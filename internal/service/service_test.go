package service

import (
	"strings"
	"testing"
)

func TestUnit_RunsLlamaSwapOnTheConfig(t *testing.T) {
	o := Options{LlamaSwap: "/opt/bin/llama-swap", Config: "/srv/stack/llama-swap.yaml", Listen: DefaultListen, Stack: "/srv/stack/multi-gufo.yaml"}
	unit := Unit(o)
	for _, want := range []string{
		"ExecStart=/opt/bin/llama-swap -config /srv/stack/llama-swap.yaml -watch-config -listen 127.0.0.1:9931\n",
		"WorkingDirectory=/srv/stack\n",
		"Restart=on-failure\n",
		"KillMode=mixed\n",
		"LimitMEMLOCK=infinity\n",
		"WantedBy=default.target\n",
		"Description=llama-swap serving the multi-gufo stack /srv/stack/multi-gufo.yaml\n",
	} {
		if !strings.Contains(unit, want) {
			t.Errorf("unit lacks %q:\n%s", want, unit)
		}
	}
	if warnings, err := o.Check(); err != nil || len(warnings) != 0 {
		t.Errorf("Check = %v, %v", warnings, err)
	}
}

func TestOptions_Check(t *testing.T) {
	good := Options{LlamaSwap: "/bin/llama-swap", Config: "/c/llama-swap.yaml", Listen: DefaultListen}
	for name, change := range map[string]func(*Options){
		"relative binary": func(o *Options) { o.LlamaSwap = "bin/llama-swap" },
		"relative config": func(o *Options) { o.Config = "llama-swap.yaml" },
		"space in a path": func(o *Options) { o.Config = "/my stack/llama-swap.yaml" },
		"percent":         func(o *Options) { o.LlamaSwap = "/bin/100%/llama-swap" },
		"no port":         func(o *Options) { o.Listen = "127.0.0.1" },
	} {
		o := good
		change(&o)
		if _, err := o.Check(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	o := good
	o.Listen = "0.0.0.0:9931"
	if warnings, err := o.Check(); err != nil || len(warnings) != 1 {
		t.Errorf("all addresses: %v, %v", warnings, err)
	}
	o.Listen = "localhost:9931"
	if warnings, _ := o.Check(); len(warnings) != 0 {
		t.Errorf("localhost: %v", warnings)
	}
}
