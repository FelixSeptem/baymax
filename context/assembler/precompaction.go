package assembler

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/FelixSeptem/baymax/core/types"
	runtimeconfig "github.com/FelixSeptem/baymax/runtime/config"
)

const (
	toolResultRefMarker      = "[tool_result_ref"
	toolResultElidedMarker   = "[tool_result_elided"
	toolResultShapeDigestLen = 12
)

type preCompactionStats struct {
	Enabled            bool
	ToolResultBudgeted int
	ReadTimeProjected  int
	OriginalRunes      int
	RetainedRunes      int
	SavedRunes         int
}

// applyPreCompactionShapers applies the opt-in tool-result budget and read-time
// projection before pressure compaction. It never mutates the caller's slice.
func applyPreCompactionShapers(
	messages []types.Message,
	cfg runtimeconfig.ContextAssemblerPreCompactionConfig,
	protection runtimeconfig.ContextAssemblerCA3ProtectionConfig,
) ([]types.Message, preCompactionStats) {
	stats := preCompactionStats{Enabled: cfg.Enabled}
	if !cfg.Enabled || len(messages) == 0 {
		return messages, stats
	}

	out := append([]types.Message(nil), messages...)
	original := make([]string, len(out))
	for i := range out {
		original[i] = out[i].Content
		stats.OriginalRunes += len([]rune(out[i].Content))
	}

	for i := range out {
		if !isToolResultMessage(out[i]) || isProtectedToolResult(out[i], protection) {
			continue
		}
		if isShapedToolResult(out[i].Content) {
			continue
		}
		if len([]rune(original[i])) <= cfg.ToolResultMaxRunes {
			continue
		}
		replacement := buildToolResultBudgetPlaceholder(original[i], cfg.ToolResultHeadRunes)
		if len([]rune(replacement)) >= len([]rune(original[i])) {
			continue
		}
		out[i].Content = replacement
		stats.ToolResultBudgeted++
	}

	if cfg.KeepRecentToolResults >= 0 {
		positions := make([]int, 0, len(out))
		for i := range out {
			if isToolResultMessage(out[i]) {
				positions = append(positions, i)
			}
		}
		excess := len(positions) - cfg.KeepRecentToolResults
		for k := 0; k < excess; k++ {
			i := positions[k]
			if isProtectedToolResult(out[i], protection) || isShapedToolResult(out[i].Content) {
				continue
			}
			replacement := buildToolResultElidedPlaceholder(original[i])
			if len([]rune(replacement)) >= len([]rune(original[i])) {
				continue
			}
			out[i].Content = replacement
			stats.ReadTimeProjected++
		}
	}

	for i := range out {
		stats.RetainedRunes += len([]rune(out[i].Content))
	}
	if stats.OriginalRunes > stats.RetainedRunes {
		stats.SavedRunes = stats.OriginalRunes - stats.RetainedRunes
	}
	return out, stats
}

func isProtectedToolResult(msg types.Message, protection runtimeconfig.ContextAssemblerCA3ProtectionConfig) bool {
	if strings.EqualFold(strings.TrimSpace(msg.Role), "system") {
		return true
	}
	return isProtectedMessage(msg.Content, protection)
}

func isShapedToolResult(content string) bool {
	trimmed := strings.TrimSpace(content)
	return strings.HasPrefix(trimmed, toolResultRefMarker) || strings.HasPrefix(trimmed, toolResultElidedMarker)
}

func buildToolResultBudgetPlaceholder(content string, headRunes int) string {
	if headRunes < 0 {
		headRunes = 0
	}
	runes := []rune(content)
	head := string(runes)
	if headRunes < len(runes) {
		head = string(runes[:headRunes])
	}
	return fmt.Sprintf(
		"%s digest=%s chars=%d]\n%s\n...[truncated]",
		toolResultRefMarker,
		toolResultDigest(content),
		len(runes),
		head,
	)
}

func buildToolResultElidedPlaceholder(content string) string {
	return fmt.Sprintf(
		"%s digest=%s chars=%d]",
		toolResultElidedMarker,
		toolResultDigest(content),
		len([]rune(content)),
	)
}

func toolResultDigest(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])[:toolResultShapeDigestLen]
}
