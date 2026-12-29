package gufo

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/stack"
)

func fixtureStore(t *testing.T) *Store {
	t.Helper()
	store, err := ReadStore(filepath.Join("testdata", "store"))
	if err != nil {
		t.Fatalf("ReadStore: %v", err)
	}
	return store
}

func config(runtime string) stack.Gufo {
	npu := true
	return stack.Gufo{
		Runtime:          runtime,
		Image:            "ghcr.io/gufo-org/toolboxes/gufo-runtime:0.43.0",
		Binary:           "/usr/bin/gufo",
		ModelsDir:        "/srv/models",
		DataDir:          "/srv/data",
		NPU:              &npu,
		ExtensionsVolume: "gufo-extensions",
		GPUGroups:        []string{"44", "992"},
	}
}

func TestStore_Read(t *testing.T) {
	store := fixtureStore(t)
	m, ok := store.Model("flash-next-q4")
	if !ok {
		t.Fatal("flash-next-q4 not found")
	}
	if got := strings.Join(m.Roles(), ","); got != "weights,dflash,mmproj" {
		t.Errorf("roles = %s", got)
	}
	c, _ := m.Component("dflash")
	if got := EntryPath("/models", m.ID, *c); got != "/models/flash-next-q4/Qwen3.8-Flash-Next-DFlash2-Q4_K_M.gguf" {
		t.Errorf("EntryPath = %s", got)
	}
	tts, _ := store.Model("qwen3-tts")
	weights, _ := tts.Component("weights")
	if got := EntryPath("/models", tts.ID, *weights); got != "/models/qwen3-tts" {
		t.Errorf("EntryPath of a directory = %s", got)
	}
}

func TestStore_MissingIsEmpty(t *testing.T) {
	store, err := ReadStore(t.TempDir())
	if err != nil {
		t.Fatalf("ReadStore: %v", err)
	}
	if len(store.Models) != 0 {
		t.Errorf("models = %v", store.Models)
	}
}

func TestStore_RefusesUnsafeAndUnknown(t *testing.T) {
	cases := map[string]string{
		"schema":   `{"schema": 2, "models": []}`,
		"escape":   `{"schema": 1, "models": [{"id": "m", "components": [{"role": "w", "entry": "../../etc/passwd"}]}]}`,
		"absolute": `{"schema": 1, "models": [{"id": "/m", "components": []}]}`,
		"json":     `{"schema": 1,`,
	}
	for name, content := range cases {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "installed.json"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadStore(dir); err == nil {
			t.Errorf("%s: ReadStore accepted %s", name, content)
		}
	}
}

func TestRuntime_ComponentArgs(t *testing.T) {
	store := fixtureStore(t)
	rt := NewRuntime(config(stack.RuntimePodman))
	args, err := rt.ComponentArgs(store, "flash-next-q4", []string{"weights", "dflash", "mmproj"})
	if err != nil {
		t.Fatalf("ComponentArgs: %v", err)
	}
	want := "--dflash-model /models/flash-next-q4/Qwen3.8-Flash-Next-DFlash2-Q4_K_M.gguf --mmproj /models/flash-next-q4/mmproj-BF16.gguf"
	if got := strings.Join(args, " "); got != want {
		t.Errorf("args = %s\nwant   %s", got, want)
	}

	native := NewRuntime(config(stack.RuntimeNative))
	args, _ = native.ComponentArgs(store, "flash-next-q4", []string{"mmproj"})
	if got := strings.Join(args, " "); got != "--mmproj /srv/models/flash-next-q4/mmproj-BF16.gguf" {
		t.Errorf("native args = %s", got)
	}

	if _, err := rt.ComponentArgs(store, "flash-next-q4", []string{"mtp"}); err == nil ||
		!strings.Contains(err.Error(), "no mtp component installed (it has weights, dflash, mmproj)") {
		t.Errorf("missing role: err = %v", err)
	}
	if _, err := rt.ComponentArgs(store, "deepseek41-q4", nil); err == nil ||
		!strings.Contains(err.Error(), "not installed") {
		t.Errorf("missing model: err = %v", err)
	}
}

