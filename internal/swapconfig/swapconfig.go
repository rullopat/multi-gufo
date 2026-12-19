// Package swapconfig turns a stack into a llama-swap configuration that
// serves every model with Gufo, loading and unloading them with llama-swap's
// capacity router.
package swapconfig

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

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
	HealthCheckTimeout int              `yaml:"healthCheckTimeout"`
	LogLevel           string           `yaml:"logLevel,omitempty"`
	StartPort          int              `yaml:"startPort"`
	Models             map[string]Model `yaml:"models"`
	Hooks              *Hooks           `yaml:"hooks,omitempty"`
	Routing            Routing          `yaml:"routing"`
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
			Use: "capacity",
			Settings: RouterSettings{Capacity: Capacity{Pools: map[string]int{
				PoolMemory: int(math.Floor(st.Machine.MemoryGiB * 1024)),
				PoolGPU:    st.Machine.GPUProcesses,
				PoolQueues: st.Machine.GPUQueues,
			}}},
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
			Capacities: map[string]int{
				PoolMemory: int(math.Ceil(m.MemoryGiB * 1024)),
				PoolGPU:    1,
				PoolQueues: m.GPUQueues,
			},
			EvictCost: m.EvictCost,
		}
		if cmd.Stop != nil {
			model.CmdStop = gufo.Render([][]string{cmd.Stop})
		}
		cfg.Models[name] = model
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("  %s", strings.Join(problems, "\n  "))
	}
	return cfg, nil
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
		ComponentArgs: componentArgs,
		Env:           m.Env,
		Args:          m.Args,
	}
	// Gufo's video server keeps its own model names: the name a request sends
	// selects a speed preset.
	if m.Serve != "video" {
		spec.ServedNames = append([]string{name}, m.Aliases...)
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
