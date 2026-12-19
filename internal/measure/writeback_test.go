package measure

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/stack"
)

const stackFile = `# The stack.
version: 1
machine:
  memory_gib: 112 # what loaded models share
models:
  # The main text model.
  chat:
    model: flash-next-q4
    memory_gib: 80 # a guess
    cache: {ram_gib: 8}
    args: [--context, 262144]

  embed:
    model: embeddinggemma-2
    serve: embedding
    memory_gib: 2
`

func TestWriteBack_KeepsCommentsAndAddsMissingKeys(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multi-gufo.yaml")
	if err := os.WriteFile(path, []byte(stackFile), 0o600); err != nil {
		t.Fatal(err)
	}
	err := WriteBack(path, map[string]Update{
		"chat":  {MemoryGiB: 110, GPUQueues: 3, Comment: "# measured"},
		"embed": {MemoryGiB: 2.5, GPUQueues: 3},
	})
	if err != nil {
		t.Fatalf("WriteBack: %v", err)
	}
	data, _ := os.ReadFile(path)
	out := string(data)
	for _, want := range []string{
		"# The stack.",
		"memory_gib: 112 # what loaded models share",
		"# The main text model.",
		"memory_gib: 110 # measured",
		"gpu_queues: 3 # measured",
		"memory_gib: 2.5\n",
		"    args: [--context, 262144]\n    gpu_queues: 3 # measured\n\n  embed:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	want := strings.Replace(stackFile, "    memory_gib: 80 # a guess\n", "    memory_gib: 110 # measured\n", 1)
	want = strings.Replace(want, "    args: [--context, 262144]\n", "    args: [--context, 262144]\n    gpu_queues: 3 # measured\n", 1)
	want = strings.Replace(want, "    memory_gib: 2\n", "    memory_gib: 2.5\n    gpu_queues: 3\n", 1)
	if out != want {
		t.Errorf("only the budget lines should change:\n%s\nwant\n%s", out, want)
	}
	if strings.Contains(out, "a guess") {
		t.Errorf("the old comment stayed:\n%s", out)
	}
	if info, _ := os.Stat(path); info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", info.Mode().Perm())
	}

	st, err := stack.Parse(data)
	if err != nil {
		t.Fatalf("the written stack doesn't parse: %v", err)
	}
	if st.Models["embed"].GPUQueues != 3 || st.Models["chat"].MemoryGiB != 110 {
		t.Errorf("models = %+v", st.Models)
	}
}

func TestWriteBack_RefusesWhatItCantEditByLine(t *testing.T) {
	for name, content := range map[string]string{
		"block scalar": "models:\n  chat:\n    description: |\n      two\n      lines\n    memory_gib: 80\n",
		"split value":  "models:\n  chat:\n    memory_gib:\n      80\n",
		"flow model":   "models:\n  chat: {memory_gib: 80}\n",
	} {
		if _, err := apply([]byte(content), map[string]Update{"chat": {MemoryGiB: 90, GPUQueues: 3}}); err == nil {
			t.Errorf("%s: apply edited it", name)
		}
	}
}

func TestWriteBack_RefusesAnUnknownModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "multi-gufo.yaml")
	if err := os.WriteFile(path, []byte(stackFile), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteBack(path, map[string]Update{"nope": {MemoryGiB: 1}}); err == nil ||
		!strings.Contains(err.Error(), "models.nope") {
		t.Errorf("err = %v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != stackFile {
		t.Errorf("the file changed after a refusal")
	}
}
