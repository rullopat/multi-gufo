package stack

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const minimal = `
machine:
  memory_gib: 100
models:
  chat:
    model: flash-next-q4
    memory_gib: 80
    cache: {ram_gib: 8}
`

func parse(t *testing.T, text string) *Stack {
	t.Helper()
	st, err := Parse([]byte(text))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	st.Path = filepath.Join(t.TempDir(), "multi-gufo.yaml")
	if err := st.ApplyDefaults(); err != nil {
		t.Fatalf("ApplyDefaults: %v", err)
	}
	return st
}

func TestStack_ExampleIsValid(t *testing.T) {
	st, warnings, err := Load(filepath.Join("..", "..", "examples", "strix-halo.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	// Its models given as a path exist only once pulled.
	for _, w := range warnings {
		if !strings.HasSuffix(w, "doesn't exist on this machine: multi-gufo pull downloads it") {
			t.Errorf("warning for the example: %s", w)
		}
	}
	chat := st.Models["qwen4-35b"]
	want := []string{"--speculative", "dflash2", "--context", "524288", "--sessions", "1"}
	if strings.Join(chat.Args, " ") != strings.Join(want, " ") {
		t.Errorf("args = %q, want %q: numbers must read as strings", chat.Args, want)
	}
}

func TestStack_Defaults(t *testing.T) {
	st := parse(t, minimal)
	if _, err := st.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	home, _ := os.UserHomeDir()
	checks := map[string][2]string{
		"version":    {"1", strconv.Itoa(st.Version)},
		"runtime":    {RuntimePodman, st.Gufo.Runtime},
		"image":      {DefaultImage, st.Gufo.Image},
		"models_dir": {filepath.Join(home, ".local/share/gufo/models"), st.Gufo.ModelsDir},
		"data_dir":   {filepath.Join(home, ".local/share/multi-gufo"), st.Gufo.DataDir},
		"serve":      {"llm", st.Models["chat"].Serve},
		"gpu":        {"4", strconv.Itoa(st.Machine.GPUProcesses)},
		"gpu_queues": {"8", strconv.Itoa(st.Machine.GPUQueues)},
		"queues":     {"3", strconv.Itoa(st.Models["chat"].GPUQueues)},
		"start_port": {"10001", strconv.Itoa(st.LlamaSwap.StartPort)},
	}
	for field, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", field, c[1], c[0])
		}
	}
	if st.Gufo.NPU == nil || !*st.Gufo.NPU {
		t.Error("npu should default to true")
	}
}

func TestStack_EveryModalityHasAQueueCount(t *testing.T) {
	for _, modality := range Modalities {
		if ModalityQueues[modality] < 1 {
			t.Errorf("%s has no gpu_queues default", modality)
		}
	}
	st := parse(t, minimal+"    gpu_queues: 2\n")
	if got := st.Models["chat"].GPUQueues; got != 2 {
		t.Errorf("gpu_queues = %d, want the model's own 2", got)
	}
}

func TestStack_RelativeDirsFollowTheStackFile(t *testing.T) {
	st := parse(t, minimal+"gufo:\n  models_dir: models\n")
	want := filepath.Join(filepath.Dir(st.Path), "models")
	if st.Gufo.ModelsDir != want {
		t.Errorf("models_dir = %s, want %s", st.Gufo.ModelsDir, want)
	}
}

