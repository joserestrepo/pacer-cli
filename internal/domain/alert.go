package domain

import "time"

// AlertReason is the rule that raised an alert. The cooldown applies per
// reason, and its message lives in the i18n catalog.
type AlertReason int

// Alert reasons, one per evaluation rule.
const (
	ReasonHours    AlertReason = iota + 1 // active hours over budget.active_hours
	ReasonParallel                        // more sessions than budget.max_parallel
	ReasonLate                            // work after budget.cutoff
	ReasonFocus                           // too few focus blocks
	ReasonScore                           // the day's score over alerts.score_threshold
)

// Delivery is what happened to an alert's notification.
type Delivery int

// Delivery results.
const (
	Delivered  Delivery = iota + 1 // the notification was shown
	Failed                         // sending the notification failed
	Suppressed                     // not sent: same reason within the cooldown, or alerts disabled
)

// Alert is one alert decision, stored even when it was not shown, so alert
// precision can be measured.
type Alert struct {
	// At is when the alert was decided.
	At time.Time
	// Reason is the rule that raised it.
	Reason AlertReason
	// Score is the day's score at that moment.
	Score float64
	// Delivery is what happened to its notification.
	Delivery Delivery
}
