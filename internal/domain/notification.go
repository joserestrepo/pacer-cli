package domain

// ReminderKind is a kind of check-in reminder. The store keeps one row per
// day and kind, so the yesterday prompt never uses up today's start prompt.
type ReminderKind int

// Reminder kinds. The store saves them as TEXT ('start', 'end',
// 'yesterday_end').
const (
	ReminderStart        ReminderKind = iota + 1 // the start check-in of today
	ReminderEnd                                  // the end check-in of today
	ReminderYesterdayEnd                         // the missing end check-in of yesterday
)

// NotificationKind is what a Notification is about.
type NotificationKind int

// Notification kinds.
const (
	NotifyAlert        NotificationKind = iota + 1 // an alert; Alert is set
	PromptStart                                    // asks for today's start check-in; Prompt is set
	PromptEnd                                      // asks for today's end check-in; Prompt is set
	PromptYesterdayEnd                             // asks for yesterday's end check-in; Prompt is set
)

// CheckinPrompt is the data of a check-in question. Its moment follows from
// the notification Kind.
type CheckinPrompt struct {
	// Day is the pacer day the question is about.
	Day Day
}

// Notification is a desktop notification as data only. The dbus adapter
// renders its title, body and buttons with the Translator.
type Notification struct {
	// Kind is what the notification is about.
	Kind NotificationKind
	// Prompt is set for the check-in kinds, nil otherwise.
	Prompt *CheckinPrompt
	// Alert is set for NotifyAlert, nil otherwise.
	Alert *Alert
	// Explain asks the adapter to add the check-in explanation; the
	// application sets it on the first reminder of each kind.
	Explain bool
}

// NotificationClosed reports that the notification server closed a
// notification, whatever the reason: expired, dismissed or closed.
type NotificationClosed struct {
	// ID is the closed notification.
	ID uint32
	// Reason is the freedesktop close reason, from 1 to 4.
	Reason uint32
}
