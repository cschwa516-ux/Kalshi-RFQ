package main

import (
	"encoding/json"
	"fmt"
)

// printJSON pretty-prints any value as indented JSON under a label.
func printJSON(label string, v any) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		fmt.Printf("%s: (marshal error: %v)\n", label, err)
		return
	}
	fmt.Printf("%s:\n%s\n", label, string(b))
}

// ptr returns a pointer to v.
func ptr[T any](v T) *T { return &v }
