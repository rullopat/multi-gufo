package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// writeStack writes a stack whose models are in the fixture store.
// TestMain stands in for Gufo's model list, so pull never runs a container:
// qwen3-tts's extension isn't installed, and flash-next-q4's is built in.
func TestMain(m *testing.M) {
	listModels = fakeModelList
	listExtensions = func(*stack.Stack) (map[string]gufo.Extension, error) {
		return nil, errors.New("this test didn't expect to need Gufo's extension list")
	}
	os.Exit(m.Run())
}

func fakeModelList(*stack.Stack) (map[string]gufo.Listed, error) {
	return map[string]gufo.Listed{
		"flash-next-q4": {ID: "flash-next-q4", Extension: "qwen38_flash_next", ExtensionStatus: gufo.ExtensionBuiltIn},
		"qwen3-tts":     {ID: "qwen3-tts", Extension: "qwen3_tts", ExtensionStatus: gufo.ExtensionNotInstalled},
	}, nil
}

func TestRun_PullWithoutGufoStillInstallsModels(t *testing.T) {
	path, _ := writeStack(t)
	listModels = func(*stack.Stack) (map[string]gufo.Listed, error) { return nil, errors.New("no podman") }
	defer func() { listModels = fakeModelList }()
	var stdout, stderr bytes.Buffer
	if code := run([]string{"pull", "-f", path, "-n", "speech"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "can't tell which Gufo extensions") || strings.Contains(stdout.String(), "extension install") ||
		!strings.Contains(stdout.String(), "gufo model install qwen3-tts") {
		t.Errorf("stdout:\n%s\nstderr:\n%s", stdout.String(), stderr.String())
	}
}

func TestRun_PullTakesGroups(t *testing.T) {
	path, _ := writeStack(t)
	data, _ := os.ReadFile(path)
	data = append(data, []byte("groups:\n  default: [speech]\n  all: [default, chat]\n")...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		args       []string
		want, not  []string
		code       int
		wantStderr string
	}{
		{[]string{}, []string{"gufo model install qwen3-tts"}, []string{"flash-next-q4"}, exitOK, "Pulling the default group: speech."},
		{[]string{"all"}, []string{"gufo model install qwen3-tts", "flash-next-q4"}, nil, exitOK, ""},
		{[]string{"chat"}, []string{"flash-next-q4"}, []string{"qwen3-tts"}, exitOK, ""},
		{[]string{"most"}, nil, nil, exitUsage, "not in the stack: most (it has the models chat, speech, voices and the groups all, default)"},
	} {
		var stdout, stderr bytes.Buffer
		code := run(append([]string{"pull", "-f", path, "-n"}, c.args...), &stdout, &stderr)
		if code != c.code || !strings.Contains(stderr.String(), c.wantStderr) {
			t.Errorf("pull %v: exit %d\n%s", c.args, code, stderr.String())
		}
		for _, want := range c.want {
			if !strings.Contains(stdout.String(), want) {
				t.Errorf("pull %v: stdout lacks %q:\n%s", c.args, want, stdout.String())
			}
		}
		for _, not := range c.not {
			if strings.Contains(stdout.String(), not) {
				t.Errorf("pull %v: stdout has %q:\n%s", c.args, not, stdout.String())
			}
		}
	}
}

func TestRun_PullDownloadsAPathModelsSource(t *testing.T) {
	path, _ := writeStack(t)
	data, _ := os.ReadFile(path)
	data = append(data, []byte("\n  design:\n    model: ./weights/design\n    serve: tts\n    memory_gib: 7\n    source: Qwen/Qwen3-TTS-12Hz-1.7B-VoiceDesign@5ecdb67327fd37bb2e042aab12ff7391903235d3\n")...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	var got string
	real := fetchModel
	defer func() { fetchModel = real }()
	fetchModel = func(source stack.Source, dir string, out io.Writer) error {
		got = source.Repo + " " + dir
		return nil
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"validate", "-f", path}, &stdout, &stderr); code != exitOK ||
		!strings.Contains(stdout.String()+stderr.String(), "doesn't exist on this machine: multi-gufo pull downloads it") {
		t.Errorf("validate: exit %d\n%s%s", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"pull", "-f", path, "design"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s%s", code, stdout.String(), stderr.String())
	}
	want := "Qwen/Qwen3-TTS-12Hz-1.7B-VoiceDesign@5ecdb67327fd37bb2e042aab12ff7391903235d3 " + filepath.Join(filepath.Dir(path), "weights", "design")
	if got != want {
		t.Errorf("fetched %q, want %q", got, want)
	}
}

// A model Gufo can't download: some files of two repositories, the first
// part of a GGUF as its entry, and an extension pull installs first.
func TestRun_PullAndGenAPathModelWithSourcesAndAnExtension(t *testing.T) {
	path, _ := writeStack(t)
	data, _ := os.ReadFile(path)
	data = append(data, []byte(`
  big:
    model: ./weights/big
    entry: big-Q4_K_M-00001-of-00002.gguf
    extension: hy4flash
    memory_gib: 90
    cache: {ram_gib: 1}
    sources:
      - repo: Some/Big-GGUF@5ecdb67327fd37bb2e042aab12ff7391903235d3
        files: ["big-Q4_K_M-*.gguf"]
      - repo: Some/Big@6ecdb67327fd37bb2e042aab12ff7391903235d3
        files: [model-00132-of-00132.safetensors]
        dir: draft
    args: [--dfly-model, "{weights}/draft"]
`)...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	weights := filepath.Join(filepath.Dir(path), "weights", "big")
	installed := false
	realExtensions, realFetch := listExtensions, fetchModel
	defer func() { listExtensions, fetchModel = realExtensions, realFetch }()
	listExtensions = func(*stack.Stack) (map[string]gufo.Extension, error) {
		return map[string]gufo.Extension{"hy4flash": {Name: "hy4flash", Installed: installed, Newest: "0.6.0"}}, nil
	}
	var got []string
	fetchModel = func(source stack.Source, dir string, out io.Writer) error {
		got = append(got, source.Repo[:13]+" "+strings.Join(source.Files, "+")+" "+dir)
		return nil
	}

	var stdout, stderr bytes.Buffer
	if code := run([]string{"pull", "-n", "-f", path, "big"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("pull -n: exit %d: %s%s", code, stdout.String(), stderr.String())
	}
	for _, want := range []string{
		"[1/2] extension hy4flash (for big)",
		" gufo extension install hy4flash\n",
		"download Some/Big-GGUF@5ecdb67327fd37bb2e042aab12ff7391903235d3 (big-Q4_K_M-*.gguf) into " + weights + ", checking every file",
		"download Some/Big@6ecdb67327fd37bb2e042aab12ff7391903235d3 (model-00132-of-00132.safetensors) into " + filepath.Join(weights, "draft") + ", checking every file",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("pull -n lacks %q:\n%s", want, stdout.String())
		}
	}
	if got != nil {
		t.Errorf("a dry run fetched %v", got)
	}

	// Installed, the extension is left alone and only the files are fetched.
	installed = true
	stdout.Reset()
	if code := run([]string{"pull", "-f", path, "big"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("pull: exit %d: %s%s", code, stdout.String(), stderr.String())
	}
	want := "Some/Big-GGUF big-Q4_K_M-*.gguf " + weights + ",Some/Big@6ecd model-00132-of-00132.safetensors " + filepath.Join(weights, "draft")
	if strings.Join(got, ",") != want || strings.Contains(stdout.String(), "extension") {
		t.Errorf("fetched %v\n%s", got, stdout.String())
	}

	// gen leaves the model out until its entry is there, then serves it.
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"gen", "-f", path, "-o", "-"}, &stdout, &stderr); code != exitOK || strings.Contains(stdout.String(), "big-Q4_K_M") ||
		!strings.Contains(stderr.String(), "left out until pulled: big") {
		t.Fatalf("gen before the files: exit %d\n%s", code, stderr.String())
	}
	if err := os.MkdirAll(weights, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(weights, "big-Q4_K_M-00001-of-00002.gguf"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"gen", "-f", path, "-o", "-"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("gen: exit %d: %s", code, stderr.String())
	}
	for _, want := range []string{
		"-v " + weights + ":/weights/big:ro",
		"--model /weights/big/big-Q4_K_M-00001-of-00002.gguf",
		"--dfly-model /weights/big/draft",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("gen lacks %q:\n%s", want, stdout.String())
		}
	}
}

func TestRun_GenServesOnlyInstalledModels(t *testing.T) {
	dir := t.TempDir()
	store, _ := filepath.Abs(filepath.Join("..", "..", "internal", "gufo", "testdata", "store"))
	write := func(preload, models string) string {
		path := filepath.Join(dir, "stack.yaml")
		stack := "gufo:\n  models_dir: " + store + "\n  data_dir: data\nmachine:\n  memory_gib: 112\n" +
			"llama_swap:\n  preload: [" + preload + "]\nmodels:\n" + models
		if err := os.WriteFile(path, []byte(stack), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	path := write("guard, chat", `  chat:
    model: flash-next-q4
    memory_gib: 80
  guard:
    model: deepseek41-q4
    serve: decision
    memory_gib: 10
  voices:
    model: ./weights/voices
    serve: tts
    memory_gib: 7
`)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"gen", "-f", path, "-o", "-"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	for _, want := range []string{"1 of 3 models are installed; left out until pulled: guard, voices", "preload: guard isn't installed"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr lacks %q:\n%s", want, stderr.String())
		}
	}
	config := stdout.String()
	for _, unwanted := range []string{"guard", "weights/voices"} {
		if strings.Contains(config, unwanted) {
			t.Errorf("the config names %s", unwanted)
		}
	}
	if !strings.Contains(config, "  chat:") || !regexp.MustCompile(`preload:\n\s+- chat\n`).MatchString(config) {
		t.Errorf("config:\n%s", config)
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "guard")); err == nil {
		t.Error("gen made a data directory for a model it left out")
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"clients", "-f", path}, &stdout, &stderr); code != exitOK || strings.Contains(stdout.String(), "guard") {
		t.Errorf("clients: exit %d, lists guard:\n%s", code, stdout.String())
	}

	path = write("guard", "  guard:\n    model: deepseek41-q4\n    serve: decision\n    memory_gib: 10\n")
	stderr.Reset()
	if code := run([]string{"gen", "-f", path, "-o", "-"}, &stdout, &stderr); code != exitError ||
		!strings.Contains(stderr.String(), "none of the stack's 1 models is installed yet") {
		t.Errorf("exit %d: %s", code, stderr.String())
	}
}

func TestRun_GenAndClientsOfferTheClassesInstalled(t *testing.T) {
	dir := t.TempDir()
	store, _ := filepath.Abs(filepath.Join("..", "..", "internal", "gufo", "testdata", "store"))
	path := filepath.Join(dir, "stack.yaml")
	stack := "gufo:\n  models_dir: " + store + "\n  data_dir: data\nmachine:\n  memory_gib: 112\n" + `models:
  chat:
    model: flash-next-q4
    memory_gib: 80
  absent:
    model: deepseek41-q2
    memory_gib: 100
  absent-too:
    model: deepseek41-q4
    memory_gib: 100
classes:
  medium: [absent, chat]
  large: [absent-too]
`
	if err := os.WriteFile(path, []byte(stack), 0o644); err != nil {
		t.Fatal(err)
	}
	for command, want := range map[string]string{
		"gen":     "  at-least-medium:\n    strategy: fit\n    targets:\n      - chat\n",
		"clients": "`at-least-small` (`chat`); `at-least-medium` (`chat`).",
	} {
		args := []string{command, "-f", path}
		if command == "gen" {
			args = append(args, "-o", "-")
		}
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != exitOK {
			t.Fatalf("%s: exit %d: %s", command, code, stderr.String())
		}
		if out := stdout.String(); !strings.Contains(out, want) || strings.Contains(out, "absent") || strings.Contains(out, "at-least-large") {
			t.Errorf("%s lacks %q, or offers what isn't installed:\n%s", command, want, out)
		}
	}
}

func writeStack(t *testing.T) (path, dataDir string) {
	t.Helper()
	dir := t.TempDir()
	store, err := filepath.Abs(filepath.Join("..", "..", "internal", "gufo", "testdata", "store"))
	if err != nil {
		t.Fatal(err)
	}
	dataDir = filepath.Join(dir, "data")
	if err := os.MkdirAll(filepath.Join(dir, "weights", "voices"), 0o755); err != nil {
		t.Fatal(err)
	}
	stack := `
gufo:
  image: ghcr.io/gufo-org/toolboxes/gufo-runtime:0.43.0
  models_dir: ` + store + `
  data_dir: data
machine:
  memory_gib: 112
models:
  chat:
    model: flash-next-q4
    components: [dflash]
    memory_gib: 80
    cache: {ram_gib: 8, disk_gib: 16}
  speech:
    model: qwen3-tts
    serve: tts
    memory_gib: 6
  voices:
    model: ./weights/voices
    serve: tts
    memory_gib: 6
`
	path = filepath.Join(dir, "multi-gufo.yaml")
	if err := os.WriteFile(path, []byte(stack), 0o644); err != nil {
		t.Fatal(err)
	}
	return path, dataDir
}

func TestRun_Gen(t *testing.T) {
	stack, dataDir := writeStack(t)
	output := filepath.Join(filepath.Dir(stack), "llama-swap.yaml")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"gen", "-f", stack, "-o", output}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"use: capacity", "multi-gufo-chat", "--dflash-model /models/flash-next-q4/",
		"/weights/voices:/weights/voices:ro", "--model /weights/voices"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("config lacks %q", want)
		}
	}
	for _, dir := range []string{"chat/cache", "speech"} {
		if info, err := os.Stat(filepath.Join(dataDir, dir)); err != nil || !info.IsDir() {
			t.Errorf("data directory %s not created: %v", dir, err)
		}
	}
	leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(output), ".llama-swap.yaml.*"))
	if len(leftovers) > 0 {
		t.Errorf("temporary files left: %v", leftovers)
	}
}

