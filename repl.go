package main

import "strings"

func cleanInput(inputString string) []string {
	lower := strings.ToLower(inputString)
	final := strings.Fields(lower)
	return final
}
