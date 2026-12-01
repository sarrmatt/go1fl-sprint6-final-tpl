package service

import (
	"errors"
	"strings"

	"github.com/sarrmatt/go1fl-sprint6-final-tpl/pkg/morse"
)

// isMorseCode проверяет, состоит ли строка только из символов азбуки Морзе:
// точек, тире и пробелов.
func isMorseCode(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune(".- ", r) {
			return false
		}
	}
	return true
}

// Convert принимает строку, сам определяет код Морзе или обычный текст и конвертирует.
func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("пустой входной файл")
	}

	if isMorseCode(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}
