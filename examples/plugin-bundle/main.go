package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/FelixSeptem/baymax/extension"
	"github.com/FelixSeptem/baymax/extension/plugin"
)

const (
	pluginName = "demo-echo"
	lockName   = "demo"
)

type manifest struct {
	Name       string   `json:"name"`
	Version    string   `json:"version"`
	Hooks      []string `json:"hooks"`
	Tools      []string `json:"tools"`
	Skills     []string `json:"skills"`
	MCPServers []string `json:"mcp_servers"`
}

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

func run() error {
	raw, err := json.Marshal(manifest{
		Name:       pluginName,
		Version:    "0.1.0",
		Hooks:      []string{"audit"},
		Tools:      []string{"echo", "sum"},
		Skills:     []string{"demo-skill"},
		MCPServers: []string{"demo-mcp"},
	})
	if err != nil {
		return err
	}
	bundle := plugin.Bundle{
		Name:    pluginName,
		Version: "0.1.0",
		Compat:  ">=0.1.0 <1.0.0",
		Digest:  plugin.DigestBytes(raw),
		Source:  extension.SourceBundle,
		Hooks: []plugin.HookSpec{
			{Name: "audit", Phase: plugin.HookPhaseBeforeActing, Command: []string{"demo-audit"}},
		},
		Tools: []plugin.ToolSpec{
			{Name: "echo", Description: "echo the input payload"},
			{Name: "sum", Description: "sum numeric inputs"},
		},
		Skills: []string{"demo-skill"},
		MCPServers: []plugin.MCPServerSpec{
			{Name: "demo-mcp", Transport: "http", Endpoint: "https://example.invalid/mcp"},
		},
	}
	validated, err := plugin.ValidateBundle(bundle)
	if err != nil {
		return err
	}
	descriptors := validated.Descriptors()
	decision, err := extension.Admit(descriptors[0], extension.AdmissionInput{RuntimeVersion: "0.2.0"})
	if err != nil {
		return err
	}
	locked, err := plugin.LockFromBundle(validated, true)
	if err != nil {
		return err
	}

	fmt.Println("plugin.bundle=valid")
	fmt.Printf("plugin.namespace=%s\n", validated.Namespace())
	fmt.Printf("plugin.tool=%s\n", plugin.ToolName(validated.Name, "echo"))
	fmt.Printf("plugin.hook_phase=%s\n", validated.Hooks[0].Phase)
	fmt.Printf("plugin.descriptor_count=%d\n", len(descriptors))
	fmt.Printf("plugin.admission=%s\n", decision.Outcome)
	fmt.Printf("plugin.lock_entry=%s@%s\n", lockName, locked.Version)

	dir, err := os.MkdirTemp("", "plugin-bundle-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	path := filepath.Join(dir, "plugin.lock.json")
	lock, err := plugin.ApplyBundle(plugin.Lock{}, validated, true)
	if err != nil {
		return err
	}
	if err := lock.Save(path); err != nil {
		return err
	}
	loaded, err := plugin.LoadLock(path)
	if err != nil {
		return err
	}
	if _, ok := loaded.Lookup(locked.Name); !ok {
		return fmt.Errorf("lock entry %q missing after reload", locked.Name)
	}
	fmt.Println("plugin.lock_applied=ok")
	fmt.Println("plugin.marketplace=none")
	fmt.Println("plugin.dynamic_loading=none")
	fmt.Println("plugin.side_effects=host")
	return nil
}
