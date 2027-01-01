// Package stack reads and checks a multi-gufo stack file: the Gufo models one
// machine serves, how Gufo runs, and how much memory loaded models may share.
package stack

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/rullopat/multi-gufo/internal/hub"
)

// Runtimes multi-gufo can start Gufo with.
const (
	RuntimePodman = "podman"
	RuntimeDocker = "docker"
	RuntimeNative = "native"
)

// Defaults applied to fields a stack leaves out.
const (
	DefaultRuntime            = RuntimePodman
	DefaultImage              = "ghcr.io/gufo-org/toolboxes/gufo-runtime:latest"
	DefaultBinary             = "gufo"
	DefaultModelsDir          = "~/.local/share/gufo/models"
	DefaultDataDir            = "~/.local/share/multi-gufo"
	DefaultExtensionsVolume   = "gufo-extensions"
	DefaultGPUProcesses       = 4
	DefaultGPUQueues          = 8
	DefaultHealthCheckTimeout = 600
	DefaultStartPort          = 10001
	DefaultServe              = "llm"
)

// Modalities lists what `gufo serve` accepts as its modality.
var Modalities = []string{
	"llm", "embedding", "asr", "tts", "image", "video", "decision", "rerank",
	"audio-generation", "frame-postprocess", "object-generation",
}

// ModalityQueues is how many of the GPU's hardware compute queues a Gufo
// server of each modality takes, the default for a model's gpu_queues: the
// compute queues KFD listed for each server alone, with a request, on a Strix
// Halo with Gufo 0.43.0 (multi-gufo measure, 2026-12-19). The modalities not
// measured yet take Gufo's upper bound of 5.
var ModalityQueues = map[string]int{
	"llm": 3, "embedding": 3, "rerank": 3, "asr": 2, "tts": 2, "video": 5, "image": 5,
	"decision": 5, "audio-generation": 5, "frame-postprocess": 5, "object-generation": 5,
}

// Inputs and Outputs are what a model's capabilities may name, as llama-swap
// takes them: what it reads and what it makes.
var (
	Inputs  = []string{"text", "audio", "image", "video"}
	Outputs = []string{"text", "audio", "image", "video", "decisions"}
)

// ReasoningEfforts are the reasoning_effort values Gufo's text server takes,
// least first. Each model maps them onto its own levels: Qwen4 35B-A3B has
// none, low, high and xhigh; Mistral 5 Nano low, high and max.
var ReasoningEfforts = []string{"none", "minimal", "low", "medium", "high", "xhigh", "max"}

// Tasks are what a model of a modality may be for when the modality doesn't
// say it: a text model that turns a picture into SVG markup, and the decision
// models that answer questions, rate safety or find personal data.
var Tasks = map[string][]string{
	"llm":      {"picture-to-svg"},
	"decision": {"questions", "moderation", "personal-data"},
}

// Questions are the types of question a decision model may answer: yes or no,
// one of several options, a level, the span of text that holds an answer, and
// where in a picture one thing or several are.
var Questions = []string{"noul", "choice", "score", "locate", "box", "boxes"}

// ReferenceAudio says whether a speech model that clones a voice speaks
// without a recording too.
var ReferenceAudio = []string{"required", "optional"}

// Classes are the sizes a stack may sort its text models into, smallest first.
// Clients can ask for a class by its AtLeast name instead of a model.
var Classes = []string{"small", "medium", "large"}

// AtLeast is the name that asks for any text model of class or a larger one.
func AtLeast(class string) string { return "at-least-" + class }

// ReservedArgs are Gufo options multi-gufo sets from stack fields, so a
// model's args must not repeat them.
var ReservedArgs = map[string]string{
	"--host":              "set by multi-gufo",
	"-i":                  "set by multi-gufo",
	"--port":              "set by multi-gufo",
	"-p":                  "set by multi-gufo",
	"--model":             "use the model field",
	"-m":                  "use the model field",
	"--served-model-name": "use the model's name and aliases",
	"--cache-ram-bytes":   "use cache.ram_gib",
	"--cache-disk":        "use cache.disk_gib",
	"--cache-disk-bytes":  "use cache.disk_gib",
}

// repeatable reports whether Gufo takes option more than once: the LoRAs of an
// image model and the voices of a speech one, each with its settings.
func repeatable(option string) bool {
	switch option {
	case "--lora", "--lora-default", "--lora-sigmas", "--voice", "--voice-lang", "--voice-text":
		return true
	}
	return false
}