func TestRun_GenToStdout(t *testing.T) {
	stack, _ := writeStack(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"gen", "-f", stack, "-o", "-"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "# Generated by multi-gufo") {
		t.Errorf("stdout:\n%s", stdout.String())
	}
}

func TestRun_GenLeavesAnIdenticalFileAlone(t *testing.T) {
	stack, _ := writeStack(t)
	out := filepath.Join(t.TempDir(), "llama-swap.yaml")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"gen", "-f", stack, "-o", out}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	before, _ := os.Stat(out)
	time.Sleep(10 * time.Millisecond)
	stderr.Reset()
	if code := run([]string{"gen", "-f", stack, "-o", out}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	after, _ := os.Stat(out)
	if !strings.Contains(stderr.String(), "up to date") || !after.ModTime().Equal(before.ModTime()) || !os.SameFile(before, after) {
		t.Errorf("the file was rewritten: %s", stderr.String())
	}
}

func TestRun_ServicePrintsTheUnit(t *testing.T) {
	stack, _ := writeStack(t)
	dir := filepath.Dir(stack)
	var stdout, stderr bytes.Buffer
	// The stack file stands in for the binary: service only checks it exists.
	args := []string{"service", "-f", stack, "-llama-swap", stack, "-config", filepath.Join(dir, "swap.yaml"), "-listen", "0.0.0.0:9931"}
	if code := run(args, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	want := "ExecStart=" + stack + " -config " + filepath.Join(dir, "swap.yaml") + " -watch-config -listen 0.0.0.0:9931\n"
	if !strings.Contains(stdout.String(), want) {
		t.Errorf("unit lacks %q:\n%s", want, stdout.String())
	}
	for _, warning := range []string{"no authentication", "run multi-gufo gen"} {
		if !strings.Contains(stderr.String(), warning) {
			t.Errorf("stderr lacks %q: %s", warning, stderr.String())
		}
	}
}

func TestRun_ExitStatuses(t *testing.T) {
	stack, _ := writeStack(t)
	cases := []struct {
		args []string
		code int
		says string
	}{
		{nil, exitUsage, "Usage"},
		{[]string{"frobnicate"}, exitUsage, `unknown command "frobnicate"`},
		{[]string{"gen", "-f", stack, "extra"}, exitUsage, "gen takes no arguments"},
		{[]string{"pull", "-f", stack, "-n", "nope"}, exitUsage, "not in the stack: nope"},
		{[]string{"measure", "-f", stack, "nope"}, exitUsage, "not in the stack: nope"},
		{[]string{"measure", "-h"}, exitOK, "-load-only"},
		{[]string{"validate", "-f", filepath.Join(t.TempDir(), "missing.yaml")}, exitError, "no such file"},
		{[]string{"validate", "-f", stack}, exitOK, ""},
		{[]string{"pull", "-f", stack, "-n", "speech"}, exitOK, "[1/2] extension qwen3_tts (for speech)"},
		{[]string{"pull", "-f", stack, "-n", "chat"}, exitOK, "[1/1] flash-next-q4"},
		{[]string{"pull", "-f", stack, "-n", "voices"}, exitOK, "a path: served as it is, nothing to install"},
		{[]string{"pull", "-f", stack, "-n", "-update", "speech"}, exitOK, "gufo model update"},
		{[]string{"service", "-f", stack, "-llama-swap", filepath.Join(t.TempDir(), "none")}, exitUsage, "no such file"},
		{[]string{"service", "-f", stack, "-llama-swap", stack, "-listen", "9931"}, exitUsage, "isn't host:port"},
		{[]string{"service", "-f", stack, "extra"}, exitUsage, "service takes no arguments"},
		{[]string{"clients", "-f", stack}, exitOK, "Base URL** for OpenAI-compatible clients: `http://127.0.0.1:9931/v1`"},
		{[]string{"clients", "-f", stack, "-url", "box:9931"}, exitUsage, "give it as http://host:port"},
		{[]string{"version"}, exitOK, ""},
	}
	for _, c := range cases {
		var stdout, stderr bytes.Buffer
		code := run(c.args, &stdout, &stderr)
		if code != c.code {
			t.Errorf("%v: exit %d, want %d\n%s", c.args, code, c.code, stderr.String())
		}
		if !strings.Contains(stdout.String()+stderr.String(), c.says) {
			t.Errorf("%v: output lacks %q:\n%s%s", c.args, c.says, stdout.String(), stderr.String())
		}
	}
}

func TestRun_Sets(t *testing.T) {
	path, _ := writeStack(t)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"sets", "-f", path}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	for _, want := range []string{
		"Of 3 models, 7 sets fit what may be loaded at once (112 GiB, 4 GPU processes, 8 GPU queues);",
		"1 of them take no other model.",
		"20 GiB  92 GiB  3          7       chat, speech, voices",
		"Every two models fit together.",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout.String())
		}
	}

	stdout.Reset()
	example := filepath.Join("..", "..", "examples", "strix-halo.yaml")
	if code := run([]string{"sets", "-f", example, "-all", "-n", "2"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("exit %d: %s", code, stderr.String())
	}
	for _, want := range []string{" GiB *  11", "more (-n 0 lists them all)", "Never loaded together", "  qwen4-35b "} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("example: stdout lacks %q:\n%s", want, stdout.String())
		}
	}
	if code := run([]string{"sets", "-f", path, "extra"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("sets with an argument: exit %d", code)
	}
}

