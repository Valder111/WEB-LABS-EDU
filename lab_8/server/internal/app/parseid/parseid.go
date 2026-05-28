package parseid

import (
	"fmt"
	"strconv"
)

// Uint парсит положительный десятичный ID из сегмента пути или строки запроса.
func Uint(s string) (uint, error) {
	s = trim(s)
	if s == "" {
		return 0, fmt.Errorf("invalid id")
	}
	id, err := strconv.ParseUint(s, 10, 32)
	if err != nil || id == 0 {
		return 0, fmt.Errorf("invalid id")
	}
	return uint(id), nil
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	return s
}
