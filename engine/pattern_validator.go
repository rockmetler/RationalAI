package engine

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"

	"codegen/workers"
)

// PatternValidationResult represents the outcome of a single validation gate.
type PatternValidationResult struct {
	Passed     bool   // true if validation passed
	Stage      string // "template_syntax", "template_render", "compile", or "lint"
	Summary    string // one-line error summary
	FullOutput string // full stderr/stdout for LLM context
}

// Fixture data used for template validation.
// Mirrors the structure in workers/multilang_test.go TestAllTemplatesRender.
var patternFixture = map[string]interface{}{
	"Entities": []*workers.EntityContext{{
		Name: "TestEntity",
		Fields: []*workers.FieldContext{
			{Name: "id", GoType: "string", ZeroValue: `""`},
			{Name: "name", GoType: "string", ZeroValue: `""`},
		},
	}},
	"Endpoints": []*workers.EndpointContext{
		{Name: "List", Method: "GET", Path: "/items"},
		{Name: "Create", Method: "POST", Path: "/items"},
	},
	"Fields":      []*workers.FieldContext{{Name: "id", GoType: "string", ZeroValue: `""`}},
	"Name":        "TestEntity",
	"ProjectName": "test-project",
	"Expression":  "x > 0",
	"TrueValue":   "true",
	"FalseValue":  "false",
	"Field":       "id",
	"TableName":   "items",
	"HandlerName": "ListItems",
}

// Scaffold and config file stubs as string constants.

const goModStub = `module probe

go 1.21
`

const csprojStub = `<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <OutputType>Library</OutputType>
    <TargetFramework>net8.0</TargetFramework>
    <Nullable>enable</Nullable>
    <ImplicitUsings>enable</ImplicitUsings>
    <TreatWarningsAsErrors>true</TreatWarningsAsErrors>
  </PropertyGroup>
</Project>
`

const packageJSONStub = `{
  "name": "probe",
  "version": "1.0.0",
  "scripts": { "build": "tsc" },
  "devDependencies": { "typescript": "^5.0.0", "@types/node": "^20.0.0" }
}
`

const tsconfigStub = `{
  "compilerOptions": {
    "target": "ES2020",
    "module": "commonjs",
    "strict": true,
    "outDir": "./dist",
    "esModuleInterop": true
  }
}
`

const golangciConfigYAML = `linters:
  enable:
    - errcheck
    - govet
    - staticcheck
    - gofmt

linters-settings:
  govet:
    check-shadowing: true

issues:
  exclude-use-default: false
`

const eslintConfigJSON = `{
  "env": { "node": true, "es2021": true },
  "parser": "@typescript-eslint/parser",
  "plugins": ["@typescript-eslint"],
  "extends": ["eslint:recommended", "plugin:@typescript-eslint/recommended"],
  "rules": { "no-unused-vars": "error" }
}
`

// validateTemplate checks template syntax and render.
func validateTemplate(content string) *PatternValidationResult {
	// Gate 1: Parse
	tmpl, err := template.New("probe").Funcs(workers.FuncMap).Parse(content)
	if err != nil {
		return &PatternValidationResult{
			Passed:     false,
			Stage:      "template_syntax",
			Summary:    err.Error(),
			FullOutput: err.Error(),
		}
	}

	// Gate 2: Render with defer recover for panics
	var buf bytes.Buffer
	defer func() {
		if r := recover(); r != nil {
			// Panic during render
		}
	}()

	err = tmpl.Execute(&buf, patternFixture)
	if err != nil {
		return &PatternValidationResult{
			Passed:     false,
			Stage:      "template_render",
			Summary:    err.Error(),
			FullOutput: err.Error(),
		}
	}

	return &PatternValidationResult{
		Passed: true,
		Stage:  "template_render",
	}
}