func TestStack_ModelPaths(t *testing.T) {
	st := parse(t, `
machine:
  memory_gib: 100
models:
  home:
    model: ~/multi-gufo-test-missing/CustomVoice
    serve: tts
    memory_gib: 6
  relative:
    model: ./weights/design
    serve: tts
    memory_gib: 6
    components: [mmproj]
  id:
    model: Qwen/Qwen3-TTS-12Hz-1.7B-Base
    serve: tts
    memory_gib: 6
  colon:
    model: /srv/a:b
    serve: tts
    memory_gib: 6
`)
	home, _ := os.UserHomeDir()
	checks := map[string]string{
		"home":     filepath.Join(home, "multi-gufo-test-missing/CustomVoice"),
		"relative": filepath.Join(filepath.Dir(st.Path), "weights/design"),
		"id":       "Qwen/Qwen3-TTS-12Hz-1.7B-Base",
	}
	for name, want := range checks {
		if got := st.Models[name].Model; got != want {
			t.Errorf("%s: model = %s, want %s", name, got, want)
		}
	}
	warnings, err := st.Validate()
	if err == nil || !strings.Contains(err.Error(), "models.relative.components: components come from Gufo's store") {
		t.Errorf("components on a path should be refused: %v", err)
	}
	if err == nil || !strings.Contains(err.Error(), "models.colon.model: /srv/a:b has a ':'") {
		t.Errorf("a ':' in a path should be refused: %v", err)
	}
	if joined := strings.Join(warnings, "\n"); !strings.Contains(joined, "models.home.model: "+checks["home"]+" doesn't exist") {
		t.Errorf("warnings lack the missing path:\n%s", joined)
	}

	weights := filepath.Join(filepath.Dir(st.Path), "weights", "design")
	if err := os.MkdirAll(weights, 0o755); err != nil {
		t.Fatal(err)
	}
	m := st.Models["relative"]
	m.Components = nil
	st.Models["relative"] = m
	delete(st.Models, "colon")
	warnings, err = st.Validate()
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if strings.Contains(strings.Join(warnings, "\n"), "models.relative") {
		t.Errorf("an existing path warns: %v", warnings)
	}
}

func TestStack_PathSourcesEntryAndExtension(t *testing.T) {
	const rev = "0c0e3051f131929182e2c023b9537f8b1c68adfe"
	st := parse(t, `
machine:
  memory_gib: 100
models:
  big:
    model: ./weights/big
    entry: big-Q4_K_M-00001-of-00002.gguf
    extension: hy4flash
    memory_gib: 90
    cache: {ram_gib: 1}
    sources:
      - repo: Some/Big-GGUF@`+rev+`
        files: ["big-Q4_K_M-*.gguf", mmproj-big.gguf]
      - repo: Some/Big@`+rev+`
        files: [model-00132-of-00132.safetensors]
        dir: draft
    args: [--dfly-model, "{weights}/draft"]
`)
	big := st.Models["big"]
	dir := filepath.Join(filepath.Dir(st.Path), "weights", "big")
	if got, want := big.Weights(), filepath.Join(dir, "big-Q4_K_M-00001-of-00002.gguf"); got != want {
		t.Errorf("Weights() = %s, want %s", got, want)
	}
	if got := big.Downloads(); len(got) != 2 || got[1].Dir != "draft" || len(got[0].Files) != 2 {
		t.Errorf("Downloads() = %+v", got)
	}
	warnings, err := st.Validate()
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if joined := strings.Join(warnings, "\n"); !strings.Contains(joined, "models.big.model: "+big.Weights()+" doesn't exist on this machine: multi-gufo pull downloads it") {
		t.Errorf("warnings:\n%s", joined)
	}
	// The directory alone isn't the model: its entry must be there.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if warnings, _ = st.Validate(); !strings.Contains(strings.Join(warnings, "\n"), "models.big.model") {
		t.Errorf("a directory without its entry should warn: %v", warnings)
	}
	if err := os.WriteFile(big.Weights(), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if warnings, _ = st.Validate(); strings.Contains(strings.Join(warnings, "\n"), "models.big.model") {
		t.Errorf("an existing entry warns: %v", warnings)
	}

	// A source alone is the one download.
	one := Model{Model: "/srv/w", Source: "Some/Big@" + rev}
	if got := one.Downloads(); len(got) != 1 || got[0].Repo != "Some/Big@"+rev || got[0].Dir != "" {
		t.Errorf("Downloads() = %+v", got)
	}
	if got := (Model{Model: "flash-next-q4", Entry: "x"}).Weights(); got != "flash-next-q4" {
		t.Errorf("Weights() of an ID = %s", got)
	}

	bad := parse(t, `
machine:
  memory_gib: 100
models:
  both:
    model: ./weights/both
    serve: tts
    memory_gib: 6
    source: Some/Big@`+rev+`
    sources: [{repo: Some/Other@`+rev+`}]
  wrong:
    model: ./weights/wrong
    serve: tts
    memory_gib: 6
    entry: ../elsewhere/model.gguf
    extension: Hy4-Flash
    sources:
      - repo: Some/Big@main
        files: ["[a"]
        dir: /srv/draft
  id:
    model: qwen3-tts
    serve: tts
    memory_gib: 6
    entry: model.gguf
    extension: qwen3_tts
    sources: [{repo: Some/Big@`+rev+`}]
    args: [--voice, "anna={weights}/anna.wav"]
`)
	_, err = bad.Validate()
	if err == nil {
		t.Fatal("Validate accepted them")
	}
	for _, want := range []string{
		"models.both.sources: give source or sources, not both",
		"models.wrong.sources[0].repo: ",
		`models.wrong.sources[0].files: "[a" isn't a pattern`,
		`models.wrong.sources[0].dir: "/srv/draft" isn't a directory under the model's path`,
		`models.wrong.entry: "../elsewhere/model.gguf" isn't a file or directory under the model's path`,
		`models.wrong.extension: "Hy4-Flash" isn't a Gufo extension's name`,
		"models.id.source: only a model given as a path has a source",
		"models.id.entry: only a model given as a path has an entry",
		"models.id.extension: only a model given as a path names its extension",
		"models.id.args: {weights} is the path of a model given as one",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("errors lack %q:\n%v", want, err)
		}
	}
}

