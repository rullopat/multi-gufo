package gufo

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/rullopat/multi-gufo/internal/stack"
)

// Where the gufo-runtime container sees the host's directories.
const (
	ContainerModelsDir     = "/models"
	ContainerDataDir       = "/data"
	ContainerExtensionsDir = "/home/gufo/.local/share/gufo/extensions"
	// ContainerWeightsDir holds a model given as a path, mounted read-only
	// under its own name.
	ContainerWeightsDir = "/weights"
)

// ContainerPrefix starts the name of every container multi-gufo runs.
const ContainerPrefix = "multi-gufo-"

// Placeholders a model's args may use; stack.PlaceholderWeights is the third.
const (
	PlaceholderData   = "{data}"
	PlaceholderModels = "{models}"
)

// Runtime builds Gufo command lines for one way of running it.
type Runtime struct {
	cfg stack.Gufo
}

// NewRuntime returns the runtime a stack's gufo section describes.
func NewRuntime(cfg stack.Gufo) Runtime {
	return Runtime{cfg: cfg}
}

// Container reports whether Gufo runs in the gufo-runtime container.
func (r Runtime) Container() bool {
	return r.cfg.Runtime != stack.RuntimeNative
}

// ModelsPath is the model store as Gufo sees it.
func (r Runtime) ModelsPath() string {
	if r.Container() {
		return ContainerModelsDir
	}
	return filepath.ToSlash(r.cfg.ModelsDir)
}

// HostDataDir is a model's data directory on this machine.
func (r Runtime) HostDataDir(name string) string {
	return filepath.Join(r.cfg.DataDir, name)
}

// DataPath is a model's data directory as Gufo sees it.
func (r Runtime) DataPath(name string) string {
	if r.Container() {
		return ContainerDataDir
	}
	return filepath.ToSlash(r.HostDataDir(name))
}

// CacheDiskPath is where a text model's disk cache lives, as Gufo sees it.
func (r Runtime) CacheDiskPath(name string) string {
	return r.DataPath(name) + "/cache"
}

// ContainerName is the container serving a model.
func ContainerName(name string) string {
	return ContainerPrefix + name
}

// ComponentArgs checks a model is installed with the roles asked and
// returns the options that pass their files to Gufo.
func (r Runtime) ComponentArgs(store *Store, id string, roles []string) ([]string, error) {
	installed, ok := store.Model(id)
	if !ok {
		return nil, fmt.Errorf("%s is not installed in %s; run multi-gufo pull", id, store.Dir)
	}
	var args []string
	for _, role := range roles {
		c, ok := installed.Component(role)
		if !ok {
			return nil, fmt.Errorf("%s has no %s component installed (it has %s); run multi-gufo pull",
				id, role, strings.Join(installed.Roles(), ", "))
		}
		// --model is the weights, passed by ID; an empty option is a file
		// Gufo finds in the model directory by itself.
		if c.Option == "" || c.Option == "--model" {
			continue
		}
		args = append(args, c.Option, EntryPath(r.ModelsPath(), id, *c))
	}
	return args, nil
}

// ServeSpec is one model to serve.
type ServeSpec struct {
	// Name is the model's name in the stack.
	Name     string
	Modality string
	// Model is the Gufo model ID, or a path on this machine (stack.IsPath),
	// absolute once the stack's defaults are applied.
	Model string
	// Entry is the file or directory under a path that --model gets, when
	// that isn't the path itself.
	Entry string
	// ComponentArgs pass the model's component files, from ComponentArgs.
	ComponentArgs []string
	// ServedNames are the names Gufo answers to; empty keeps its own.
	ServedNames    []string
	CacheRAMBytes  int64
	CacheDiskBytes int64
	Env            map[string]string
	// Args may use {data}, {models} and, for a path, {weights}.
	Args []string
}

// Command is a model's llama-swap command.
type Command struct {
	// Lines is the command, one group of options per line.
	Lines [][]string
	// Stop stops it; nil lets llama-swap send SIGTERM.
	Stop []string
	// Env is set in the command's environment by llama-swap, as KEY=VALUE.
	Env []string
}

