// Package service writes the systemd user unit that runs llama-swap on a
// stack's generated configuration, so the models are served after a reboot
// without anyone logged in.
package service

import (
	"fmt"
	"net"
	"path/filepath"
	"strings"
)

// Name is the unit's file name.
const Name = "multi-gufo.service"

// DefaultListen is the address llama-swap listens on unless -listen says otherwise.
const DefaultListen = "127.0.0.1:9931"

// Options are the paths and address the unit runs llama-swap with. Paths
// must be absolute: a unit has no working directory to resolve them against.
type Options struct {
	LlamaSwap string // the llama-swap binary
	Config    string // the configuration multi-gufo gen writes
	Listen    string // host:port
	Stack     string // the stack file, named in the description only
}

// Check reports what would make the unit fail or expose the stack.
func (o Options) Check() (warnings []string, err error) {
	for _, p := range []struct{ what, path string }{{"llama-swap", o.LlamaSwap}, {"config", o.Config}} {
		if !filepath.IsAbs(p.path) {
			return nil, fmt.Errorf("the %s path %q isn't absolute", p.what, p.path)
		}
		if strings.ContainsAny(p.path, " \t\n\"'\\%$") {
			return nil, fmt.Errorf("the %s path %q has a character a unit file would need quoted; move it", p.what, p.path)
		}
	}
	host, port, err := net.SplitHostPort(o.Listen)
	if err != nil || port == "" {
		return nil, fmt.Errorf("listen %q isn't host:port", o.Listen)
	}
	if ip := net.ParseIP(host); host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		warnings = append(warnings, fmt.Sprintf("listen %s: Gufo has no authentication; anyone who reaches it can use every model (set llama-swap's apiKeys, or keep it on 127.0.0.1 and forward it)", o.Listen))
	}
	return warnings, nil
}

// Unit renders the unit file.
//
// KillMode=mixed sends SIGTERM to llama-swap alone, so it stops the Gufo
// servers it started (podman stop for containers) before systemd kills what
// is left. LimitMEMLOCK asks for what Gufo needs; the user manager's own
// limit caps it, which scripts/strix-halo-host.sh sets.
func Unit(o Options) string {
	return fmt.Sprintf(`# Written by multi-gufo service. Regenerate it rather than editing it.
[Unit]
Description=llama-swap serving the multi-gufo stack %[4]s
Documentation=https://github.com/rullopat/multi-gufo

[Service]
Type=simple
ExecStart=%[1]s -config %[2]s -watch-config -listen %[3]s
WorkingDirectory=%[5]s
Restart=on-failure
RestartSec=5
KillMode=mixed
TimeoutStopSec=90
LimitMEMLOCK=infinity

[Install]
WantedBy=default.target
`, o.LlamaSwap, o.Config, o.Listen, o.Stack, filepath.Dir(o.Config))
}