func TestIsPath(t *testing.T) {
	for model, want := range map[string]bool{
		"/srv/w": true, "~": true, "~/w": true, "./w": true, "../w": true,
		"qwen3-tts": false, "Qwen/Qwen3-TTS-12Hz-1.7B-Base": false, "~w": false, ".w": false,
	} {
		if got := IsPath(model); got != want {
			t.Errorf("IsPath(%q) = %v, want %v", model, got, want)
		}
	}
}

func TestStack_UnknownFieldsAreRefused(t *testing.T) {
	_, err := Parse([]byte(minimal + "    memroy_gib: 3\n"))
	if err == nil || !strings.Contains(err.Error(), "memroy_gib") {
		t.Fatalf("err = %v, want the misspelt field named", err)
	}
}

func TestStack_EmptyFile(t *testing.T) {
	if _, err := Parse(nil); err == nil {
		t.Fatal("an empty file should be refused")
	}
}

func TestStack_ValidateReportsEveryProblem(t *testing.T) {
	st := parse(t, `
gufo:
  runtime: docker
machine:
  memory_gib: 64
llama_swap:
  preload: [missing]
models:
  chat:
    model: flash-next-q4
    memory_gib: 80
    aliases: [voice]
    args: [--port, "9000", --context=4096]
    gpu_queues: 9
    source: Qwen/Chat@0c0e3051f131929182e2c023b9537f8b1c68adfe
  voices:
    model: /srv/weights/voices
    serve: tts
    memory_gib: 7
    source: Qwen/Voices@main
  voice:
    model: qwen3-tts
    serve: speak
    cache: {ram_gib: 1}
    env: {"1BAD": x}
    capabilities:
      in: [text, smell]
      out: [audio, audio]
      reasoning_efforts: [low]
      voices: [aiden, ""]
  "bad name":
    memory_gib: 1
`)
	_, err := st.Validate()
	if err == nil {
		t.Fatal("Validate passed an invalid stack")
	}
	for _, want := range []string{
		"gufo.gpu_groups",
		"models.chat.memory_gib: 80 is more than machine.memory_gib",
		"models.chat.aliases: voice is already the name",
		"models.chat.args: --port is set by multi-gufo",
		"models.chat.gpu_queues: 9 is more than machine.gpu_queues (8)",
		`models.voice.serve: "speak" is not one of`,
		"models.voice.cache: only text models",
		`models.voice.env: "1BAD"`,
		"models.voice.memory_gib: required",
		"models.bad name: a name uses",
		"models.bad name.model: required",
		"llama_swap.preload: missing is not a model",
		`models.voice.capabilities.in: "smell" is not one of text, audio, image, video`,
		"models.voice.capabilities.out: audio is listed twice",
		"models.voice.capabilities.reasoning_efforts: only text models",
		`models.voice.capabilities.voices: "" is not a name`,
		"models.voice.capabilities.voices: only speech models",
		"models.chat.source: only a model given as a path has a source",
		`models.voices.source: "Qwen/Voices@main" isn't owner/name@<commit>`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("problems lack %q:\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), "--context") {
		t.Errorf("--context is the model's own option and should pass:\n%v", err)
	}
}

func TestStack_Warnings(t *testing.T) {
	st := parse(t, `
machine:
  memory_gib: 100
  gpu_processes: 6
  gpu_queues: 12
models:
  chat:
    model: flash-next-q4
    memory_gib: 80
  video:
    model: minimax-h3
    serve: video
    memory_gib: 40
`)
	warnings, err := st.Validate()
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
	joined := strings.Join(warnings, "\n")
	for _, want := range []string{
		"gufo.image",
		"machine.gpu_processes",
		"machine.gpu_queues",
		"models.chat.cache.ram_gib",
		"models.video.evict_cost",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings lack %s:\n%s", want, joined)
		}
	}
}

