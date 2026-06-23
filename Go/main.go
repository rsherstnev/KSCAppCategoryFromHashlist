package main

import (
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/http"
)

func main() {
	if err := Execute(); err != nil {
		fatal(err.Error())
	}
}

func runApp(cfg cliConfig) error {
	hashes, err := loadHashes(cfg.hashFile, cfg.singleHash, cfg.filesToHash)
	if err != nil {
		return err
	}

	password, err := getPassword(fmt.Sprintf("Введите пароль от учетной записи \"%s\": ", cfg.username))
	if err != nil {
		return fmt.Errorf("не удалось прочитать пароль: %w", err)
	}

	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	b64User := base64.StdEncoding.EncodeToString([]byte(cfg.username))
	b64Pass := base64.StdEncoding.EncodeToString([]byte(password))
	apiURL := fmt.Sprintf("https://%s:%s/api/v1.0/", cfg.address, cfg.port)

	session, err := authenticate(client, apiURL, b64User, b64Pass, cfg.internal)
	if err != nil {
		return fmt.Errorf("Произошла ошибка при аутентификации: %w", err)
	}
	defer endSession(client, apiURL, session)

	if err := createOrUpdateCategory(client, apiURL, session, cfg.categoryName, hashes); err != nil {
		return fmt.Errorf("Произошла ошибка при работе с категорией: %w", err)
	}

	reportSuccess("Категория с хешами была успешно импортирована!")
	return nil
}