// Serve returns the command that serves spec on llama-swap's ${PORT}.
func (r Runtime) Serve(spec ServeSpec) Command {
	var cmd Command
	gufo := r.cfg.Binary
	env := map[string]string{}
	for key, value := range spec.Env {
		env[key] = value
	}
	if r.Container() {
		gufo = "gufo"
		env["GUFO_MODELS_DIR"] = ContainerModelsDir
		// With a disk cache Gufo hashes the model's files at load (150 GiB take
		// two minutes) and keeps the hashes in the user's cache directory,
		// which would go with the container.
		if _, set := env["XDG_CACHE_HOME"]; !set && spec.CacheDiskBytes > 0 {
			env["XDG_CACHE_HOME"] = r.DataPath(spec.Name) + "/xdg-cache"
		}
		cmd.Lines = r.containerRun(spec.Name, env, spec.Model)
		cmd.Stop = []string{r.cfg.Runtime, "stop", "-t", "10", ContainerName(spec.Name)}
	} else {
		env["GUFO_MODELS_DIR"] = filepath.ToSlash(r.cfg.ModelsDir)
		for _, key := range sortedKeys(env) {
			cmd.Env = append(cmd.Env, key+"="+env[key])
		}
	}

	entry := ""
	if stack.IsPath(spec.Model) && spec.Entry != "" {
		entry = "/" + spec.Entry
	}
	cmd.Lines = append(cmd.Lines,
		[]string{gufo, "serve", "--host", "127.0.0.1", "--port", "${PORT}", spec.Modality},
		[]string{"--model", r.ModelPath(spec.Model) + entry})
	cmd.Lines = append(cmd.Lines, splitOptions(spec.ComponentArgs)...)
	if len(spec.ServedNames) > 0 {
		var names []string
		for _, name := range spec.ServedNames {
			names = append(names, "--served-model-name", name)
		}
		cmd.Lines = append(cmd.Lines, names)
	}
	if spec.CacheRAMBytes > 0 {
		cmd.Lines = append(cmd.Lines, []string{"--cache-ram-bytes", strconv.FormatInt(spec.CacheRAMBytes, 10)})
	}
	if spec.CacheDiskBytes > 0 {
		cmd.Lines = append(cmd.Lines, []string{
			"--cache-disk", r.CacheDiskPath(spec.Name),
			"--cache-disk-bytes", strconv.FormatInt(spec.CacheDiskBytes, 10),
		})
	}
	args := make([]string, len(spec.Args))
	for i, arg := range spec.Args {
		arg = strings.ReplaceAll(arg, PlaceholderData, r.DataPath(spec.Name))
		if stack.IsPath(spec.Model) {
			arg = strings.ReplaceAll(arg, stack.PlaceholderWeights, r.ModelPath(spec.Model))
		}
		args[i] = strings.ReplaceAll(arg, PlaceholderModels, r.ModelsPath())
	}
	cmd.Lines = append(cmd.Lines, splitOptions(args)...)
	return cmd
}

// ModelPath is what Gufo's --model gets: the ID as it is, or a path as Gufo
// sees it.
func (r Runtime) ModelPath(model string) string {
	if !stack.IsPath(model) {
		return model
	}
	if r.Container() {
		return ContainerWeightsDir + "/" + filepath.Base(model)
	}
	return filepath.ToSlash(model)
}

// containerRun is `podman run` or `docker run` up to and including the
// image, with the GPU, the model store, the model's data directory, a model
// given as a path, and the extension modules.
func (r Runtime) containerRun(name string, env map[string]string, model string) [][]string {
	engine := r.cfg.Runtime
	first := []string{engine, "run", "--rm"}
	if engine == stack.RuntimePodman {
		first = append(first, "--replace")
	}
	first = append(first, "--name", ContainerName(name), "--network", "host")
	lines := [][]string{first, r.userOptions(), r.deviceOptions(), {"--ulimit", "memlock=-1"}}

	var envLine []string
	for _, key := range sortedKeys(env) {
		envLine = append(envLine, "-e", key+"="+env[key])
	}
	lines = append(lines, envLine,
		[]string{"-v", r.mount(r.cfg.ModelsDir, ContainerModelsDir, true)},
		[]string{"-v", r.mount(r.HostDataDir(name), ContainerDataDir, false)})
	if stack.IsPath(model) {
		lines = append(lines, []string{"-v", r.mount(model, r.ModelPath(model), true)})
	}
	lines = append(lines,
		[]string{"-v", r.cfg.ExtensionsVolume + ":" + ContainerExtensionsDir},
		[]string{r.cfg.Image})
	return lines
}

// Install returns the command that installs a model and the components asked,
// with `gufo model install`. Without roles Gufo installs the model's
// defaults; with them, only the required files and those roles.
func (r Runtime) Install(id string, roles []string, interactive bool) []string {
	gufoArgs := []string{"model", "install", id}
	for _, role := range roles {
		gufoArgs = append(gufoArgs, "--component", role)
	}
	return r.modelCommand(gufoArgs, interactive)
}

// Update returns the command that moves an installed model to the files its
// extension pins now, with `gufo model update`: after the stack's image
// changes to a Gufo release that pins new files.
func (r Runtime) Update(id string, interactive bool) []string {
	return r.modelCommand([]string{"model", "update", id}, interactive)
}

