package domain

import "time"

// SessionID identifies one Claude Code session. It is an opaque id copied
// from the logs, never prompt or tool text.
type SessionID string

// EventKind classifies one log line of a Claude Code session.
type EventKind int

// Event kinds. Zero is not a valid kind, so an unset Kind stands out.
const (
	EventHumanPrompt  EventKind = iota + 1 // the person sent a prompt
	EventToolUse                           // the model called a tool
	EventToolResult                        // a tool call returned its result
	EventInterruption                      // the person interrupted the model
	EventAssistant                         // the model answered; carries token counts
)

// Event is the metadata of one log line. By design it has no text field:
// the parser reads the content only to classify the line and drops it.
type Event struct {
	// At is when the line was written, in UTC.
	At time.Time
	// Session is the session the line belongs to.
	Session SessionID
	// IsSubagent is true for lines from a subagent's own log file.
	IsSubagent bool
	// Kind is what the line records.
	Kind EventKind
	// TokensIn and TokensOut are the tokens the request read and wrote;
	// zero for lines that are not model answers.
	TokensIn  int
	TokensOut int
}

// Bucket adds up the Events of one session in a 5-minute window aligned in
// UTC. Buckets are the stored source of truth for every score.
type Bucket struct {
	// Start is when the window begins, in UTC.
	Start time.Time
	// Session is the session the events belong to.
	Session SessionID
	// IsSubagent is true when the events come from a subagent.
	IsSubagent bool
	// HumanPrompts, ToolUses, ToolResults and Interruptions count the
	// events of each kind in the window.
	HumanPrompts  int
	ToolUses      int
	ToolResults   int
	Interruptions int
	// TokensIn and TokensOut add up the tokens of the window's answers.
	TokensIn  int
	TokensOut int
}
