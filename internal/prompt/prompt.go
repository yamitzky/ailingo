package prompt

import (
	"fmt"
	"path/filepath"
	"strings"
	"text/template"
)

type PromptBuilder struct {
	templates map[string]*template.Template
}

type PromptData struct {
	InputPath      string
	InputText      string
	SourceLanguage string
	TargetLanguage string
	Request        string
	CurrentText    string
}

func NewPromptBuilder() (*PromptBuilder, error) {
	templates := make(map[string]*template.Template)
	templateFiles := []string{"translate", "edit"}

	for _, name := range templateFiles {
		tmpl, err := template.New(name).ParseFiles(filepath.Join("prompts", name+".txt"))
		if err != nil {
			return nil, fmt.Errorf("error parsing template %s: %v", name, err)
		}
		templates[name] = tmpl
	}

	return &PromptBuilder{
		templates: templates,
	}, nil
}

func (pb *PromptBuilder) Build(
	data *PromptData,
) (string, error) {
	var templateName string
	if data.CurrentText != "" {
		templateName = "edit"
	} else {
		templateName = "translate"
	}

	tmpl, ok := pb.templates[templateName]
	if !ok {
		return "", fmt.Errorf("template %s not found", templateName)
	}

	var result strings.Builder
	if err := tmpl.Execute(&result, data); err != nil {
		return "", fmt.Errorf("error executing template: %v", err)
	}

	return result.String(), nil
}
