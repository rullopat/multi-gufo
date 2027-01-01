// Package swapconfig turns a stack into a llama-swap configuration that
// serves every model with Gufo, loading and unloading them with llama-swap's
// capacity router.
package swapconfig

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/rullopat/multi-gufo/internal/clients"
	"github.com/rullopat/multi-gufo/internal/gufo"
	"github.com/rullopat/multi-gufo/internal/stack"
)

// The capacity pools every model draws on.
const (
	PoolMemory = "memory_mib"
	PoolGPU    = "gpu_processes"
	PoolQueues = "gpu_queues"
)

// Config is the part of llama-swap's configuration multi-gufo writes.
type Config struct {
	HealthCheckTimeout int                 `yaml:"healthCheckTimeout"`
	LogLevel           string              `yaml:"logLevel,omitempty"`
	StartPort          int                 `yaml:"startPort"`
	Models             map[string]Model    `yaml:"models"`
	Selectors          map[string]Selector `yaml:"selectors,omitempty"`
	Hooks              *Hooks              `yaml:"hooks,omitempty"`
	Routing            Routing             `yaml:"routing"`
}

// Selector is a name llama-swap resolves to one of its targets, on every
// request.
type Selector struct {
	Strategy    string   `yaml:"strategy"`
	Targets     []string `yaml:"targets"`
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
}

// Model is one llama-swap model.
type Model struct {
	Description   string         `yaml:"description,omitempty"`
	Cmd           string         `yaml:"cmd"`
	CmdStop       string         `yaml:"cmdStop,omitempty"`
	Env           []string       `yaml:"env,omitempty"`
	CheckEndpoint string         `yaml:"checkEndpoint"`
	Aliases       []string       `yaml:"aliases,omitempty"`
	TTL           *int           `yaml:"ttl,omitempty"`
	Capacities    map[string]int `yaml:"capacities"`
	EvictCost     int            `yaml:"evict_cost,omitempty"`
	Capabilities  *Capabilities  `yaml:"capabilities,omitempty"`
	Metadata      *Metadata      `yaml:"metadata,omitempty"`
}

// Capabilities are what llama-swap's /v1/models says a model reads and
// makes, loaded or not. What llama-swap discovers from a loaded model fills
// only the fields left unset.
type Capabilities struct {
	In               []string `yaml:"in,omitempty"`
	Out              []string `yaml:"out,omitempty"`
	Tools            bool     `yaml:"tools,omitempty"`
	Reranker         bool     `yaml:"reranker,omitempty"`
	Embeddings       bool     `yaml:"embeddings,omitempty"`
	Context          int      `yaml:"context,omitempty"`
	ReasoningEfforts []string `yaml:"reasoning_efforts,omitempty"`
	// Voices answer GET /v1/audio/voices without loading the model.
	Voices []string `yaml:"voices,omitempty"`
}

// Metadata is passed through to the model's meta.llamaswap in /v1/models.
type Metadata struct {
	MultiGufo Listing `yaml:"multi_gufo"`
}

// Listing tells a client what a model is and where to send it: paths are
// under the address's host, such as /upstream/<name>/... for the routes
// llama-swap doesn't route by model.
type Listing struct {
	Modality string   `yaml:"modality"`
	Kind     string   `yaml:"kind"`
	Route    string   `yaml:"route"`
	Also     []string `yaml:"also,omitempty"`
	Voices   []string `yaml:"voices,omitempty"`
	// ReasoningDefault is the reasoning effort a text model gives a request
	// that names none: one of its capabilities' reasoning_efforts. llama-swap's
	// own listing has no place for it.
	ReasoningDefault string `yaml:"reasoning_default,omitempty"`
	// ReferenceAudio is set for a speech model that clones the voice of a
	// request's reference_audio: required, or optional when it speaks without.
	ReferenceAudio string `yaml:"reference_audio,omitempty"`
	// Task is what the model is for when its modality doesn't say.
	Task string `yaml:"task,omitempty"`
	// Questions are the types of question a decision model answers.
	Questions []string `yaml:"questions,omitempty"`
}

// Hooks are llama-swap's startup actions.
type Hooks struct {
	OnStartup OnStartup `yaml:"on_startup"`
}

// OnStartup lists models to load when llama-swap starts.
type OnStartup struct {
	Preload []string `yaml:"preload"`
}

// Routing selects llama-swap's capacity router.
type Routing struct {
	Router Router `yaml:"router"`
}