// Gufo 0.46.0 refuses an option given twice, but for the few that take
// several values.
func TestStack_WarnsOfRepeatedArgs(t *testing.T) {
	for _, tc := range []struct {
		args string
		want string // the option warned about, once
	}{
		{args: `[--context, "4096", --sessions, "1"]`},
		{args: `[--context, "4096", --context, "8192"]`, want: "--context"},
		{args: `[--context, "4096", --context=8192, --context, "1024"]`, want: "--context"},
		{args: `[--voice, "anna=anna.wav", --voice, "ben=ben.wav", --voice-text, "anna=Hi", --voice-text, "ben=Hi"]`},
		{args: `[--lora, a=a.gguf, --lora, b=b.gguf]`},
		{args: `["1", "1"]`},
	} {
		t.Run(tc.args, func(t *testing.T) {
			st := parse(t, `
gufo: {image: gufo-runtime:test}
machine: {memory_gib: 100}
models:
  voice:
    model: qwen3-tts
    serve: tts
    memory_gib: 9
    args: `+tc.args+`
`)
			warnings, err := st.Validate()
			if err != nil {
				t.Fatalf("Validate: %v", err)
			}
			var got []string
			for _, w := range warnings {
				if strings.Contains(w, "models.voice.args") {
					got = append(got, w)
				}
			}
			switch {
			case tc.want == "" && len(got) > 0:
				t.Errorf("unexpected warnings: %q", got)
			case tc.want != "" && (len(got) != 1 || !strings.Contains(got[0], tc.want+" is given more than once")):
				t.Errorf("warnings %q, want one about %s", got, tc.want)
			}
		})
	}
}

