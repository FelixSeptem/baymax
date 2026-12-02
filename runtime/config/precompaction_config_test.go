package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPreCompactionDefaults(t *testing.T) {
	cfg, err := Load(LoadOptions{EnvPrefix: "BAYMAX"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := cfg.ContextAssembler.PreCompaction
	if got.Enabled {
		t.Fatalf("pre_compaction must default to disabled")
	}
	if got.ToolResultMaxRunes != 8000 || got.ToolResultHeadRunes != 800 || got.KeepRecentToolResults != 6 {
		t.Fatalf("unexpected defaults: %#v", got)
	}
}

func TestPreCompactionEnvOverride(t *testing.T) {
	t.Setenv("BAYMAX_CONTEXT_ASSEMBLER_PRE_COMPACTION_ENABLED", "true")
	t.Setenv("BAYMAX_CONTEXT_ASSEMBLER_PRE_COMPACTION_TOOL_RESULT_MAX_RUNES", "4096")
	t.Setenv("BAYMAX_CONTEXT_ASSEMBLER_PRE_COMPACTION_TOOL_RESULT_HEAD_RUNES", "256")
	t.Setenv("BAYMAX_CONTEXT_ASSEMBLER_PRE_COMPACTION_KEEP_RECENT_TOOL_RESULTS", "3")

	cfg, err := Load(LoadOptions{EnvPrefix: "BAYMAX"})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	got := cfg.ContextAssembler.PreCompaction
	if !got.Enabled || got.ToolResultMaxRunes != 4096 || got.ToolResultHeadRunes != 256 || got.KeepRecentToolResults != 3 {
		t.Fatalf("env override not applied: %#v", got)
	}
}

func TestPreCompactionInvalidConfigFailsFast(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	body := []byte(`context_assembler:
  pre_compaction:
    enabled: true
    tool_result_max_runes: 100
    tool_result_head_runes: 100
`)
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	_, err := Load(LoadOptions{FilePath: path, EnvPrefix: "BAYMAX"})
	if err == nil || !strings.Contains(err.Error(), "pre_compaction.tool_result_head_runes") {
		t.Fatalf("expected head runes validation error, got %v", err)
	}
}
