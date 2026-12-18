package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("пустая строка")
	}

	if strings.Trim(trimmed, ".- \n\r") == "" {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}
