package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func compileExpression(hashes []string) []Inclusion {
	expressions := make([]Inclusion, 0, len(hashes))
	for _, hash := range hashes {
		expr := Inclusion{
			Type: "params",
			Value: InclusionValue{
				ExType: 3,
				Str2:   hash,
				StrOp:  0,
			},
		}
		expressions = append(expressions, expr)
	}
	return expressions
}

func getHashList(response GetCategoryResponse) []string {
	hashList := make([]string, 0)
	for _, inclusion := range response.PCategory.Inclusions {
		if inclusion.Value.Str2 != "" {
			hashList = append(hashList, inclusion.Value.Str2)
		}
	}
	return hashList
}

func authenticate(client *http.Client, apiURL, b64User, b64Pass string, internal bool) (string, error) {
	url := apiURL + "Session.StartSession"

	isInternal := "0"
	if internal {
		isInternal = "1"
	}

	headers := map[string]string{
		"Authorization": fmt.Sprintf(`KSCBasic user="%s", pass="%s", internal="%s"`,
			b64User, b64Pass, isInternal),
	}

	req, err := http.NewRequest("POST", url, strings.NewReader("{}"))
	if err != nil {
		return "", err
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 {
		mfaHeader := resp.Header.Get("X-KSC-Session")
		if mfaHeader == "" {
			return "", fmt.Errorf("MFA required but no X-KSC-Session header provided")
		}

		reportWarning("На аккаунте включена двухфакторная аутентификация! Введите код для аутентификации: ")
		var mfaCode string
		fmt.Scanln(&mfaCode)

		mfaReq, err := http.NewRequest("POST", url, strings.NewReader("{}"))
		if err != nil {
			return "", err
		}

		mfaReq.Header.Set("X-KSC-Session", mfaHeader)
		mfaReq.Header.Set("Authorization", fmt.Sprintf(`KSCMFA totp="%s"`, mfaCode))

		mfaResp, err := client.Do(mfaReq)
		if err != nil {
			return "", err
		}
		defer mfaResp.Body.Close()

		if mfaResp.StatusCode != 200 {
			return "", fmt.Errorf("MFA authentication failed")
		}

		var mfaSessionResp SessionResponse
		if err := json.NewDecoder(mfaResp.Body).Decode(&mfaSessionResp); err != nil {
			return "", err
		}

		if mfaSessionResp.PxgRetVal == "" {
			return "", fmt.Errorf("no session token returned after MFA")
		}

		return mfaSessionResp.PxgRetVal, nil
	}

	var sessionResp SessionResponse
	if err := json.NewDecoder(resp.Body).Decode(&sessionResp); err != nil {
		return "", err
	}

	if sessionResp.PxgRetVal == "" {
		return "", fmt.Errorf("no session token returned")
	}

	return sessionResp.PxgRetVal, nil
}

func unique(strSlice []string) []string {
	keys := make(map[string]bool)
	list := []string{}

	for _, entry := range strSlice {
		if _, value := keys[entry]; !value {
			keys[entry] = true
			list = append(list, entry)
		}
	}

	return list
}

func createOrUpdateCategory(client *http.Client, apiURL, session, categoryName string, hashes []string) error {
	category := Category{
		Name:         categoryName,
		CategoryType: 0,
		Inclusions:   compileExpression(hashes),
	}

	url := apiURL + "FileCategorizer2.CreateCategory"

	reqBody, err := json.Marshal(map[string]Category{"pCategory": category})
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, strings.NewReader(string(reqBody)))
	if err != nil {
		return err
	}

	req.Header.Set("X-KSC-Session", session)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	var response map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		resp.Body.Close()
		return err
	}
	resp.Body.Close()

	if errorData, ok := response["PxgError"]; ok {
		errorMap, ok := errorData.(map[string]interface{})
		if !ok {
			return fmt.Errorf("unexpected error format")
		}

		var errorCode int
		if code, ok := errorMap["code"].(float64); ok {
			errorCode = int(code)
		} else if code, ok := errorMap["code"].(int); ok {
			errorCode = code
		} else {
			return fmt.Errorf("unexpected error code format")
		}

		if errorCode == 1224 {
			const maxScan = 500000
			for categoryID := 0; categoryID < maxScan; categoryID++ {
				getCategoryURL := apiURL + "FileCategorizer2.GetCategory"
				getReqBody, _ := json.Marshal(map[string]int{"nCategoryId": categoryID})

				getReq, _ := http.NewRequest("POST", getCategoryURL, strings.NewReader(string(getReqBody)))
				getReq.Header.Set("X-KSC-Session", session)

				getResp, err := client.Do(getReq)
				if err != nil {
					return err
				}

				var getCategoryResp GetCategoryResponse
				if err := json.NewDecoder(getResp.Body).Decode(&getCategoryResp); err != nil {
					getResp.Body.Close()
					continue
				}
				getResp.Body.Close()

				if getCategoryResp.PxgError != nil {
					continue
				}

				if getCategoryResp.PCategory.Name == categoryName {
					existingHashes := getHashList(getCategoryResp)

					combinedHashes := unique(append(hashes, existingHashes...))

					updatedCategory := Category{
						Name:         categoryName,
						CategoryType: 0,
						Inclusions:   compileExpression(combinedHashes),
					}

					updateURL := apiURL + "FileCategorizer2.UpdateCategory"
					updateReqBody, _ := json.Marshal(map[string]interface{}{
						"nCategoryId": categoryID,
						"pCategory":   updatedCategory,
					})

					updateReq, _ := http.NewRequest("POST", updateURL, strings.NewReader(string(updateReqBody)))
					updateReq.Header.Set("X-KSC-Session", session)

					updateResp, err := client.Do(updateReq)
					if err != nil {
						return err
					}
					defer updateResp.Body.Close()

					var updateResponse map[string]interface{}
					if err := json.NewDecoder(updateResp.Body).Decode(&updateResponse); err != nil {
						return err
					}

					if _, hasError := updateResponse["PxgError"]; hasError {
						return fmt.Errorf("failed to update category")
					}

					return nil
				}

			}

			return fmt.Errorf("категория с таким именем не найдена для обновления (код 1224 при создании)")
		}

		return fmt.Errorf("API error: %v", errorMap["message"])
	}

	return nil
}

func endSession(client *http.Client, apiURL, session string) {
	url := apiURL + "Session.EndSession"

	req, err := http.NewRequest("POST", url, strings.NewReader("{}"))
	if err != nil {
		reportWarning("Failed to create end session request: %v", err)
		return
	}

	req.Header.Set("X-KSC-Session", session)

	resp, err := client.Do(req)
	if err != nil {
		reportWarning("Failed to end session: %v", err)
		return
	}

	resp.Body.Close()
}
