package clients

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/stack"
)

func TestGuide(t *testing.T) {
	st, err := stack.Parse([]byte(`
gufo:
  runtime: native
  binary: gufo
  models_dir: /srv/models
machine:
  memory_gib: 100
llama_swap:
  preload: [qwen]
models:
  aaa:
    model: inkling-2-mini
    memory_gib: 40
  qwen:
    model: qwen4-35b-a3b-q4
    description: Qwen4 35B-A3B | Q4
    aliases: [chat]
    memory_gib: 66
    args: [--context, 1048576, --sessions, 2]
  song:
    model: yue2-3b
    serve: audio-generation
    memory_gib: 12
    ttl: 900
`))
	if err != nil {
		t.Fatal(err)
	}
	if err := st.ApplyDefaults(); err != nil {
		t.Fatal(err)
	}
	guide := Guide(st, "http://127.0.0.1:9931/v1/")
	for _, want := range []string{
		"Base URL** for OpenAI-compatible clients: `http://127.0.0.1:9931/v1`",
		"**Loaded at start:** `qwen`.",
		"| `qwen` | `chat` | Chat | `/v1/chat/completions` | Qwen4 35B-A3B \\| Q4; 1,048,576-token context, 2 requests at once |",
		"| `song` |  | Music and sound | `/upstream/song/v1/audio/music` | unloads after 15 min idle |",
		"## Chat\n\nModels: `aaa`, `qwen`.\n\n`POST /v1/chat/completions`; also `/v1/responses`",
		"-d '{\"model\":\"qwen\",\"messages\"",
		"curl -sS http://127.0.0.1:9931/upstream/song/v1/audio/music \\\n  -H 'Content-Type: application/json' -H 'Prefer: wait' -d '{\"model\":\"song\"",
		"also `/upstream/<name>/v1/audio/sound-effects`",
	} {
		if !strings.Contains(guide, want) {
			t.Errorf("guide lacks %q:\n%s", want, guide)
		}
	}
	if strings.Contains(guide, "at-least-") {
		t.Errorf("the guide offers classes the stack doesn't have:\n%s", guide)
	}
	if strings.Contains(guide, "{model}") || strings.Contains(guide, "{name}") {
		t.Errorf("a placeholder is left:\n%s", guide)
	}
}

func TestThousands(t *testing.T) {
	for in, want := range map[string]string{"1048576": "1,048,576", "262144": "262,144", "8192": "8,192", "512": "512", "32k": "32k"} {
		if got := thousands(in); got != want {
			t.Errorf("thousands(%s) = %s, want %s", in, got, want)
		}
	}
}

// Every modality the stack accepts has a route, so no model falls back to a
// bare /upstream/ path.
func TestRoutes_CoverEveryModality(t *testing.T) {
	for _, modality := range stack.Modalities {
		if _, ok := Routes[modality]; !ok {
			t.Errorf("no route for %s", modality)
		}
	}
}

func TestGuide_Example(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	st, _, err := stack.Load(filepath.Join(filepath.Dir(file), "..", "..", "examples", "strix-halo.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	guide := Guide(st, "http://127.0.0.1:9931")
	for name := range st.Models {
		if !strings.Contains(guide, "| `"+name+"` |") {
			t.Errorf("no row for %s", name)
		}
	}
}

func TestModelRoutes(t *testing.T) {
	kind, path, also := ModelRoutes("audio-generation", "yue2-3b")
	if kind != "Music and sound" || path != "/upstream/yue2-3b/v1/audio/music" ||
		strings.Join(also, " ") != "/upstream/yue2-3b/v1/audio/sound-effects" {
		t.Errorf("music = %q %q %q", kind, path, also)
	}
	if _, _, also := ModelRoutes("tts", "speech"); strings.Join(also, " ") != "/v1/audio/voices?model=speech" {
		t.Errorf("tts also = %q", also)
	}
	if kind, path, _ := ModelRoutes("new-modality", "x"); kind != "new-modality" || path != "/upstream/x/" {
		t.Errorf("unknown modality = %q %q", kind, path)
	}
}