// Stack is the whole stack file.
type Stack struct {
	Version   int              `yaml:"version"`
	Gufo      Gufo             `yaml:"gufo"`
	Machine   Machine          `yaml:"machine"`
	LlamaSwap LlamaSwap        `yaml:"llama_swap"`
	Models    map[string]Model `yaml:"models"`
	// Groups name sets of models, for pull and measure: each member is a
	// model or another group. pull without names takes the group named
	// DefaultGroup when there is one.
	Groups map[string][]string `yaml:"groups"`
	// Classes sort text models by size, for clients that ask for a model of
	// at least one (see AtLeast): by class, from Classes, the models in the
	// order to load them.
	Classes map[string][]string `yaml:"classes"`

	// Path is the file the stack was read from; relative directories in it
	// are resolved against the file's directory.
	Path string `yaml:"-"`
}

// Gufo says how Gufo runs and where it keeps its files.
type Gufo struct {
	// Runtime is podman, docker or native.
	Runtime string `yaml:"runtime"`
	// Image is the gufo-runtime container image, for podman and docker.
	Image string `yaml:"image"`
	// Binary is the gufo executable, for native.
	Binary string `yaml:"binary"`
	// ModelsDir is Gufo's model store (GUFO_MODELS_DIR) on this machine.
	ModelsDir string `yaml:"models_dir"`
	// DataDir holds one writable directory per model, for its disk cache
	// and any files its args name through {data}.
	DataDir string `yaml:"data_dir"`
	// NPU passes the XDNA NPU (/dev/accel/accel0) into containers.
	NPU *bool `yaml:"npu"`
	// SELinux relabels bind mounts (":z"), as Fedora hosts need.
	SELinux bool `yaml:"selinux"`
	// ExtensionsVolume is the container volume holding installed Gufo
	// extension modules.
	ExtensionsVolume string `yaml:"extensions_volume"`
	// GPUGroups are the group IDs owning /dev/kfd and the render node,
	// which docker needs instead of podman's keep-groups.
	GPUGroups []string `yaml:"gpu_groups"`
}

// Machine is what loaded models may share.
type Machine struct {
	// MemoryGiB is the memory every loaded model may use together.
	MemoryGiB float64 `yaml:"memory_gib"`
	// GPUProcesses is how many Gufo processes may hold the GPU at once.
	// Past 4, the GPU's hardware queues are oversubscribed and it stays busy
	// at idle.
	GPUProcesses int `yaml:"gpu_processes"`
	// GPUQueues is how many hardware compute queues loaded models may take
	// together. Past the GPU's 8, it stays busy at idle.
	GPUQueues int `yaml:"gpu_queues"`
}

// LlamaSwap holds the llama-swap settings multi-gufo writes.
type LlamaSwap struct {
	HealthCheckTimeout int      `yaml:"health_check_timeout"`
	StartPort          int      `yaml:"start_port"`
	LogLevel           string   `yaml:"log_level"`
	Preload            []string `yaml:"preload"`
}

// Model is one model clients can ask for by its name.
type Model struct {
	// Model is the Gufo model ID, as `gufo model list` shows it, or the
	// path of weights downloaded outside Gufo's store (see IsPath), which
	// `gufo serve --model` reads as they are.
	Model string `yaml:"model"`
	// Serve is the `gufo serve` modality.
	Serve       string `yaml:"serve"`
	Description string `yaml:"description"`
	// Components are the optional files to install and pass to Gufo, by
	// role, such as dflash or mmproj. Empty installs the model's defaults
	// and passes none.
	Components []string `yaml:"components"`
	// Source is where `pull` downloads a model given as a path: a Hugging
	// Face repository at one commit, owner/name@<40-hex commit>.
	Source string `yaml:"source"`
	// Sources are what Source can't say: a path filled from more than one
	// repository, or from some of a repository's files.
	Sources []Source `yaml:"sources"`
	// Entry is, for a model given as a path, the file or directory under it
	// that `gufo serve --model` gets when that isn't the path itself, such as
	// the first part of a GGUF.
	Entry string `yaml:"entry"`
	// Extension is the Gufo extension that serves a model given as a path,
	// which `pull` installs first. For a Gufo model ID, Gufo's registry says.
	Extension string   `yaml:"extension"`
	Aliases   []string `yaml:"aliases"`
	// MemoryGiB is what the loaded model uses: weights, the context its
	// sessions reserve, and its RAM cache.
	MemoryGiB float64 `yaml:"memory_gib"`
	// GPUQueues is how many of the GPU's hardware compute queues the loaded
	// model takes; ModalityQueues gives the default.
	GPUQueues int `yaml:"gpu_queues"`
	// EvictCost: a higher value keeps the model loaded over others.
	EvictCost int `yaml:"evict_cost"`
	// TTL unloads the model after this many idle seconds; 0 never does.
	TTL   *int              `yaml:"ttl"`
	Cache *Cache            `yaml:"cache"`
	Env   map[string]string `yaml:"env"`
	// Args are more `gufo serve` options. {data}, {models} and {weights}
	// stand for the model's data directory, the model store and the path of
	// a model given as one, as Gufo sees them.
	Args []string `yaml:"args"`
	// Capabilities replace what multi-gufo derives from the modality for
	// llama-swap's model listing.
	Capabilities *Capabilities `yaml:"capabilities"`
}