func TestRuntime_ServePodman(t *testing.T) {
	rt := NewRuntime(config(stack.RuntimePodman))
	cmd := rt.Serve(ServeSpec{
		Name:           "chat",
		Modality:       "llm",
		Model:          "flash-next-q4",
		ComponentArgs:  []string{"--mmproj", "/models/flash-next-q4/mmproj-BF16.gguf"},
		ServedNames:    []string{"chat", "flash-next"},
		CacheRAMBytes:  8 << 30,
		CacheDiskBytes: 64 << 30,
		Env:            map[string]string{"GPU_MAX_HW_QUEUES": "2"},
		Args:           []string{"--context", "131072", "--trace", "{data}/trace.jsonl"},
	})
	want := `podman run --rm --replace --name multi-gufo-chat --network host
--userns=keep-id:uid=1000,gid=1000 --group-add keep-groups
--device /dev/kfd --device /dev/dri --device /dev/accel/accel0
--ulimit memlock=-1
-e GPU_MAX_HW_QUEUES=2 -e GUFO_MODELS_DIR=/models -e XDG_CACHE_HOME=/data/xdg-cache
-v /srv/models:/models:ro
-v /srv/data/chat:/data
-v gufo-extensions:/home/gufo/.local/share/gufo/extensions
ghcr.io/gufo-org/toolboxes/gufo-runtime:0.43.0
gufo serve --host 127.0.0.1 --port ${PORT} llm
--model flash-next-q4
--mmproj /models/flash-next-q4/mmproj-BF16.gguf
--served-model-name chat --served-model-name flash-next
--cache-ram-bytes 8589934592
--cache-disk /data/cache --cache-disk-bytes 68719476736
--context 131072
--trace /data/trace.jsonl`
	if got := Render(cmd.Lines); got != want {
		t.Errorf("cmd =\n%s\n\nwant\n%s", got, want)
	}
	if got := strings.Join(cmd.Stop, " "); got != "podman stop -t 10 multi-gufo-chat" {
		t.Errorf("stop = %s", got)
	}
	if cmd.Env != nil {
		t.Errorf("a container takes its environment in -e, not llama-swap's env: %v", cmd.Env)
	}
}

func TestRuntime_ServeDockerAndSELinux(t *testing.T) {
	cfg := config(stack.RuntimeDocker)
	cfg.SELinux = true
	*cfg.NPU = false
	got := Render(NewRuntime(cfg).Serve(ServeSpec{Name: "tts", Modality: "tts", Model: "qwen3-tts"}).Lines)
	for _, want := range []string{
		"docker run --rm --name multi-gufo-tts --network host\n",
		"--group-add 44 --group-add 992\n",
		"--device /dev/kfd --device /dev/dri\n",
		"-v /srv/models:/models:ro,z\n",
		"-v /srv/data/tts:/data:z\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("cmd lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "--replace") || strings.Contains(got, "keep-id") {
		t.Errorf("docker has no --replace or keep-id:\n%s", got)
	}
}

func TestRuntime_ServeNative(t *testing.T) {
	cmd := NewRuntime(config(stack.RuntimeNative)).Serve(ServeSpec{
		Name: "video", Modality: "video", Model: "minimax-h3",
		Args: []string{"--root", "{data}/jobs", "--lora", "{models}/loras/x.safetensors"},
	})
	want := `/usr/bin/gufo serve --host 127.0.0.1 --port ${PORT} video
--model minimax-h3
--root /srv/data/video/jobs
--lora /srv/models/loras/x.safetensors`
	if got := Render(cmd.Lines); got != want {
		t.Errorf("cmd =\n%s\n\nwant\n%s", got, want)
	}
	if cmd.Stop != nil {
		t.Errorf("native stop = %v, want llama-swap's SIGTERM", cmd.Stop)
	}
	if got := strings.Join(cmd.Env, " "); got != "GUFO_MODELS_DIR=/srv/models" {
		t.Errorf("env = %s", got)
	}
}

func TestRuntime_ServeModelPath(t *testing.T) {
	spec := ServeSpec{Name: "voices", Modality: "tts", Model: "/home/me/models/Qwen3-TTS CustomVoice"}
	got := Render(NewRuntime(config(stack.RuntimePodman)).Serve(spec).Lines)
	for _, want := range []string{
		"-v /srv/data/voices:/data\n" +
			"-v '/home/me/models/Qwen3-TTS CustomVoice:/weights/Qwen3-TTS CustomVoice:ro'\n" +
			"-v gufo-extensions:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("podman cmd lacks %q:\n%s", want, got)
		}
	}
	if !strings.HasSuffix(got, "\n--model '/weights/Qwen3-TTS CustomVoice'") {
		t.Errorf("podman --model:\n%s", got)
	}
	got = Render(NewRuntime(config(stack.RuntimeNative)).Serve(spec).Lines)
	if !strings.HasSuffix(got, "\n--model '/home/me/models/Qwen3-TTS CustomVoice'") {
		t.Errorf("native cmd:\n%s", got)
	}
	got = Render(NewRuntime(config(stack.RuntimePodman)).Serve(ServeSpec{Name: "tts", Modality: "tts", Model: "qwen3-tts"}).Lines)
	if strings.Contains(got, "/weights") {
		t.Errorf("a model ID mounts no weights:\n%s", got)
	}
}

