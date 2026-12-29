package hub

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const rev = "0c0e3051f131929182e2c023b9537f8b1c68adfe"

// fakeHub serves a repository with an LFS file and a plain one, over two
// listing pages, as the Hub does.
type fakeHub struct {
	files     map[string][]byte
	lfs       map[string]bool
	corrupt   string
	downloads []string
	token     string
}

func (h *fakeHub) entry(p string) File {
	content := h.files[p]
	f := File{Type: "file", Path: p, Size: int64(len(content))}
	if h.lfs[p] {
		sum := sha256.Sum256(content)
		f.LFS = &struct {
			OID  string `json:"oid"`
			Size int64  `json:"size"`
		}{hex.EncodeToString(sum[:]), f.Size}
	} else {
		s := sha1.New()
		fmt.Fprintf(s, "blob %d\x00", len(content))
		s.Write(content)
		f.OID = hex.EncodeToString(s.Sum(nil))
	}
	return f
}

func (h *fakeHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.token = r.Header.Get("Authorization")
	switch {
	case r.URL.Path == "/api/models/Qwen/Voices/tree/"+rev && r.URL.Query().Get("cursor") == "":
		w.Header().Set("Link", `</api/models/Qwen/Voices/tree/`+rev+`?recursive=true&cursor=2>; rel="next"`)
		json.NewEncoder(w).Encode([]File{{Type: "directory", Path: "speech_tokenizer"}, h.entry("config.json")})
	case r.URL.Path == "/api/models/Qwen/Voices/tree/"+rev:
		// The second page: every other file, sorted.
		var rest []File
		for p := range h.files {
			if p != "config.json" {
				rest = append(rest, h.entry(p))
			}
		}
		sort.Slice(rest, func(i, j int) bool { return rest[i].Path < rest[j].Path })
		json.NewEncoder(w).Encode(rest)
	case strings.HasPrefix(r.URL.Path, "/Qwen/Voices/resolve/"+rev+"/"):
		p := strings.TrimPrefix(r.URL.Path, "/Qwen/Voices/resolve/"+rev+"/")
		h.downloads = append(h.downloads, p)
		content := h.files[p]
		if p == h.corrupt {
			content = bytes.ToUpper(content)
		}
		w.Write(content)
	default:
		http.NotFound(w, r)
	}
}

func newHub() *fakeHub {
	return &fakeHub{
		files: map[string][]byte{
			"config.json":                        []byte(`{"model_type": "qwen3_tts"}`),
			"speech_tokenizer/model.safetensors": []byte("weights weights weights"),
		},
		lfs: map[string]bool{"speech_tokenizer/model.safetensors": true},
	}
}