// Source is one Hugging Face repository `pull` downloads into a model given
// as a path.
type Source struct {
	// Repo is the repository at one commit, owner/name@<40-hex commit>.
	Repo string `yaml:"repo"`
	// Files are patterns for the files to take (hub.Selects); empty takes
	// them all.
	Files []string `yaml:"files"`
	// Dir is the directory under the model's path they go to; empty is the
	// path itself.
	Dir string `yaml:"dir"`
}

// PlaceholderWeights stands, in a model's args, for the path of a model
// given as one, as Gufo sees it.
const PlaceholderWeights = "{weights}"

// Downloads are the repositories `pull` fetches into a model given as a
// path: its Sources, or its Source alone.
func (m Model) Downloads() []Source {
	if m.Source != "" {
		return []Source{{Repo: m.Source}}
	}
	return m.Sources
}

// Weights is what must exist on this machine for the model to be served:
// the Gufo model ID, or a path with its Entry.
func (m Model) Weights() string {
	if IsPath(m.Model) && m.Entry != "" {
		return filepath.Join(m.Model, filepath.FromSlash(m.Entry))
	}
	return m.Model
}

// Capabilities say what a model reads and makes, for clients of llama-swap's
// /v1/models. Each field set replaces the one derived from the modality.
type Capabilities struct {
	In  []string `yaml:"in"`
	Out []string `yaml:"out"`
	// ReasoningEfforts are a text model's own levels, from ReasoningEfforts.
	ReasoningEfforts []string `yaml:"reasoning_efforts"`
	// ReasoningDefault is the level a request gets when it names none.
	ReasoningDefault string `yaml:"reasoning_default"`
	// Voices are a speech model's voices: llama-swap lists them without
	// loading the model.
	Voices []string `yaml:"voices"`
	// ReferenceAudio is set for a speech model that clones the voice of the
	// recording a request sends, from ReferenceAudio. Voices can't say it:
	// some of these models refuse the name voice-clone.
	ReferenceAudio string `yaml:"reference_audio"`
	// Task is what the model is for when its modality doesn't say, from Tasks.
	Task string `yaml:"task"`
	// Questions are the types a model whose Task is questions answers.
	Questions []string `yaml:"questions"`
}

// Arg returns the value Args give option, as `--option value` or
// `--option=value`, or "" when they don't.
func (m Model) Arg(option string) string {
	for i, a := range m.Args {
		if a == option && i+1 < len(m.Args) {
			return m.Args[i+1]
		}
		if v, ok := strings.CutPrefix(a, option+"="); ok {
			return v
		}
	}
	return ""
}

// ReasoningDefault is the reasoning effort a text model gives a request that
// names none, when the stack says: the one Args set for the server, else the
// capabilities' reasoning_default. It is "" when neither does.
func (m Model) ReasoningDefault() string {
	if effort, _ := m.argsReasoningDefault(); effort != "" {
		return effort
	}
	if m.Capabilities != nil {
		return m.Capabilities.ReasoningDefault
	}
	return ""
}

// argsReasoningDefault is the reasoning effort Args make the server's
// default, with the option that does: `--think off` is none.
func (m Model) argsReasoningDefault() (effort, option string) {
	if m.Arg("--think") == "off" {
		return "none", "--think off"
	}
	if e := m.Arg("--reasoning-effort"); e != "" && e != "auto" {
		return e, "--reasoning-effort " + e
	}
	return "", ""
}

// Cache sizes a text model's prompt cache.
type Cache struct {
	RAMGiB  float64 `yaml:"ram_gib"`
	DiskGiB float64 `yaml:"disk_gib"`
}

var (
	namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)
	// extensionPattern is a Gufo extension's name: a CMake identifier.
	extensionPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
	envPattern       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// Load reads, completes and checks a stack file. Warnings are returned with