func TestStack_ReasoningDefault(t *testing.T) {
	// One text model, with the capabilities and args a case gives it.
	stackWith := func(capabilities, args string) *Stack {
		return parse(t, `
machine:
  memory_gib: 100
models:
  chat:
    model: qwen4-35b-a3b-q4
    memory_gib: 60
    cache: {ram_gib: 2}
    capabilities: `+capabilities+`
    args: `+args+`
  speech:
    model: qwen3-tts
    serve: tts
    memory_gib: 7
`)
	}
	for _, c := range []struct {
		name, capabilities, args string
		want                     string // what ReasoningDefault returns
		problem, warning         string
	}{
		{name: "unset", capabilities: "{}", args: "[]"},
		{name: "declared", capabilities: "{reasoning_efforts: [none, low, high, xhigh], reasoning_default: high}", args: "[]", want: "high"},
		{name: "declared, of every effort", capabilities: "{reasoning_default: medium}", args: "[]", want: "medium"},
		{name: "not one of the model's efforts", capabilities: "{reasoning_efforts: [low, high, max], reasoning_default: none}", args: "[]",
			problem: `models.chat.capabilities.reasoning_default: "none" is not one of the model's reasoning efforts (low, high, max)`},
		{name: "not an effort", capabilities: "{reasoning_default: extreme}", args: "[]",
			problem: `models.chat.capabilities.reasoning_default: "extreme" is not one of the model's reasoning efforts`},
		{name: "args set it", capabilities: "{reasoning_efforts: [none, low, high, xhigh]}", args: "[--reasoning-effort, low]", want: "low"},
		{name: "args turn thinking off", capabilities: "{}", args: "[--think=off, --reasoning-effort, high]", want: "none"},
		{name: "args leave it to the model", capabilities: "{reasoning_default: high}", args: "[--think, auto, --reasoning-effort, auto]", want: "high"},
		{name: "args and capabilities agree", capabilities: "{reasoning_default: low}", args: "[--reasoning-effort, low]", want: "low"},
		{name: "args and capabilities differ", capabilities: "{reasoning_default: high}", args: "[--think, \"off\"]",
			problem: "models.chat.capabilities.reasoning_default: args set --think off, so the default is none, not high"},
		{name: "args name a level the model lacks", capabilities: "{reasoning_efforts: [none, low, high, xhigh]}", args: "[--reasoning-effort, medium]",
			want: "medium", warning: "models.chat.args: --reasoning-effort medium makes medium the default, which is not one of the model's reasoning_efforts (none, low, high, xhigh)"},
	} {
		st := stackWith(c.capabilities, c.args)
		warnings, err := st.Validate()
		switch {
		case c.problem == "" && err != nil:
			t.Errorf("%s: Validate: %v", c.name, err)
			continue
		case c.problem != "" && (err == nil || !strings.Contains(err.Error(), c.problem)):
			t.Errorf("%s: problems lack %q:\n%v", c.name, c.problem, err)
			continue
		case c.problem != "":
			continue
		}
		var reasoning []string // the stack's other warnings aren't this test's
		for _, w := range warnings {
			if strings.Contains(w, "reasoning") {
				reasoning = append(reasoning, w)
			}
		}
		if joined := strings.Join(reasoning, "\n"); (c.warning == "") != (joined == "") || !strings.Contains(joined, c.warning) {
			t.Errorf("%s: warnings = %q, want %q", c.name, joined, c.warning)
		}
		if got := st.Models["chat"].ReasoningDefault(); got != c.want {
			t.Errorf("%s: ReasoningDefault = %q, want %q", c.name, got, c.want)
		}
	}

	// Only text models reason.
	st := parse(t, strings.Replace(minimal, "cache: {ram_gib: 8}", "serve: tts\n    capabilities: {reasoning_default: high}", 1))
	if _, err := st.Validate(); err == nil || !strings.Contains(err.Error(), "models.chat.capabilities.reasoning_default: only text models") {
		t.Errorf("a speech model with a reasoning default passed: %v", err)
	}
}

