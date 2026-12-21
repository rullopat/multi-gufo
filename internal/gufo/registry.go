package gufo

import (
	"encoding/json"
	"fmt"
)

// ExtensionBuiltIn and ExtensionNotInstalled are the extension states `gufo
// model list --json` reports that matter here. An installed module reports
// others, such as needing an update after Gufo changed.
const (
	ExtensionBuiltIn      = "built-in"
	ExtensionNotInstalled = "not installed"
)

// Listed is one model of `gufo model list --registry --json`: the extension
// that offers it and that extension's state.
type Listed struct {
	ID              string `json:"id"`
	Extension       string `json:"extension"`
	ExtensionStatus string `json:"extensionStatus"`
}

// ParseModelList reads `gufo model list --registry --json`, by model ID.
func ParseModelList(data []byte) (map[string]Listed, error) {
	var doc struct {
		Models []Listed `json:"models"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("reading gufo model list: %w", err)
	}
	models := make(map[string]Listed, len(doc.Models))
	for _, m := range doc.Models {
		models[m.ID] = m
	}
	return models, nil
}