// a valid stack; problems that make it unusable are returned as one error.
func Load(path string) (*Stack, []string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	st, err := Parse(data)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	st.Path = path
	if err := st.ApplyDefaults(); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", path, err)
	}
	warnings, err := st.Validate()
	if err != nil {
		return nil, nil, fmt.Errorf("%s:\n%w", path, err)
	}
	return st, warnings, nil
}

// Parse decodes a stack, refusing fields it does not know.
func Parse(data []byte) (*Stack, error) {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	var st Stack
	if err := decoder.Decode(&st); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, errors.New("the stack file is empty")
		}
		return nil, err
	}
	return &st, nil
}

// ApplyDefaults fills the fields left out and resolves directories to
// absolute paths.
func (st *Stack) ApplyDefaults() error {
	if st.Version == 0 {
		st.Version = 1
	}
	g := &st.Gufo
	g.Runtime = orDefault(g.Runtime, DefaultRuntime)
	g.Image = orDefault(g.Image, DefaultImage)
	g.Binary = orDefault(g.Binary, DefaultBinary)
	g.ModelsDir = orDefault(g.ModelsDir, DefaultModelsDir)
	g.DataDir = orDefault(g.DataDir, DefaultDataDir)
	g.ExtensionsVolume = orDefault(g.ExtensionsVolume, DefaultExtensionsVolume)
	if g.NPU == nil {
		npu := true
		g.NPU = &npu
	}
	var err error
	if g.ModelsDir, err = st.resolveDir(g.ModelsDir); err != nil {
		return err
	}
	if g.DataDir, err = st.resolveDir(g.DataDir); err != nil {
		return err
	}
	if st.Machine.GPUProcesses == 0 {
		st.Machine.GPUProcesses = DefaultGPUProcesses
	}
	if st.Machine.GPUQueues == 0 {
		st.Machine.GPUQueues = DefaultGPUQueues
	}
	if st.LlamaSwap.HealthCheckTimeout == 0 {
		st.LlamaSwap.HealthCheckTimeout = DefaultHealthCheckTimeout
	}
	if st.LlamaSwap.StartPort == 0 {
		st.LlamaSwap.StartPort = DefaultStartPort
	}
	for name, m := range st.Models {
		m.Serve = orDefault(m.Serve, DefaultServe)
		if m.GPUQueues == 0 {
			m.GPUQueues = ModalityQueues[m.Serve]
		}
		if IsPath(m.Model) {
			if m.Model, err = st.resolveDir(m.Model); err != nil {
				return err
			}
		}
		st.Models[name] = m
	}
	return nil
}

// IsPath reports whether a model is given as a path rather than a Gufo model
// ID: it starts with /, ~, ./ or ../. Gufo's own IDs and repositories
// (owner/name) never do.
func IsPath(model string) bool {
	return strings.HasPrefix(model, "/") || model == "~" || strings.HasPrefix(model, "~/") ||
		strings.HasPrefix(model, "./") || strings.HasPrefix(model, "../")
}

// resolveDir expands a leading ~ and makes a relative path relative to the
// stack file's directory.
func (st *Stack) resolveDir(dir string) (string, error) {
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("expanding %s: %w", dir, err)
		}
		dir = filepath.Join(home, strings.TrimPrefix(dir, "~"))
	}
	if !filepath.IsAbs(dir) {
		base := "."
		if st.Path != "" {
			base = filepath.Dir(st.Path)
		}
		abs, err := filepath.Abs(filepath.Join(base, dir))
		if err != nil {
			return "", err
		}
		dir = abs
	}
	return filepath.Clean(dir), nil
}

