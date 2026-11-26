package config

import (
	"fmt"
	"slices"
	"time"
)

// Rule identifies which validation rule a setting broke. The CLI uses it to
// pick the message shown to the user in their language.
type Rule int

// Validation rules.
const (
	RuleOneOf         Rule = iota // the value must be one of a fixed list
	RuleRange                     // the value is well formed but outside its allowed limits
	RuleTimeFormat                // the value must be a local time in "HH:MM" form
	RuleAfterDayStart             // the time must be later than general.day_starts_at
)

// FieldError reports that one setting has an invalid value. It carries data
// instead of user-facing text, so the caller can translate it.
type FieldError struct {
	// Key is the path of the invalid setting, e.g. "general.language".
	Key string
	// Rule is the rule the value broke.
	Rule Rule
}

// Error returns an English message for logs and tests. It is not shown to
// the user.
func (e FieldError) Error() string {
	switch e.Rule {
	case RuleOneOf:
		return fmt.Sprintf("invalid value for %q: must be one of the allowed values", e.Key)
	case RuleRange:
		return fmt.Sprintf("invalid value for %q: out of the allowed range", e.Key)
	case RuleTimeFormat:
		return fmt.Sprintf("invalid value for %q: must be a time in HH:MM format", e.Key)
	case RuleAfterDayStart:
		return fmt.Sprintf("invalid value for %q: must be later than general.day_starts_at", e.Key)
	default:
		return fmt.Sprintf("invalid value for %q", e.Key)
	}
}

// languages lists the accepted values of general.language. The match is
// exact: "ES" is rejected.
var languages = []string{
	"auto",
	"en",
	"es",
}

// latestDayStart is the latest allowed general.day_starts_at, in minutes after
// midnight (12:00). A later start would make the morning count as the
// previous day.
const latestDayStart = 12 * 60

// Validate checks that every setting in c has an allowed value. It returns
// nil when c is valid, or a FieldError for the first invalid setting.
func Validate(c Config) error {
	isValid := slices.Contains(languages, c.General.Language)
	if !isValid {
		return FieldError{Key: "general.language", Rule: RuleOneOf}
	}

	startMinutes, ok := minutesAfterMidnight(c.General.DayStartsAt)
	if !ok {
		return FieldError{Key: "general.day_starts_at", Rule: RuleTimeFormat}
	}
	if startMinutes > latestDayStart {
		return FieldError{Key: "general.day_starts_at", Rule: RuleRange}
	}

	if err := validateAfterDayStart("budget.cutoff", c.Budget.Cutoff, startMinutes); err != nil {
		return err
	}
	// An empty reminder_at means "use the budget cutoff", which was just checked.
	if c.Checkin.ReminderAt != "" {
		if err := validateAfterDayStart("checkin.reminder_at", c.Checkin.ReminderAt, startMinutes); err != nil {
			return err
		}
	}
	return nil
}

// validateAfterDayStart checks that value is an "HH:MM" time strictly later
// than the day start, given in minutes after midnight. key names the setting
// in the returned FieldError.
func validateAfterDayStart(key, value string, startMinutes int) error {
	minutes, ok := minutesAfterMidnight(value)
	if !ok {
		return FieldError{Key: key, Rule: RuleTimeFormat}
	}
	if minutes <= startMinutes {
		return FieldError{Key: key, Rule: RuleAfterDayStart}
	}
	return nil
}

// minutesAfterMidnight parses an "HH:MM" local time and returns it as minutes
// after midnight, so times compare as numbers instead of strings. ok is false
// when hhmm is not a valid time. A one-digit hour such as "4:00" is accepted.
func minutesAfterMidnight(hhmm string) (minutes int, ok bool) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return 0, false
	}
	return t.Hour()*60 + t.Minute(), true
}
