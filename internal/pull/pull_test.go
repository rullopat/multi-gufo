package pull

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

func testStack(t *testing.T) *stack.Stack {
	t.Helper()
	st, err := stack.Parse([]byte(`
gufo:
  runtime: native
  binary: gufo
  models_dir: /srv/models
machine:
  memory_gib: 100
models:
  chat:
    model: flash-next-q4
    components: [dflash]
    memory_gib: 80
  chat-images:
    model: flash-next-q4
    components: [mmproj, dflash]
    memory_gib: 82
  speech:
    model: qwen3-tts
    serve: tts
    memory_gib: 6
  voices:
    model: /srv/weights/CustomVoice
    serve: tts
    memory_gib: 6
`))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ApplyDefaults(); err != nil {
		t.Fatal(err)
	}
	return st
}

func TestPlan_SharesAGufoModel(t *testing.T) {
	steps, err := Plan(testStack(t), nil, nil, false, false)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(steps) != 3 {
		t.Fatalf("%d steps, want one per Gufo model: %+v", len(steps), steps)
	}
	flash := steps[0]
	if flash.Model != "flash-next-q4" || strings.Join(flash.Names, ",") != "chat,chat-images" {
		t.Errorf("step = %+v", flash)
	}
	want := "gufo model install flash-next-q4 --component dflash --component mmproj"
	if got := strings.Join(flash.Argv, " "); got != want {
		t.Errorf("argv = %s, want %s", got, want)
	}
	if got := strings.Join(steps[1].Argv, " "); got != "gufo model install qwen3-tts" {
		t.Errorf("without components Gufo installs the defaults: %s", got)
	}
	if strings.Join(flash.Env, " ") != "GUFO_MODELS_DIR=/srv/models" {
		t.Errorf("env = %v", flash.Env)
	}
	if path := steps[2]; path.Model != "/srv/weights/CustomVoice" || path.Argv != nil {
		t.Errorf("a path has nothing to install: %+v", path)
	}
}

func TestPlan_Update(t *testing.T) {
	steps, err := Plan(testStack(t), nil, nil, false, true)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(steps[0].Argv, " "); got != "gufo model update flash-next-q4" {
		t.Errorf("argv = %s", got)
	}
	if steps[2].Argv != nil {
		t.Errorf("a path has nothing to update: %v", steps[2].Argv)
	}
}

func TestPlan_Names(t *testing.T) {
	steps, err := Plan(testStack(t), []string{"speech"}, nil, false, false)
	if err != nil || len(steps) != 1 || steps[0].Model != "qwen3-tts" {
		t.Fatalf("steps = %+v, err = %v", steps, err)
	}
	_, err = Plan(testStack(t), []string{"speech", "nope"}, nil, false, false)
	if err == nil || !strings.Contains(err.Error(), "not in the stack: nope") {
		t.Errorf("err = %v", err)
	}
}