// Validate reports every problem at once, and warnings about settings that
// work but are likely wrong.
func (st *Stack) Validate() ([]string, error) {
	var problems, warnings []string
	fail := func(field, format string, args ...any) {
		problems = append(problems, field+": "+fmt.Sprintf(format, args...))
	}
	warn := func(field, format string, args ...any) {
		warnings = append(warnings, field+": "+fmt.Sprintf(format, args...))
	}

	if st.Version != 1 {
		fail("version", "%d is not supported; this multi-gufo reads version 1", st.Version)
	}

	g := st.Gufo
	switch g.Runtime {
	case RuntimePodman, RuntimeDocker:
		if g.Image == "" {
			fail("gufo.image", "required with runtime %s", g.Runtime)
		} else if tag := imageTag(g.Image); tag == "" || tag == "latest" || tag == "edge" {
			warn("gufo.image", "%s moves with every release; pin a version such as gufo-runtime:0.43.0 so a restart doesn't change Gufo under you", g.Image)
		}
		if g.Runtime == RuntimeDocker && len(g.GPUGroups) == 0 {
			fail("gufo.gpu_groups", "docker needs the group IDs owning /dev/kfd and /dev/dri/renderD* (stat -c %%g /dev/kfd)")
		}
	case RuntimeNative:
		if g.Binary == "" {
			fail("gufo.binary", "required with runtime native")
		}
	default:
		fail("gufo.runtime", "%q is not one of podman, docker or native", g.Runtime)
	}

	if st.Machine.MemoryGiB <= 0 {
		fail("machine.memory_gib", "set how much memory loaded models may use together, such as 112 on a 128 GiB machine")
	}
	if st.Machine.GPUProcesses < 1 {
		fail("machine.gpu_processes", "must be at least 1")
	} else if st.Machine.GPUProcesses > DefaultGPUProcesses {
		warn("machine.gpu_processes", "more than %d GPU processes oversubscribe the GPU's hardware queues: it stays busy and draws about 26 W more at idle", DefaultGPUProcesses)
	}
	if st.Machine.GPUQueues < 1 {
		fail("machine.gpu_queues", "must be at least 1")
	} else if st.Machine.GPUQueues > DefaultGPUQueues {
		warn("machine.gpu_queues", "the GPU has %d hardware compute queues; past them it stays busy and draws about 26 W more at idle", DefaultGPUQueues)
	}

	ls := st.LlamaSwap
	if ls.HealthCheckTimeout < 15 {
		fail("llama_swap.health_check_timeout", "must be at least 15 seconds")
	}
	if ls.StartPort < 1 || ls.StartPort > 65535 {
		fail("llama_swap.start_port", "%d is not a port", ls.StartPort)
	}
	switch ls.LogLevel {
	case "", "debug", "info", "warn", "error":
	default:
		fail("llama_swap.log_level", "%q is not one of debug, info, warn or error", ls.LogLevel)
	}

	if len(st.Models) == 0 {
		fail("models", "the stack serves no model")
	}
	owner := map[string]string{}
	for _, name := range st.ModelNames() {
		owner[name] = name
	}
	for _, name := range st.ModelNames() {
		m := st.Models[name]
		field := "models." + name
		if !namePattern.MatchString(name) {
			fail(field, "a name uses letters, digits, '.', '_' and '-', and starts with a letter or digit")
		}
		if m.Model == "" {
			fail(field+".model", "required: the Gufo model ID, as gufo model list shows it, or a path to weights")
		} else if IsPath(m.Model) {
			if len(m.Components) > 0 {
				fail(field+".components", "components come from Gufo's store; a model given as a path has none")
			}
			if g.Runtime != RuntimeNative && strings.Contains(m.Model, ":") {
				fail(field+".model", "%s has a ':', which a container mount can't take", m.Model)
			}
			if m.Source != "" {
				if _, err := hub.ParseSource(m.Source); err != nil {
					fail(field+".source", "%v", err)
				}
				if len(m.Sources) > 0 {
					fail(field+".sources", "give source or sources, not both")
				}
			}
			for i, src := range m.Sources {
				at := fmt.Sprintf("%s.sources[%d]", field, i)
				if _, err := hub.ParseSource(src.Repo); err != nil {
					fail(at+".repo", "%v", err)
				}
				for _, pattern := range src.Files {
					if err := hub.CheckPattern(pattern); err != nil {
						fail(at+".files", "%v", err)
					}
				}
				if src.Dir != "" && !safeRelative(src.Dir) {
					fail(at+".dir", "%q isn't a directory under the model's path", src.Dir)
				}
			}
			if m.Entry != "" && !safeRelative(m.Entry) {
				fail(field+".entry", "%q isn't a file or directory under the model's path", m.Entry)
			}
			if m.Extension != "" && !extensionPattern.MatchString(m.Extension) {
				fail(field+".extension", "%q isn't a Gufo extension's name, as gufo extension list shows it", m.Extension)
			}
			if _, err := os.Stat(m.Weights()); err != nil {
				if len(m.Downloads()) > 0 {
					warn(field+".model", "%s doesn't exist on this machine: multi-gufo pull downloads it", m.Weights())
				} else {
					warn(field+".model", "%s doesn't exist on this machine", m.Weights())
				}
			}
		} else {
			if m.Source != "" || len(m.Sources) > 0 {
				fail(field+".source", "only a model given as a path has a source; gufo model install fetches %s", m.Model)
			}
			if m.Entry != "" {
				fail(field+".entry", "only a model given as a path has an entry; Gufo knows the files of %s", m.Model)
			}
			if m.Extension != "" {
				fail(field+".extension", "only a model given as a path names its extension; Gufo's registry says which one offers %s", m.Model)
			}
		}
		if m.Model != "" && !IsPath(m.Model) && strings.ContainsAny(m.Model, " \t\n") {
			fail(field+".model", "%q has spaces", m.Model)
		}
		if !contains(Modalities, m.Serve) {
			fail(field+".serve", "%q is not one of %s", m.Serve, strings.Join(Modalities, ", "))
		}
		if m.MemoryGiB <= 0 {
			fail(field+".memory_gib", "required: what the loaded model uses, its weights, reserved context and RAM cache included")
		} else if st.Machine.MemoryGiB > 0 && m.MemoryGiB > st.Machine.MemoryGiB {
			fail(field+".memory_gib", "%g is more than machine.memory_gib (%g), so it could never load", m.MemoryGiB, st.Machine.MemoryGiB)
		}
		if m.GPUQueues < 0 {
			fail(field+".gpu_queues", "must not be negative")
		} else if st.Machine.GPUQueues > 0 && m.GPUQueues > st.Machine.GPUQueues {
			fail(field+".gpu_queues", "%d is more than machine.gpu_queues (%d), so it could never load", m.GPUQueues, st.Machine.GPUQueues)
		}
		if m.EvictCost < 0 {
			fail(field+".evict_cost", "must not be negative")
		}
		if m.TTL != nil && *m.TTL < 0 {
			fail(field+".ttl", "must not be negative; 0 never unloads")
		}
		seen := map[string]bool{}
		for _, role := range m.Components {
			if role == "" || strings.ContainsAny(role, " \t\n") {
				fail(field+".components", "%q is not a component role", role)
			} else if seen[role] {
				fail(field+".components", "%s is listed twice", role)
			}
			seen[role] = true
		}
		for _, alias := range m.Aliases {
			if alias == "" || strings.ContainsAny(alias, " \t\n") {
				fail(field+".aliases", "%q is not a model name", alias)
			} else if other, taken := owner[alias]; taken {
				fail(field+".aliases", "%s is already the name or an alias of %s", alias, other)
			} else {
				owner[alias] = name
			}
		}
		if m.Cache != nil {
			if m.Serve != "llm" {
				fail(field+".cache", "only text models (serve: llm) have a prompt cache")
			}
			if m.Cache.RAMGiB < 0 || m.Cache.DiskGiB < 0 {
				fail(field+".cache", "sizes must not be negative")
			}
		}
		if m.Serve == "llm" && (m.Cache == nil || m.Cache.RAMGiB == 0) {
			warn(field+".cache.ram_gib", "unset, Gufo gives its RAM cache half the memory free at load, up to 32 GiB, so memory_gib no longer says what the model uses")
		}
		if m.Serve == "video" && m.EvictCost == 0 {
			warn(field+".evict_cost", "a video renders after its POST returns, so llama-swap sees the model idle and may unload it mid-render; raise evict_cost and keep polling the job")
		}
		for _, key := range sortedKeys(m.Env) {
			if !envPattern.MatchString(key) {
				fail(field+".env", "%q is not a variable name", key)
			}
		}
		given := map[string]int{}
		for _, arg := range m.Args {
			flag, _, _ := strings.Cut(arg, "=")
			if why, reserved := ReservedArgs[flag]; reserved {
				fail(field+".args", "%s is set by multi-gufo (%s)", flag, why)
			}
			if strings.HasPrefix(flag, "--") && !repeatable(flag) {
				if given[flag]++; given[flag] == 2 {
					warn(field+".args", "%s is given more than once: since 0.46.0 Gufo refuses to start then, where it used to take the last one", flag)
				}
			}
			if strings.Contains(arg, PlaceholderWeights) && !IsPath(m.Model) {
				fail(field+".args", "%s is the path of a model given as one; %s is in Gufo's store, which is %s", PlaceholderWeights, m.Model, "{models}")
			}
		}
		if c := m.Capabilities; c != nil {
			field := field + ".capabilities"
			checkList := func(key string, values, allowed []string) {
				seen := map[string]bool{}
				for _, v := range values {
					switch {
					case allowed != nil && !contains(allowed, v):
						fail(field+"."+key, "%q is not one of %s", v, strings.Join(allowed, ", "))
					case allowed == nil && (v == "" || strings.ContainsAny(v, " \t\n")):
						fail(field+"."+key, "%q is not a name", v)
					case seen[v]:
						fail(field+"."+key, "%s is listed twice", v)
					}
					seen[v] = true
				}
			}
			checkList("in", c.In, Inputs)
			checkList("out", c.Out, Outputs)
			checkList("reasoning_efforts", c.ReasoningEfforts, ReasoningEfforts)
			checkList("voices", c.Voices, nil)
			if len(c.ReasoningEfforts) > 0 && m.Serve != "llm" {
				fail(field+".reasoning_efforts", "only text models (serve: llm) reason")
			}
			if c.ReasoningDefault != "" && m.Serve != "llm" {
				fail(field+".reasoning_default", "only text models (serve: llm) reason")
			}
			if len(c.Voices) > 0 && m.Serve != "tts" {
				fail(field+".voices", "only speech models (serve: tts) have voices")
			}
			checkList("questions", c.Questions, Questions)
			switch {
			case c.ReferenceAudio == "":
			case m.Serve != "tts":
				fail(field+".reference_audio", "only speech models (serve: tts) clone a voice")
			case !contains(ReferenceAudio, c.ReferenceAudio):
				fail(field+".reference_audio", "%q is not one of %s", c.ReferenceAudio, strings.Join(ReferenceAudio, ", "))
			}
			switch tasks := Tasks[m.Serve]; {
			case c.Task == "" || contains(tasks, c.Task):
			case len(tasks) == 0:
				fail(field+".task", "serve: %s says what the model is for", m.Serve)
			default:
				fail(field+".task", "%q is not one of %s", c.Task, strings.Join(tasks, ", "))
			}
			if len(c.Questions) > 0 && c.Task != "questions" {
				fail(field+".questions", "only a model with task: questions answers them")
			}
		}
		if m.Serve == "llm" {
			efforts, declared := ReasoningEfforts, ""
			if c := m.Capabilities; c != nil {
				if len(c.ReasoningEfforts) > 0 {
					efforts = c.ReasoningEfforts
				}
				declared = c.ReasoningDefault
			}
			fromArgs, option := m.argsReasoningDefault()
			switch {
			case declared != "" && !contains(efforts, declared):
				fail(field+".capabilities.reasoning_default", "%q is not one of the model's reasoning efforts (%s)", declared, strings.Join(efforts, ", "))
			case declared != "" && fromArgs != "" && fromArgs != declared:
				fail(field+".capabilities.reasoning_default", "args set %s, so the default is %s, not %s", option, fromArgs, declared)
			case fromArgs != "" && !contains(efforts, fromArgs):
				warn(field+".args", "%s makes %s the default, which is not one of the model's reasoning_efforts (%s), so /v1/models won't say its default", option, fromArgs, strings.Join(efforts, ", "))
			}
		}
	}
	for _, name := range ls.Preload {
		if _, ok := st.Models[name]; !ok {
			fail("llama_swap.preload", "%s is not a model of this stack", name)
		}
	}
	for _, name := range sortedKeys(st.Groups) {
		field := "groups." + name
		if !namePattern.MatchString(name) {
			fail(field, "a name uses letters, digits, '.', '_' and '-', and starts with a letter or digit")
		}
		if _, ok := st.Models[name]; ok {
			fail(field, "%s is also a model's name, so pull %s would be ambiguous", name, name)
		}
		if len(st.Groups[name]) == 0 {
			fail(field, "a group needs at least one model or group")
		}
		seen := map[string]bool{}
		for _, member := range st.Groups[name] {
			_, isModel := st.Models[member]
			_, isGroup := st.Groups[member]
			switch {
			case seen[member]:
				fail(field, "%s is listed twice", member)
			case !isModel && !isGroup:
				fail(field, "%s is neither a model nor a group of this stack", member)
			}
			seen[member] = true
		}
		if cycle := st.groupCycle(name, nil); cycle != nil {
			fail(field, "groups include each other: %s", strings.Join(cycle, " -> "))
		}
	}

	classOf := map[string]string{}
	for _, class := range sortedKeys(st.Classes) {
		field := "classes." + class
		if !contains(Classes, class) {
			fail(field, "%q is not one of %s", class, strings.Join(Classes, ", "))
		}
		if len(st.Classes[class]) == 0 {
			fail(field, "a class needs at least one model")
		}
		for _, name := range st.Classes[class] {
			m, isModel := st.Models[name]
			other, taken := classOf[name]
			switch {
			case !isModel:
				fail(field, "%s is not a model of this stack", name)
			case m.Serve != "llm":
				fail(field, "%s is served as %s; only text models (serve: llm) have a class", name, m.Serve)
			case taken && other == class:
				fail(field, "%s is listed twice", name)
			case taken:
				fail(field, "%s is already in %s", name, other)
			}
			classOf[name] = class
		}
	}
	for _, class := range Classes {
		if other, taken := owner[AtLeast(class)]; taken && len(st.AtLeastModels(class)) > 0 {
			fail("classes", "%s asks for a class, and is also the name or an alias of %s", AtLeast(class), other)
		}
	}

	if len(problems) > 0 {
		return warnings, errors.New("  " + strings.Join(problems, "\n  "))
	}
	return warnings, nil
}

