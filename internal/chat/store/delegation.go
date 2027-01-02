package store

import (
	"slices"
	"strings"

	"github.com/coollabsio/jean/internal/chat/model"
	"github.com/coollabsio/jean/internal/core"
)

// IsReadOnlyChild reports whether the session's current run answers a lead
// that asked for read-only work, or a side question of the user. Its plan-mode
// reply is the answer, not a plan to approve.
func IsReadOnlyChild(rt *core.Runtime, sessionID string) bool {
	m, err := LoadMetadata(rt, sessionID)
	if err != nil || m == nil || m.DelegatedBy == nil {
		return false
	}
	return m.DelegatedBy.SideQuestion || (m.DelegatedBy.Armed && m.DelegatedBy.ReadOnly)
}

// planIsAnswer reports whether the plan of a run is its answer, and never
// waited for the approval of the user.
func planIsAnswer(m *model.SessionMetadata, run *model.RunEntry) bool {
	link := m.DelegatedBy
	if link == nil || run.ExecutionMode == nil || *run.ExecutionMode != "plan" {
		return false
	}
	if link.SideQuestion {
		return true
	}
	// The user can also ask a read-only child for a plan.
	id := run.AssistantMessageID
	return link.ReadOnly && id != nil && !slices.Contains(m.ApprovedPlanMessageIDs, *id) &&
		(m.PendingPlanMessageID == nil || *m.PendingPlanMessageID != *id)
}

// PlanAsAnswer replaces the plan tool calls of msg with their text, so that
// no client asks for an approval. It does not change the slices it gets: they
// can be in the parsed-run cache.
func PlanAsAnswer(msg *model.ChatMessage) {
	plans := map[string]string{}
	calls := []model.ToolCall{}
	for _, call := range msg.ToolCalls {
		if call.Name != "ExitPlanMode" && call.Name != "CodexPlan" {
			calls = append(calls, call)
			continue
		}
		input, _ := call.Input.Any().(map[string]any)
		plan, _ := input["plan"].(string)
		plans[call.ID] = strings.TrimSpace(plan)
	}
	if len(plans) == 0 {
		return
	}
	msg.ToolCalls = calls
	var shown strings.Builder
	for _, block := range msg.ContentBlocks {
		if block.Type == model.BlockText {
			shown.WriteString(block.Text)
		}
	}
	blocks := []model.ContentBlock{}
	for _, block := range msg.ContentBlocks {
		plan, isPlan := plans[block.ToolCallID]
		if block.Type != model.BlockToolUse || !isPlan {
			blocks = append(blocks, block)
		} else if plan != "" && !strings.Contains(shown.String(), plan) {
			blocks = append(blocks, model.TextBlock(plan))
		}
	}
	msg.ContentBlocks = blocks
	for _, plan := range plans {
		if !strings.Contains(msg.Content, plan) {
			msg.Content = strings.TrimSpace(msg.Content + "\n\n" + plan)
		}
	}
}

// IsStoppedChild reports whether the session was stopped together with its
// lead and nobody started it again.
func IsStoppedChild(rt *core.Runtime, sessionID string) bool {
	m, err := LoadMetadata(rt, sessionID)
	return err == nil && m != nil && m.DelegatedBy != nil && m.DelegatedBy.Stopped
}

// ReleaseStoppedChild records that the user started the session again.
func ReleaseStoppedChild(rt *core.Runtime, sessionID string) error {
	if !IsStoppedChild(rt, sessionID) {
		return nil
	}
	return WithExistingMetadataMut(rt, sessionID, func(m *model.SessionMetadata) {
		if m.DelegatedBy != nil {
			m.DelegatedBy.Stopped = false
		}
	})
}
