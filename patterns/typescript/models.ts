{{range .Entities}}
export interface {{.Name}} {
{{range .Fields}}  {{toLower .Name}}: {{typeScriptType .GoType}};
{{end}}  createdAt: Date;
  updatedAt: Date;
}

export function validate{{.Name}}(obj: any): obj is {{.Name}} {
  return (
    typeof obj === 'object' &&
    obj !== null
    {{- range .Fields }}
    && typeof obj.{{toLower .Name}} === '{{ typeScriptTypeCheck .GoType }}'
    {{- end }}
  );
}
{{end}}