func TestValidate_WhatAModelIsFor(t *testing.T) {
	cases := []struct {
		serve, capabilities string
		problem             string // empty when the stack is valid
	}{
		{"tts", "{voices: [auto], reference_audio: optional}", ""},
		{"tts", "{reference_audio: required}", ""},
		{"tts", "{reference_audio: always}", `reference_audio: "always" is not one of required, optional`},
		{"asr", "{reference_audio: optional}", "reference_audio: only speech models (serve: tts) clone a voice"},
		{"llm", "{task: picture-to-svg}", ""},
		{"llm", "{task: moderation}", `task: "moderation" is not one of picture-to-svg`},
		{"decision", "{task: moderation}", ""},
		{"decision", "{task: personal-data}", ""},
		{"decision", "{task: questions}", ""},
		{"decision", "{task: questions, questions: [noul, choice, score, locate, box, boxes]}", ""},
		{"decision", "{task: questions, questions: [yesno]}", `questions: "yesno" is not one of noul, choice`},
		{"decision", "{task: questions, questions: [noul, noul]}", "questions: noul is listed twice"},
		{"decision", "{task: moderation, questions: [noul]}", "questions: only a model with task: questions answers them"},
		{"decision", "{questions: [noul]}", "questions: only a model with task: questions answers them"},
		{"rerank", "{task: questions}", "task: serve: rerank says what the model is for"},
	}
	for _, c := range cases {
		st := parse(t, strings.Replace(minimal, "cache: {ram_gib: 8}", "serve: "+c.serve+"\n    capabilities: "+c.capabilities, 1))
		_, err := st.Validate()
		switch {
		case c.problem == "" && err != nil:
			t.Errorf("%s %s: Validate: %v", c.serve, c.capabilities, err)
		case c.problem != "" && (err == nil || !strings.Contains(err.Error(), "models.chat.capabilities."+c.problem)):
			t.Errorf("%s %s: problems lack %q:\n%v", c.serve, c.capabilities, c.problem, err)
		}
	}
}

func TestStack_ImageTag(t *testing.T) {
	cases := map[string]string{
		"ghcr.io/gufo-org/toolboxes/gufo-runtime:0.43.0":    "0.43.0",
		"ghcr.io/gufo-org/toolboxes/gufo-runtime":           "",
		"localhost:5000/gufo":                               "",
		"localhost:5000/gufo:edge":                          "edge",
		"ghcr.io/gufo-org/toolboxes/gufo-runtime@sha256:ab": "digest",
	}
	for image, want := range cases {
		if got := imageTag(image); got != want {
			t.Errorf("imageTag(%s) = %q, want %q", image, got, want)
		}
	}
}

func TestModel_Arg(t *testing.T) {
	m := Model{Args: []string{"--speculative", "dflash2", "--context=262144", "--sessions"}}
	for option, want := range map[string]string{
		"--speculative": "dflash2",
		"--context":     "262144",
		"--sessions":    "", // no value follows
		"--missing":     "",
	} {
		if got := m.Arg(option); got != want {
			t.Errorf("Arg(%s) = %q, want %q", option, got, want)
		}
	}
}

func TestStack_Only(t *testing.T) {
	st := parse(t, `
machine:
  memory_gib: 100
llama_swap:
  preload: [chat, speech]
models:
  chat:
    model: flash-next-q4
    memory_gib: 80
  speech:
    model: qwen3-tts
    serve: tts
    memory_gib: 6
`)
	only := st.Only([]string{"chat", "missing"})
	if names := strings.Join(only.ModelNames(), ","); names != "chat" {
		t.Errorf("models %s", names)
	}
	if strings.Join(only.LlamaSwap.Preload, ",") != "chat" {
		t.Errorf("preload %v", only.LlamaSwap.Preload)
	}
	if len(st.Models) != 2 || len(st.LlamaSwap.Preload) != 2 {
		t.Error("Only changed the stack it was called on")
	}
}

const grouped = `
machine:
  memory_gib: 100
models:
  chat:
    model: qwen4-35b-a3b-q4
    memory_gib: 66
  big:
    model: flash-next-q4
    memory_gib: 95
  speech:
    model: qwen3-tts
    serve: tts
    aliases: [voice]
    memory_gib: 7
groups:
  default: [chat, speech]
  extended: [default, big]
`

