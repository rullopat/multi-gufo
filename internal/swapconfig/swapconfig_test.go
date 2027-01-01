package swapconfig

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

func example(t *testing.T) (*stack.Stack, *gufo.Store) {
	t.Helper()
	st, _, err := stack.Load(filepath.Join("..", "..", "examples", "strix-halo.yaml"))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	st.Gufo.DataDir = "/srv/data"
	store, err := gufo.ReadStore(filepath.Join("..", "gufo", "testdata", "store"))
	if err != nil {
		t.Fatalf("ReadStore: %v", err)
	}
	return st, store
}

func TestGenerate_Example(t *testing.T) {
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if cfg.Routing.Router.Use != "capacity" {
		t.Errorf("router = %s", cfg.Routing.Router.Use)
	}
	pools := cfg.Routing.Router.Settings.Capacity.Pools
	if pools[PoolMemory] != 112*1024 || pools[PoolGPU] != 4 || pools[PoolQueues] != 8 {
		t.Errorf("pools = %v", pools)
	}
	if len(cfg.Models) != len(st.Models) {
		t.Fatalf("%d models, want %d", len(cfg.Models), len(st.Models))
	}

	chat := cfg.Models["qwen4-35b"]
	if chat.Capacities[PoolMemory] != 56*1024 || chat.Capacities[PoolGPU] != 1 || chat.Capacities[PoolQueues] != 3 {
		t.Errorf("chat capacities = %v", chat.Capacities)
	}
	if chat.EvictCost != 5 || chat.CheckEndpoint != "/ready" || chat.TTL != nil {
		t.Errorf("chat = %+v", chat)
	}
	for _, want := range []string{
		"--dflash-model /models/qwen4-35b-a3b-q4/Qwen4-35B-A3B-DFlash2-Q4_K_M.gguf",
		"--mmproj /models/qwen4-35b-a3b-q4/mmproj-BF16.gguf",
		"--served-model-name chat --served-model-name qwen4",
		"--cache-ram-bytes 4294967296",
		"--cache-disk /data/cache --cache-disk-bytes 34359738368",
	} {
		if !strings.Contains(chat.Cmd, want) {
			t.Errorf("chat cmd lacks %q:\n%s", want, chat.Cmd)
		}
	}

	// MG-001's failing set: chat, embed, rerank and transcribe overran the
	// GPU's 8 queues, so together they must not fit the pool.
	queues := 0
	for _, name := range []string{"qwen4-35b", "embeddinggemma-2", "qwen3-reranker-0.6b", "qwen3-asr"} {
		queues += cfg.Models[name].Capacities[PoolQueues]
	}
	if queues <= pools[PoolQueues] {
		t.Errorf("chat, embed, rerank and transcribe take %d queues, within the pool of %d", queues, pools[PoolQueues])
	}

	video := cfg.Models["minimax-h3"]
	if !strings.Contains(video.Cmd, "--served-model-name video") || strings.Contains(video.Cmd, "--served-model-name minimax-h3") {
		t.Errorf("video is served by its aliases, and keeps Gufo's own names:\n%s", video.Cmd)
	}
	if !strings.Contains(video.Cmd, "--root /data/jobs") {
		t.Errorf("video cmd lacks its job root:\n%s", video.Cmd)
	}
	if video.TTL == nil || *video.TTL != 900 {
		t.Errorf("video ttl = %v", video.TTL)
	}

	if cfg.Hooks == nil || strings.Join(cfg.Hooks.OnStartup.Preload, ",") != "qwen4-35b" {
		t.Errorf("hooks = %+v", cfg.Hooks)
	}
}

func TestGenerate_Classes(t *testing.T) {
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if len(cfg.Selectors) != 3 {
		t.Fatalf("selectors = %v", cfg.Selectors)
	}
	for id, want := range map[string]struct{ name, first, last string }{
		"at-least-small":  {"Small or larger", "qwen4-35b", "deepseek-v4.1-flash-1m"},
		"at-least-medium": {"Medium or larger", "mistral5-nano", "deepseek-v4.1-flash-1m"},
		"at-least-large":  {"Large", "deepseek-v4.1-flash", "deepseek-v4.1-flash-1m"},
	} {
		s := cfg.Selectors[id]
		if s.Strategy != "fit" || s.Name != want.name || !strings.Contains(s.Description, want.first) {
			t.Errorf("%s = %+v", id, s)
		}
		if n := len(s.Targets); n == 0 || s.Targets[0] != want.first || s.Targets[n-1] != want.last {
			t.Errorf("%s targets = %v", id, s.Targets)
		}
		for _, target := range s.Targets {
			if _, ok := cfg.Models[target]; !ok {
				t.Errorf("%s: %s is not in the configuration", id, target)
			}
		}
	}

	// A stack without classes writes none.
	st.Classes = nil
	if cfg, err = Generate(st, store); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if data, err := Marshal(cfg, "strix-halo.yaml"); err != nil || strings.Contains(string(data), "selectors") {
		t.Errorf("without classes: %v, selectors written", err)
	}
}

