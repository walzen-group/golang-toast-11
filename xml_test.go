package toast

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

type parsedToast struct {
	XMLName        xml.Name      `xml:"toast"`
	Scenario       string        `xml:"scenario,attr"`
	ActivationType string        `xml:"activationType,attr"`
	Launch         string        `xml:"launch,attr"`
	Duration       string        `xml:"duration,attr"`
	Header         *parsedHeader `xml:"header"`
	Visual         struct {
		Binding struct {
			Template string `xml:"template,attr"`
			Images   []struct {
				Placement string `xml:"placement,attr"`
				Src       string `xml:"src,attr"`
			} `xml:"image"`
			Texts []struct {
				Placement string `xml:"placement,attr"`
				Value     string `xml:",chardata"`
			} `xml:"text"`
			Progress *struct {
				Title               string `xml:"title,attr"`
				Value               string `xml:"value,attr"`
				ValueStringOverride string `xml:"valueStringOverride,attr"`
				Status              string `xml:"status,attr"`
			} `xml:"progress"`
		} `xml:"binding"`
	} `xml:"visual"`
	Audio struct {
		Src    string `xml:"src,attr"`
		Loop   string `xml:"loop,attr"`
		Silent string `xml:"silent,attr"`
	} `xml:"audio"`
	Actions *struct {
		Input *struct {
			ID           string `xml:"id,attr"`
			Type         string `xml:"type,attr"`
			DefaultInput string `xml:"defaultInput,attr"`
			Selections   []struct {
				ID      string `xml:"id,attr"`
				Content string `xml:"content,attr"`
			} `xml:"selection"`
		} `xml:"input"`
		Actions []struct {
			ActivationType string `xml:"activationType,attr"`
			Content        string `xml:"content,attr"`
			Arguments      string `xml:"arguments,attr"`
		} `xml:"action"`
	} `xml:"actions"`
}

type parsedHeader struct {
	ID        string `xml:"id,attr"`
	Title     string `xml:"title,attr"`
	Arguments string `xml:"arguments,attr"`
}

func parseToastXML(t *testing.T, xmlText string) parsedToast {
	t.Helper()

	decoder := xml.NewDecoder(strings.NewReader(xmlText))
	allowed := map[string]bool{
		"toast": true, "header": true, "visual": true, "binding": true,
		"image": true, "text": true, "progress": true, "audio": true,
		"actions": true, "input": true, "selection": true, "action": true,
	}
	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			t.Fatalf("generated XML is not well formed: %v\n%s", err, xmlText)
		}
		if start, ok := token.(xml.StartElement); ok && !allowed[start.Name.Local] {
			t.Fatalf("generated XML contains unexpected element %q:\n%s", start.Name.Local, xmlText)
		}
	}

	var parsed parsedToast
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		t.Fatalf("unmarshal generated XML: %v\n%s", err, xmlText)
	}
	return parsed
}

func TestBuildXMLDefaults(t *testing.T) {
	n := Notification{Title: "Hello"}
	n.applyDefaults()
	if n.ActivationType != "protocol" {
		t.Fatalf("ActivationType default = %q, want protocol", n.ActivationType)
	}
	if n.Duration != Short {
		t.Fatalf("Duration default = %q, want short", n.Duration)
	}
	if n.Audio != Default {
		t.Fatalf("Audio default = %q, want %q", n.Audio, Default)
	}

	xmlText, err := n.buildXML()
	if err != nil {
		t.Fatalf("buildXML: %v", err)
	}
	parsed := parseToastXML(t, xmlText)
	if parsed.ActivationType != "protocol" || parsed.Duration != "short" || parsed.Launch != "" {
		t.Fatalf("unexpected toast attrs: activationType=%q duration=%q launch=%q",
			parsed.ActivationType, parsed.Duration, parsed.Launch)
	}
	if parsed.Audio.Src != string(Default) || parsed.Audio.Loop != "false" || parsed.Audio.Silent != "" {
		t.Fatalf("unexpected default audio: %+v", parsed.Audio)
	}
	if len(parsed.Visual.Binding.Texts) != 1 || parsed.Visual.Binding.Texts[0].Value != "Hello" {
		t.Fatalf("unexpected texts: %+v", parsed.Visual.Binding.Texts)
	}
	if parsed.Header != nil || parsed.Actions != nil || parsed.Visual.Binding.Progress != nil {
		t.Fatalf("optional elements should be absent: header=%+v actions=%+v progress=%+v",
			parsed.Header, parsed.Actions, parsed.Visual.Binding.Progress)
	}
}