// Remove returns the command that removes an installed model, and the files
// no other installed model uses, with `gufo model remove`. It asks nothing.
func (r Runtime) Remove(id string) []string {
	return r.modelCommand([]string{"model", "remove", id}, false)
}

// ModelList returns the command that lists Gufo's models as JSON, those of
// the registry's extensions included, with the extension behind each.
func (r Runtime) ModelList() []string {
	return r.modelCommand([]string{"model", "list", "--registry", "--json"}, false)
}

// ExtensionList returns the command that lists Gufo's extensions as JSON:
// the built-in ones, those installed, and the registry's others.
func (r Runtime) ExtensionList() []string {
	return r.modelCommand([]string{"extension", "list", "--json"}, false)
}

// ExtensionInstall returns the command that builds and installs an extension
// from Gufo's registry of reviewed releases.
func (r Runtime) ExtensionInstall(name string, interactive bool) []string {
	return r.modelCommand([]string{"extension", "install", name}, interactive)
}

// ExtensionUpdate returns the command that rebuilds the named extensions for
// this Gufo, moving each to its newest reviewed release: after the stack's
// image changes, since a module works only with the Gufo build it was
// compiled for.
func (r Runtime) ExtensionUpdate(names []string, interactive bool) []string {
	return r.modelCommand(append([]string{"extension", "update"}, names...), interactive)
}

// modelCommand runs `gufo <gufoArgs>` on the model store, natively or in a
// container with the store, the extensions and the download variables.
func (r Runtime) modelCommand(gufoArgs []string, interactive bool) []string {
	if !r.Container() {
		return append([]string{r.cfg.Binary}, gufoArgs...)
	}
	run := []string{r.cfg.Runtime, "run", "--rm"}
	if interactive {
		run = append(run, "-it")
	}
	run = append(run, r.userOptions()...)
	run = append(run,
		"-e", "GUFO_MODELS_DIR="+ContainerModelsDir,
		// Passed by name, so the values never appear in the command line.
		"-e", "HF_TOKEN", "-e", "HF_ENDPOINT",
		"-v", r.mount(r.cfg.ModelsDir, ContainerModelsDir, false),
		"-v", r.cfg.ExtensionsVolume+":"+ContainerExtensionsDir,
		r.cfg.Image, "gufo")
	return append(run, gufoArgs...)
}

// InstallEnv is the environment Install's command needs when Gufo runs
// natively, as KEY=VALUE.
func (r Runtime) InstallEnv() []string {
	if r.Container() {
		return nil
	}
	return []string{"GUFO_MODELS_DIR=" + r.cfg.ModelsDir}
}

func (r Runtime) userOptions() []string {
	if r.cfg.Runtime == stack.RuntimeDocker {
		var groups []string
		for _, gid := range r.cfg.GPUGroups {
			groups = append(groups, "--group-add", gid)
		}
		return groups
	}
	return []string{"--userns=keep-id:uid=1000,gid=1000", "--group-add", "keep-groups"}
}

func (r Runtime) deviceOptions() []string {
	devices := []string{"--device", "/dev/kfd", "--device", "/dev/dri"}
	if r.cfg.NPU != nil && *r.cfg.NPU {
		devices = append(devices, "--device", "/dev/accel/accel0")
	}
	return devices
}

func (r Runtime) mount(host, container string, readOnly bool) string {
	var options []string
	if readOnly {
		options = append(options, "ro")
	}
	if r.cfg.SELinux {
		options = append(options, "z")
	}
	spec := host + ":" + container
	if len(options) > 0 {
		spec += ":" + strings.Join(options, ",")
	}
	return spec
}

// splitOptions puts each option and its values on a line of its own.
func splitOptions(args []string) [][]string {
	var lines [][]string
	for _, arg := range args {
		if len(lines) == 0 || isOption(arg) {
			lines = append(lines, []string{arg})
			continue
		}
		last := len(lines) - 1
		lines[last] = append(lines[last], arg)
	}
	return lines
}

var optionPattern = regexp.MustCompile(`^--?[A-Za-z]`)

func isOption(arg string) bool {
	return optionPattern.MatchString(arg)
}

var shellSafe = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./${}-]+$`)

// Quote quotes an argument for a POSIX shell, as llama-swap splits cmd.
func Quote(arg string) string {
	if shellSafe.MatchString(arg) {
		return arg
	}
	return "'" + strings.ReplaceAll(arg, "'", `'\''`) + "'"
}

// Render writes lines as a command, one quoted line per group.
func Render(lines [][]string) string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}
		quoted := make([]string, len(line))
		for i, arg := range line {
			quoted[i] = Quote(arg)
		}
		out = append(out, strings.Join(quoted, " "))
	}
	return strings.Join(out, "\n")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
