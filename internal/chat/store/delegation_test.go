package store

import (
	"testing"

	"github.com/coollabsio/jean/internal/chat/model"
	"github.com/coollabsio/jean/internal/core"
)

func TestPlanAsAnswerKeepsThePlanTextAndOtherTools(t *testing.T) {
	read := model.ToolCall{ID: "r", Name: "Read", Input: toValue(map[string]any{})}
	plan := model.ToolCall{ID: "p", Name: "ExitPlanMode", Input: toValue(map[string]any{"plan": "It is 90 s."})}
	msg := model.ChatMessage{
		Content:       "I looked.",
		ToolCalls:     []model.ToolCall{read, plan},
		ContentBlocks: []model.ContentBlock{model.TextBlock("I looked."), model.ToolUseBlock("r"), model.ToolUseBlock("p")},
	}
	cached := msg.ContentBlocks
	PlanAsAnswer(&msg)
	if len(msg.ToolCalls) != 1 || msg.ToolCalls[0].ID != "r" || msg.Content != "I looked.\n\nIt is 90 s." {
		t.Errorf("message %+v", msg)
	}
	if last := msg.ContentBlocks[len(msg.ContentBlocks)-1]; last.Type != model.BlockText || last.Text != "It is 90 s." {
		t.Errorf("last block %+v", last)
	}
	if cached[2].Type != model.BlockToolUse {
		t.Error("the cached blocks changed")
	}
}

func TestPlanIsAnswerKeepsPlansThatTheUserAskedFor(t *testing.T) {
	run := &model.RunEntry{ExecutionMode: core.Ptr("plan"), AssistantMessageID: core.Ptr("a")}
	child := func(link model.SessionDelegation, pending *string, approved ...string) *model.SessionMetadata {
		return &model.SessionMetadata{DelegatedBy: &link, PendingPlanMessageID: pending, ApprovedPlanMessageIDs: approved}
	}
	readOnly := model.SessionDelegation{ReadOnly: true}
	for name, c := range map[string]struct {
		m    *model.SessionMetadata
		want bool
	}{
		"normal session":     {&model.SessionMetadata{}, false},
		"side question":      {child(model.SessionDelegation{SideQuestion: true}, nil), true},
		"read-only child":    {child(readOnly, nil), true},
		"waits for the user": {child(readOnly, core.Ptr("a")), false},
		"approved":           {child(readOnly, nil, "a"), false},
		"editing child":      {child(model.SessionDelegation{}, nil), false},
	} {
		if got := planIsAnswer(c.m, run); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