type Router struct {
	Use      string         `yaml:"use"`
	Settings RouterSettings `yaml:"settings"`
}

type RouterSettings struct {
	Capacity Capacity `yaml:"capacity"`
}

// Capacity declares the pools models draw on.
type Capacity struct {
	Pools map[string]int `yaml:"pools"`
}

// Generate builds the llama-swap configuration for a stack, checking that
// every model and the components it names are installed in store. A model
// given as a path is served from it, without the store.
func Generate(st *stack.Stack, store *gufo.Store) (*Config, error) {
	cfg := &Config{
		HealthCheckTimeout: st.LlamaSwap.HealthCheckTimeout,
		LogLevel:           st.LlamaSwap.LogLevel,
		StartPort:          st.LlamaSwap.StartPort,
		Models:             map[string]Model{},
		Routing: Routing{Router: Router{
			Use:      "capacity",
			Settings: RouterSettings{Capacity: Capacity{Pools: Pools(st)}},
		}},
	}
	if len(st.LlamaSwap.Preload) > 0 {
		cfg.Hooks = &Hooks{OnStartup: OnStartup{Preload: st.LlamaSwap.Preload}}
	}

	var problems []string
	for _, name := range st.ModelNames() {
		m := st.Models[name]
		cmd, err := ServeCommand(st, store, name)
		if err != nil {
			problems = append(problems, fmt.Sprintf("models.%s: %v", name, err))
			continue
		}
		model := Model{
			Description:   m.Description,
			Cmd:           gufo.Render(cmd.Lines),
			Env:           cmd.Env,
			CheckEndpoint: "/ready",
			Aliases:       m.Aliases,
			TTL:           m.TTL,
			Capacities:    Capacities(m),
			EvictCost:     m.EvictCost,
			Capabilities:  capabilities(m),
		}
		kind, path, also := clients.ModelRoutes(m.Serve, name)
		model.Metadata = &Metadata{MultiGufo: Listing{Modality: m.Serve, Kind: kind, Route: path, Also: also}}
		if c := model.Capabilities; c != nil {
			model.Metadata.MultiGufo.Voices = c.Voices
			if effort := m.ReasoningDefault(); slices.Contains(c.ReasoningEfforts, effort) {
				model.Metadata.MultiGufo.ReasoningDefault = effort
			}
		}
		if c := m.Capabilities; c != nil {
			listing := &model.Metadata.MultiGufo
			listing.ReferenceAudio, listing.Task, listing.Questions = c.ReferenceAudio, c.Task, c.Questions
		}
		if cmd.Stop != nil {
			model.CmdStop = gufo.Render([][]string{cmd.Stop})
		}
		cfg.Models[name] = model
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("  %s", strings.Join(problems, "\n  "))
	}
	cfg.Selectors = selectors(st)
	return cfg, nil
}

// selectors are the names that ask for a text model of at least a class. The
// strategy fit takes the target that makes the capacity router unload the
// least, so a loaded one before any other, and the first listed among equals.
func selectors(st *stack.Stack) map[string]Selector {
	var all map[string]Selector
	for i, class := range stack.Classes {
		targets := st.AtLeastModels(class)
		if len(targets) == 0 {
			continue
		}
		name := strings.ToUpper(class[:1]) + class[1:]
		if i < len(stack.Classes)-1 {
			name += " or larger"
		}
		if all == nil {
			all = map[string]Selector{}
		}
		all[stack.AtLeast(class)] = Selector{
			Strategy:    "fit",
			Targets:     targets,
			Name:        name,
			Description: "A text model of at least this size: a loaded one, or else the one that unloads the least, " + targets[0] + " first",
		}
	}
	return all
}

// Pools are what the stack's machine lets models use together: memory in
// MiB, rounded down, GPU processes and GPU queues.
func Pools(st *stack.Stack) map[string]int {
	return map[string]int{
		PoolMemory: int(math.Floor(st.Machine.MemoryGiB * 1024)),
		PoolGPU:    st.Machine.GPUProcesses,
		PoolQueues: st.Machine.GPUQueues,
	}
}

// Capacities are what one model takes from the Pools: its memory in MiB,
// rounded up, one GPU process and its GPU queues.
func Capacities(m stack.Model) map[string]int {
	return map[string]int{
		PoolMemory: int(math.Ceil(m.MemoryGiB * 1024)),
		PoolGPU:    1,
		PoolQueues: m.GPUQueues,
	}
}