func TestRuntime_Install(t *testing.T) {
	podman := NewRuntime(config(stack.RuntimePodman))
	got := strings.Join(podman.Install("flash-next-q4", []string{"dflash"}, false), " ")
	want := "podman run --rm --userns=keep-id:uid=1000,gid=1000 --group-add keep-groups " +
		"-e GUFO_MODELS_DIR=/models -e HF_TOKEN -e HF_ENDPOINT " +
		"-v /srv/models:/models -v gufo-extensions:/home/gufo/.local/share/gufo/extensions " +
		"ghcr.io/gufo-org/toolboxes/gufo-runtime:0.43.0 gufo model install flash-next-q4 --component dflash"
	if got != want {
		t.Errorf("install =\n%s\nwant\n%s", got, want)
	}
	if got := podman.Install("qwen3-asr", nil, true); got[3] != "-it" {
		t.Errorf("an interactive install should attach a terminal: %v", got)
	}

	native := NewRuntime(config(stack.RuntimeNative))
	if got := strings.Join(native.Install("qwen3-asr", nil, true), " "); got != "/usr/bin/gufo model install qwen3-asr" {
		t.Errorf("native install = %s", got)
	}
	if got := strings.Join(native.InstallEnv(), " "); got != "GUFO_MODELS_DIR=/srv/models" {
		t.Errorf("native install env = %s", got)
	}
}