func TestDownload_FetchesChecksAndSkips(t *testing.T) {
	fake := newHub()
	server := httptest.NewServer(fake)
	defer server.Close()
	dir := t.TempDir()
	var out bytes.Buffer
	c := Client{Endpoint: server.URL, Token: "secret", Out: &out}
	src := Source{Repo: "Qwen/Voices", Revision: rev}

	n, err := c.Download(context.Background(), src, dir)
	if err != nil {
		t.Fatalf("Download: %v", err)
	}
	if n != int64(len(fake.files["config.json"])+len(fake.files["speech_tokenizer/model.safetensors"])) {
		t.Errorf("%d bytes", n)
	}
	for p, want := range fake.files {
		if got, _ := os.ReadFile(filepath.Join(dir, p)); !bytes.Equal(got, want) {
			t.Errorf("%s = %q", p, got)
		}
	}
	if fake.token != "Bearer secret" {
		t.Errorf("Authorization = %q", fake.token)
	}

	// Again: nothing to download. A file changed on disk is fetched again.
	os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"model_type": "qwen3_TTS"}`), 0o644)
	fake.downloads, out = nil, bytes.Buffer{}
	if n, err := c.Download(context.Background(), src, dir); err != nil || n != int64(len(fake.files["config.json"])) {
		t.Fatalf("second Download: %d, %v", n, err)
	}
	if strings.Join(fake.downloads, ",") != "config.json" || !strings.Contains(out.String(), "model.safetensors (23 B): up to date") {
		t.Errorf("downloads %v\n%s", fake.downloads, out.String())
	}
}

func TestDownloadFiles_TakesOnlyWhatThePatternsSelect(t *testing.T) {
	fake := newHub()
	fake.files["model-Q4_K_M-00001-of-00002.gguf"] = []byte("first part")
	fake.files["model-Q4_K_M-00002-of-00002.gguf"] = []byte("second part")
	fake.files["model-Q8_0.gguf"] = []byte("another quantization")
	fake.files["speech_tokenizer/config.json"] = []byte(`{}`)
	server := httptest.NewServer(fake)
	defer server.Close()
	c := Client{Endpoint: server.URL}
	src := Source{Repo: "Qwen/Voices", Revision: rev}

	dir := t.TempDir()
	if _, err := c.DownloadFiles(context.Background(), src, []string{"model-Q4_K_M-*.gguf", "speech_tokenizer/"}, dir); err != nil {
		t.Fatalf("DownloadFiles: %v", err)
	}
	var got []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	want := "model-Q4_K_M-00001-of-00002.gguf,model-Q4_K_M-00002-of-00002.gguf,speech_tokenizer/config.json,speech_tokenizer/model.safetensors"
	if strings.Join(got, ",") != want {
		t.Errorf("downloaded %v, want %s", got, want)
	}

	// A pattern written for another repository is an error, not an empty download.
	_, err := c.DownloadFiles(context.Background(), src, []string{"*.json", "model-Q5_*.gguf"}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), `no file that "model-Q5_*.gguf" selects`) {
		t.Errorf("err = %v", err)
	}
}

func TestSelects(t *testing.T) {
	for _, c := range []struct {
		pattern, file string
		want          bool
	}{
		{"*.json", "config.json", true},
		{"*.json", "vae/config.json", false},
		{"vae", "vae/config.json", true},
		{"vae/", "vae/deep/model.safetensors", true},
		{"vae/*.json", "vae/config.json", true},
		{"va", "vae/config.json", false},
		{"model-00132-of-00132.safetensors", "model-00131-of-00132.safetensors", false},
		{"*", "vae/config.json", true},
	} {
		if got := Selects(c.pattern, c.file); got != c.want {
			t.Errorf("Selects(%q, %q) = %v", c.pattern, c.file, got)
		}
	}
	for _, bad := range []string{"", "/", "[a"} {
		if CheckPattern(bad) == nil {
			t.Errorf("CheckPattern(%q) accepted it", bad)
		}
	}
	if err := CheckPattern("model-*.gguf"); err != nil {
		t.Errorf("CheckPattern: %v", err)
	}
}

func TestDownload_RefusesAWrongFile(t *testing.T) {
	for _, corrupt := range []string{"config.json", "speech_tokenizer/model.safetensors"} {
		fake := newHub()
		fake.corrupt = corrupt
		server := httptest.NewServer(fake)
		dir := t.TempDir()
		_, err := Client{Endpoint: server.URL}.Download(context.Background(), Source{"Qwen/Voices", rev}, dir)
		server.Close()
		if err == nil || !strings.Contains(err.Error(), "hash") {
			t.Errorf("%s: err = %v", corrupt, err)
		}
		if _, err := os.Stat(filepath.Join(dir, corrupt)); err == nil {
			t.Errorf("%s was kept", corrupt)
		}
		if parts, _ := filepath.Glob(filepath.Join(dir, "*", "*.part")); len(parts) > 0 {
			t.Errorf("left %v", parts)
		}
	}
}

func TestDownload_ReportsGatedRepositories(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "gated", http.StatusUnauthorized)
	}))
	defer server.Close()
	_, err := Client{Endpoint: server.URL}.Download(context.Background(), Source{"Qwen/Voices", rev}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "needs HF_TOKEN") {
		t.Errorf("err = %v", err)
	}
}

func TestParseSource(t *testing.T) {
	src, err := ParseSource("Qwen/Qwen3-TTS-12Hz-1.7B-CustomVoice@" + rev)
	if err != nil || src.Repo != "Qwen/Qwen3-TTS-12Hz-1.7B-CustomVoice" || src.Revision != rev || src.String() != "Qwen/Qwen3-TTS-12Hz-1.7B-CustomVoice@"+rev {
		t.Errorf("got %+v, %v", src, err)
	}
	for _, bad := range []string{"Qwen/Voices", "Qwen/Voices@main", "Qwen/Voices@0c0e305", "Voices@" + rev, "../x/y@" + rev, "Qwen/Voices@" + strings.ToUpper(rev)} {
		if _, err := ParseSource(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSafePath(t *testing.T) {
	for p, want := range map[string]bool{
		"config.json": true, "a/b.bin": true, "../x": false, "a/../../x": false, "/etc/x": false, "./a": false, "a//b": false, "": false,
	} {
		if got := safePath(p); got != want {
			t.Errorf("safePath(%q) = %v", p, got)
		}
	}
}
