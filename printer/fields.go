package printer

import (
	"fmt"
	"strings"
)

var defaultFields = []string{"path", "line", "author", "resolved", "body", "url"}

var validFields = map[string]bool{
	"path":       true,
	"line":       true,
	"startLine":  true,
	"author":     true,
	"resolved":   true,
	"outdated":   true,
	"body":       true,
	"url":        true,
	"diffHunk":   true,
	"commitOID":  true,
	"state":      true,
	"createdAt":  true,
	"updatedAt":  true,
	"diffSide":   true,
	"resolvedBy": true,
}

func ValidateFields(fields []string) error {
	var invalid []string
	for _, f := range fields {
		if !validFields[f] {
			invalid = append(invalid, f)
		}
	}
	if len(invalid) > 0 {
		valid := make([]string, 0, len(validFields))
		for k := range validFields {
			valid = append(valid, k)
		}
		return fmt.Errorf("invalid field(s): %s\nValid fields: %s", strings.Join(invalid, ", "), strings.Join(valid, ", "))
	}
	return nil
}

func resolveFields(fields []string) []string {
	if len(fields) > 0 {
		return fields
	}
	return defaultFields
}
