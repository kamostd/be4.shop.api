package templates

import (
	"bytes"
	"text/template"
)

const (
	templateName = "notification"
	templatePath = "static/*.tmpl"
)

const (
	resetPasswordTemplate = "restore_password.tmpl"
)

type TemplateRenderer struct {
	tpl *template.Template
}

func NewTemplateRenderer() *TemplateRenderer {
	tpl := template.Must(
		template.
			New(templateName).
			Option("missingkey=error").
			ParseGlob(templatePath),
	)

	return &TemplateRenderer{
		tpl: tpl,
	}
}

func (t TemplateRenderer) RenderRestorePassword(data any) (string, error) {
	var buf bytes.Buffer

	if err := t.tpl.ExecuteTemplate(&buf, resetPasswordTemplate, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}
