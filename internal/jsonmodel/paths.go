package jsonmodel

import (
	"encoding/json"
	"fmt"
	"strings"
)

// PathConfig represents a single path configuration entry.
type PathConfig struct {
	Path      string `json:"path"`
	Translate bool   `json:"translate"`
	Tag       string `json:"tag,omitempty"`
}

// DiscoverPaths traverses a JSON object and returns all candidate paths.
// Arrays are ignored for simplicity (only objects are traversed).
func DiscoverPaths(data interface{}) ([]PathConfig, error) {
	var paths []PathConfig
	var traverse func(interface{}, string)

	traverse = func(value interface{}, prefix string) {
		switch v := value.(type) {
		case map[string]interface{}:
			for key, val := range v {
				path := key
				if prefix != "" {
					path = prefix + "." + key
				}
				// Check if the value is a nested object or array
				switch val.(type) {
				case map[string]interface{}:
					traverse(val, path)
				case []interface{}:
					// For arrays, we could traverse but for simplicity, we'll just add the path
					// and mark it as non-translatable by default
					paths = append(paths, PathConfig{
						Path:      path,
						Translate: false,
						Tag:       "",
					})
				default:
					// Leaf value - add as candidate path
					paths = append(paths, PathConfig{
						Path:      path,
						Translate: false,
						Tag:       "",
					})
				}
			}
		case []interface{}:
			// Arrays are ignored for now
			return
		}
	}

	traverse(data, "")
	return paths, nil
}

// GetByPath retrieves a value from a JSON object using dot notation.
func GetByPath(data map[string]interface{}, path string) (interface{}, error) {
	keys := splitPath(path)
	current := data

	for i, key := range keys[:len(keys)-1] {
		val, ok := current[key]
		if !ok {
			return nil, fmt.Errorf("path not found: %s (at key: %s)", path, key)
		}
		next, ok := val.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("path not found: %s (not an object at: %s)", path, keys[:i+1])
		}
		current = next
	}

	lastKey := keys[len(keys)-1]
	val, ok := current[lastKey]
	if !ok {
		return nil, fmt.Errorf("path not found: %s", path)
	}
	return val, nil
}

// SetByPath sets a value in a JSON object using dot notation.
func SetByPath(data map[string]interface{}, path string, value interface{}) error {
	keys := splitPath(path)
	current := data

	for i, key := range keys[:len(keys)-1] {
		val, ok := current[key]
		if !ok {
			// Create nested object if it doesn't exist
			current[key] = make(map[string]interface{})
			current = current[key].(map[string]interface{})
		} else {
			next, ok := val.(map[string]interface{})
			if !ok {
				return fmt.Errorf("cannot set path %s: %s is not an object", path, keys[:i+1])
			}
			current = next
		}
	}

	lastKey := keys[len(keys)-1]
	current[lastKey] = value
	return nil
}

// GetSampleValue returns a sample value from the JSON for a given path.
func GetSampleValue(data map[string]interface{}, path string) string {
	val, err := GetByPath(data, path)
	if err != nil {
		return ""
	}
	// Convert to string representation
	switch v := val.(type) {
	case string:
		if len(v) > 100 {
			return v[:100] + "..."
		}
		return v
	case float64, bool:
		return fmt.Sprintf("%v", v)
	default:
		jsonBytes, _ := json.Marshal(v)
		str := string(jsonBytes)
		if len(str) > 100 {
			return str[:100] + "..."
		}
		return str
	}
}

// splitPath splits a dot-notation path into individual keys.
func splitPath(path string) []string {
	if path == "" {
		return []string{}
	}
	var keys []string
	var current strings.Builder
	escaped := false

	for _, char := range path {
		if escaped {
			current.WriteRune(char)
			escaped = false
			continue
		}
		if char == '\\' {
			escaped = true
			continue
		}
		if char == '.' {
			keys = append(keys, current.String())
			current.Reset()
		} else {
			current.WriteRune(char)
		}
	}
	keys = append(keys, current.String())
	return keys
}
