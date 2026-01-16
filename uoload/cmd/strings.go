package cmd

import (
	"strings"
)

func JoinStrings(str ...string) string {
	result := strings.Join(str, ",")
	return result
}
