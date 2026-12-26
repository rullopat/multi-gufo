package gufo

import (
	"strings"
	"testing"

	"github.com/rullopat/multi-gufo/internal/stack"
)

// Gufo's hashes of the model files must outlive the --rm container.
func TestServe_DiskCacheKeepsGufosCacheDirectory(t *testing.T) {
	const kept = "XDG_CACHE_HOME=/data/xdg-cache"
	tests := []struct {
		name    string
		runtime string
		spec    ServeSpec
		want    string
	}{
		{"disk cache", stack.RuntimePodman, ServeSpec{CacheDiskBytes: 1 << 30}, kept},
		{"no disk cache", stack.RuntimePodman, ServeSpec{}, ""},
		{"set in the stack", stack.RuntimePodman, ServeSpec{CacheDiskBytes: 1 << 30,
			Env: map[string]string{"XDG_CACHE_HOME": "/data/mine"}}, "XDG_CACHE_HOME=/data/mine"},
		{"native", stack.RuntimeNative, ServeSpec{CacheDiskBytes: 1 << 30}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.spec.Name, tt.spec.Modality, tt.spec.Model = "chat", "llm", "some-model"
			cmd := NewRuntime(config(tt.runtime)).Serve(tt.spec)
			var got []string
			for _, line := range append(cmd.Lines, cmd.Env) {
				for _, arg := range line {
					if strings.HasPrefix(arg, "XDG_CACHE_HOME=") {
						got = append(got, arg)
					}
				}
			}
			if strings.Join(got, " ") != tt.want {
				t.Errorf("XDG_CACHE_HOME: got %q, want %q", got, tt.want)
			}
		})
	}
}
