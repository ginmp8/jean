package chat

import (
	"context"
	"strings"
	"testing"

	"github.com/coollabsio/jean/internal/chat/backend"
	"github.com/coollabsio/jean/internal/chat/model"
	"github.com/coollabsio/jean/internal/chat/sessions"
	"github.com/coollabsio/jean/internal/chat/store"
	"github.com/coollabsio/jean/internal/core"
)

func TestSideQuestionKnowsTheMainSessionAndStaysIndependent(t *testing.T) {
	h := newSendHarness(t)
	main := h.createSession("codex")
	setFakeRun(t, model.BackendCodex, func(context.Context, *core.Runtime, *backend.TurnRequest) (*backend.TurnResult, error) {
		return &backend.TurnResult{Content: "ok", ResumeID: "main-thread"}, nil
	})
	if _, err := h.send(main.ID, "rename the lease table", nil); err != nil {
		t.Fatal(err)
	}
	if err := mutateSession(h.rt, "wt-1", main.ID, func(s *model.Session) { s.SelectedModel = core.Ptr("gpt-side") }); err != nil {
		t.Fatal(err)
	}

	side, err := sessions.CreateSession(context.Background(), h.rt, sessions.CreateSessionArgs{
		WorktreeID: "wt-1", WorktreePath: h.wtPath, SourceSessionID: &main.ID})
	if err != nil {
		t.Fatal(err)
	}
	if side.Backend != model.BackendCodex || deref(side.SelectedModel) != "gpt-side" || deref(side.SelectedExecutionMode) != "plan" {
		t.Errorf("settings: %s %v %v", side.Backend, debugOpt(side.SelectedModel), debugOpt(side.SelectedExecutionMode))
	}
	if side.DelegatedBy == nil || side.DelegatedBy.OriginSessionID != main.ID || !side.DelegatedBy.SideQuestion {
		t.Fatalf("link %+v", side.DelegatedBy)
	}

	var prompts []string
	setFakeRun(t, model.BackendCodex, func(_ context.Context, _ *core.Runtime, req *backend.TurnRequest) (*backend.TurnResult, error) {
		prompts = append(prompts, req.Message)
		return &backend.TurnResult{Content: "Because.", ResumeID: "side-thread"}, nil
	})
	for _, question := range []string{"why?", "sure?"} {
		if _, err := h.send(side.ID, question, nil); err != nil {
			t.Fatal(err)
		}
	}
	if !strings.HasPrefix(prompts[0], sideQuestionOpenTag) || !strings.HasSuffix(prompts[0], "\n\nwhy?") ||
		!strings.Contains(prompts[0], "User: rename the lease table") || !strings.Contains(prompts[0], "Main session ID: "+main.ID) {
		t.Errorf("first prompt:\n%s", prompts[0])
	}
	if prompts[1] != "sure?" {
		t.Errorf("a resumed conversation got the history again:\n%s", prompts[1])
	}
	if run := h.runs(side.ID)[0]; run.UserMessage != "why?" {
		t.Errorf("visible message %q", run.UserMessage)
	}

	loaded, err := store.LoadSessionMessagesWindow(h.rt, side.ID, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range loaded.Messages {
		if len(msg.ToolCalls) > 0 {
			t.Errorf("the history asks for an approval: %+v", msg.ToolCalls)
		}
	}

	// The plan-mode answer is the result, the main session hears nothing, and
	// the user sees that the answer is there.
	if saved := h.session(side.ID); saved.WaitingForInput {
		t.Error("the answer waits for plan approval")
	}
	metadata, err := store.LoadMetadata(h.rt, side.ID)
	if err != nil {
		t.Fatal(err)
	}
	if metadata.DelegatedBy.Armed || metadata.DelegatedBy.Outcome != nil {
		t.Errorf("link reports to the main session: %+v", metadata.DelegatedBy)
	}
	if !metadata.ToUnreadSummary().HasUnreadActivity {
		t.Error("the answer does not count as unread activity")
	}
}

func TestSideQuestionNeedsASessionOfTheSameWorktree(t *testing.T) {
	h := newSendHarness(t)
	main := h.createSession("")
	for name, args := range map[string]sessions.CreateSessionArgs{
		"other worktree": {WorktreeID: "wt-2", WorktreePath: h.wtPath, SourceSessionID: &main.ID},
		"unknown":        {WorktreeID: "wt-1", WorktreePath: h.wtPath, SourceSessionID: core.Ptr("nope")},
	} {
		if _, err := sessions.CreateSession(context.Background(), h.rt, args); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
