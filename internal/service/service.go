package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Функция проверяет текст на наличие только символов морзе
func isMorse(data string) bool {
	for _, char := range data {
		if char != '.' && char != '-' && char != ' ' && char != '\n' && char != '\r' && char != '\t' {
			return false
		}
	}

	return true
}

// Функция конвертирует текст в морзе или морзе в текст в зависимости от содержания
func Convert(data string) (string, error) {
	if strings.TrimSpace(data) == "" {
		return "", errors.New("Нет данных")
	}

	if isMorse(data) {
		return morse.ToText(data), nil
	}

	return morse.ToMorse(data), nil
}
