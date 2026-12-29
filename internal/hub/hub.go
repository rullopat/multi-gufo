// Package hub downloads one pinned revision of a Hugging Face model
// repository into a directory, checking every file against the hash the Hub
// records: SHA-256 for files stored with Git LFS, the Git object ID for the
// rest. It is how `pull` fetches weights given to the stack as a path, which
// Gufo serves but `gufo model install` doesn't know.
package hub

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// DefaultEndpoint is the Hub's address; HF_ENDPOINT overrides it, as it does
// for Gufo and Hugging Face's own tools.
const DefaultEndpoint = "https://huggingface.co"

// Source is a repository at one commit.
type Source struct {
	Repo     string
	Revision string
}

var sourcePattern = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9._-]*/[A-Za-z0-9][A-Za-z0-9._-]*)@([0-9a-f]{40})$`)

// ParseSource reads `owner/name@<40-hex commit>`. A branch or tag isn't
// accepted: the files would change under the same stack.
func ParseSource(s string) (Source, error) {
	m := sourcePattern.FindStringSubmatch(s)
	if m == nil {
		return Source{}, fmt.Errorf("%q isn't owner/name@<commit>, with the commit's full 40-digit hash", s)
	}
	return Source{Repo: m[1], Revision: m[2]}, nil
}

func (s Source) String() string { return s.Repo + "@" + s.Revision }

// Client downloads from the Hub.
type Client struct {
	// Endpoint is the Hub's address, DefaultEndpoint when empty.
	Endpoint string
	// Token, when set, is sent as a bearer token, for gated repositories.
	Token string
	HTTP  *http.Client
	// Out gets one line per file.
	Out io.Writer
}

// File is one file of a repository, as the Hub's tree listing gives it.
type File struct {
	Type string `json:"type"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	// OID is the Git object ID, the SHA-1 of "blob <size>\0" and the content.
	OID string `json:"oid"`
	// LFS is set for a file stored with Git LFS; its OID is the content's
	// SHA-256.
	LFS *struct {
		OID  string `json:"oid"`
		Size int64  `json:"size"`
	} `json:"lfs"`
}

// Download puts every file of src into dir, skipping those already there and
// correct, and returns the number of bytes downloaded. Files are written
// beside their final name and renamed once checked, so an interrupted
// download leaves no wrong file behind.
func (c Client) Download(ctx context.Context, src Source, dir string) (int64, error) {
	return c.DownloadFiles(ctx, src, nil, dir)
}

// DownloadFiles is Download for the files of src that patterns select (see
// Selects), or all of them without patterns. A pattern that selects nothing
// is an error: the repository isn't what the pattern was written for.
func (c Client) DownloadFiles(ctx context.Context, src Source, patterns []string, dir string) (int64, error) {
	files, err := c.List(ctx, src)
	if err != nil {
		return 0, err
	}
	if files, err = selectFiles(src, files, patterns); err != nil {
		return 0, err
	}
	var total int64
	for _, f := range files {
		if !safePath(f.Path) {
			return total, fmt.Errorf("%s: the Hub lists an unsafe path %q", src, f.Path)
		}
		dest := filepath.Join(dir, filepath.FromSlash(f.Path))
		if ok, err := matches(dest, f); err != nil {
			return total, err
		} else if ok {
			c.printf("  %s (%s): up to date\n", f.Path, size(f.Size))
			continue
		}
		c.printf("  %s (%s): downloading\n", f.Path, size(f.Size))
		if err := c.fetch(ctx, src, f, dest); err != nil {
			return total, err
		}
		total += f.Size
	}
	return total, nil
}

// Selects reports whether pattern takes a repository's file: it matches the
// file's path, or a directory above it, the way path.Match does, so `*`
// stays within one name. `vae` takes everything under vae/, `*.json` the
// JSON files at the top.
func Selects(pattern, file string) bool {
	pattern = strings.TrimSuffix(pattern, "/")
	for p := file; p != "." && p != "/"; p = path.Dir(p) {
		if ok, _ := path.Match(pattern, p); ok {
			return true
		}
	}
	return false
}

// CheckPattern refuses a pattern path.Match can't read.
func CheckPattern(pattern string) error {
	if strings.TrimSuffix(pattern, "/") == "" {
		return errors.New("an empty pattern")
	}
	if _, err := path.Match(pattern, ""); err != nil {
		return fmt.Errorf("%q isn't a pattern: %w", pattern, err)
	}
	return nil
}