func TestGenerate_ReportsEveryMissingModel(t *testing.T) {
	st, _ := example(t)
	_, err := Generate(st, &gufo.Store{Dir: "/nowhere"})
	if err == nil {
		t.Fatal("Generate passed with nothing installed")
	}
	for _, name := range st.ModelNames() {
		if stack.IsPath(st.Models[name].Model) {
			continue // weights downloaded outside Gufo's store
		}
		if !strings.Contains(err.Error(), "models."+name+":") {
			t.Errorf("error does not name %s:\n%v", name, err)
		}
	}
}

func TestGenerate_ModelPathNeedsNoStore(t *testing.T) {
	st, _ := example(t)
	st.Models = map[string]stack.Model{"voices": {Model: "/srv/weights/CustomVoice", Serve: "tts", MemoryGiB: 6}}
	st.LlamaSwap.Preload = nil
	cfg, err := Generate(st, &gufo.Store{Dir: "/nowhere"})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if cmd := cfg.Models["voices"].Cmd; !strings.Contains(cmd, "--model /weights/CustomVoice") {
		t.Errorf("cmd:\n%s", cmd)
	}
}

func TestMarshal_ReadsBackAsLlamaSwapConfig(t *testing.T) {
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	data, err := Marshal(cfg, "strix-halo.yaml")
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	text := string(data)
	if !strings.HasPrefix(text, "# Generated by multi-gufo from strix-halo.yaml.") {
		t.Errorf("header missing:\n%s", text[:200])
	}
	// The cmd must stay a readable block, not a quoted one-liner.
	if !strings.Contains(text, "cmd: |-\n      podman run") {
		t.Errorf("cmd is not a literal block:\n%s", text)
	}

	var back Config
	if err := yaml.Unmarshal(data, &back); err != nil {
		t.Fatalf("the output is not YAML: %v", err)
	}
	if back.Models["qwen4-35b"].Cmd != cfg.Models["qwen4-35b"].Cmd {
		t.Errorf("cmd changed in the round trip")
	}
	// llama-swap's own keys, as its config.example.yaml spells them.
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"healthCheckTimeout", "startPort", "models", "hooks", "routing"} {
		if _, ok := raw[key]; !ok {
			t.Errorf("top-level key %s missing", key)
		}
	}
	chat := raw["models"].(map[string]any)["qwen4-35b"].(map[string]any)
	for _, key := range []string{"cmd", "cmdStop", "checkEndpoint", "aliases", "capacities", "evict_cost", "capabilities", "metadata"} {
		if _, ok := chat[key]; !ok {
			t.Errorf("model key %s missing", key)
		}
	}
	// The keys of llama-swap's capabilities block (docs/config-schema.json).
	caps := chat["capabilities"].(map[string]any)
	for _, key := range []string{"in", "out", "tools", "context", "reasoning_efforts"} {
		if _, ok := caps[key]; !ok {
			t.Errorf("capabilities key %s missing: %v", key, caps)
		}
	}
	speech := raw["models"].(map[string]any)["qwen3-tts-customvoice"].(map[string]any)
	if voices := speech["capabilities"].(map[string]any)["voices"]; voices == nil {
		t.Errorf("speech capabilities lack voices: %v", speech["capabilities"])
	}
}

