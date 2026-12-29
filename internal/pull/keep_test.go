package pull

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// keepStack is a stack whose Gufo models are those of the test store, with
// three models given as a path under a temporary folder: mine has no source,
// fetched has one and is on disk, absent has one and isn't.
func keepStack(t *testing.T) (*stack.Stack, *gufo.Store, string) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"mine", "fetched"} {
		if err := os.MkdirAll(filepath.Join(dir, "weights", name, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "weights", "fetched", "sub", "model.bin"), make([]byte, 2500), 0o644); err != nil {
		t.Fatal(err)
	}
	storeDir, err := filepath.Abs(filepath.Join("..", "gufo", "testdata", "store"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := stack.Parse([]byte(`
gufo:
  runtime: native
  binary: gufo
  models_dir: ` + storeDir + `
  data_dir: ` + filepath.Join(dir, "data") + `
machine:
  memory_gib: 100
models:
  chat:
    model: flash-next-q4
    memory_gib: 80
  chat-long:
    model: flash-next-q4
    memory_gib: 90
  speech:
    model: qwen3-tts
    serve: tts
    memory_gib: 6
  transcribe:
    model: qwen3-asr
    serve: asr
    memory_gib: 6
  not-pulled:
    model: some-model-nobody-installed
    memory_gib: 6
  mine:
    model: ` + filepath.Join(dir, "weights", "mine") + `
    serve: tts
    memory_gib: 6
  fetched:
    model: ` + filepath.Join(dir, "weights", "fetched") + `
    source: Some/Voice@5ecdb67327fd37bb2e042aab12ff7391903235d3
    serve: tts
    memory_gib: 6
  absent:
    model: ` + filepath.Join(dir, "weights", "absent") + `
    source: Some/Other@6ecdb67327fd37bb2e042aab12ff7391903235d3
    serve: tts
    memory_gib: 6
`))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ApplyDefaults(); err != nil {
		t.Fatal(err)
	}
	store, err := gufo.ReadStore(storeDir)
	if err != nil {
		t.Fatal(err)
	}
	return st, store, dir
}

func TestPlanKeep_DeletesWhatIsInstalledAndNotKept(t *testing.T) {
	st, store, dir := keepStack(t)
	plan, err := PlanKeep(st, []string{"chat", "not-pulled", "chat"}, store)
	if err != nil {
		t.Fatalf("PlanKeep: %v", err)
	}
	var got []string
	for _, r := range plan.Remove {
		got = append(got, strings.Join(r.Names, "+")+"="+strings.Join(r.Argv, " "))
	}
	want := "fetched=,speech=gufo model remove qwen3-tts,transcribe=gufo model remove qwen3-asr"
	if strings.Join(got, ",") != want {
		t.Errorf("removals = %v\nwant %s", got, want)
	}
	for field, c := range map[string][2]string{
		"kept":    {"chat", strings.Join(plan.Kept, ",")},
		"missing": {"not-pulled", strings.Join(plan.Missing, ",")},
		"shared":  {"chat-long", strings.Join(plan.Shared, ",")},
		"yours":   {"mine", strings.Join(plan.Yours, ",")},
	} {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", field, c[1], c[0])
		}
	}
	// The store has models the stack doesn't list: they are named, not removed.
	if !contains(plan.Foreign, "minimax-h3") || contains(plan.Foreign, "qwen3-tts") {
		t.Errorf("foreign = %v", plan.Foreign)
	}
	folder := plan.Remove[0]
	if folder.Model != filepath.Join(dir, "weights", "fetched") || folder.Bytes != 2500 || plan.Bytes() != 2500 {
		t.Errorf("folder = %+v, %d bytes in all", folder, plan.Bytes())
	}
	if env := strings.Join(plan.Remove[1].Env, " "); env != "GUFO_MODELS_DIR="+store.Dir {
		t.Errorf("env = %q", env)
	}

	var out bytes.Buffer
	plan.Describe(&out)
	for _, want := range []string{
		"Keeping 1 installed models: chat.",
		"Not installed, though named to keep: not-pulled.",
		"served from a kept model's files: chat-long.",
		"no source to download it from again: mine.",
		"To delete, about 0.0 GB:",
		"gufo model remove qwen3-asr",
		"the folder " + filepath.Join(dir, "weights", "fetched"),
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the plan lacks %q:\n%s", want, out.String())
		}
	}
}