// selectFiles keeps the files a pattern takes, in the listing's order.
func selectFiles(src Source, files []File, patterns []string) ([]File, error) {
	if len(patterns) == 0 {
		return files, nil
	}
	used := make([]bool, len(patterns))
	var kept []File
	for _, f := range files {
		keep := false
		for i, pattern := range patterns {
			if Selects(pattern, f.Path) {
				keep, used[i] = true, true
			}
		}
		if keep {
			kept = append(kept, f)
		}
	}
	for i, pattern := range patterns {
		if !used[i] {
			return nil, fmt.Errorf("%s has no file that %q selects", src, pattern)
		}
	}
	return kept, nil
}

// List returns the files of src, following the listing's pages.
func (c Client) List(ctx context.Context, src Source) ([]File, error) {
	next := c.endpoint() + "/api/models/" + src.Repo + "/tree/" + src.Revision + "?recursive=true"
	var files []File
	for next != "" {
		resp, err := c.get(ctx, next)
		if err != nil {
			return nil, err
		}
		var page []File
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", src, err)
		}
		for _, f := range page {
			if f.Type == "file" {
				files = append(files, f)
			}
		}
		if next, err = nextPage(resp, next); err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s has no files", src)
	}
	return files, nil
}

func (c Client) fetch(ctx context.Context, src Source, f File, dest string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	resp, err := c.get(ctx, c.endpoint()+"/"+src.Repo+"/resolve/"+src.Revision+"/"+escapePath(f.Path))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	part := dest + ".part"
	out, err := os.Create(part)
	if err != nil {
		return err
	}
	h, want := hasher(f)
	n, err := io.Copy(io.MultiWriter(out, h), resp.Body)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n != f.Size {
		err = fmt.Errorf("got %d bytes, the Hub lists %d", n, f.Size)
	}
	if err == nil {
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			err = fmt.Errorf("hash %s, the Hub lists %s", got, want)
		}
	}
	if err != nil {
		os.Remove(part)
		return fmt.Errorf("%s: %s: %w", src, f.Path, err)
	}
	return os.Rename(part, dest)
}

// matches reports whether dest already holds f.
func matches(dest string, f File) (bool, error) {
	in, err := os.Open(dest)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	defer in.Close()
	if info, err := in.Stat(); err != nil || info.Size() != f.Size {
		return false, err
	}
	h, want := hasher(f)
	if _, err := io.Copy(h, in); err != nil {
		return false, err
	}
	return hex.EncodeToString(h.Sum(nil)) == want, nil
}

// hasher returns the hash the Hub records for f, ready to be fed its content,
// and the value it must end with.
func hasher(f File) (hash.Hash, string) {
	if f.LFS != nil {
		return sha256.New(), f.LFS.OID
	}
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", f.Size)
	return h, f.OID
}

func (c Client) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		hint := ""
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			hint = " (a gated repository needs HF_TOKEN, and its terms accepted on the Hub)"
		}
		return nil, fmt.Errorf("GET %s: %s%s", req.URL.Redacted(), resp.Status, hint)
	}
	return resp, nil
}

var linkNext = regexp.MustCompile(`<([^>]+)>\s*;\s*rel="next"`)

// nextPage returns the listing's next page from its Link header, resolved
// against the current one, or "" on the last page.
func nextPage(resp *http.Response, current string) (string, error) {
	m := linkNext.FindStringSubmatch(resp.Header.Get("Link"))
	if m == nil {
		return "", nil
	}
	base, err := url.Parse(current)
	if err != nil {
		return "", err
	}
	ref, err := url.Parse(m[1])
	if err != nil {
		return "", err
	}
	return base.ResolveReference(ref).String(), nil
}

func (c Client) endpoint() string {
	if c.Endpoint == "" {
		return DefaultEndpoint
	}
	return strings.TrimRight(c.Endpoint, "/")
}

func (c Client) printf(format string, args ...any) {
	if c.Out != nil {
		fmt.Fprintf(c.Out, format, args...)
	}
}

func safePath(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") || path.Clean(p) != p {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." {
			return false
		}
	}
	return true
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func size(n int64) string {
	switch {
	case n >= 1<<30:
		return strconv.FormatFloat(float64(n)/(1<<30), 'f', 1, 64) + " GiB"
	case n >= 1<<20:
		return strconv.FormatFloat(float64(n)/(1<<20), 'f', 1, 64) + " MiB"
	case n >= 1<<10:
		return strconv.FormatFloat(float64(n)/(1<<10), 'f', 1, 64) + " KiB"
	}
	return strconv.FormatInt(n, 10) + " B"
}