func TestRun_MeasureSetsFlags(t *testing.T) {
	path, _ := writeStack(t)
	for _, args := range [][]string{
		{"-sets", "-write"},
		{"-sets", "chat"},
		{"-n", "3"},
		{"-sets", "-n", "-1"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(append([]string{"measure", "-f", path}, args...), &stdout, &stderr); code != exitUsage {
			t.Errorf("measure %v: exit %d, want a usage error: %s", args, code, stderr.String())
		}
	}
}

func TestRun_Keep(t *testing.T) {
	path, _ := writeStack(t)
	data, _ := os.ReadFile(path)
	data = append(data, []byte(`
  fetched:
    model: ./weights/fetched
    source: Some/Voice@5ecdb67327fd37bb2e042aab12ff7391903235d3
    serve: tts
    memory_gib: 6
groups:
  default: [chat]
`)...)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	weights := filepath.Join(filepath.Dir(path), "weights")
	fetched := filepath.Join(weights, "fetched")
	if err := os.MkdirAll(fetched, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fetched, "model.safetensors"), []byte("weights"), 0o644); err != nil {
		t.Fatal(err)
	}

	realRemove, realConfirm := removeModel, confirm
	defer func() { removeModel, confirm = realRemove, realConfirm }()
	var removed []string
	removeModel = func(argv, env []string) error {
		removed = append(removed, strings.Join(argv[len(argv)-3:], " "))
		return nil
	}
	asked, answer := 0, false
	confirm = func(question string, out io.Writer) (bool, error) {
		asked++
		return answer, nil
	}
	exists := func(dir string) bool {
		_, err := os.Stat(dir)
		return err == nil
	}

	// It deletes, so it takes no default group and no unknown name.
	var stdout, stderr bytes.Buffer
	if code := run([]string{"keep", "-f", path}, &stdout, &stderr); code != exitUsage || !strings.Contains(stderr.String(), "keep needs the models or groups to keep") {
		t.Errorf("keep without names: exit %d: %s", code, stderr.String())
	}
	if code := run([]string{"keep", "-f", path, "nobody"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("keep with an unknown name: exit %d: %s", code, stderr.String())
	}

	// -n lists and deletes nothing; a group names what to keep.
	stdout.Reset()
	if code := run([]string{"keep", "-n", "-f", path, "default"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("keep -n: exit %d: %s", code, stderr.String())
	}
	for _, want := range []string{
		"Keeping 1 installed models: chat.",
		"no source to download it from again: voices.",
		" gufo model remove qwen3-tts",
		"the folder " + fetched,
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("keep -n lacks %q:\n%s", want, stdout.String())
		}
	}
	if removed != nil || asked != 0 || !exists(fetched) {
		t.Errorf("keep -n removed %v, asked %d times, folder there: %v", removed, asked, exists(fetched))
	}

	// It asks first, and a no deletes nothing.
	stdout.Reset()
	if code := run([]string{"keep", "-f", path, "chat"}, &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), "Nothing deleted.") {
		t.Errorf("keep, answered no: exit %d:\n%s", code, stdout.String())
	}
	if removed != nil || asked != 1 || !exists(fetched) {
		t.Errorf("answered no: removed %v, asked %d times, folder there: %v", removed, asked, exists(fetched))
	}

	// A yes removes the Gufo model with Gufo and deletes the pulled folder,
	// and leaves the folder that has no source.
	answer = true
	stdout.Reset()
	if code := run([]string{"keep", "-f", path, "chat"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("keep: exit %d: %s%s", code, stdout.String(), stderr.String())
	}
	if strings.Join(removed, ",") != "model remove qwen3-tts" || exists(fetched) || !exists(filepath.Join(weights, "voices")) {
		t.Errorf("removed %v; fetched there: %v; voices there: %v", removed, exists(fetched), exists(filepath.Join(weights, "voices")))
	}
	if !strings.Contains(stdout.String(), "Run multi-gufo gen next") {
		t.Errorf("keep doesn't say to run gen:\n%s", stdout.String())
	}

	// -y doesn't ask.
	if code := run([]string{"keep", "-y", "-f", path, "chat"}, &stdout, &stderr); code != exitOK || asked != 2 || len(removed) != 2 {
		t.Errorf("keep -y: exit %d, asked %d times, removed %v", code, asked, removed)
	}

	// With nobody to ask and no -y, it refuses.
	if !isTerminal(os.Stdin) {
		confirm = realConfirm
		stderr.Reset()
		if code := run([]string{"keep", "-f", path, "chat"}, &stdout, &stderr); code != exitError || !strings.Contains(stderr.String(), "no terminal to ask on") || len(removed) != 2 {
			t.Errorf("keep without a terminal: exit %d, removed %v: %s", code, removed, stderr.String())
		}
	}
}

func TestRun_Clear(t *testing.T) {
	path, dataDir := writeStack(t)
	cache := func(name string, bytes int) string {
		dir := filepath.Join(dataDir, name, "cache")
		if err := os.MkdirAll(filepath.Join(dir, "v2"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "LOCK"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "v2", "state"), make([]byte, bytes), 0o644); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	chat, gone := cache("chat", 5000), cache("a-model-deleted", 3000)
	size := func(dir string) (n int64) {
		filepath.Walk(dir, func(_ string, info os.FileInfo, err error) error {
			if err == nil && info.Mode().IsRegular() {
				n += info.Size()
			}
			return nil
		})
		return n
	}

	realConfirm := confirm
	defer func() { confirm = realConfirm }()
	asked, answer := 0, false
	confirm = func(question string, out io.Writer) (bool, error) {
		asked++
		return answer, nil
	}

	// It deletes, so it takes no default and no unknown name.
	var stdout, stderr bytes.Buffer
	if code := run([]string{"clear", "-f", path}, &stdout, &stderr); code != exitUsage || !strings.Contains(stderr.String(), "clear needs the models or groups") {
		t.Errorf("clear without names: exit %d: %s", code, stderr.String())
	}
	if code := run([]string{"clear", "-f", path, "nobody"}, &stdout, &stderr); code != exitUsage {
		t.Errorf("clear with an unknown name: exit %d: %s", code, stderr.String())
	}

	// -n lists and deletes nothing.
	stdout.Reset()
	if code := run([]string{"clear", "-n", "-unused", "-f", path, "chat", "speech"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("clear -n: exit %d: %s", code, stderr.String())
	}
	for _, want := range []string{
		"Nothing cached on disk for: speech.",
		"Prompt caches to delete, about 0.0 GB:",
		chat,
		gone + "  (not in the stack)",
	} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("clear -n lacks %q:\n%s", want, stdout.String())
		}
	}
	if asked != 0 || size(chat) != 5000 || size(gone) != 3000 {
		t.Errorf("clear -n asked %d times; chat %d, gone %d bytes", asked, size(chat), size(gone))
	}

	// It asks first, and a no deletes nothing.
	stdout.Reset()
	if code := run([]string{"clear", "-f", path, "chat"}, &stdout, &stderr); code != exitOK || !strings.Contains(stdout.String(), "Nothing deleted.") || size(chat) != 5000 {
		t.Errorf("clear, answered no: exit %d, chat %d bytes:\n%s", code, size(chat), stdout.String())
	}

	// A yes empties the cache named and no other.
	answer = true
	if code := run([]string{"clear", "-f", path, "chat"}, &stdout, &stderr); code != exitOK || size(chat) != 0 || size(gone) != 3000 {
		t.Errorf("clear chat: exit %d, chat %d, gone %d bytes: %s", code, size(chat), size(gone), stderr.String())
	}
	if _, err := os.Stat(filepath.Join(chat, "LOCK")); err != nil {
		t.Errorf("the lock file should stay: %v", err)
	}

	// -unused takes the cache no model of the stack owns; -y doesn't ask.
	before := asked
	if code := run([]string{"clear", "-y", "-unused", "-f", path}, &stdout, &stderr); code != exitOK || size(gone) != 0 || asked != before {
		t.Errorf("clear -y -unused: exit %d, gone %d bytes, asked %d more times: %s", code, size(gone), asked-before, stderr.String())
	}

	// With nobody to ask and no -y, it refuses.
	if !isTerminal(os.Stdin) {
		cache("chat", 100)
		confirm = realConfirm
		stderr.Reset()
		if code := run([]string{"clear", "-f", path, "chat"}, &stdout, &stderr); code != exitError || !strings.Contains(stderr.String(), "clear asks before it deletes, and there is no terminal to ask on") || size(chat) != 100 {
			t.Errorf("clear without a terminal: exit %d, chat %d bytes: %s", code, size(chat), stderr.String())
		}
	}
}
