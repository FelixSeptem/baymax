package assembler

import (
	"strings"
	"testing"

	"github.com/FelixSeptem/baymax/core/types"
	runtimeconfig "github.com/FelixSeptem/baymax/runtime/config"
)

func preCompactionTestConfig() runtimeconfig.ContextAssemblerPreCompactionConfig {
	return runtimeconfig.ContextAssemblerPreCompactionConfig{
		Enabled:               true,
		ToolResultMaxRunes:    32,
		ToolResultHeadRunes:   8,
		KeepRecentToolResults: 2,
	}
}

func TestPreCompactionDisabledLeavesMessagesUnchanged(t *testing.T) {
	messages := []types.Message{
		{Role: "system", Content: "system"},
		{Role: "tool", Content: strings.Repeat("x", 128)},
		{Role: "user", Content: "hello"},
	}
	cfg := preCompactionTestConfig()
	cfg.Enabled = false

	got, stats := applyPreCompactionShapers(messages, cfg, runtimeconfig.ContextAssemblerCA3ProtectionConfig{})
	if stats.Enabled || stats.ToolResultBudgeted != 0 || stats.ReadTimeProjected != 0 || stats.SavedRunes != 0 {
		t.Fatalf("unexpected stats when disabled: %#v", stats)
	}
	for i := range messages {
		if got[i] != messages[i] {
			t.Fatalf("message %d changed when disabled: %#v != %#v", i, got[i], messages[i])
		}
	}
}

func TestPreCompactionBudgetsOversizedToolResult(t *testing.T) {
	long := strings.Repeat("a", 200)
	messages := []types.Message{
		{Role: "system", Content: "system"},
		{Role: "tool", Content: long},
		{Role: "assistant", Content: "done"},
	}
	cfg := preCompactionTestConfig()

	got, stats := applyPreCompactionShapers(messages, cfg, runtimeconfig.ContextAssemblerCA3ProtectionConfig{})
	if stats.ToolResultBudgeted != 1 {
		t.Fatalf("budgeted = %d, want 1", stats.ToolResultBudgeted)
	}
	if stats.SavedRunes <= 0 || stats.RetainedRunes >= stats.OriginalRunes {
		t.Fatalf("unexpected rune stats: %#v", stats)
	}
	if got[0].Content != "system" || got[2].Content != "done" {
		t.Fatalf("non-tool messages must be unchanged")
	}
	content := got[1].Content
	if !strings.HasPrefix(content, toolResultRefMarker) {
		t.Fatalf("tool content not replaced: %q", content)
	}
	if !strings.Contains(content, "digest="+toolResultDigest(long)) {
		t.Fatalf("digest missing: %q", content)
	}
	if !strings.Contains(content, "chars=200") {
		t.Fatalf("original chars missing: %q", content)
	}
	if messages[1].Content != long {
		t.Fatalf("input message was mutated")
	}
}

func TestPreCompactionSkipsSystemAndProtectedMessages(t *testing.T) {
	protected := "critical " + strings.Repeat("p", 200)
	messages := []types.Message{
		{Role: "system", Content: strings.Repeat("s", 200)},
		{Role: "tool", Content: protected},
	}
	cfg := preCompactionTestConfig()
	protection := runtimeconfig.ContextAssemblerCA3ProtectionConfig{CriticalKeywords: []string{"critical"}}

	got, stats := applyPreCompactionShapers(messages, cfg, protection)
	if stats.ToolResultBudgeted != 0 || stats.ReadTimeProjected != 0 {
		t.Fatalf("protected messages must not be shaped: %#v", stats)
	}
	if got[0].Content != messages[0].Content || got[1].Content != messages[1].Content {
		t.Fatalf("protected/system content changed")
	}
}

func TestPreCompactionProjectsOlderToolResults(t *testing.T) {
	messages := []types.Message{
		{Role: "tool", Content: strings.Repeat("first-", 20)},
		{Role: "assistant", Content: "a1"},
		{Role: "tool", Content: strings.Repeat("second-", 20)},
		{Role: "assistant", Content: "a2"},
		{Role: "tool", Content: strings.Repeat("third-", 20)},
	}
	cfg := preCompactionTestConfig()
	cfg.ToolResultMaxRunes = 1000
	cfg.KeepRecentToolResults = 1

	got, stats := applyPreCompactionShapers(messages, cfg, runtimeconfig.ContextAssemblerCA3ProtectionConfig{})
	if stats.ReadTimeProjected != 2 || stats.ToolResultBudgeted != 0 {
		t.Fatalf("unexpected stats: %#v", stats)
	}
	if !strings.HasPrefix(got[0].Content, toolResultElidedMarker) {
		t.Fatalf("first tool result not projected: %q", got[0].Content)
	}
	if !strings.HasPrefix(got[2].Content, toolResultElidedMarker) {
		t.Fatalf("second tool result not projected: %q", got[2].Content)
	}
	if got[4].Content != strings.Repeat("third-", 20) {
		t.Fatalf("latest tool result changed: %q", got[4].Content)
	}
	if got[1].Content != "a1" || got[3].Content != "a2" {
		t.Fatalf("assistant messages must be unchanged")
	}
}

func TestPreCompactionIsIdempotent(t *testing.T) {
	messages := []types.Message{
		{Role: "tool", Content: strings.Repeat("x", 200)},
		{Role: "tool", Content: strings.Repeat("y", 200)},
		{Role: "tool", Content: strings.Repeat("z", 200)},
	}
	cfg := preCompactionTestConfig()

	first, firstStats := applyPreCompactionShapers(messages, cfg, runtimeconfig.ContextAssemblerCA3ProtectionConfig{})
	second, secondStats := applyPreCompactionShapers(first, cfg, runtimeconfig.ContextAssemblerCA3ProtectionConfig{})
	if firstStats.ToolResultBudgeted+firstStats.ReadTimeProjected == 0 {
		t.Fatalf("first pass did not shape anything: %#v", firstStats)
	}
	if secondStats.ToolResultBudgeted != 0 || secondStats.ReadTimeProjected != 0 || secondStats.SavedRunes != 0 {
		t.Fatalf("second pass changed already-shaped content: %#v", secondStats)
	}
	for i := range first {
		if first[i] != second[i] {
			t.Fatalf("message %d changed on second pass", i)
		}
	}
}

func TestPreCompactionIgnoresNonToolMessages(t *testing.T) {
	long := strings.Repeat("u", 200)
	messages := []types.Message{
		{Role: "user", Content: long},
		{Role: "assistant", Content: long},
	}
	cfg := preCompactionTestConfig()

	got, stats := applyPreCompactionShapers(messages, cfg, runtimeconfig.ContextAssemblerCA3ProtectionConfig{})
	if stats.ToolResultBudgeted != 0 || stats.ReadTimeProjected != 0 {
		t.Fatalf("non-tool messages must not be shaped: %#v", stats)
	}
	if got[0].Content != long || got[1].Content != long {
		t.Fatalf("non-tool content changed")
	}
}