// AtLeastModels are the models that answer a client asking for AtLeast(class):
// those of the class, then those of each larger one, in the stack's order.
func (st *Stack) AtLeastModels(class string) []string {
	var models []string
	for i, c := range Classes {
		if c == class {
			for _, larger := range Classes[i:] {
				models = append(models, st.Classes[larger]...)
			}
		}
	}
	return models
}

// DefaultGroup is the group pull takes when it is given no names.
const DefaultGroup = "default"

// groupCycle returns a path of groups from name back to a group already on
// path, or nil when name's groups all end in models.
func (st *Stack) groupCycle(name string, path []string) []string {
	for i, seen := range path {
		if seen == name {
			return append(path[i:len(path):len(path)], name)
		}
	}
	path = append(path, name)
	for _, member := range st.Groups[name] {
		if _, ok := st.Groups[member]; ok {
			if cycle := st.groupCycle(member, path); cycle != nil {
				return cycle
			}
		}
	}
	return nil
}

// Expand turns model names, aliases and group names into model names, each
// once, in the order given, a group's in the order it lists them. A group
// wins over an alias of the same name. Without names it
// expands the default group, or every model when the stack has none. A
// name that is none of them is an error. Validate first: a
// cycle of groups is cut short here, not reported.
func (st *Stack) Expand(names []string) ([]string, error) {
	if len(names) == 0 {
		if _, ok := st.Groups[DefaultGroup]; !ok {
			return st.ModelNames(), nil
		}
		names = []string{DefaultGroup}
	}
	owner := map[string]string{} // each alias's model
	for name, m := range st.Models {
		for _, alias := range m.Aliases {
			owner[alias] = name
		}
	}
	var models, unknown []string
	seen := map[string]bool{}
	var add func(name string)
	add = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		if _, ok := st.Models[name]; ok {
			models = append(models, name)
		} else if members, ok := st.Groups[name]; ok {
			for _, member := range members {
				add(member)
			}
		} else if model, ok := owner[name]; ok {
			add(model)
		} else {
			unknown = append(unknown, name)
		}
	}
	for _, name := range names {
		add(name)
	}
	if len(unknown) > 0 {
		has := "it has the models " + strings.Join(st.ModelNames(), ", ")
		if len(st.Groups) > 0 {
			has += " and the groups " + strings.Join(sortedKeys(st.Groups), ", ")
		}
		return nil, fmt.Errorf("not in the stack: %s (%s)", strings.Join(unknown, ", "), has)
	}
	return models, nil
}

