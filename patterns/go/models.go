package main

import "time"

{{range .Entities}}
type {{.Name}} struct {
{{range .Fields}}	{{fieldName .Name}} {{.GoType}} `json:"{{toLower .Name}}"`
{{end}}	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (t *{{.Name}}) Validate() error {
	return Validate{{.Name}}(*t)
}
{{end}}
