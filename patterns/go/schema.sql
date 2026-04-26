-- Schema Migrations Tracking Table
CREATE TABLE IF NOT EXISTS schema_migrations (
	version VARCHAR(255) PRIMARY KEY,
	description VARCHAR(1000),
	applied_at TIMESTAMP DEFAULT NOW()
);

{{range .Entities}}
CREATE TABLE IF NOT EXISTS {{toLower .Name}}s (
	id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
{{range .Fields}}	{{toLower .Name}} {{fieldTypeToSQL .GoType}},
{{end}}	created_at TIMESTAMP DEFAULT NOW(),
	updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_{{toLower .Name}}s_created_at ON {{toLower .Name}}s(created_at);
{{end}}
