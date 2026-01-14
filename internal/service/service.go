package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", errors.New("empty input")
	}

	morseResult := morse.ToText(input)

	if morseResult != "" && morseResult != input {
		return morseResult, nil
	}

	textResult := morse.ToMorse(input)
	if textResult == "" {
		return "", errors.New("error convert")
	}

	return textResult, nil
}