func TestRun_CarriesOnPastFailures(t *testing.T) {
	steps, _ := Plan(testStack(t), nil, nil, false, false)
	var ran []string
	exec := func(argv, env []string) error {
		ran = append(ran, argv[3])
		if argv[3] == "flash-next-q4" {
			return errors.New("exit status 1")
		}
		return nil
	}
	var out bytes.Buffer
	err := Run(steps, exec, nil, &out, false)
	if err == nil || !strings.Contains(err.Error(), "1 of 2 steps failed: flash-next-q4") {
		t.Errorf("err = %v", err)
	}
	if strings.Join(ran, ",") != "flash-next-q4,qwen3-tts" {
		t.Errorf("ran = %v; a path must not run", ran)
	}
	if !strings.Contains(out.String(), "/srv/weights/CustomVoice (for voices)\n  a path: served as it is, nothing to install") {
		t.Errorf("output:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "$ GUFO_MODELS_DIR=/srv/models gufo model install qwen3-tts") {
		t.Errorf("output:\n%s", out.String())
	}
}

func TestRun_DryRunRunsNothing(t *testing.T) {
	steps, _ := Plan(testStack(t), nil, nil, false, false)
	exec := func(argv, env []string) error {
		t.Fatalf("dry run executed %v", argv)
		return nil
	}
	var out bytes.Buffer
	if err := Run(steps, exec, nil, &out, true); err != nil {
		t.Fatal(err)
	}
	if strings.Count(out.String(), "$ ") != 2 {
		t.Errorf("output:\n%s", out.String())
	}
}

func TestPlan_InstallsMissingExtensionsFirst(t *testing.T) {
	listed := map[string]gufo.Listed{
		"flash-next-q4": {ID: "flash-next-q4", Extension: "qwen38_flash_next", ExtensionStatus: gufo.ExtensionBuiltIn},
		"qwen3-tts":     {ID: "qwen3-tts", Extension: "qwen3_tts", ExtensionStatus: gufo.ExtensionNotInstalled},
	}
	steps, err := Plan(testStack(t), nil, listed, false, false)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(steps) != 4 {
		t.Fatalf("%d steps, want the extension and three models: %+v", len(steps), steps)
	}
	ext := steps[0]
	if strings.Join(ext.Extensions, ",") != "qwen3_tts" || ext.Model != "" || strings.Join(ext.Names, ",") != "speech" {
		t.Errorf("first step = %+v", ext)
	}
	if got := strings.Join(ext.Argv, " "); got != "gufo extension install qwen3_tts" {
		t.Errorf("argv = %s", got)
	}
	if steps[1].Model != "flash-next-q4" {
		t.Errorf("the models follow: %+v", steps[1])
	}
}

func TestPlan_UpdateRebuildsInstalledExtensions(t *testing.T) {
	listed := map[string]gufo.Listed{
		"flash-next-q4": {ID: "flash-next-q4", Extension: "qwen38_flash_next", ExtensionStatus: gufo.ExtensionBuiltIn},
		"qwen3-tts":     {ID: "qwen3-tts", Extension: "qwen3_tts", ExtensionStatus: "needs update"},
	}
	steps, err := Plan(testStack(t), nil, listed, false, true)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if got := strings.Join(steps[0].Argv, " "); got != "gufo extension update qwen3_tts" {
		t.Errorf("first step = %s", got)
	}
	if got := strings.Join(steps[2].Argv, " "); got != "gufo model update qwen3-tts" {
		t.Errorf("third step = %s", got)
	}
	// Installing takes only the missing ones: this one is there.
	steps, _ = Plan(testStack(t), nil, listed, false, false)
	if len(steps) != 3 {
		t.Errorf("%d steps, want only the models: %+v", len(steps), steps)
	}
}

func TestRun_DownloadsPathModelsWithASource(t *testing.T) {
	st := testStack(t)
	voices := st.Models["voices"]
	voices.Source = "Qwen/Voices@0c0e3051f131929182e2c023b9537f8b1c68adfe"
	st.Models["voices"] = voices
	steps, err := Plan(st, []string{"voices", "speech"}, nil, false, false)
	if err != nil {
		t.Fatal(err)
	}
	var fetched []string
	fetch := func(source, dir string) error {
		fetched = append(fetched, source+" "+dir)
		return errors.New("offline")
	}
	exec := func(argv, env []string) error { return nil }
	var out bytes.Buffer
	err = Run(steps, exec, fetch, &out, false)
	if strings.Join(fetched, ",") != "Qwen/Voices@0c0e3051f131929182e2c023b9537f8b1c68adfe /srv/weights/CustomVoice" {
		t.Errorf("fetched %v", fetched)
	}
	if err == nil || !strings.Contains(err.Error(), "1 of 2 steps failed: /srv/weights/CustomVoice") {
		t.Errorf("err = %v\n%s", err, out.String())
	}
	out.Reset()
	fetched = nil
	if err := Run(steps, exec, fetch, &out, true); err != nil || fetched != nil {
		t.Errorf("dry run: %v, fetched %v", err, fetched)
	}
	if !strings.Contains(out.String(), "download Qwen/Voices@0c0e3051f131929182e2c023b9537f8b1c68adfe into /srv/weights/CustomVoice") {
		t.Errorf("dry run says:\n%s", out.String())
	}
}
