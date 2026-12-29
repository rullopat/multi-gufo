// Package gufo knows how Gufo runs: its model store, and the command lines
// that install and serve models, natively or in the gufo-runtime container.
package gufo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/rullopat/multi-gufo/internal/stack"
)

// StoreSchema is the installed.json schema this package reads.
const StoreSchema = 1

// Store is what `gufo model install` has put in a model store, read from its
// installed.json.
type Store struct {
	// Dir is the store on this machine.
	Dir    string
	Models []InstalledModel
}

// InstalledModel is one installed model and the components it has.
type InstalledModel struct {
	ID               string      `json:"id"`
	Extension        string      `json:"extension"`
	ExtensionVersion string      `json:"extension_version"`
	Components       []Component `json:"components"`
}

// Component is one installed part of a model, such as its weights or a draft
// model.
type Component struct {
	Role string `json:"role"`
	// Option is the command option its path fills, such as --dflash-model;
	// --model for the weights, empty when Gufo finds the file itself.
	Option string `json:"option"`
	// Entry is the path passed to Option, relative to the model's
	// directory; "." is the directory itself.
	Entry string `json:"entry"`
}

// ReadStore reads dir/installed.json. A store nothing was installed in yet
// reads as empty.
func ReadStore(dir string) (*Store, error) {
	store := &Store{Dir: dir}
	data, err := os.ReadFile(filepath.Join(dir, "installed.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, err
	}
	var state struct {
		Schema int              `json:"schema"`
		Models []InstalledModel `json:"models"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Join(dir, "installed.json"), err)
	}
	if state.Schema != StoreSchema {
		return nil, fmt.Errorf("%s: schema %d is not supported; multi-gufo reads schema %d, so update multi-gufo",
			filepath.Join(dir, "installed.json"), state.Schema, StoreSchema)
	}
	for _, m := range state.Models {
		unsafe := !safeRelative(m.ID)
		for _, c := range m.Components {
			unsafe = unsafe || (c.Entry != "." && c.Entry != "" && !safeRelative(c.Entry))
		}
		if unsafe {
			return nil, fmt.Errorf("%s: %q has an unsafe path", filepath.Join(dir, "installed.json"), m.ID)
		}
	}
	store.Models = state.Models
	return store, nil
}

// Model returns an installed model by its ID.
func (s *Store) Model(id string) (*InstalledModel, bool) {
	for i := range s.Models {
		if s.Models[i].ID == id {
			return &s.Models[i], true
		}
	}
	return nil, false
}

// Has reports whether a stack model's weights (stack.Model.Weights) are on
// this machine: a Gufo model ID installed in the store, or a path
// (stack.IsPath) that exists.
func (s *Store) Has(model string) bool {
	if stack.IsPath(model) {
		_, err := os.Stat(model)
		return err == nil
	}
	_, ok := s.Model(model)
	return ok
}

// Component returns a model's installed component by its role.
func (m *InstalledModel) Component(role string) (*Component, bool) {
	for i := range m.Components {
		if m.Components[i].Role == role {
			return &m.Components[i], true
		}
	}
	return nil, false
}

// Roles lists the model's installed component roles.
func (m *InstalledModel) Roles() []string {
	roles := make([]string, 0, len(m.Components))
	for _, c := range m.Components {
		roles = append(roles, c.Role)
	}
	return roles
}

// EntryPath is a component's path under a store that Gufo sees at base,
// with '/' separators: the path inside the container, or on this machine.
func EntryPath(base, id string, c Component) string {
	if c.Entry == "." || c.Entry == "" {
		return path.Join(base, id)
	}
	return path.Join(base, id, c.Entry)
}

// safeRelative refuses absolute paths and paths that leave their directory.
func safeRelative(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "" {
			return false
		}
	}
	return true
}
