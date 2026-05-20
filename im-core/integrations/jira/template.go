package jira

import (
	"bytes"
	"encoding/json"
	"text/template"

	"github.com/Masterminds/sprig/v3"
)

func renderTemplate(tpl string, data map[string]any) ([]byte, error) {
	t, err := template.
		New("jira").
		Funcs(sprig.FuncMap()). // 👈 adds toJson, etc
		Parse(tpl)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func renderToMap(tpl string, data map[string]any) (map[string]any, error) {
	rendered, err := renderTemplate(tpl, data)
	if err != nil {
		return nil, err
	}

	var payload map[string]any
	if err := json.Unmarshal(rendered, &payload); err != nil {
		return nil, err
	}

	return payload, nil
}
