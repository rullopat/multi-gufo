package measure

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// fakeHost writes a machine's counters as a Strix Halo shows them: an AMD
// card among connector directories that have no counters, /proc/meminfo,
// and KFD's per-process queues. Values were recorded with the embed server
// loaded, on 2026-12-19.
func fakeHost(t *testing.T) Host {
	t.Helper()
	root := t.TempDir()
	write := func(path, content string) {
		t.Helper()
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sys/class/drm/card1-DP-1/device/uevent", "")
	write("sys/class/drm/card0/device/vendor", "0x8086\n")
	write("sys/class/drm/card1/device/vendor", "0x1002\n")
	write("sys/class/drm/card1/device/mem_info_gtt_used", "1072730112\n")
	write("sys/class/drm/card1/device/mem_info_vram_used", "996462592\n")
	write("proc/meminfo", "MemTotal:       130483432 kB\nMemFree:        100000000 kB\nMemAvailable:   118496084 kB\n")
	for id, kind := range []string{"0", "0", "0", "1"} {
		write(filepath.Join("sys/class/kfd/kfd/proc/143420/queues", string(rune('0'+id)), "type"), kind+"\n")
	}
	write("sys/class/kfd/kfd/proc/143420/vram_37982", "1084407808\n")
	write("sys/class/kfd/kfd/proc/143420/pasid", "32770\n")
	write("proc/143420/status", "Name:\t.gufo-wrapped\nVmRSS:\t  846168 kB\nRssAnon:\t  612340 kB\nRssFile:\t  233828 kB\nRssShmem:\t       0 kB\n")
	return Host{Root: root}
}

func TestHost_Read(t *testing.T) {
	r, err := fakeHost(t).Read()
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if r.GTT != 1072730112 || r.VRAM != 996462592 || r.GPU() != 2069192704 {
		t.Errorf("GTT %d, VRAM %d", r.GTT, r.VRAM)
	}
	if r.MemAvailable != 118496084*1024 {
		t.Errorf("MemAvailable = %d", r.MemAvailable)
	}
	if len(r.Procs) != 1 {
		t.Fatalf("procs = %+v", r.Procs)
	}
	p := r.Procs[0]
	if p.PID != 143420 || p.ComputeQueues != 3 || p.SDMAQueues != 1 || p.VRAM != 1084407808 {
		t.Errorf("proc = %+v", p)
	}
	if p.MappedFile != 233828*1024 || r.MappedFile() != p.MappedFile {
		t.Errorf("mapped file = %d, all %d", p.MappedFile, r.MappedFile())
	}
	if r.ComputeQueues() != 3 || r.ProcVRAM() != 1084407808 {
		t.Errorf("totals: %d queues, %d bytes", r.ComputeQueues(), r.ProcVRAM())
	}
}

// Another user's process, or one that has just ended, still counts for its
// queues and GPU memory.
func TestHost_ProcessWithoutStatus(t *testing.T) {
	h := fakeHost(t)
	if err := os.RemoveAll(filepath.Join(h.Root, "proc/143420")); err != nil {
		t.Fatal(err)
	}
	r, err := h.Read()
	if err != nil || len(r.Procs) != 1 || r.ComputeQueues() != 3 || r.MappedFile() != 0 {
		t.Errorf("reading = %+v, err = %v", r, err)
	}
}

func TestHost_NoGPUProcess(t *testing.T) {
	h := fakeHost(t)
	if err := os.RemoveAll(filepath.Join(h.Root, "sys/class/kfd")); err != nil {
		t.Fatal(err)
	}
	r, err := h.Read()
	if err != nil || len(r.Procs) != 0 {
		t.Errorf("procs = %v, err = %v", r.Procs, err)
	}
	if err := idle(h, 0); err != nil {
		t.Errorf("idle: %v", err)
	}
}

func TestIdle_NamesTheProcessHoldingTheGPU(t *testing.T) {
	err := idle(fakeHost(t), 0)
	if err == nil || !strings.Contains(err.Error(), "in use by process 143420") {
		t.Errorf("err = %v", err)
	}
}

func TestHost_NoAMDCard(t *testing.T) {
	h := fakeHost(t)
	if err := os.RemoveAll(filepath.Join(h.Root, "sys/class/drm/card1")); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Read(); err == nil || !strings.Contains(err.Error(), "no AMD GPU") {
		t.Errorf("err = %v", err)
	}
}

func TestSampler_KeepsPeaksAboveTheBaseline(t *testing.T) {
	base := Reading{GTT: 2 * gib, VRAM: gib, MemAvailable: 120 * gib}
	s := &sampler{base: base}
	for _, r := range []Reading{
		{GTT: 30 * gib, VRAM: gib, MemAvailable: 90 * gib, Procs: []GPUProc{{ComputeQueues: 3, VRAM: 28 * gib}}},
		{GTT: 34 * gib, VRAM: gib, MemAvailable: 88 * gib, Procs: []GPUProc{{ComputeQueues: 5, VRAM: 31 * gib}}},
		{GTT: gib, VRAM: gib, MemAvailable: 125 * gib},
	} {
		s.add(r)
	}
	p := s.peaks()
	if p.gpu != 32*gib || p.memDrop != 32*gib || p.procVRAM != 31*gib || p.withFile != 32*gib || p.queues != 5 {
		t.Errorf("peaks: gpu %d, drop %d, proc %d, with file %d, queues %d",
			p.gpu/gib, p.memDrop/gib, p.procVRAM/gib, p.withFile/gib, p.queues)
	}
}

// The file counts beside the GPU memory of the same moment: a loader that
// lets go of it as it copies needs less than its two peaks added up.
func TestSampler_AddsTheMappedFileOfTheSameMoment(t *testing.T) {
	s := &sampler{base: Reading{GTT: 2 * gib, MemAvailable: 100 * gib}}
	for _, r := range []Reading{
		{GTT: 12 * gib, MemAvailable: 90 * gib, Procs: []GPUProc{{MappedFile: 30 * gib}}},
		{GTT: 38 * gib, MemAvailable: 64 * gib, Procs: []GPUProc{{MappedFile: 20 * gib}}},
		{GTT: 42 * gib, MemAvailable: 60 * gib, Procs: []GPUProc{{MappedFile: gib}}},
	} {
		s.add(r)
	}
	if p := s.peaks(); p.gpu != 40*gib || p.withFile != 56*gib {
		t.Errorf("gpu %d, with file %d; want 40, 56", p.gpu/gib, p.withFile/gib)
	}
}

func TestPropose(t *testing.T) {
	chat := stack.Model{MemoryGiB: 80, GPUQueues: 3, Cache: &stack.Cache{RAMGiB: 8}}
	cases := []struct {
		name   string
		r      Result
		m      stack.Model
		memory float64
		queues int
	}{
		// 91.8 GiB measured + 8 GiB cache = 99.8, + 4 (10% capped) -> 104.
		{"cache added, headroom capped", Result{PeakGPU: 90_600 << 20, PeakMemDrop: 94003 << 20, Queues: 3}, chat, 104, 3},
		// The larger of the two drops counts: 31.7 GiB, +10% = 34.9 -> 35.
		{"larger drop", Result{PeakGPU: 32460 << 20, PeakMemDrop: 32358 << 20, Queues: 5}, stack.Model{MemoryGiB: 32, GPUQueues: 5}, 35, 5},
		// Fish Audio Drama-3, 2026-12-31: 40.3 GiB once loaded, 74.6 with its
		// file while loading, + 4 -> 79.
		{"file held while loading", Result{PeakGPU: 39424 << 20, PeakMemDrop: 41267 << 20, PeakWithFile: 76390 << 20, Queues: 3}, stack.Model{MemoryGiB: 44, GPUQueues: 3}, 79, 3},
		// The prompt cache fills only after the load: 60 + 8 is more than 66.
		{"cache not added to the load", Result{PeakGPU: 60 * gib, PeakWithFile: 66 * gib, Queues: 3}, chat, 72, 3},
		// No queues seen keeps the model's own.
		{"no queues", Result{PeakGPU: gib}, stack.Model{GPUQueues: 2}, 2, 2},
	}
	for _, c := range cases {
		memory, queues := Propose(c.r, c.m)
		if memory != c.memory || queues != c.queues {
			t.Errorf("%s: Propose = %g GiB, %d queues; want %g, %d", c.name, memory, queues, c.memory, c.queues)
		}
	}
}

func TestOutstanding_FromGufosLoadLine(t *testing.T) {
	log := []byte("2026-12-19 13:30:01 [INFO] [cache] event=configured sessions=2\n" +
		"2026-12-19 13:30:02 [INFO] [loader] event=load_completed kind=text elapsed_ms=64418 model=chat sessions=2 " +
		"context_tokens=262144 gpu_device_used_mib=90237 state_reserved_mib=13780 state_mapped_mib=468 " +
		"state_pooled_mib=906 state_outstanding_mib=12406\n")
	if got := outstanding(log); got != 12406<<20 {
		t.Errorf("outstanding = %d MiB", got>>20)
	}
	embed := []byte("[loader] event=load_completed kind=embedding_gemma2 elapsed_ms=2288 gpu_device_used_mib=97359\n")
	if got := outstanding(embed); got != 0 {
		t.Errorf("a server without prompt state: %d", got)
	}
	r := Result{PeakGPU: 92 * gib, PeakMemDrop: 91 * gib, Outstanding: 12 * gib}
	if r.Peak() != 104*gib {
		t.Errorf("Peak = %d GiB, want the larger rise plus the state to fill", r.Peak()/gib)
	}
	r.PeakWithFile = 110 * gib
	if r.Peak() != 110*gib || r.Held() != 104*gib {
		t.Errorf("Peak = %d GiB, Held = %d; want what the load took, and what stays", r.Peak()/gib, r.Held()/gib)
	}
}

func TestArgv_FixesThePort(t *testing.T) {
	cmd := gufo.Command{Lines: [][]string{{"gufo", "serve", "--port", "${PORT}", "llm"}, {"--model", "m"}}}
	if got := strings.Join(argv(cmd, 18001), " "); got != "gufo serve --port 18001 llm --model m" {
		t.Errorf("argv = %s", got)
	}
}

// gufoServer fakes a Gufo server answering as model, recording the requests
// it gets.
func gufoServer(t *testing.T, model string, voices []string, handle func(w http.ResponseWriter, r *http.Request, body []byte)) (*httptest.Server, *[]string) {
	t.Helper()
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/v1/models":
			json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": model}}})
		case "/v1/audio/voices":
			json.NewEncoder(w).Encode(map[string]any{"voices": voices})
		default:
			handle(w, r, body)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func TestExercise_ChatUsesTheServedName(t *testing.T) {
	var got map[string]any
	srv, _ := gufoServer(t, "chat", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		json.Unmarshal(body, &got)
		w.Write([]byte(`{}`))
	})
	if _, err := Exercises["llm"](context.Background(), srv.Client(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if got["model"] != "chat" {
		t.Errorf("body = %v", got)
	}
}

func TestExercise_APictureForAModelThatReadsOnlyPictures(t *testing.T) {
	svg := stack.Model{Serve: "llm", Capabilities: &stack.Capabilities{In: []string{"image"}}}
	both := stack.Model{Serve: "llm", Capabilities: &stack.Capabilities{In: []string{"text", "image"}}}
	if !picturesOnly(svg) || picturesOnly(both) || picturesOnly(stack.Model{Serve: "llm"}) ||
		picturesOnly(stack.Model{Serve: "embedding", Capabilities: svg.Capabilities}) {
		t.Fatal("only a text model whose capabilities.in is image without text reads only pictures")
	}
	var got struct {
		Model    string
		Messages []struct {
			Content []struct {
				Type     string
				ImageURL struct{ URL string } `json:"image_url"`
			}
		}
	}
	srv, _ := gufoServer(t, "svg", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		json.Unmarshal(body, &got)
		w.Write([]byte(`{}`))
	})
	if _, err := exercisePicture(context.Background(), srv.Client(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if got.Model != "svg" || len(got.Messages) != 1 || len(got.Messages[0].Content) != 1 {
		t.Fatalf("body = %+v", got)
	}
	url := got.Messages[0].Content[0].ImageURL.URL
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(url, "data:image/png;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	if img, err := png.Decode(bytes.NewReader(data)); err != nil || img.Bounds().Dx() != 256 {
		t.Errorf("the picture isn't a 256-pixel PNG: %v", err)
	}
}

func TestExercise_SpeechSkipsACloningCheckpoint(t *testing.T) {
	srv, seen := gufoServer(t, "speech-clone", []string{"voice-clone"}, func(w http.ResponseWriter, r *http.Request, body []byte) {
		t.Errorf("unexpected %s", r.URL.Path)
	})
	note, err := Exercises["tts"](context.Background(), srv.Client(), srv.URL)
	if err != nil || !strings.Contains(note, "loaded only") {
		t.Errorf("note %q, err %v, requests %v", note, err, *seen)
	}
}

func TestExercise_SpeechUsesTheFirstVoice(t *testing.T) {
	var got map[string]any
	srv, _ := gufoServer(t, "speech", []string{"aiden", "serena"}, func(w http.ResponseWriter, r *http.Request, body []byte) {
		json.Unmarshal(body, &got)
	})
	if _, err := Exercises["tts"](context.Background(), srv.Client(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if got["voice"] != "aiden" || got["model"] != "speech" {
		t.Errorf("body = %v", got)
	}
	if _, has := got["instructions"]; has {
		t.Errorf("a named voice was sent instructions, which some models refuse: %v", got)
	}
}

func TestExercise_SpeechDescribesADesignedVoice(t *testing.T) {
	var got map[string]any
	srv, _ := gufoServer(t, "speech-design", []string{"voice-design"}, func(w http.ResponseWriter, r *http.Request, body []byte) {
		json.Unmarshal(body, &got)
	})
	if _, err := Exercises["tts"](context.Background(), srv.Client(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if got["voice"] != "voice-design" || got["instructions"] == nil {
		t.Errorf("body = %v", got)
	}
}

// A model with neither named voices nor presets can only clone.
func TestExercise_SpeechWithoutVoicesIsOnlyLoaded(t *testing.T) {
	srv, seen := gufoServer(t, "drama", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		t.Errorf("unexpected %s", r.URL.Path)
	})
	note, err := Exercises["tts"](context.Background(), srv.Client(), srv.URL)
	if err != nil || !strings.Contains(note, "loaded only") {
		t.Errorf("note %q, err %v, requests %v", note, err, *seen)
	}
}

func TestExercise_TranscriptionSendsAWAV(t *testing.T) {
	var file []byte
	var model string
	srv, _ := gufoServer(t, "transcribe", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		r.Body = io.NopCloser(bytes.NewReader(body))
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Error(err)
			return
		}
		model = r.FormValue("model")
		f, _, err := r.FormFile("file")
		if err != nil {
			t.Error(err)
			return
		}
		file, _ = io.ReadAll(f)
		w.Write([]byte(`{"text":""}`))
	})
	if _, err := Exercises["asr"](context.Background(), srv.Client(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if model != "transcribe" || !bytes.HasPrefix(file, []byte("RIFF")) || len(file) != 44+16000*2 {
		t.Errorf("model %q, %d bytes", model, len(file))
	}
}

func TestExercise_VideoPollsUntilDone(t *testing.T) {
	defer func(d time.Duration) { videoPoll = d }(videoPoll)
	videoPoll = time.Millisecond
	polls := 0
	srv, _ := gufoServer(t, "minimax-h3", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch {
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"id":"video_1","status":"queued"}`))
		default:
			polls++
			w.Write([]byte(`{"id":"video_1","status":"completed"}`))
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, err := Exercises["video"](ctx, srv.Client(), srv.URL); err != nil {
		t.Fatal(err)
	}
	if polls != 1 {
		t.Errorf("%d polls", polls)
	}
}

func TestExercise_MusicPollsItsRoute(t *testing.T) {
	defer func(d time.Duration) { videoPoll = d }(videoPoll)
	videoPoll = time.Millisecond
	var paths []string
	srv, _ := gufoServer(t, "music", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodPost:
			w.WriteHeader(http.StatusAccepted)
			w.Write([]byte(`{"id":"audio_1","status":"in_progress"}`))
		case len(paths) < 3:
			w.Write([]byte(`{"id":"audio_1","status":"in_progress"}`))
		default:
			w.Write([]byte(`{"id":"audio_1","status":"failed","error":{"code":"x"}}`))
		}
	})
	_, err := Exercises["audio-generation"](context.Background(), srv.Client(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "audio_1 failed") {
		t.Errorf("err = %v", err)
	}
	want := "POST /v1/audio/music,GET /v1/audio/music/audio_1,GET /v1/audio/music/audio_1"
	if strings.Join(paths, ",") != want {
		t.Errorf("paths = %v", paths)
	}
}

// An image model makes an image and edits it: the edit takes more memory.
func TestExercise_ImageIsMadeThenEdited(t *testing.T) {
	picture := discPNG(8)
	var edited struct {
		model, prompt string
		image         []byte
	}
	srv, seen := gufoServer(t, "image", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/v1/images/generations":
			json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{
				{"b64_json": base64.StdEncoding.EncodeToString(picture)}}})
		case "/v1/images/edits":
			r.Body = io.NopCloser(bytes.NewReader(body))
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Errorf("the edit isn't a form: %v", err)
				return
			}
			edited.model, edited.prompt = r.FormValue("model"), r.FormValue("prompt")
			if file, _, err := r.FormFile("image"); err == nil {
				edited.image, _ = io.ReadAll(file)
			}
			w.Write([]byte(`{"data":[{"b64_json":""}]}`))
		default:
			t.Errorf("unexpected %s", r.URL.Path)
		}
	})
	note, err := Exercises["image"](context.Background(), srv.Client(), srv.URL)
	if err != nil || !strings.Contains(note, "edited") {
		t.Fatalf("note %q, err %v, requests %v", note, err, *seen)
	}
	if edited.model != "image" || edited.prompt == "" || !bytes.Equal(edited.image, picture) {
		t.Errorf("the edit got model %q, prompt %q and %d bytes, want the image made", edited.model, edited.prompt, len(edited.image))
	}
}

// Krea 2 answers 400 to an edit: the image it made is the measurement.
func TestExercise_ImageModelThatDoesNotEdit(t *testing.T) {
	srv, _ := gufoServer(t, "krea", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/v1/images/edits" {
			http.Error(w, `{"error":{"message":"model krea does not support image edits"}}`, http.StatusBadRequest)
			return
		}
		w.Write([]byte(`{"data":[{"b64_json":"aGk="}]}`))
	})
	note, err := Exercises["image"](context.Background(), srv.Client(), srv.URL)
	if err != nil || !strings.Contains(note, "refused") || !strings.Contains(note, "400") {
		t.Errorf("note %q, err %v", note, err)
	}
}

// A server that fails while editing is an error, not a model without edits.
func TestExercise_ImageEditThatFails(t *testing.T) {
	srv, _ := gufoServer(t, "image", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		if r.URL.Path == "/v1/images/edits" {
			http.Error(w, `{"error":"out of memory"}`, http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"data":[{"b64_json":"aGk="}]}`))
	})
	if _, err := Exercises["image"](context.Background(), srv.Client(), srv.URL); err == nil || !strings.Contains(err.Error(), "out of memory") {
		t.Errorf("err = %v", err)
	}
}

func TestExercise_ReportsAFailedRequest(t *testing.T) {
	srv, _ := gufoServer(t, "embed", nil, func(w http.ResponseWriter, r *http.Request, body []byte) {
		http.Error(w, `{"error":"boom"}`, http.StatusInternalServerError)
	})
	_, err := Exercises["embedding"](context.Background(), srv.Client(), srv.URL)
	if err == nil || !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "boom") {
		t.Errorf("err = %v", err)
	}
}
