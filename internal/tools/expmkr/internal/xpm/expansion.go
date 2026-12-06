package xpm

import (
	"bytes"
	"text/template"
)

// ExpansionInfo holds the metadata for an MPC expansion.
type ExpansionInfo struct {
	Name         string
	Identifier   string
	Title        string
	Manufacturer string
	Description  string
}

// RenderExpansion returns an expansion's Expansion.xml, made from the
// expansion template.
func (t Templates) RenderExpansion(info ExpansionInfo) (result []byte, err error) {
	tmpl, err := template.New("t").Parse(string(t.Expansion))
	if err != nil {
		return
	}
	rendered := new(bytes.Buffer)
	if err = tmpl.Execute(rendered, info); err != nil {
		return
	}
	result = rendered.Bytes()
	return
}