func TestGenerate_Capabilities(t *testing.T) {
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for name, want := range map[string]Capabilities{
		// The example's chat has its projector, so it reads images.
		"qwen4-35b": {In: []string{"text", "image"}, Out: []string{"text"}, Tools: true, Context: 524288,
			ReasoningEfforts: []string{"none", "low", "high", "xhigh"}},
		"embeddinggemma-2":    {In: []string{"text"}, Embeddings: true},
		"qwen3-reranker-0.6b": {In: []string{"text"}, Reranker: true},
		"qwen3-asr":           {In: []string{"audio"}, Out: []string{"text"}},
		"qwen3-tts-customvoice": {In: []string{"text"}, Out: []string{"audio"},
			Voices: []string{"aiden", "dylan", "eric", "ono_anna", "ryan", "serena", "sohee", "uncle_fu", "vivian"}},
		"qwen3-tts-base": {In: []string{"text"}, Out: []string{"audio"}, Voices: []string{"voice-clone"}},
		// Music takes no input llama-swap knows: text in and audio out reads as speech.
		"yue2-3b":              {Out: []string{"audio"}},
		"qwen3guard-gen-4b":    {Out: []string{"decisions"}},
		"qwen-image-2.1-turbo": {In: []string{"text", "image"}, Out: []string{"image"}},
		"minimax-h3":           {In: []string{"text", "image"}, Out: []string{"video"}},
	} {
		got := cfg.Models[name].Capabilities
		if got == nil || !reflect.DeepEqual(*got, want) {
			t.Errorf("%s capabilities = %+v, want %+v", name, got, want)
		}
	}

	for name, want := range map[string]Listing{
		"qwen4-35b": {Modality: "llm", Kind: "Chat", Route: "/v1/chat/completions",
			Also: []string{"/v1/responses", "/v1/messages", "/v1/completions"}, ReasoningDefault: "high"},
		"qwen3-tts-customvoice": {Modality: "tts", Kind: "Text to speech", Route: "/v1/audio/speech",
			Also:   []string{"/v1/audio/voices?model=qwen3-tts-customvoice"},
			Voices: []string{"aiden", "dylan", "eric", "ono_anna", "ryan", "serena", "sohee", "uncle_fu", "vivian"}},
		"yue2-3b": {Modality: "audio-generation", Kind: "Music and sound", Route: "/upstream/yue2-3b/v1/audio/music",
			Also: []string{"/upstream/yue2-3b/v1/audio/sound-effects"}},
		"minimax-h3": {Modality: "video", Kind: "Video", Route: "/v1/videos"},
		"qwen3-tts-base": {Modality: "tts", Kind: "Text to speech", Route: "/v1/audio/speech",
			Also: []string{"/v1/audio/voices?model=qwen3-tts-base"}, Voices: []string{"voice-clone"}, ReferenceAudio: "required"},
		"qwen3guard-gen-4b": {Modality: "decision", Kind: "Decisions", Route: "/v1/systemone", Task: "moderation"},
	} {
		got := cfg.Models[name].Metadata
		if got == nil || !reflect.DeepEqual(got.MultiGufo, want) {
			t.Errorf("%s metadata = %+v, want %+v", name, got, want)
		}
	}
}

// Each of the example's text models says which of its levels a request gets
// when it names none, and lists no level Gufo maps onto another.
// The example says which speech models clone a voice, and what each decision
// model and the one that draws is for: clients sort the models by it.
func TestExample_WhatEachModelIsFor(t *testing.T) {
	st, _ := example(t)
	questions := []string{"noul", "choice", "score"}
	want := map[string]stack.Capabilities{
		"qwen3-tts-base":          {ReferenceAudio: "required"},
		"voxcpm2":                 {ReferenceAudio: "optional"},
		"omnivoice":               {ReferenceAudio: "optional"},
		"fish-drama-3":            {ReferenceAudio: "optional"},
		"unlimited-svg":           {Task: "picture-to-svg"},
		"qwen3guard-gen-4b":       {Task: "moderation"},
		"privacy-filter":          {Task: "personal-data"},
		"clef-2":                  {Task: "questions", Questions: questions},
		"pplx-decider-v1.3":       {Task: "questions", Questions: append(slices.Clone(questions), "locate")},
		"pplx-decider-flash-v1.3": {Task: "questions", Questions: append(slices.Clone(questions), "locate")},
		"d1-omni-2b":              {Task: "questions", Questions: append(slices.Clone(questions), "box", "boxes")},
	}
	for _, name := range st.ModelNames() {
		m := st.Models[name]
		var got stack.Capabilities
		if c := m.Capabilities; c != nil {
			got = stack.Capabilities{ReferenceAudio: c.ReferenceAudio, Task: c.Task, Questions: c.Questions}
		}
		if !reflect.DeepEqual(got, want[name]) {
			t.Errorf("%s = %+v, want %+v", name, got, want[name])
		}
		// Without them llama-swap loads the model to list its voices.
		if m.Serve == "tts" && (m.Capabilities == nil || len(m.Capabilities.Voices) == 0) {
			t.Errorf("%s: a speech model without its voices", name)
		}
		if m.Serve == "decision" && got.Task == "" {
			t.Errorf("%s: a decision model without a task", name)
		}
	}
}