func TestPlanKeep_NothingToDelete(t *testing.T) {
	st, store, _ := keepStack(t)
	plan, err := PlanKeep(st, []string{"chat", "speech", "transcribe", "fetched"}, store)
	if err != nil || len(plan.Remove) != 0 {
		t.Fatalf("plan = %+v, %v", plan, err)
	}
	var out bytes.Buffer
	plan.Describe(&out)
	if !strings.Contains(out.String(), "Nothing to delete") {
		t.Errorf("plan:\n%s", out.String())
	}
	if _, err := PlanKeep(st, []string{"nobody"}, store); err == nil {
		t.Error("a name that isn't in the stack should fail")
	}
}

func TestPlanKeep_RefusesAFolderThatHoldsSomethingElse(t *testing.T) {
	for name, change := range map[string]func(st *stack.Stack, dir string){
		"another model's folder": func(st *stack.Stack, dir string) {
			m := st.Models["mine"]
			m.Model = filepath.Join(dir, "weights", "fetched", "sub")
			st.Models["mine"] = m
		},
		"inside another model's folder": func(st *stack.Stack, dir string) {
			m := st.Models["mine"]
			m.Model = filepath.Join(dir, "weights")
			st.Models["mine"] = m
		},
		"the data directory": func(st *stack.Stack, dir string) {
			st.Gufo.DataDir = filepath.Join(dir, "weights", "fetched", "sub")
		},
		"the model store": func(st *stack.Stack, dir string) {
			m := st.Models["fetched"]
			m.Model = filepath.Dir(st.Gufo.ModelsDir)
			st.Models["fetched"] = m
		},
	} {
		st, store, dir := keepStack(t)
		change(st, dir)
		if _, err := PlanKeep(st, []string{"chat"}, store); err == nil || !strings.Contains(err.Error(), "keep won't delete the folder of fetched") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if err := deletable("/models", nil, nil); err == nil || !strings.Contains(err.Error(), "too close to the root") {
		t.Errorf("a folder under the root: %v", err)
	}
	if err := deletable("models/x", nil, nil); err == nil {
		t.Error("a relative path should be refused")
	}
}

func TestRunKeep_DeletesAndCarriesOnPastFailures(t *testing.T) {
	st, store, dir := keepStack(t)
	plan, err := PlanKeep(st, []string{"chat"}, store)
	if err != nil {
		t.Fatal(err)
	}
	var ran []string
	var out bytes.Buffer
	err = RunKeep(plan, func(argv, env []string) error {
		ran = append(ran, strings.Join(argv, " "))
		if strings.HasSuffix(argv[len(argv)-1], "qwen3-tts") {
			return errors.New("exit status 1")
		}
		return nil
	}, &out)
	if err == nil || !strings.Contains(err.Error(), "1 of 3 weren't deleted: speech") {
		t.Errorf("err = %v", err)
	}
	if strings.Join(ran, ",") != "gufo model remove qwen3-tts,gufo model remove qwen3-asr" {
		t.Errorf("ran %v", ran)
	}
	if _, err := os.Stat(filepath.Join(dir, "weights", "fetched")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the fetched folder is still there: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "weights", "mine")); err != nil {
		t.Errorf("the folder without a source is gone: %v", err)
	}
	if !strings.Contains(out.String(), "$ GUFO_MODELS_DIR="+store.Dir+" gufo model remove qwen3-asr") {
		t.Errorf("output:\n%s", out.String())
	}
}
