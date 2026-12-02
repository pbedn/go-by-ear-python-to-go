package main

import (
	"fmt"
	"strings"
)

// normalizeNames keeps an uncomplicated transformation close to its use.
func normalizeNames(names []string) []string {
	result := make([]string, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		result = append(result, strings.ToLower(name))
	}
	return result
}

func main() {
	fmt.Println(normalizeNames([]string{"  Ada  ", "", " GRACE "}))
}