func TestGenerate_ReasoningDefault(t *testing.T) {
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	want := map[string]string{
		"qwen4-35b": "high", "qwen4-35b-1m": "high", "qwen4-35b-q8": "high", "qwen4-35b-q8-1m": "high",
		"qwen3.8-27b": "xhigh", "qwen3.8-27b-q8": "xhigh", "flash-next": "xhigh",
		"inkling-2-mini": "high", "inkling-2-mini-1m": "high",
		"mistral5-nano": "high", "mistral5-nano-1m": "high",
		"deepseek-v4.1-flash": "high", "deepseek-v4.1-flash-1m": "high",
		"lfm3-1.7b": "high", "lfm3-vl-2b": "high", "hy4.1-flash": "high",
		"muse-glimmer-1.5-30b": "xhigh", "muse-glimmer-1.5-30b-1m": "xhigh",
		"unlimited-svg": "none", // it draws, and never reasons
	}
	for name, model := range cfg.Models {
		got := model.Metadata.MultiGufo.ReasoningDefault
		switch effort, text := want[name], st.Models[name].Serve == "llm"; {
		case text && effort == "":
			t.Errorf("%s: the test doesn't say this text model's default", name)
		case got != effort:
			t.Errorf("%s: reasoning_default = %q, want %q", name, got, effort)
		case text && !slices.Contains(model.Capabilities.ReasoningEfforts, got):
			t.Errorf("%s: reasoning_default %s is not in its efforts %v", name, got, model.Capabilities.ReasoningEfforts)
		case text && len(model.Capabilities.ReasoningEfforts) == len(stack.ReasoningEfforts):
			t.Errorf("%s lists every effort; no Gufo model has them all as levels of its own", name)
		}
	}

	// The server's own options decide before the capabilities do, and a
	// default that isn't one of the listed levels is left out.
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, "high"},
		{[]string{"--think", "off"}, "none"},
		{[]string{"--reasoning-effort", "xhigh"}, "xhigh"},
		{[]string{"--reasoning-effort", "medium"}, ""},
	} {
		st, store := example(t)
		m := st.Models["qwen4-35b"]
		m.Args = append(append([]string{}, m.Args...), c.args...)
		m.Capabilities = &stack.Capabilities{ReasoningEfforts: m.Capabilities.ReasoningEfforts}
		if c.args == nil {
			m.Capabilities.ReasoningDefault = "high"
		}
		st.Models["qwen4-35b"] = m
		cfg, err := Generate(st, store)
		if err != nil {
			t.Fatalf("Generate with %v: %v", c.args, err)
		}
		if got := cfg.Models["qwen4-35b"].Metadata.MultiGufo.ReasoningDefault; got != c.want {
			t.Errorf("args %v: reasoning_default = %q, want %q", c.args, got, c.want)
		}
	}
}

func TestCapabilities_ByModality(t *testing.T) {
	// Music declares no input: llama-swap would call text in, audio out speech.
	if c := capabilities(stack.Model{Serve: "audio-generation"}); c == nil || len(c.In) != 0 || !reflect.DeepEqual(c.Out, []string{"audio"}) {
		t.Errorf("music = %+v", c)
	}
	// A text model without a projector reads text only, and without
	// --context leaves the context to what llama-swap discovers.
	c := capabilities(stack.Model{Serve: "llm", Components: []string{"dflash"}})
	if !reflect.DeepEqual(c.In, []string{"text"}) || c.Context != 0 {
		t.Errorf("text model without mmproj = %+v", c)
	}
	// The stack's capabilities replace the derived fields they set.
	c = capabilities(stack.Model{Serve: "llm", Args: []string{"--context", "1048576"},
		Capabilities: &stack.Capabilities{In: []string{"text", "image"}, ReasoningEfforts: []string{"low", "high", "max"}}})
	if !reflect.DeepEqual(c.In, []string{"text", "image"}) || !reflect.DeepEqual(c.ReasoningEfforts, []string{"low", "high", "max"}) ||
		c.Context != 1048576 || !c.Tools {
		t.Errorf("text model with overrides = %+v", c)
	}
	// 3D has nothing llama-swap can say: no capabilities block at all.
	if c := capabilities(stack.Model{Serve: "object-generation"}); c != nil {
		t.Errorf("3D = %+v, want none", c)
	}
}

