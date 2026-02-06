package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert автоматически определяет тип входных данных.
// Если входные данные представлены в виде кода Морзе —
// конвертирует их в текст.
// Если входные данные представлены в виде обычного текста —
// конвертирует их в код Морзе.
func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("input is empty")
	}

	if isMorse(input) {
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil
}

// isMorse проверяет, состоит ли строка только из допустимых
// символов кода Морзе: точек, тире и пробелов.
func isMorse(s string) bool {
	for _, r := range s {
		if r != '.' && r != '-' && r != ' ' {
			return false
		}
	}
	return true
}
