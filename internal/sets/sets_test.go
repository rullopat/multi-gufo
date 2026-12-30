package sets

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

// small: 100 GiB, 4 processes and 8 queues for five models.
const small = `
machine: {memory_gib: 100, gpu_processes: 4, gpu_queues: 8}
models:
  big:    {model: a, serve: llm, memory_gib: 80, gpu_queues: 3}
  mid:    {model: b, serve: llm, memory_gib: 50, gpu_queues: 3}
  small:  {model: c, serve: embedding, memory_gib: 10, gpu_queues: 3}
  speech: {model: d, serve: tts, memory_gib: 8, gpu_queues: 2}
  video:  {model: e, serve: video, memory_gib: 40, gpu_queues: 5}
`

func parse(t *testing.T, text string) *stack.Stack {
	t.Helper()
	st, err := stack.Parse([]byte(text))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	st.Path = filepath.Join(t.TempDir(), "multi-gufo.yaml")
	if err := st.ApplyDefaults(); err != nil {
		t.Fatalf("ApplyDefaults: %v", err)
	}
	return st
}

func TestNew_MaximalSetsTightestFirst(t *testing.T) {
	p, err := New(parse(t, small))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range p.Maximal {
		got = append(got, strings.Join(s.Models, "+"))
	}
	// big+small+speech leaves 2 GiB; mid+speech+video would take 10 queues.
	want := []string{"big+small+speech", "mid+video", "mid+small+speech", "small+video", "speech+video"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("maximal sets = %q, want %q", got, want)
	}
	if p.Fitting != 15 {
		t.Errorf("fitting = %d, want 15 (5 alone, 8 pairs, 2 triples)", p.Fitting)
	}
	first := p.Maximal[0]
	if first.Use[swapconfig.PoolMemory] != 98*1024 || first.Use[swapconfig.PoolQueues] != 8 || first.Use[swapconfig.PoolGPU] != 3 {
		t.Errorf("use of %v = %v", first.Models, first.Use)
	}
	if !p.Tight(first) || p.Tight(p.Maximal[1]) {
		t.Errorf("tight: %v %v, want only the first", p.Tight(first), p.Tight(p.Maximal[1]))
	}
}

func TestNew_Apart(t *testing.T) {
	p, err := New(parse(t, small))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"big": {"mid", "video"}, "mid": {"big"}, "video": {"big"}}
	if !reflect.DeepEqual(p.Apart, want) {
		t.Errorf("apart = %v, want %v", p.Apart, want)
	}
}

func TestNew_ProcessesBound(t *testing.T) {
	p, err := New(parse(t, `
machine: {memory_gib: 100, gpu_processes: 2, gpu_queues: 16}
models:
  a: {model: a, serve: tts, memory_gib: 1, gpu_queues: 2}
  b: {model: b, serve: tts, memory_gib: 1, gpu_queues: 2}
  c: {model: c, serve: tts, memory_gib: 1, gpu_queues: 2}
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Maximal) != 3 {
		t.Errorf("maximal = %v, want the three pairs", p.Maximal)
	}
	for _, s := range p.Maximal {
		if len(s.Models) != 2 {
			t.Errorf("%v: two processes at most", s.Models)
		}
	}
}

func TestNew_Example(t *testing.T) {
	st, _, err := stack.Load(filepath.Join("..", "..", "examples", "strix-halo.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	p, err := New(st)
	if err != nil {
		t.Fatal(err)
	}
	pools := swapconfig.Pools(st)
	for _, s := range p.Maximal {
		for pool, n := range s.Use {
			if n > pools[pool] {
				t.Errorf("%v takes %d of %s, over %d", s.Models, n, pool, pools[pool])
			}
		}
	}
	if len(p.Maximal) == 0 || len(p.Apart["deepseek-v4.1-flash-1m"]) != len(st.Models)-1 {
		t.Errorf("deepseek-v4.1-flash-1m is apart from %v: it runs alone", p.Apart["deepseek-v4.1-flash-1m"])
	}
	// Search keeps working beside a chat: a client that alternates embedding
	// and reranking mustn't make llama-swap reload one for the other.
	for _, text := range []string{"deepseek-v4.1-flash", "qwen4-35b"} {
		want := []string{text, "embeddinggemma-2", "qwen3-reranker-0.6b"}
		if !slices.ContainsFunc(p.Maximal, func(s Set) bool {
			return !slices.ContainsFunc(want, func(name string) bool { return !slices.Contains(s.Models, name) })
		}) {
			t.Errorf("no set holds %v together", want)
		}
	}
}
