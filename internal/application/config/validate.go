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
	RuleOneOf          Rule = iota // the value must be one of a fixed list
	RuleRange                      // the value is well formed but outside its allowed limits
	RuleTimeFormat                 // the value must be a local time in "HH:MM" form
	RuleAfterDayStart              // the time must be later than general.day_starts_at
	RulePositive                   // the number or duration must be greater than zero
	RuleWithinBaseline             // the day count must not exceed scoring.baseline_days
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
	case RulePositive:
		return fmt.Sprintf("invalid value for %q: must be greater than zero", e.Key)
	case RuleWithinBaseline:
		return fmt.Sprintf("invalid value for %q: must not be greater than scoring.baseline_days", e.Key)
	default:
		return fmt.Sprintf("invalid value for %q", e.Key)
	}
}

// UnknownKeyError reports a setting path that is not in Keys, such as a
// typo in `pacer config set budget.cutof 18:00`.
type UnknownKeyError struct {
	// Key is the path as the user wrote it.
	Key string
}

// Error returns an English message for logs and tests. It is not shown to
// the user.
func (e UnknownKeyError) Error() string {
	return fmt.Sprintf("unknown setting %q", e.Key)
}

// LookupKey returns the Key whose Path is exactly path. The match is case
// sensitive. It returns an UnknownKeyError when no setting has that path.
func LookupKey(path string) (Key, error) {
	i := slices.IndexFunc(Keys, func(k Key) bool { return k.Path == path })
	if i < 0 {
		return Key{}, UnknownKeyError{Key: path}
	}
	return Keys[i], nil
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

// check validates one aspect of a Config. It returns nil when that aspect is
// valid, or a FieldError for the first invalid setting it finds.
type check func(Config) error

// all composes checks into a single check. It runs them in order and stops
// at the first error, so a Config reports one problem at a time.
func all(checks ...check) check {
	return func(c Config) error {
		for _, ch := range checks {
			if err := ch(c); err != nil {
				return err
			}
		}
		return nil
	}
}

// Validate checks that every setting in c has an allowed value. It returns
// nil when c is valid, or a FieldError for the first invalid setting.
func Validate(c Config) error {
	return all(
		validateLanguage,
		validateTimes,
		validatePositives,
		validateBaseline,
	)(c)
}

// validateLanguage checks that general.language is one of the accepted
// values.
func validateLanguage(c Config) error {
	if !slices.Contains(languages, c.General.Language) {
		return FieldError{Key: "general.language", Rule: RuleOneOf}
	}
	return nil
}

// validateTimes checks the local times of the day: general.day_starts_at
// first, then budget.cutoff and checkin.reminder_at, which must come after
// it.
func validateTimes(c Config) error {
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

// validatePositives checks that the settings listed in its table are greater
// than zero. To cover a new setting, add one row.
func validatePositives(c Config) error {
	positives := []struct {
		key   string
		value int64 // time.Duration is an int64 count of nanoseconds
	}{
		{"budget.active_hours", int64(c.Budget.ActiveHours)},
		{"budget.max_parallel", int64(c.Budget.MaxParallel)},
		{"alerts.cooldown", int64(c.Alerts.Cooldown)},
		{"ingest.poll_interval", int64(c.Ingest.PollInterval)},
		{"ingest.idle_gap", int64(c.Ingest.IdleGap)},
		{"scoring.evaluate_every", int64(c.Scoring.EvaluateEvery)},
		{"scoring.baseline_days", int64(c.Scoring.BaselineDays)},
		{"validation.min_pairs", int64(c.Validation.MinPairs)},
	}
	for _, p := range positives {
		if p.value <= 0 {
			return FieldError{Key: p.key, Rule: RulePositive}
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

// validateBaseline checks that scoring.min_baseline_days fits inside the
// baseline window of scoring.baseline_days: the window cannot hold more
// active days than it has days.
func validateBaseline(c Config) error {
	if c.Scoring.MinBaselineDays > c.Scoring.BaselineDays {
		return FieldError{Key: "scoring.min_baseline_days", Rule: RuleWithinBaseline}
	}
	return nil
}
