package domain

import "time"

// Moment is which of the two daily check-ins an answer belongs to.
type Moment int

// Check-in moments. The store saves them as TEXT ('end', 'start'), never as
// these numbers, so reordering the constants cannot corrupt data.
const (
	MomentEnd   Moment = iota // zero value: "pacer checkin N" without flags is the end check-in
	MomentStart               // how fresh the person feels when the day starts
)

// The check-in scale: 1 is fresh, 5 is drained. Higher means more tired.
const (
	MinValue = 1
	MaxValue = 5
)

// Anchor names one value of the scale. Its label lives in the i18n catalog,
// so the domain holds only the id, which equals the value it names.
type Anchor int

// Scale anchors, from MinValue to MaxValue.
const (
	AnchorFresh   Anchor = iota + 1 // 1
	AnchorGood                      // 2
	AnchorOkay                      // 3
	AnchorTired                     // 4
	AnchorDrained                   // 5
)

// CheckinSource is how a check-in was recorded.
type CheckinSource string

// Check-in sources. They are persisted, so the codes must never change.
const (
	SourceCLI          CheckinSource = "cli"          // `pacer checkin N`
	SourceNotification CheckinSource = "notification" // a notification button
)

// Checkin is one answer to the fatigue question.
type Checkin struct {
	// Day is the pacer day the answer is about.
	Day Day
	// Moment is whether it is the start or the end check-in of Day.
	Moment Moment
	// Value is the answer, from MinValue to MaxValue.
	Value int
	// Lang is the language the question was asked in.
	Lang Lang
	// At is when the answer was recorded.
	At time.Time
	// Source is how the answer was recorded.
	Source CheckinSource
}

// CheckinAnswer is a press on a check-in notification button, parsed from
// its action key "checkin:<moment>:<day>:<lang>:<N>".
type CheckinAnswer struct {
	// ID is the notification the button belongs to.
	ID uint32
	// Day and Moment say which check-in is answered.
	Day    Day
	Moment Moment
	// Value is the pressed value, from MinValue to MaxValue.
	Value int
	// Lang is the language the notification was shown in.
	Lang Lang
}
