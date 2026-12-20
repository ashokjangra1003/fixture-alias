package main

import (
	"fmt"
)

type Input struct {
	Fields []string            `json:"fields"`
	Rows   []map[string]string `json:"rows"`
}

// Alias replaces repeated fixture identifiers with stable labels while preserving relationships between rows.
func Alias(in Input) ([]map[string]string, error) {
	var zero []map[string]string
	labels := map[string]map[string]string{}
	for _, field := range in.Fields {
		if field == "" || labels[field] != nil {
			return zero, fmt.Errorf("invalid or duplicate field")
		}
		labels[field] = map[string]string{}
	}
	out := []map[string]string{}
	for _, r := range in.Rows {
		copy := map[string]string{}
		for k, v := range r {
			if lookup, ok := labels[k]; ok && v != "" {
				if _, found := lookup[v]; !found {
					lookup[v] = fmt.Sprintf("%s-%03d", k, len(lookup)+1)
				}
				v = lookup[v]
			}
			copy[k] = v
		}
		out = append(out, copy)
	}
	return out, nil
}
