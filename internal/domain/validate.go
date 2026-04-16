package domain

import "strings"

func CheckNotEmpty(field string) bool {
	if strings.TrimSpace(field) == "" {
		return false
	}
	return true
}
