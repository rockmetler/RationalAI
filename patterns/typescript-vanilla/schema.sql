{{range .Entities}}
-- {{.Name}} table
CREATE TABLE {{toLower .Name}}s (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  {{range .Fields}}
  {{toLower .Name}} {{fieldTypeToSQL .GoType}},
  {{end}}
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes
CREATE INDEX idx_{{toLower .Name}}s_created_at ON {{toLower .Name}}s(created_at);

{{end}}
