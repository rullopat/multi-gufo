package measure

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// fakeGufoEnv makes the test binary act as `gufo serve`: TestMain serves a
// model on the --port it is given, as Gufo would, logging what a text
// server logs at load.
const fakeGufoEnv = "MEASURE_FAKE_GUFO"

func TestMain(m *testing.M) {
	if os.Getenv(fakeGufoEnv) != "" {
		fakeGufo(os.Args[1:])
		return
	}
	os.Exit(m.Run())
}

func fakeGufo(args []string) {
	port := ""
	for i, a := range args {
		if a == "--port" && i+1 < len(args) {
			port = args[i+1]
		}
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "[loader] event=load_completed state_outstanding_mib=1024")
	fmt.Fprintln(os.Stderr, "[cache] event=ram_cache_refused budget_bytes=1")
	mux := http.NewServeMux()
	mux.HandleFunc("/ready", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"status":"ready"}`)) })
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"data":[{"id":"fake"}]}`)) })
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{}`)) })
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, os.Interrupt)
	go func() { <-stop; os.Exit(0) }()
	_ = http.Serve(l, mux)
}

// fakeGufoStack is a stack of two text models served by the fake gufo.
func fakeGufoStack(t *testing.T) (*stack.Stack, *gufo.Store) {
	t.Helper()
	dir := t.TempDir()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(dir, "gufo")
	script := "#!/bin/sh\n" + fakeGufoEnv + "=1 exec '" + self + "' \"$@\"\n"
	if err := os.WriteFile(binary, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	storeDir, _ := filepath.Abs(filepath.Join("..", "gufo", "testdata", "store"))
	st, err := stack.Parse([]byte(`
gufo: {runtime: native, binary: ` + binary + `, models_dir: ` + storeDir + `, data_dir: ` + filepath.Join(dir, "data") + `}
machine: {memory_gib: 100}
llama_swap: {health_check_timeout: 20}
models:
  a: {model: flash-next-q4, memory_gib: 30}
  b: {model: flash-next-q4, memory_gib: 40}
`))
	if err != nil {
		t.Fatal(err)
	}
	st.Path = filepath.Join(dir, "multi-gufo.yaml")
	if err := st.ApplyDefaults(); err != nil {
		t.Fatal(err)
	}
	store, err := gufo.ReadStore(st.Gufo.ModelsDir)
	if err != nil {
		t.Fatal(err)
	}
	return st, store
}

func TestRunSets_LoadsTheSetTogether(t *testing.T) {
	st, store := fakeGufoStack(t)
	h := fakeHost(t)
	if err := os.RemoveAll(filepath.Join(h.Root, "sys/class/kfd")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(h.Root, "sys/class/drm/card1/device/gpu_busy_percent"), []byte("3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var progress strings.Builder
	results, err := RunSets(context.Background(), st, store, [][]string{{"a", "b"}},
		Options{Host: h, Progress: &progress, Settle: 50 * time.Millisecond})
	if err != nil {
		t.Fatalf("RunSets: %v\n%s", err, progress.String())
	}
	if len(results) != 1 {
		t.Fatalf("results = %+v", results)
	}
	r := results[0]
	if r.Err != nil {
		t.Fatalf("set failed: %v\n%s", r.Err, progress.String())
	}
	if r.DeclaredMiB != 70*1024 || r.Outstanding != 2<<30 || r.BusyIdle != 3 {
		t.Errorf("declared %d MiB, outstanding %d, busy %d", r.DeclaredMiB, r.Outstanding, r.BusyIdle)
	}
	want := []string{"a: ram_cache_refused", "b: ram_cache_refused"}
	if !reflect.DeepEqual(r.Warnings, want) || !reflect.DeepEqual(r.Problems(st), want) {
		t.Errorf("warnings %v, problems %v, want %v", r.Warnings, r.Problems(st), want)
	}
	for _, line := range []string{"[1/1] a, b", "a ready in", "b ready in"} {
		if !strings.Contains(progress.String(), line) {
			t.Errorf("progress lacks %q:\n%s", line, progress.String())
		}
	}
}

func TestSetResult_Problems(t *testing.T) {
	st := &stack.Stack{Machine: stack.Machine{MemoryGiB: 112, GPUQueues: 8}}
	r := SetResult{PeakGPU: 110 << 30, PeakMemDrop: 100 << 30, Outstanding: 3 << 30, Queues: 9, BusyIdle: 100,
		Warnings: []string{"chat: queue_budget_exceeded"}, Err: errors.New("speech: request: 500")}
	want := []string{
		"speech: request: 500",
		"took 113.0 GiB, over the 112 GiB that may be loaded",
		"held 9 GPU queues, over the 8 that may be",
		"the GPU stayed 100% busy at idle",
		"chat: queue_budget_exceeded",
	}
	if got := r.Problems(st); !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %q\nwant %q", got, want)
	}
	if got := (SetResult{PeakGPU: 50 << 30, Queues: 8, BusyIdle: -1}).Problems(st); len(got) != 0 {
		t.Errorf("a set that fits: %q", got)
	}
	// Loaded, the set fits; while its last model loads, its file doesn't.
	r = SetResult{PeakGPU: 82 << 30, PeakWithFile: 117 << 30, Queues: 6, BusyIdle: -1}
	want = []string{"took 117.0 GiB, over the 112 GiB that may be loaded"}
	if got := r.Problems(st); !reflect.DeepEqual(got, want) {
		t.Errorf("problems = %q\nwant %q", got, want)
	}
}

func TestLogWarnings_Distinct(t *testing.T) {
	path := filepath.Join(t.TempDir(), "measure.log")
	log := "[gpu] event=queue_budget_exceeded kind=llm\n[gpu] event=queue_budget_exceeded kind=llm\n" +
		"[cache] event=host_pressure_release shortfall_bytes=1\n[cache] event=disk_evicted\n"
	if err := os.WriteFile(path, []byte(log), 0o644); err != nil {
		t.Fatal(err)
	}
	want := []string{"chat: queue_budget_exceeded", "chat: host_pressure_release"}
	if got := logWarnings("chat", path); !reflect.DeepEqual(got, want) {
		t.Errorf("warnings = %q, want %q", got, want)
	}
}