func TestStack_Expand(t *testing.T) {
	st := parse(t, grouped)
	if _, err := st.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		names []string
		want  string
	}{
		{nil, "chat,speech"},
		{[]string{"extended"}, "chat,speech,big"},
		{[]string{"big", "default", "chat"}, "big,chat,speech"},
		{[]string{"speech"}, "speech"},
		{[]string{"voice", "speech"}, "speech"},
	} {
		got, err := st.Expand(c.names)
		if err != nil || strings.Join(got, ",") != c.want {
			t.Errorf("Expand(%v) = %v, %v; want %s", c.names, got, err, c.want)
		}
	}
	if _, err := st.Expand([]string{"chat", "huge"}); err == nil ||
		!strings.Contains(err.Error(), "not in the stack: huge (it has the models big, chat, speech and the groups default, extended)") {
		t.Errorf("an unknown name: %v", err)
	}
	// Without a default group, every model.
	delete(st.Groups, DefaultGroup)
	st.Groups["extended"] = []string{"big"}
	if got, _ := st.Expand(nil); strings.Join(got, ",") != "big,chat,speech" {
		t.Errorf("without a default group: %v", got)
	}
}

func TestStack_ValidateGroups(t *testing.T) {
	st := parse(t, grouped+`  chat: [speech]
  empty: []
  loop: [again, chat]
  again: [loop]
  odd: [speech, speech, missing]
`)
	_, err := st.Validate()
	if err == nil {
		t.Fatal("no problems")
	}
	for _, want := range []string{
		"groups.chat: chat is also a model's name",
		"groups.empty: a group needs at least one model or group",
		"groups.loop: groups include each other: loop -> again -> loop",
		"groups.again: groups include each other: again -> loop -> again",
		"groups.odd: speech is listed twice",
		"groups.odd: missing is neither a model nor a group of this stack",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("problems lack %q:\n%v", want, err)
		}
	}
}

const classed = `
machine:
  memory_gib: 100
models:
  chat:
    model: qwen4-35b-a3b-q4
    memory_gib: 66
  fast:
    model: inkling-2-mini
    memory_gib: 52
  big:
    model: flash-next-q4
    memory_gib: 95
  speech:
    model: qwen3-tts
    serve: tts
    aliases: [voice]
    memory_gib: 7
`

func TestStack_Classes(t *testing.T) {
	st := parse(t, classed+"classes:\n  small: [fast, chat]\n  large: [big]\n")
	if _, err := st.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		st    *Stack
		class string
		want  string
	}{
		{st, "small", "fast,chat,big"},
		{st, "medium", "big"}, // no model of its own: a larger one answers
		{st, "large", "big"},
		{st, "huge", ""},
		{st.Only([]string{"chat", "speech"}), "small", "chat"},
		{st.Only([]string{"chat", "speech"}), "medium", ""},
		{st.Only([]string{"big"}), "small", "big"},
	} {
		if got := strings.Join(c.st.AtLeastModels(c.class), ","); got != c.want {
			t.Errorf("AtLeastModels(%s) = %s, want %s", c.class, got, c.want)
		}
	}
	if len(st.Classes["small"]) != 2 {
		t.Error("Only changed the stack it was called on")
	}
}

func TestStack_ValidateClasses(t *testing.T) {
	st := parse(t, strings.Replace(classed, "aliases: [voice]", "aliases: [voice, at-least-medium]", 1)+`classes:
  micro: [chat]
  small: []
  medium: [fast, fast, speech, missing]
  large: [fast, big]
`)
	_, err := st.Validate()
	if err == nil {
		t.Fatal("no problems")
	}
	for _, want := range []string{
		`classes.micro: "micro" is not one of small, medium, large`,
		"classes.small: a class needs at least one model",
		"classes.medium: fast is listed twice",
		"classes.medium: speech is served as tts; only text models (serve: llm) have a class",
		"classes.medium: missing is not a model of this stack",
		"classes.medium: fast is already in large",
		"classes: at-least-medium asks for a class, and is also the name or an alias of speech",
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("problems lack %q:\n%v", want, err)
		}
	}

	// Without classes the name is free.
	st = parse(t, strings.Replace(classed, "aliases: [voice]", "aliases: [at-least-medium]", 1))
	if _, err := st.Validate(); err != nil {
		t.Errorf("without classes: %v", err)
	}
}
