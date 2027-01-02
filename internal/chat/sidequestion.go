package chat

import (
	"strings"

	"github.com/coollabsio/jean/internal/chat/model"
	"github.com/coollabsio/jean/internal/chat/store"
	"github.com/coollabsio/jean/internal/core"
)

const (
	sideQuestionOpenTag  = "<jean_side_question>"
	sideQuestionCloseTag = "</jean_side_question>"
)

// withSideQuestionContext prepends the history of the session that a side
// question is about, in a hidden block. It is Jean's own history, so it works
// on every backend and also while that session runs. Each new conversation of
// the backend needs it, not only the first turn.
func withSideQuestionContext(rt *core.Runtime, metadata *model.SessionMetadata, message string) string {
	if metadata == nil || metadata.DelegatedBy == nil || !metadata.DelegatedBy.SideQuestion {
		return message
	}
	originID := metadata.DelegatedBy.OriginSessionID
	origin, err := store.LoadMetadata(rt, originID)
	if err != nil || origin == nil {
		return message
	}
	history := "The main session has no messages yet."
	if text := strings.TrimSpace(buildHandoffHistoryText(rt, originID, origin)); text != "" {
		history = "<main_session_history>\n" + text + "\n</main_session_history>\n\nThis history has only the latest messages, without tool output."
	}
	return sideQuestionOpenTag + "\n" +
		"The user asks a side question about another session, the main session. The main session continues its own work in the same worktree and does not see this conversation.\n" +
		"Answer the question directly and briefly. Do not continue the task of the main session, do not change files, and do not write an implementation plan, unless the user asks for it here.\n\n" +
		history + "\n\n" +
		"Main session ID: " + originID + "\n" +
		"When you need more, or its newest state, read it with the Jean MCP tool read_session_messages and this sessionId. For tool inputs and outputs, set detail to \"full\" and limit to 1 or 2.\n" +
		sideQuestionCloseTag + "\n\n" + message
}
