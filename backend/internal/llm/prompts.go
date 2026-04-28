package llm

import (
	"bytes"
	"embed"
	"fmt"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

var prompts = template.Must(
	template.New("prompts").
		ParseFS(templateFS, "templates/*.tmpl"),
)

// Render renders a named prompt template with the given data.
func Render(name string, data any) (string, error) {
	var b bytes.Buffer
	t := prompts.Lookup(name)
	if t == nil {
		return "", fmt.Errorf("prompt template not found: %s", name)
	}
	if err := t.Execute(&b, data); err != nil {
		return "", err
	}
	return b.String(), nil
}
