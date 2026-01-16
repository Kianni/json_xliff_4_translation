package xliff

import (
	"encoding/xml"
	"fmt"
)

// ParseXLIFF parses an XLIFF 2.2 document and extracts target translations.
func ParseXLIFF(xliffXML string) (map[string]string, error) {
	var xliff XLIFF
	if err := xml.Unmarshal([]byte(xliffXML), &xliff); err != nil {
		return nil, fmt.Errorf("failed to parse XLIFF: %w", err)
	}

	translations := make(map[string]string)
	for _, unit := range xliff.File.Units {
		if unit.Segment.Target != nil {
			translations[unit.ID] = unit.Segment.Target.Text
		}
	}

	return translations, nil
}

// ValidateXLIFFStructure validates that an XLIFF has the expected structure.
func ValidateXLIFFStructure(xliffXML string, expectedUnitIDs []string) error {
	var xliff XLIFF
	if err := xml.Unmarshal([]byte(xliffXML), &xliff); err != nil {
		return fmt.Errorf("failed to parse XLIFF: %w", err)
	}

	// Build map of expected IDs
	expectedMap := make(map[string]bool)
	for _, id := range expectedUnitIDs {
		expectedMap[id] = true
	}

	// Check that all expected units are present
	foundMap := make(map[string]bool)
	for _, unit := range xliff.File.Units {
		foundMap[unit.ID] = true
		if !expectedMap[unit.ID] {
			return fmt.Errorf("unexpected unit ID in XLIFF: %s", unit.ID)
		}
	}

	// Check that all expected units were found
	for _, id := range expectedUnitIDs {
		if !foundMap[id] {
			return fmt.Errorf("missing unit ID in XLIFF: %s", id)
		}
	}

	// Validate that each unit has a target
	for _, unit := range xliff.File.Units {
		if unit.Segment.Target == nil || unit.Segment.Target.Text == "" {
			return fmt.Errorf("unit %s is missing a target translation", unit.ID)
		}
	}

	return nil
}
