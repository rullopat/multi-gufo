package measure

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Update is what --write sets on one model.
type Update struct {
	MemoryGiB float64
	GPUQueues int
	// Comment replaces the line comment of the values set.
	Comment string
}

// WriteBack sets memory_gib and gpu_queues of the named models in the stack
// file at path, keeping its other content and comments, and replaces the
// file in one rename.
func WriteBack(path string, updates map[string]Update) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	out, err := apply(data, updates)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// apply edits the lines that hold memory_gib and gpu_queues, found through
// yaml.v3's node positions, and leaves every other byte as it was: blank
// lines and comments included, which re-encoding the document would lose.
func apply(data []byte, updates map[string]Update) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 {
		return nil, fmt.Errorf("not a stack file")
	}
	models := mapValue(doc.Content[0], "models")
	if models == nil || models.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("no models mapping")
	}
	lines := strings.SplitAfter(string(data), "\n")
	// Edits by line, applied from the bottom so earlier line numbers hold.
	type edit struct {
		line    int // 0-based
		replace bool
		text    string
	}
	var edits []edit
	for _, name := range sortedNames(updates) {
		u := updates[name]
		model := mapValue(models, name)
		if model == nil || model.Kind != yaml.MappingNode || model.Style&yaml.FlowStyle != 0 || len(model.Content) == 0 {
			return nil, fmt.Errorf("models.%s is not in the file as a block mapping", name)
		}
		if hasMultilineScalar(model) {
			return nil, fmt.Errorf("models.%s has a multi-line text block; edit its memory_gib and gpu_queues by hand", name)
		}
		indent := strings.Repeat(" ", model.Content[0].Column-1)
		last := lastLine(model)
		memory := strconv.FormatFloat(u.MemoryGiB, 'f', -1, 64)
		for _, kv := range [][2]string{{"memory_gib", memory}, {"gpu_queues", strconv.Itoa(u.GPUQueues)}} {
			text := indent + kv[0] + ": " + kv[1]
			if u.Comment != "" {
				text += " " + u.Comment
			}
			text += "\n"
			if node := mapKey(model, kv[0]); node != nil {
				if value := mapValue(model, kv[0]); value.Line != node.Line || value.Kind != yaml.ScalarNode {
					return nil, fmt.Errorf("models.%s.%s isn't a value on its key's line; edit it by hand", name, kv[0])
				}
				edits = append(edits, edit{line: node.Line - 1, replace: true, text: text})
			} else {
				edits = append(edits, edit{line: last, text: text})
			}
		}
	}
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].line > edits[j].line })
	for _, e := range edits {
		if e.line >= len(lines) {
			return nil, fmt.Errorf("line %d is past the end of the file", e.line+1)
		}
		if e.replace {
			lines[e.line] = e.text
			continue
		}
		// Insert after the line, which may lack a final newline.
		if !strings.HasSuffix(lines[e.line], "\n") {
			lines[e.line] += "\n"
		}
		lines = append(lines[:e.line+1], append([]string{e.text}, lines[e.line+1:]...)...)
	}
	return []byte(strings.Join(lines, "")), nil
}

// mapKey is the key node of key in a mapping, or nil.
func mapKey(mapping *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i]
		}
	}
	return nil
}

// mapValue is the value under key in a mapping node, or nil.
func mapValue(mapping *yaml.Node, key string) *yaml.Node {
	if mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

// lastLine is the 0-based line of a node's last scalar: where a key added to
// it goes after. A value spanning lines, such as a block list, ends on its
// last item.
func lastLine(n *yaml.Node) int {
	last := n.Line - 1
	for _, c := range n.Content {
		last = max(last, lastLine(c))
	}
	return last
}

func hasMultilineScalar(n *yaml.Node) bool {
	if n.Kind == yaml.ScalarNode && n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0 {
		return true
	}
	for _, c := range n.Content {
		if hasMultilineScalar(c) {
			return true
		}
	}
	return false
}

func sortedNames(updates map[string]Update) []string {
	names := make([]string, 0, len(updates))
	for name := range updates {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