func TestBuildXMLFeatures(t *testing.T) {
	n := Notification{
		AppID:   "Walzen Ntfy (High Prio)",
		Title:   "🚨 Alert",
		Message: "line one\nline two",
		Header: Header{
			Id:        "42",
			Title:     "Camping",
			Arguments: "action=open&id=42",
		},
		Banner: `C:\images\banner.png`,
		Image:  `C:\images\inline.png`,
		ProgressBar: ProgressBar{
			Title:               "Weekly playlist",
			Value:               0.6,
			Status:              "Downloading...",
			ValueStringOverride: "15/26 songs",
		},
		Attribution:         "via ntfy.sh/walzen",
		Icon:                `C:\images\icon.ico`,
		ActivationType:      "protocol",
		Scenario:            "reminder",
		ActivationArguments: "https://ntfy.sh/walzen",
		Actions: []Action{
			{Type: "protocol", Label: "Go to Event Source", Arguments: "https://example.com/event", HintInputId: "1"},
			{Type: "protocol", Label: "View Attachment", Arguments: "https://example.com/file", HintInputId: "2"},
		},
		Input: Input{
			Id:           "snoozeTime",
			Type:         "selection",
			DefaultInput: "15",
			Selections: []Selection{
				{Id: "1", Content: "1 minute"},
				{Id: "15", Content: "15 minutes"},
			},
		},
		Audio:    Mail,
		Loop:     true,
		Duration: Long,
	}
	n.applyDefaults()

	xmlText, err := n.buildXML()
	if err != nil {
		t.Fatalf("buildXML: %v", err)
	}
	parsed := parseToastXML(t, xmlText)

	if parsed.Scenario != "reminder" || parsed.ActivationType != "protocol" ||
		parsed.Launch != "https://ntfy.sh/walzen" || parsed.Duration != "long" {
		t.Fatalf("unexpected toast attrs: %+v", parsed)
	}
	if parsed.Header == nil || parsed.Header.ID != "42" || parsed.Header.Title != "Camping" ||
		parsed.Header.Arguments != "action=open&id=42" {
		t.Fatalf("unexpected header: %+v", parsed.Header)
	}

	images := parsed.Visual.Binding.Images
	if len(images) != 3 {
		t.Fatalf("got %d images, want 3: %+v", len(images), images)
	}
	if images[0].Placement != "hero" || images[0].Src != `C:\images\banner.png` ||
		images[1].Placement != "appLogoOverride" || images[1].Src != `C:\images\icon.ico` ||
		images[2].Placement != "" || images[2].Src != `C:\images\inline.png` {
		t.Fatalf("unexpected images: %+v", images)
	}

	texts := parsed.Visual.Binding.Texts
	if len(texts) != 3 {
		t.Fatalf("got %d texts, want 3: %+v", len(texts), texts)
	}
	if texts[0].Placement != "" || texts[0].Value != "🚨 Alert" ||
		texts[1].Placement != "" || texts[1].Value != "line one\nline two" ||
		texts[2].Placement != "attribution" || texts[2].Value != "via ntfy.sh/walzen" {
		t.Fatalf("unexpected texts: %+v", texts)
	}

	progress := parsed.Visual.Binding.Progress
	if progress == nil || progress.Title != "Weekly playlist" || progress.Value != "0.6" ||
		progress.Status != "Downloading..." || progress.ValueStringOverride != "15/26 songs" {
		t.Fatalf("unexpected progress: %+v", progress)
	}

	if parsed.Audio.Src != string(Mail) || parsed.Audio.Loop != "true" || parsed.Audio.Silent != "" {
		t.Fatalf("unexpected audio: %+v", parsed.Audio)
	}

	if parsed.Actions == nil || parsed.Actions.Input == nil {
		t.Fatalf("missing actions or input: %+v", parsed.Actions)
	}
	input := parsed.Actions.Input
	if input.ID != "snoozeTime" || input.Type != "selection" || input.DefaultInput != "15" ||
		len(input.Selections) != 2 || input.Selections[1].ID != "15" || input.Selections[1].Content != "15 minutes" {
		t.Fatalf("unexpected input: %+v", input)
	}
	if len(parsed.Actions.Actions) != 2 {
		t.Fatalf("got %d actions, want 2", len(parsed.Actions.Actions))
	}
	first := parsed.Actions.Actions[0]
	second := parsed.Actions.Actions[1]
	if first.ActivationType != "protocol" || first.Content != "Go to Event Source" ||
		first.Arguments != "https://example.com/event" ||
		second.ActivationType != "protocol" || second.Content != "View Attachment" ||
		second.Arguments != "https://example.com/file" {
		t.Fatalf("unexpected actions: %+v", parsed.Actions.Actions)
	}
}

func TestBuildXMLSilentAudio(t *testing.T) {
	n := Notification{Title: "Quiet", Audio: Silent, Duration: Long, Loop: true}
	n.applyDefaults()
	xmlText, err := n.buildXML()
	if err != nil {
		t.Fatalf("buildXML: %v", err)
	}
	parsed := parseToastXML(t, xmlText)
	if parsed.Audio.Silent != "true" || parsed.Audio.Src != "" || parsed.Audio.Loop != "" {
		t.Fatalf("unexpected silent audio: %+v", parsed.Audio)
	}
}