// ModelNames returns the model names in order.
func (st *Stack) ModelNames() []string {
	return sortedKeys(st.Models)
}

// Only returns a copy of the stack with only the named models, and only the
// preloads and members of classes among them: what gen serves when some
// models aren't installed.
func (st *Stack) Only(names []string) *Stack {
	only := *st
	only.Models = make(map[string]Model, len(names))
	for _, name := range names {
		if m, ok := st.Models[name]; ok {
			only.Models[name] = m
		}
	}
	only.LlamaSwap.Preload = nil
	for _, name := range st.LlamaSwap.Preload {
		if _, ok := only.Models[name]; ok {
			only.LlamaSwap.Preload = append(only.LlamaSwap.Preload, name)
		}
	}
	only.Classes = nil
	for class, members := range st.Classes {
		for _, name := range members {
			if _, ok := only.Models[name]; ok {
				if only.Classes == nil {
					only.Classes = map[string][]string{}
				}
				only.Classes[class] = append(only.Classes[class], name)
			}
		}
	}
	return &only
}

// imageTag returns the tag of an image reference, or "" without one.
func imageTag(image string) string {
	if i := strings.Index(image, "@"); i >= 0 {
		return "digest"
	}
	last := image[strings.LastIndex(image, "/")+1:]
	if _, tag, ok := strings.Cut(last, ":"); ok {
		return tag
	}
	return ""
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// safeRelative refuses absolute paths and paths that leave their directory.
func safeRelative(p string) bool {
	if p == "" || strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
		return false
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." || part == "." || part == "" {
			return false
		}
	}
	return true
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