// validateCompile renders the template, writes project scaffold, and runs compile.
func validateCompile(content, language, extension, tmpDir string) *PatternValidationResult {
	// Render template with fixture data
	tmpl, err := template.New("probe").Funcs(workers.FuncMap).Parse(content)
	if err != nil {
		return &PatternValidationResult{
			Passed:     false,
			Stage:      "compile",
			Summary:    "Failed to parse template during compile gate: " + err.Error(),
			FullOutput: err.Error(),
		}
	}

	var renderedBuf bytes.Buffer
	err = tmpl.Execute(&renderedBuf, patternFixture)
	if err != nil {
		return &PatternValidationResult{
			Passed:     false,
			Stage:      "compile",
			Summary:    "Failed to render template during compile gate: " + err.Error(),
			FullOutput: err.Error(),
		}
	}

	rendered := renderedBuf.String()

	// Write scaffold based on language
	switch language {
	case "go":
		if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModStub), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write go.mod: " + err.Error(),
				FullOutput: err.Error(),
			}
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "probe.go"), []byte(rendered), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write probe.go: " + err.Error(),
				FullOutput: err.Error(),
			}
		}

		cmd := exec.Command("go", "build", ".")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}

	case "csharp", "c#":
		if err := os.WriteFile(filepath.Join(tmpDir, "Probe.csproj"), []byte(csprojStub), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write .csproj: " + err.Error(),
				FullOutput: err.Error(),
			}
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "Probe.cs"), []byte(rendered), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write .cs file: " + err.Error(),
				FullOutput: err.Error(),
			}
		}

		cmd := exec.Command("dotnet", "build")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}

	case "python":
		if err := os.WriteFile(filepath.Join(tmpDir, "requirements.txt"), []byte(""), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write requirements.txt: " + err.Error(),
				FullOutput: err.Error(),
			}
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "probe.py"), []byte(rendered), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write probe.py: " + err.Error(),
				FullOutput: err.Error(),
			}
		}

		cmd := exec.Command("python", "-m", "py_compile", "probe.py")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}

	case "typescript":
		if err := os.WriteFile(filepath.Join(tmpDir, "package.json"), []byte(packageJSONStub), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write package.json: " + err.Error(),
				FullOutput: err.Error(),
			}
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "tsconfig.json"), []byte(tsconfigStub), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write tsconfig.json: " + err.Error(),
				FullOutput: err.Error(),
			}
		}
		if err := os.WriteFile(filepath.Join(tmpDir, "probe.ts"), []byte(rendered), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "Failed to write probe.ts: " + err.Error(),
				FullOutput: err.Error(),
			}
		}

		// npm install + tsc
		cmdInstall := exec.Command("npm", "install", "--prefix", tmpDir)
		if out, err := cmdInstall.CombinedOutput(); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    "npm install failed: " + firstLine(string(out)),
				FullOutput: string(out),
			}
		}

		cmd := exec.Command("npx", "tsc", "--noEmit")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "compile",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}
	}

	return &PatternValidationResult{
		Passed: true,
		Stage:  "compile",
	}
}

// validateLint runs language-specific linters.
func validateLint(language, tmpDir string) *PatternValidationResult {
	switch language {
	case "go":
		// Write golangci-lint config
		if err := os.WriteFile(filepath.Join(tmpDir, ".golangci.yml"), []byte(golangciConfigYAML), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "lint",
				Summary:    "Failed to write .golangci.yml: " + err.Error(),
				FullOutput: err.Error(),
			}
		}

		// Check if golangci-lint is on PATH
		if _, err := exec.LookPath("golangci-lint"); err != nil {
			return &PatternValidationResult{
				Passed:     true,
				Stage:      "lint",
				Summary:    "golangci-lint not installed (skipped)",
				FullOutput: "",
			}
		}

		cmd := exec.Command("golangci-lint", "run", "./...")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "lint",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}

	case "typescript":
		// Write eslint config
		if err := os.WriteFile(filepath.Join(tmpDir, ".eslintrc.json"), []byte(eslintConfigJSON), 0644); err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "lint",
				Summary:    "Failed to write .eslintrc.json: " + err.Error(),
				FullOutput: err.Error(),
			}
		}

		// Check if npx is available
		if _, err := exec.LookPath("npx"); err != nil {
			return &PatternValidationResult{
				Passed:     true,
				Stage:      "lint",
				Summary:    "npx not installed (skipped)",
				FullOutput: "",
			}
		}

		cmd := exec.Command("npx", "eslint", "--ext", ".ts", ".")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "lint",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}

	case "python":
		// Check if pylint is on PATH
		if _, err := exec.LookPath("pylint"); err != nil {
			return &PatternValidationResult{
				Passed:     true,
				Stage:      "lint",
				Summary:    "pylint not installed (skipped)",
				FullOutput: "",
			}
		}

		cmd := exec.Command("pylint", "--fail-under=8", "probe.py")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "lint",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}

	case "csharp", "c#":
		// For C#, use dotnet build with warnings-as-errors
		cmd := exec.Command("dotnet", "build", "/p:TreatWarningsAsErrors=true", "/p:EnforceCodeStyleInBuild=true")
		cmd.Dir = tmpDir
		out, err := cmd.CombinedOutput()
		if err != nil {
			return &PatternValidationResult{
				Passed:     false,
				Stage:      "lint",
				Summary:    firstLine(string(out)),
				FullOutput: string(out),
			}
		}
	}

	return &PatternValidationResult{
		Passed: true,
		Stage:  "lint",
	}
}

// Helper to extract first line of multi-line output for concise summaries.
func firstLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > 0 {
		return lines[0]
	}
	return ""
}
