package textmsg

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// TEMP globals used in other packages
var (
	Msgs TextMsgs
	MsgIdA, MsgIdB, MsgIdC MsgId
)

type MsgId int

// Extensively used by textbox, but not owned by it. Owner should be room, since different rooms will have different messages
// NOTE: Maybe have setters/getters instead of accessing fields directly?
type TextMsgs struct {
	Msgs []string
	NextMsg []MsgId // negative value indicates the textbox should close and control should return to the player
	Len MsgId // differs from len(msgs) because this gets reset every room, but the slice space is pooled
	MaxLen MsgId // equivalent to len() on one of the arrays; they should be the same
}

func (m *TextMsgs) AddMessage(msg string, isLastMsg bool) MsgId {
	index := m.Len
	var nextMsg MsgId
	if !isLastMsg {
		nextMsg = index + 1
	} else {
		nextMsg = -1
	}
	if m.Len < m.MaxLen {
		m.Msgs[index] = msg
		m.NextMsg[index] = nextMsg
	} else {
		m.Msgs = append(m.Msgs, msg)
		m.NextMsg= append(m.NextMsg, nextMsg)
	}
	m.Len++
	m.MaxLen++
	rl.TraceLog(rl.LogDebug, "textmsgs added string: %s", m.Msgs[index])
	return index
}

// Needs to be called upon room exit, perhaps have a destructor function call this internally
func (m *TextMsgs) ClearMessages() {
	m.Len = 0
}
