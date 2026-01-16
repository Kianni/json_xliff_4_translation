package xliff

import (
	"encoding/xml"
	"fmt"
	"strings"

	"jsonxlifflab/internal/jsonmodel"
)

// XLIFF represents the root XLIFF 2.2 document.
type XLIFF struct {
	XMLName xml.Name `xml:"xliff"`
	Version string   `xml:"version,attr"`
	File    File     `xml:"file"`
}

// File represents a file element in XLIFF.
type File struct {
	ID      string `xml:"id,attr"`
	SrcLang string `xml:"srcLang,attr"`
	TrgLang string `xml:"trgLang,attr"`
	Units   []Unit  `xml:"unit"`
}

// Unit represents a translation unit.
type Unit struct {
	ID      string   `xml:"id,attr"`
	Notes   Notes    `xml:"notes,omitempty"`
	Segment Segment  `xml:"segment"`
}

// Notes represents notes for a unit.
type Notes struct {
	Note []Note `xml:"note"`
}

// Note represents a single note.
type Note struct {
	Category string `xml:"category,attr"`
	Text     string `xml:",chardata"`
}

// Segment represents a translation segment.
type Segment struct {
	Source Source  `xml:"source"`
	Target *Target `xml:"target,omitempty"`
}

// Source represents source text.
type Source struct {
	Text string `xml:",chardata"`
}

// Target represents target text.
type Target struct {
	State  string `xml:"state,attr,omitempty"`
	Origin string `xml:"origin,attr,omitempty"`
	Text   string `xml:",chardata"`
}

// GenerateSourceXLIFF generates a source XLIFF 2.2 document from JSON paths and config.
func GenerateSourceXLIFF(jobID string, sourceLang, targetLang string, sourceJSON map[string]interface{}, config []jsonmodel.PathConfig) (string, error) {
	xliff := XLIFF{
		Version: "2.2",
		File: File{
			ID:      fmt.Sprintf("job-%s", jobID),
			SrcLang: sourceLang,
			TrgLang: targetLang,
			Units:   []Unit{},
		},
	}

	for _, pathConfig := range config {
		if !pathConfig.Translate {
			continue
		}

		// Get source value
		sourceValue, err := jsonmodel.GetByPath(sourceJSON, pathConfig.Path)
		if err != nil {
			return "", fmt.Errorf("failed to get value for path %s: %w", pathConfig.Path, err)
		}

		// Convert to string
		sourceText := fmt.Sprintf("%v", sourceValue)
		if str, ok := sourceValue.(string); ok {
			sourceText = str
		}

		unit := Unit{
			ID:      pathConfig.Path,
			Segment: Segment{Source: Source{Text: sourceText}},
		}

		// Add notes
		unit.Notes = Notes{
			Note: []Note{
				{Category: "json_path", Text: pathConfig.Path},
			},
		}
		if pathConfig.Tag != "" {
			unit.Notes.Note = append(unit.Notes.Note, Note{
				Category: "user_tag",
				Text:     pathConfig.Tag,
			})
		}

		xliff.File.Units = append(xliff.File.Units, unit)
	}

	// Generate XML
	var b strings.Builder
	b.WriteString(xml.Header)
	encoder := xml.NewEncoder(&b)
	encoder.Indent("", "  ")
	if err := encoder.Encode(xliff); err != nil {
		return "", fmt.Errorf("failed to encode XLIFF: %w", err)
	}

	return b.String(), nil
}

// AddTargetsToXLIFF adds target elements to an existing XLIFF document.
func AddTargetsToXLIFF(xliffXML string, translations map[string]string) (string, error) {
	var xliff XLIFF
	if err := xml.Unmarshal([]byte(xliffXML), &xliff); err != nil {
		return "", fmt.Errorf("failed to parse XLIFF: %w", err)
	}

	// Add targets to each unit
	for i := range xliff.File.Units {
		unitID := xliff.File.Units[i].ID
		if targetText, ok := translations[unitID]; ok {
			xliff.File.Units[i].Segment.Target = &Target{
				State:  "translated",
				Origin: "mt-openai",
				Text:   targetText,
			}
		}
	}

	// Regenerate XML
	var b strings.Builder
	b.WriteString(xml.Header)
	encoder := xml.NewEncoder(&b)
	encoder.Indent("", "  ")
	if err := encoder.Encode(xliff); err != nil {
		return "", fmt.Errorf("failed to encode XLIFF: %w", err)
	}

	return b.String(), nil
}