func TestBuildXMLEscapesInjectionPayloads(t *testing.T) {
	payloads := []string{
		`$(Start-Process calc -Verb RunAs)`,
		"\"@\n$(Shutdown -r -t 0)",
		`]]>`,
		`<script>alert("x")</script> & ' " > <`,
		"line1\r\n\tline2 &amp; &#x41;",
		`'; Start-Process calc; '`,
	}

	for _, payload := range payloads {
		t.Run(payload, func(t *testing.T) {
			value := "before " + payload + " after"
			n := Notification{
				AppID:   value,
				Title:   value,
				Message: value,
				Header: Header{
					Id:        value,
					Title:     value,
					Arguments: value,
				},
				Banner: value,
				Image:  value,
				ProgressBar: ProgressBar{
					Title:               value,
					Value:               1.5,
					Status:              value,
					ValueStringOverride: value,
				},
				Attribution:         value,
				Icon:                value,
				ActivationType:      "protocol",
				Scenario:            value,
				ActivationArguments: value,
				Actions: []Action{
					{Type: "protocol", Label: value, Arguments: value},
				},
				Input: Input{
					Id:           value,
					Type:         "selection",
					DefaultInput: value,
					Selections: []Selection{
						{Id: value, Content: value},
					},
				},
				Duration: Long,
			}
			n.applyDefaults()

			xmlText, err := n.buildXML()
			if err != nil {
				t.Fatalf("buildXML: %v", err)
			}
			if strings.Contains(xmlText, "]]>") {
				t.Fatalf("raw CDATA terminator leaked into XML:\n%s", xmlText)
			}
			if strings.Contains(xmlText, "<![CDATA[") {
				t.Fatalf("CDATA should not be used in XML:\n%s", xmlText)
			}
			if strings.Contains(xmlText, "<script") {
				t.Fatalf("raw script tag leaked into XML:\n%s", xmlText)
			}

			parsed := parseToastXML(t, xmlText)
			if parsed.Scenario != value || parsed.Launch != value {
				t.Fatalf("toast attrs did not round trip: %+v", parsed)
			}
			if parsed.Header == nil || parsed.Header.ID != value ||
				parsed.Header.Title != value || parsed.Header.Arguments != value {
				t.Fatalf("header did not round trip: %+v", parsed.Header)
			}
			images := parsed.Visual.Binding.Images
			if len(images) != 3 || images[0].Src != value || images[1].Src != value || images[2].Src != value {
				t.Fatalf("images did not round trip: %+v", images)
			}
			texts := parsed.Visual.Binding.Texts
			if len(texts) != 3 || texts[0].Value != value || texts[1].Value != value ||
				texts[2].Value != value || texts[2].Placement != "attribution" {
				t.Fatalf("texts did not round trip: %+v", texts)
			}
			progress := parsed.Visual.Binding.Progress
			if progress == nil || progress.Title != value || progress.Status != value ||
				progress.ValueStringOverride != value || progress.Value != "1.5" {
				t.Fatalf("progress did not round trip: %+v", progress)
			}
			if parsed.Actions == nil || parsed.Actions.Input == nil ||
				len(parsed.Actions.Actions) != 1 || len(parsed.Actions.Input.Selections) != 1 {
				t.Fatalf("actions did not round trip: %+v", parsed.Actions)
			}
			if parsed.Actions.Input.ID != value || parsed.Actions.Input.Type != "selection" ||
				parsed.Actions.Input.DefaultInput != value ||
				parsed.Actions.Input.Selections[0].ID != value ||
				parsed.Actions.Input.Selections[0].Content != value {
				t.Fatalf("input did not round trip: %+v", parsed.Actions.Input)
			}
			action := parsed.Actions.Actions[0]
			if action.ActivationType != "protocol" || action.Content != value || action.Arguments != value {
				t.Fatalf("action did not round trip: %+v", action)
			}
		})
	}
}

func TestAudioAndDurationHelpers(t *testing.T) {
	if audio, err := Audio("MAIL"); err != nil || audio != Mail {
		t.Fatalf("Audio(MAIL) = %q, %v", audio, err)
	}
	if audio, err := Audio("unknown"); err != ErrorInvalidAudio || audio != Default {
		t.Fatalf("Audio(unknown) = %q, %v", audio, err)
	}
	if duration, err := Duration("Long"); err != nil || duration != Long {
		t.Fatalf("Duration(Long) = %q, %v", duration, err)
	}
	if duration, err := Duration("unknown"); err != ErrorInvalidDuration || duration != Short {
		t.Fatalf("Duration(unknown) = %q, %v", duration, err)
	}
}