func TestQuote(t *testing.T) {
	cases := map[string]string{
		"--port":               "--port",
		"${PORT}":              "${PORT}",
		"/a/b.gguf":            "/a/b.gguf",
		"keep-id:uid=1000,gid": "keep-id:uid=1000,gid",
		"two words":            "'two words'",
		"it's":                 `'it'\''s'`,
		"":                     "''",
	}
	for in, want := range cases {
		if got := Quote(in); got != want {
			t.Errorf("Quote(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestSplitOptions(t *testing.T) {
	got := splitOptions([]string{"--speculative", "dflash2", "--temperature", "-1", "-c", "4096", "--flag"})
	want := [][]string{{"--speculative", "dflash2"}, {"--temperature", "-1"}, {"-c", "4096"}, {"--flag"}}
	if Render(got) != Render(want) {
		t.Errorf("splitOptions = %q, want %q", got, want)
	}
}

func TestRuntime_Update(t *testing.T) {
	podman := NewRuntime(config(stack.RuntimePodman))
	got := strings.Join(podman.Update("qwen3-asr", false), " ")
	if !strings.HasSuffix(got, " gufo model update qwen3-asr") || !strings.Contains(got, "-e HF_TOKEN") {
		t.Errorf("podman: %s", got)
	}
	native := NewRuntime(config(stack.RuntimeNative))
	if got := strings.Join(native.Update("qwen3-asr", false), " "); got != "/usr/bin/gufo model update qwen3-asr" {
		t.Errorf("native: %s", got)
	}
}

func TestRuntime_ServeModelPathWithAnEntry(t *testing.T) {
	spec := ServeSpec{
		Name: "big", Modality: "llm", Model: "/home/me/models/hy4.1-flash",
		Entry: "Hy4.1-flash-Q4_K_M-00001-of-00002.gguf",
		Args:  []string{"--dfly-model", "{weights}/dfly21", "--log-file", "{data}/serve.log"},
	}
	got := Render(NewRuntime(config(stack.RuntimePodman)).Serve(spec).Lines)
	for _, want := range []string{
		"-v /home/me/models/hy4.1-flash:/weights/hy4.1-flash:ro\n",
		"\n--model /weights/hy4.1-flash/Hy4.1-flash-Q4_K_M-00001-of-00002.gguf\n",
		"\n--dfly-model /weights/hy4.1-flash/dfly21\n--log-file /data/serve.log",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("podman cmd lacks %q:\n%s", want, got)
		}
	}
	got = Render(NewRuntime(config(stack.RuntimeNative)).Serve(spec).Lines)
	for _, want := range []string{
		"\n--model /home/me/models/hy4.1-flash/Hy4.1-flash-Q4_K_M-00001-of-00002.gguf\n",
		"\n--dfly-model /home/me/models/hy4.1-flash/dfly21\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("native cmd lacks %q:\n%s", want, got)
		}
	}
	// A model ID has no entry of its own, and {weights} means nothing for it.
	id := ServeSpec{Name: "chat", Modality: "llm", Model: "flash-next-q4", Entry: "x.gguf", Args: []string{"--note", "{weights}"}}
	got = Render(NewRuntime(config(stack.RuntimeNative)).Serve(id).Lines)
	if !strings.Contains(got, "\n--model flash-next-q4\n") || !strings.Contains(got, "--note {weights}") {
		t.Errorf("a model ID:\n%s", got)
	}
}

func TestParseExtensionList(t *testing.T) {
	data, err := os.ReadFile("testdata/extension-list.json")
	if err != nil {
		t.Fatal(err)
	}
	extensions, err := ParseExtensionList(data)
	if err != nil {
		t.Fatalf("ParseExtensionList: %v", err)
	}
	want := map[string]Extension{
		"qwen":        {Name: "qwen", BuiltIn: true},
		"qwen3_guard": {Name: "qwen3_guard", Installed: true, Newest: "0.3.0"},
		"hy4flash":    {Name: "hy4flash", Newest: "0.6.0"},
		"upscale":     {Name: "upscale", Reason: "no reviewed upscale release supports linux and extension API 0.3.138"},
	}
	if !reflect.DeepEqual(extensions, want) {
		t.Errorf("got %+v", extensions)
	}
	if _, err := ParseExtensionList([]byte("Warning: not JSON")); err == nil {
		t.Error("no error for text")
	}
}

func TestParseModelList(t *testing.T) {
	data, err := os.ReadFile("testdata/model-list.json")
	if err != nil {
		t.Fatal(err)
	}
	models, err := ParseModelList(data)
	if err != nil {
		t.Fatalf("ParseModelList: %v", err)
	}
	want := map[string]Listed{
		"qwen4-35b-a3b-q4":  {ID: "qwen4-35b-a3b-q4", Extension: "qwen4_35b_a3b", ExtensionStatus: ExtensionBuiltIn},
		"qwen3guard-gen-4b": {ID: "qwen3guard-gen-4b", Extension: "qwen3_guard", ExtensionStatus: "installed"},
		"gemma-4-31B-it":    {ID: "gemma-4-31B-it", Extension: "gemma4", ExtensionStatus: ExtensionNotInstalled},
	}
	if !reflect.DeepEqual(models, want) {
		t.Errorf("got %+v", models)
	}
	if _, err := ParseModelList([]byte("Warning: not JSON")); err == nil {
		t.Error("no error for text")
	}
}

func TestRuntime_Extensions(t *testing.T) {
	podman := NewRuntime(config(stack.RuntimePodman))
	got := strings.Join(podman.ExtensionInstall("qwen3_guard", false), " ")
	if !strings.HasSuffix(got, " gufo extension install qwen3_guard") || !strings.Contains(got, ":"+ContainerExtensionsDir) {
		t.Errorf("install: %s", got)
	}
	native := NewRuntime(config(stack.RuntimeNative))
	if got := strings.Join(native.ExtensionUpdate([]string{"a", "b"}, false), " "); got != "/usr/bin/gufo extension update a b" {
		t.Errorf("update: %s", got)
	}
	if got := strings.Join(native.ModelList(), " "); got != "/usr/bin/gufo model list --registry --json" {
		t.Errorf("list: %s", got)
	}
	if got := strings.Join(native.ExtensionList(), " "); got != "/usr/bin/gufo extension list --json" {
		t.Errorf("extension list: %s", got)
	}
}

func TestStore_Has(t *testing.T) {
	store := fixtureStore(t)
	dir := t.TempDir()
	for model, want := range map[string]bool{
		"flash-next-q4": true, "deepseek41-q4": false, dir: true, filepath.Join(dir, "missing"): false,
	} {
		if got := store.Has(model); got != want {
			t.Errorf("Has(%q) = %v", model, got)
		}
	}
}

func TestRuntime_Remove(t *testing.T) {
	podman := NewRuntime(config(stack.RuntimePodman))
	got := strings.Join(podman.Remove("qwen3-asr"), " ")
	if !strings.HasSuffix(got, " gufo model remove qwen3-asr") || !strings.Contains(got, "-v /srv/models:/models ") || strings.Contains(got, "-it") {
		t.Errorf("podman: %s", got)
	}
	native := NewRuntime(config(stack.RuntimeNative))
	if got := strings.Join(native.Remove("qwen3-asr"), " "); got != "/usr/bin/gufo model remove qwen3-asr" {
		t.Errorf("native: %s", got)
	}
}
