package loader

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	runtimeconfig "github.com/FelixSeptem/baymax/runtime/config"
)

func TestDiscoverLayeredAgentsMDInstructionOrder(t *testing.T) {
	base := t.TempDir()
	globalDir := filepath.Join(base, "global")
	outer := filepath.Join(base, "outer")
	inner := filepath.Join(outer, "inner")
	for _, dir := range []string{globalDir, outer, inner} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeLayer := func(dir string, skills map[string]string) {
		t.Helper()
		lines := make([]string, 0, len(skills))
		for name, description := range skills {
			skillDir := filepath.Join(dir, name)
			if err := os.MkdirAll(skillDir, 0o755); err != nil {
				t.Fatal(err)
			}
			skillPath := filepath.Join(skillDir, "SKILL.md")
			content := "description: " + description + "\n- tool: local." + name
			if err := os.WriteFile(skillPath, []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, "- "+name+": test (file: "+filepath.ToSlash(skillPath)+")")
		}
		if err := os.WriteFile(filepath.Join(dir, "AGENTS.md"), []byte(strings.Join(lines, "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeLayer(globalDir, map[string]string{"global-only": "from global", "shared": "from global"})
	writeLayer(base, map[string]string{"base-only": "from base"})
	writeLayer(outer, map[string]string{"outer-only": "from outer", "shared": "from outer"})
	writeLayer(inner, map[string]string{"inner-only": "from inner", "shared": "from inner"})

	discover := func(t *testing.T, ancestorLayers bool, maxDepth int, globalRoot string) []string {
		t.Helper()
		mgr := newLoaderLayeredDiscoveryManager(t, runtimeconfig.RuntimeSkillDiscoveryModeAgentsMD, []string{inner}, ancestorLayers, maxDepth, globalRoot)
		defer func() { _ = mgr.Close() }()
		l := NewWithRuntimeManager(nil, mgr)
		specs, err := l.Discover(context.Background(), inner)
		if err != nil {
			t.Fatalf("Discover failed: %v", err)
		}
		names := make([]string, 0, len(specs))
		descriptions := map[string]string{}
		for _, spec := range specs {
			names = append(names, spec.Name)
			descriptions[spec.Name] = spec.Description
		}
		if names[len(names)-1] != "shared" || descriptions["shared"] != "from inner" {
			t.Fatalf("specific layer must win shared skill: names=%v descriptions=%v", names, descriptions)
		}
		return names
	}

	t.Run("global_ancestors_and_current", func(t *testing.T) {
		names := discover(t, true, 2, globalDir)
		want := "base-only,global-only,inner-only,outer-only,shared"
		if got := strings.Join(names, ","); got != want {
			t.Fatalf("layered names = %q, want %q", got, want)
		}
	})

	t.Run("layer_depth_budget", func(t *testing.T) {
		names := discover(t, true, 1, globalDir)
		for _, name := range names {
			if name == "base-only" {
				t.Fatalf("max_layer_depth=1 must exclude the second ancestor layer: %v", names)
			}
		}
	})

	t.Run("disabled_keeps_legacy_single_root", func(t *testing.T) {
		mgr := newLoaderLayeredDiscoveryManager(t, runtimeconfig.RuntimeSkillDiscoveryModeAgentsMD, []string{inner}, false, 2, globalDir)
		defer func() { _ = mgr.Close() }()
		l := NewWithRuntimeManager(nil, mgr)
		specs, err := l.Discover(context.Background(), inner)
		if err != nil {
			t.Fatalf("Discover failed: %v", err)
		}
		if len(specs) != 2 {
			t.Fatalf("legacy discovery specs = %#v, want only current root", specs)
		}
	})

	t.Run("global_root_must_be_readable", func(t *testing.T) {
		missing := filepath.Join(base, "missing-global")
		mgr := newLoaderLayeredDiscoveryManager(t, runtimeconfig.RuntimeSkillDiscoveryModeAgentsMD, []string{inner}, true, 2, missing)
		defer func() { _ = mgr.Close() }()
		l := NewWithRuntimeManager(nil, mgr)
		_, err := l.Discover(context.Background(), inner)
		if err == nil || !strings.Contains(err.Error(), "runtime.skill.discovery.global_root") {
			t.Fatalf("expected global_root error, got %v", err)
		}
	})
}

func newLoaderLayeredDiscoveryManager(t testing.TB, mode string, roots []string, ancestorLayers bool, maxDepth int, globalRoot string) *runtimeconfig.Manager {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "runtime-layered-discovery.yaml")
	rootLines := make([]string, 0, len(roots))
	for _, item := range roots {
		rootLines = append(rootLines, "        - "+filepath.ToSlash(strings.TrimSpace(item)))
	}
	cfg := `
runtime:
  skill:
    discovery:
      mode: ` + strings.TrimSpace(mode) + `
      ancestor_layers: ` + boolText(ancestorLayers) + `
      max_layer_depth: ` + intText(maxDepth) + `
      global_root: ` + filepath.ToSlash(strings.TrimSpace(globalRoot)) + `
      roots:
` + strings.Join(rootLines, "\n")
	if err := os.WriteFile(cfgPath, []byte(strings.TrimSpace(cfg)), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	mgr, err := runtimeconfig.NewManager(runtimeconfig.ManagerOptions{FilePath: cfgPath, EnvPrefix: "BAYMAX"})
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	return mgr
}

func boolText(value bool) string {
	if value {
		return "true"
	}
	return "false"
}

func intText(value int) string {
	return strconv.Itoa(value)
}
