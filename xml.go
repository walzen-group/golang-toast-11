package toast

import (
	"bytes"
	"encoding/xml"
	"strconv"
)

func (n *Notification) buildXML() (string, error) {
	var b bytes.Buffer

	b.WriteString("<toast")
	writeAttr(&b, "scenario", n.Scenario)
	writeAttr(&b, "activationType", n.ActivationType)
	writeAttr(&b, "launch", n.ActivationArguments)
	writeAttr(&b, "duration", string(n.Duration))
	b.WriteString(">\n")

	if n.Header.Id != "" || n.Header.Title != "" || n.Header.Arguments != "" {
		b.WriteString("  <header")
		writeAttr(&b, "id", n.Header.Id)
		writeAttr(&b, "title", n.Header.Title)
		writeAttr(&b, "arguments", n.Header.Arguments)
		b.WriteString("/>\n")
	}

	b.WriteString("  <visual>\n    <binding template=\"ToastGeneric\">\n")

	if n.Banner != "" {
		b.WriteString("      <image")
		writeAttr(&b, "placement", "hero")
		writeAttr(&b, "src", n.Banner)
		b.WriteString("/>\n")
	}
	if n.Icon != "" {
		b.WriteString("      <image")
		writeAttr(&b, "placement", "appLogoOverride")
		writeAttr(&b, "src", n.Icon)
		b.WriteString("/>\n")
	}
	if n.Title != "" {
		writeTextElement(&b, "      <text", "", n.Title)
	}
	if n.Message != "" {
		writeTextElement(&b, "      <text", "", n.Message)
	}
	if n.Image != "" {
		b.WriteString("      <image")
		writeAttr(&b, "src", n.Image)
		b.WriteString("/>\n")
	}
	if n.Attribution != "" {
		writeTextElement(&b, "      <text", "attribution", n.Attribution)
	}
	if n.ProgressBar.Title != "" || n.ProgressBar.Value != 0 ||
		n.ProgressBar.ValueStringOverride != "" || n.ProgressBar.Status != "" {
		b.WriteString("      <progress")
		writeAttr(&b, "title", n.ProgressBar.Title)
		writeAttr(&b, "value", strconv.FormatFloat(float64(n.ProgressBar.Value), 'g', -1, 32))
		writeAttr(&b, "valueStringOverride", n.ProgressBar.ValueStringOverride)
		writeAttr(&b, "status", n.ProgressBar.Status)
		b.WriteString("/>\n")
	}

	b.WriteString("    </binding>\n  </visual>\n")

	if n.Audio == Silent {
		b.WriteString("  <audio silent=\"true\" />\n")
	} else {
		b.WriteString("  <audio")
		writeAttr(&b, "src", string(n.Audio))
		writeAttr(&b, "loop", strconv.FormatBool(n.Loop))
		b.WriteString(" />\n")
	}

	if len(n.Actions) > 0 {
		b.WriteString("  <actions>\n")
		if n.Input.Id != "" || n.Input.Type != "" || n.Input.DefaultInput != "" {
			b.WriteString("    <input")
			writeAttr(&b, "id", n.Input.Id)
			writeAttr(&b, "type", n.Input.Type)
			writeAttr(&b, "defaultInput", n.Input.DefaultInput)
			b.WriteString(">\n")
			for _, selection := range n.Input.Selections {
				b.WriteString("      <selection")
				writeAttr(&b, "id", selection.Id)
				writeAttr(&b, "content", selection.Content)
				b.WriteString("/>\n")
			}
			b.WriteString("    </input>\n")
		}
		for _, action := range n.Actions {
			b.WriteString("    <action")
			writeAttr(&b, "activationType", action.Type)
			writeAttr(&b, "content", action.Label)
			writeAttr(&b, "arguments", action.Arguments)
			b.WriteString("/>\n")
		}
		b.WriteString("  </actions>\n")
	}

	b.WriteString("</toast>")
	return b.String(), nil
}

func writeAttr(b *bytes.Buffer, name, value string) {
	b.WriteByte(' ')
	b.WriteString(name)
	b.WriteString("=\"")
	writeEscaped(b, value)
	b.WriteByte('"')
}

func writeTextElement(b *bytes.Buffer, prefix, placement, value string) {
	b.WriteString(prefix)
	if placement != "" {
		writeAttr(b, "placement", placement)
	}
	b.WriteByte('>')
	writeEscaped(b, value)
	b.WriteString("</text>\n")
}

func writeEscaped(b *bytes.Buffer, s string) {
	// bytes.Buffer writes never fail. EscapeText also replaces XML-invalid
	// control characters with the Unicode replacement character.
	_ = xml.EscapeText(b, []byte(s))
}
