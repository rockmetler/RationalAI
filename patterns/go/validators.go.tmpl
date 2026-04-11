package main

import (
	"fmt"
	"strings"
)

{{range .Entities}}
func Validate{{.Name}}(t {{.Name}}) error {
	{{- if gt (len .Fields) 0 }}
	{{- range .Fields }}
	{{- if eq (toLower .Name) "title" }}
	// Validate title
	if strings.TrimSpace(t.{{fieldName .Name}}) == "" {
		return fmt.Errorf("title is required")
	}
	if len(t.{{fieldName .Name}}) > 255 {
		return fmt.Errorf("title must be less than 255 characters")
	}
	{{- end }}
	{{- end }}
	{{- end }}
	return nil
}
{{end}}