// capabilities derives what a model reads and makes from its modality, then
// lets the stack's capabilities replace a field.
func capabilities(m stack.Model) *Capabilities {
	var c Capabilities
	switch m.Serve {
	case "llm":
		c.In = []string{"text"}
		if slices.Contains(m.Components, "mmproj") {
			c.In = append(c.In, "image")
		}
		c.Out = []string{"text"}
		c.Tools = true
		c.ReasoningEfforts = stack.ReasoningEfforts
		if n, err := strconv.Atoi(m.Arg("--context")); err == nil && n > 0 {
			c.Context = n
		}
	case "embedding":
		c.In, c.Embeddings = []string{"text"}, true
	case "rerank":
		c.In, c.Reranker = []string{"text"}, true
	case "asr":
		c.In, c.Out = []string{"audio"}, []string{"text"}
	case "tts":
		c.In, c.Out = []string{"text"}, []string{"audio"}
	case "image":
		c.In, c.Out = []string{"text", "image"}, []string{"image"}
	case "video":
		c.In, c.Out = []string{"text", "image"}, []string{"video"}
	case "audio-generation":
		// No input: llama-swap calls text in and audio out speech.
		c.Out = []string{"audio"}
	case "decision":
		c.Out = []string{"decisions"}
	case "frame-postprocess":
		c.In, c.Out = []string{"image", "video"}, []string{"image", "video"}
	}
	if o := m.Capabilities; o != nil {
		if len(o.In) > 0 {
			c.In = o.In
		}
		if len(o.Out) > 0 {
			c.Out = o.Out
		}
		if len(o.ReasoningEfforts) > 0 {
			c.ReasoningEfforts = o.ReasoningEfforts
		}
		c.Voices = o.Voices
	}
	if len(c.In) == 0 && len(c.Out) == 0 && !c.Embeddings && !c.Reranker {
		return nil
	}
	return &c
}

// ServeCommand is the command that serves a stack model on ${PORT}, checking
// that it and the components it names are installed in store.
func ServeCommand(st *stack.Stack, store *gufo.Store, name string) (gufo.Command, error) {
	m, ok := st.Models[name]
	if !ok {
		return gufo.Command{}, fmt.Errorf("%s is not a model of this stack", name)
	}
	rt := gufo.NewRuntime(st.Gufo)
	var componentArgs []string
	if !stack.IsPath(m.Model) {
		var err error
		if componentArgs, err = rt.ComponentArgs(store, m.Model, m.Components); err != nil {
			return gufo.Command{}, err
		}
	}
	spec := gufo.ServeSpec{
		Name:          name,
		Modality:      m.Serve,
		Model:         m.Model,
		Entry:         m.Entry,
		ComponentArgs: componentArgs,
		Env:           m.Env,
		Args:          m.Args,
	}
	for _, served := range append([]string{name}, m.Aliases...) {
		// Gufo's video server answers to its own names, some of which select
		// a speed preset; given as a served name, one would lose its preset.
		if m.Serve != "video" || !strings.HasPrefix(served, "minimax-h3") {
			spec.ServedNames = append(spec.ServedNames, served)
		}
	}
	if m.Cache != nil {
		spec.CacheRAMBytes = gibToBytes(m.Cache.RAMGiB)
		spec.CacheDiskBytes = gibToBytes(m.Cache.DiskGiB)
	}
	return rt.Serve(spec), nil
}

// DataDirs lists the directories on this machine a stack's models write to,
// which must exist before a container mounts them.
func DataDirs(st *stack.Stack) []string {
	rt := gufo.NewRuntime(st.Gufo)
	var dirs []string
	for _, name := range st.ModelNames() {
		m := st.Models[name]
		dir := rt.HostDataDir(name)
		dirs = append(dirs, dir)
		if m.Cache != nil && m.Cache.DiskGiB > 0 {
			dirs = append(dirs, filepath.Join(dir, "cache"))
		}
	}
	return dirs
}

// Marshal writes the configuration as YAML, after a header saying where it
// came from.
func Marshal(cfg *Config, source string) ([]byte, error) {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "# Generated by multi-gufo from %s.\n", source)
	fmt.Fprintf(&buf, "# Edit the stack and run multi-gufo gen again; changes here are overwritten.\n\n")
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(cfg); err != nil {
		return nil, err
	}
	if err := encoder.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gibToBytes(gib float64) int64 {
	return int64(math.Round(gib * (1 << 30)))
}
