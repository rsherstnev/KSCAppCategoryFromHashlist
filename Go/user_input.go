package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"golang.org/x/term"
)

var sha256HashRegex = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)

func getPassword(prompt string) (string, error) {
	fmt.Print(prompt)

	passwordBytes, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		return "", err
	}

	fmt.Println()

	return strings.TrimSpace(string(passwordBytes)), nil
}

func validateHash(hashValue string) (string, bool) {
	if sha256HashRegex.MatchString(hashValue) {
		return hashValue, true
	}
	reportErrorf("Хеш \"%s\" не соответствует формату SHA-256 и будет пропущен при обработке программой!", hashValue)
	return "", false
}

func loadHashesFromFile(hashFilePath string) ([]string, error) {
	absPath, err := filepath.Abs(hashFilePath)
	if err != nil {
		absPath = hashFilePath
	}
	reportInfo("Считывание файла %s...", absPath)

	file, err := os.Open(hashFilePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var hashes []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		hashValue := strings.TrimRight(scanner.Text(), "\r\n")
		if hashValue == "" {
			continue
		}
		if validated, ok := validateHash(hashValue); ok {
			hashes = append(hashes, validated)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return hashes, nil
}

func computeSHA256(filePath string) (string, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		absPath = filePath
	}
	reportInfo("Вычисление SHA-256 для файла %s...", absPath)

	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	buf := make([]byte, 8192)
	for {
		n, readErr := file.Read(buf)
		if n > 0 {
			if _, err := hasher.Write(buf[:n]); err != nil {
				return "", err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func loadHashes(hashFilePath, singleHash string, filesToHash []string) ([]string, error) {
	var hashes []string

	if hashFilePath != "" {
		fileHashes, err := loadHashesFromFile(hashFilePath)
		if err != nil {
			return nil, fmt.Errorf("произошла ошибка при чтении файла хешей: %w", err)
		}
		hashes = append(hashes, fileHashes...)
	}

	if singleHash != "" {
		if validated, ok := validateHash(singleHash); ok {
			hashes = append(hashes, validated)
		}
	}

	for _, filePath := range filesToHash {
		hash, err := computeSHA256(filePath)
		if err != nil {
			return nil, fmt.Errorf("произошла ошибка при вычислении SHA-256: %w", err)
		}
		hashes = append(hashes, hash)
	}

	if len(hashes) == 0 {
		return nil, errors.New("не указано ни одного валидного SHA-256 хеша; используйте --hash-file, --hash и/или --file-to-hash")
	}

	return hashes, nil
}