func TestDataDirs(t *testing.T) {
	st, _ := example(t)
	dirs := strings.Join(DataDirs(st), "\n")
	for _, want := range []string{"/srv/data/qwen4-35b\n/srv/data/qwen4-35b/cache", "/srv/data/minimax-h3"} {
		if !strings.Contains(dirs, want) {
			t.Errorf("dirs lack %s:\n%s", want, dirs)
		}
	}
	if strings.Contains(dirs, "/srv/data/qwen3-tts-customvoice/cache") {
		t.Errorf("only models with a disk cache get a cache directory:\n%s", dirs)
	}
}

// TestMarshal_LlamaSwapValidates asks llama-swap itself whether it takes the
// example's configuration: every key, as its schema has them. It runs only
// when LLAMA_SWAP names a llama-swap binary, as CI sets it.
func TestMarshal_LlamaSwapValidates(t *testing.T) {
	bin := os.Getenv("LLAMA_SWAP")
	if bin == "" {
		t.Skip("LLAMA_SWAP is not set")
	}
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	data, err := Marshal(cfg, "strix-halo.yaml")
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	path := filepath.Join(t.TempDir(), "llama-swap.yaml")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(bin, "-config", path, "-validate").CombinedOutput()
	if err != nil {
		t.Fatalf("llama-swap -validate: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "config is valid") {
		t.Errorf("llama-swap -validate said:\n%s", out)
	}
}

// TestMarshal_KeysAreInLlamaSwapsSchema checks every key of the example's
// configuration against llama-swap's docs/config-schema.json: llama-swap
// ignores a key it doesn't know, and -validate passes it. It runs only when
// LLAMA_SWAP_SCHEMA names the schema, as CI sets it.
func TestMarshal_KeysAreInLlamaSwapsSchema(t *testing.T) {
	path := os.Getenv("LLAMA_SWAP_SCHEMA")
	if path == "" {
		t.Skip("LLAMA_SWAP_SCHEMA is not set")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	st, store := example(t)
	cfg, err := Generate(st, store)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	data, err := Marshal(cfg, "strix-halo.yaml")
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	defs, _ := schema["definitions"].(map[string]any)
	for _, problem := range unknownKeys(schema, defs, doc, "") {
		t.Errorf("%s is not in llama-swap's schema", problem)
	}
}

// unknownKeys lists the keys of value that schema doesn't declare, by path.
// It follows $ref into defs and looks in every allOf, anyOf, oneOf, then and
// else branch; an object whose additionalProperties is true takes any key.
func unknownKeys(schema, defs map[string]any, value any, path string) []string {
	branches := schemaBranches(schema, defs)
	var problems []string
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			var matched []map[string]any
			free := false
			for _, b := range branches {
				if props, ok := b["properties"].(map[string]any); ok {
					if s, ok := props[key].(map[string]any); ok {
						matched = append(matched, s)
					}
				}
				switch extra := b["additionalProperties"].(type) {
				case bool:
					free = free || extra
				case map[string]any:
					matched = append(matched, extra)
				}
			}
			switch {
			case len(matched) > 0:
				// Any declaring branch will do: the first that knows every key below.
				var best []string
				for i, s := range matched {
					p := unknownKeys(s, defs, child, path+"."+key)
					if i == 0 || len(p) < len(best) {
						best = p
					}
				}
				problems = append(problems, best...)
			case !free:
				problems = append(problems, strings.TrimPrefix(path+"."+key, "."))
			}
		}
	case []any:
		for _, b := range branches {
			if items, ok := b["items"].(map[string]any); ok {
				for i, child := range v {
					problems = append(problems, unknownKeys(items, defs, child, fmt.Sprintf("%s[%d]", path, i))...)
				}
				break
			}
		}
	}
	return problems
}

// schemaBranches is schema with its $ref resolved, and every branch it may
// take, resolved too.
func schemaBranches(schema, defs map[string]any) []map[string]any {
	if ref, ok := schema["$ref"].(string); ok {
		if def, ok := defs[strings.TrimPrefix(ref, "#/definitions/")].(map[string]any); ok {
			schema = def
		}
	}
	out := []map[string]any{schema}
	for _, key := range []string{"allOf", "anyOf", "oneOf"} {
		list, _ := schema[key].([]any)
		for _, item := range list {
			if s, ok := item.(map[string]any); ok {
				out = append(out, schemaBranches(s, defs)...)
			}
		}
	}
	for _, key := range []string{"then", "else"} {
		if s, ok := schema[key].(map[string]any); ok {
			out = append(out, schemaBranches(s, defs)...)
		}
	}
	return out
}
