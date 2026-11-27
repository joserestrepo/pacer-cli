package config

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// The defaults must always be a valid configuration.
func TestValidateDefaults(t *testing.T) {
	if err := Validate(Defaults()); err != nil {
		t.Errorf("Validate(Defaults()) = %v, want nil", err)
	}
}

// Spec: config-management, "Requirement: Language", scenario "Invalid language".
func TestValidateLanguage(t *testing.T) {
	tests := []struct {
		name     string
		language string
		wantErr  bool
	}{
		{"auto", "auto", false},
		{"english", "en", false},
		{"spanish", "es", false},
		{"unsupported language", "fr", true},
		{"uppercase is rejected", "ES", true},
		{"empty is rejected", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Defaults()
			c.General.Language = tt.language

			err := Validate(c)

			if !tt.wantErr {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}

			var fieldErr FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("Validate() = %v, want a FieldError", err)
			}
			if fieldErr.Key != "general.language" {
				t.Errorf("Key = %q, want %q", fieldErr.Key, "general.language")
			}
			if fieldErr.Rule != RuleOneOf {
				t.Errorf("Rule = %v, want RuleOneOf", fieldErr.Rule)
			}
		})
	}
}

// Spec: config-management, day_starts_at must be "HH:MM" between 00:00 and 12:00.
func TestValidateDayStartsAt(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		wantErr  bool
		wantRule Rule
	}{
		{"default", "04:00", false, 0},
		{"midnight is the lower bound", "00:00", false, 0},
		{"noon is the upper bound", "12:00", false, 0},
		{"after noon is out of range", "12:01", true, RuleRange},
		{"afternoon is out of range", "18:00", true, RuleRange},
		{"not HH:MM", "4am", true, RuleTimeFormat},
		{"hour 25 does not exist", "25:00", true, RuleTimeFormat},
		{"empty is rejected", "", true, RuleTimeFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Defaults()
			c.General.DayStartsAt = tt.value

			err := Validate(c)

			if !tt.wantErr {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}

			var fieldErr FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("Validate() = %v, want a FieldError", err)
			}
			if fieldErr.Key != "general.day_starts_at" {
				t.Errorf("Key = %q, want %q", fieldErr.Key, "general.day_starts_at")
			}
			if fieldErr.Rule != tt.wantRule {
				t.Errorf("Rule = %v, want %v", fieldErr.Rule, tt.wantRule)
			}
		})
	}
}

// Spec: config-management, scenario "cutoff and reminder_at after day start".
// Both times must be strictly after day_starts_at; the limit moves with it.
func TestValidateTimesAfterDayStart(t *testing.T) {
	tests := []struct {
		name        string
		dayStartsAt string
		cutoff      string
		reminderAt  string
		wantKey     string // empty means the config is valid
		wantRule    Rule
	}{
		{"defaults", "04:00", "19:00", "", "", 0},
		{"cutoff after day start", "04:00", "04:30", "", "", 0},
		{"cutoff before day start", "04:00", "03:30", "", "budget.cutoff", RuleAfterDayStart},
		{"cutoff equal to day start", "04:00", "04:00", "", "budget.cutoff", RuleAfterDayStart},
		{"limit follows day start", "06:00", "05:00", "", "budget.cutoff", RuleAfterDayStart},
		{"cutoff not HH:MM", "04:00", "7pm", "", "budget.cutoff", RuleTimeFormat},
		{"empty reminder uses the cutoff", "04:00", "19:00", "", "", 0},
		{"reminder after day start", "04:00", "19:00", "04:30", "", 0},
		{"reminder before day start", "04:00", "19:00", "03:30", "checkin.reminder_at", RuleAfterDayStart},
		{"reminder not HH:MM", "04:00", "19:00", "late", "checkin.reminder_at", RuleTimeFormat},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Defaults()
			c.General.DayStartsAt = tt.dayStartsAt
			c.Budget.Cutoff = tt.cutoff
			c.Checkin.ReminderAt = tt.reminderAt

			err := Validate(c)

			if tt.wantKey == "" {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}

			var fieldErr FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("Validate() = %v, want a FieldError", err)
			}
			if fieldErr.Key != tt.wantKey {
				t.Errorf("Key = %q, want %q", fieldErr.Key, tt.wantKey)
			}
			if fieldErr.Rule != tt.wantRule {
				t.Errorf("Rule = %v, want %v", fieldErr.Rule, tt.wantRule)
			}
		})
	}
}

// Spec: config-management, "Table of values" (active_hours=-1 is rejected)
// and design: cooldown and evaluate_every must be positive Go durations.
func TestValidatePositive(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		set     func(c *Config)
		wantErr bool
	}{
		{"one active hour", "budget.active_hours", func(c *Config) { c.Budget.ActiveHours = 1 }, false},
		{"zero active hours", "budget.active_hours", func(c *Config) { c.Budget.ActiveHours = 0 }, true},
		{"negative active hours", "budget.active_hours", func(c *Config) { c.Budget.ActiveHours = -1 }, true},
		{"one second cooldown", "alerts.cooldown", func(c *Config) { c.Alerts.Cooldown = time.Second }, false},
		{"zero cooldown", "alerts.cooldown", func(c *Config) { c.Alerts.Cooldown = 0 }, true},
		{"negative cooldown", "alerts.cooldown", func(c *Config) { c.Alerts.Cooldown = -time.Minute }, true},
		{"one second evaluation", "scoring.evaluate_every", func(c *Config) { c.Scoring.EvaluateEvery = time.Second }, false},
		{"zero evaluation", "scoring.evaluate_every", func(c *Config) { c.Scoring.EvaluateEvery = 0 }, true},
		{"negative evaluation", "scoring.evaluate_every", func(c *Config) { c.Scoring.EvaluateEvery = -time.Second }, true},
		// Task 1.4b: beyond the spec's text, zero makes these settings meaningless.
		{"one second poll", "ingest.poll_interval", func(c *Config) { c.Ingest.PollInterval = time.Second }, false},
		{"zero poll", "ingest.poll_interval", func(c *Config) { c.Ingest.PollInterval = 0 }, true},
		{"negative poll", "ingest.poll_interval", func(c *Config) { c.Ingest.PollInterval = -time.Second }, true},
		{"one second idle gap", "ingest.idle_gap", func(c *Config) { c.Ingest.IdleGap = time.Second }, false},
		{"zero idle gap", "ingest.idle_gap", func(c *Config) { c.Ingest.IdleGap = 0 }, true},
		{"negative idle gap", "ingest.idle_gap", func(c *Config) { c.Ingest.IdleGap = -time.Minute }, true},
		{"one parallel session", "budget.max_parallel", func(c *Config) { c.Budget.MaxParallel = 1 }, false},
		{"zero parallel sessions", "budget.max_parallel", func(c *Config) { c.Budget.MaxParallel = 0 }, true},
		{"negative parallel sessions", "budget.max_parallel", func(c *Config) { c.Budget.MaxParallel = -1 }, true},
		// The minimum must fit in the window too (TestValidateMinBaselineWithinWindow).
		{"one baseline day", "scoring.baseline_days", func(c *Config) { c.Scoring.BaselineDays = 1; c.Scoring.MinBaselineDays = 1 }, false},
		{"zero baseline days", "scoring.baseline_days", func(c *Config) { c.Scoring.BaselineDays = 0 }, true},
		{"negative baseline days", "scoring.baseline_days", func(c *Config) { c.Scoring.BaselineDays = -1 }, true},
		{"one pair", "validation.min_pairs", func(c *Config) { c.Validation.MinPairs = 1 }, false},
		{"zero pairs", "validation.min_pairs", func(c *Config) { c.Validation.MinPairs = 0 }, true},
		{"negative pairs", "validation.min_pairs", func(c *Config) { c.Validation.MinPairs = -1 }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Defaults()
			tt.set(&c)

			err := Validate(c)

			if !tt.wantErr {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}

			var fieldErr FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("Validate() = %v, want a FieldError", err)
			}
			if fieldErr.Key != tt.key {
				t.Errorf("Key = %q, want %q", fieldErr.Key, tt.key)
			}
			if fieldErr.Rule != RulePositive {
				t.Errorf("Rule = %v, want RulePositive", fieldErr.Rule)
			}
		})
	}
}

// The minimum number of active days must fit inside the baseline window:
// asking for 7 active days out of the last 3 can never be met.
func TestValidateMinBaselineWithinWindow(t *testing.T) {
	tests := []struct {
		name    string
		window  int
		minDays int
		wantErr bool
	}{
		{"defaults", 28, 7, false},
		{"minimum equals window", 7, 7, false},
		{"minimum of one", 3, 1, false},
		{"minimum above window", 3, 7, true},
		{"one day above", 7, 8, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Defaults()
			c.Scoring.BaselineDays = tt.window
			c.Scoring.MinBaselineDays = tt.minDays

			err := Validate(c)

			if !tt.wantErr {
				if err != nil {
					t.Errorf("Validate() = %v, want nil", err)
				}
				return
			}

			var fieldErr FieldError
			if !errors.As(err, &fieldErr) {
				t.Fatalf("Validate() = %v, want a FieldError", err)
			}
			if fieldErr.Key != "scoring.min_baseline_days" {
				t.Errorf("Key = %q, want %q", fieldErr.Key, "scoring.min_baseline_days")
			}
			if fieldErr.Rule != RuleWithinBaseline {
				t.Errorf("Rule = %v, want RuleWithinBaseline", fieldErr.Rule)
			}
		})
	}
}

// The message is for logs and tests, so it is in English, names the key and
// explains which rule was broken: each rule has its own message.
func TestFieldErrorMessage(t *testing.T) {
	rules := []Rule{RuleOneOf, RuleTimeFormat, RuleRange, RuleAfterDayStart, RulePositive, RuleWithinBaseline}
	seen := map[string]Rule{}

	for _, rule := range rules {
		msg := FieldError{Key: "general.language", Rule: rule}.Error()

		if !strings.Contains(msg, "general.language") {
			t.Errorf("rule %v: Error() = %q, want it to contain the key", rule, msg)
		}
		if other, dup := seen[msg]; dup {
			t.Errorf("rules %v and %v share the message %q", other, rule, msg)
		}
		seen[msg] = rule
	}
}

// all runs its checks in order and stops at the first error, so later checks
// never see a Config that already failed.
func TestAllStopsAtFirstError(t *testing.T) {
	first := FieldError{Key: "first", Rule: RuleOneOf}
	var ran []string
	pass := func(name string) check {
		return func(Config) error { ran = append(ran, name); return nil }
	}
	fail := func(name string, err error) check {
		return func(Config) error { ran = append(ran, name); return err }
	}

	err := all(pass("a"), fail("b", first), pass("c"))(Defaults())

	if !errors.Is(err, first) {
		t.Errorf("all() = %v, want %v", err, first)
	}
	if got := strings.Join(ran, ","); got != "a,b" {
		t.Errorf("ran %q, want %q", got, "a,b")
	}
}

// Spec: config-management, "Table of values" (an unknown key is rejected
// naming the key) and design: `config set` checks the key exists in Keys.
func TestLookupKey(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantKind Kind
		wantErr  bool
	}{
		{"first key", "general.day_starts_at", KindString, false},
		{"duration key", "alerts.cooldown", KindDuration, false},
		{"nested key", "scoring.weights.late", KindFloat, false},
		{"last key", "validation.min_pairs", KindInt, false},
		{"unknown key", "foo.bar", 0, true},
		{"typo", "budget.cutof", 0, true},
		{"section only", "budget", 0, true},
		{"wrong case", "Budget.Cutoff", 0, true},
		{"empty", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := LookupKey(tt.path)

			if !tt.wantErr {
				if err != nil {
					t.Fatalf("LookupKey(%q) error = %v, want nil", tt.path, err)
				}
				if key.Path != tt.path {
					t.Errorf("Path = %q, want %q", key.Path, tt.path)
				}
				if key.Kind != tt.wantKind {
					t.Errorf("Kind = %v, want %v", key.Kind, tt.wantKind)
				}
				return
			}

			var unknown UnknownKeyError
			if !errors.As(err, &unknown) {
				t.Fatalf("LookupKey(%q) error = %v, want an UnknownKeyError", tt.path, err)
			}
			if unknown.Key != tt.path {
				t.Errorf("Key = %q, want %q", unknown.Key, tt.path)
			}
		})
	}
}

// The message is for logs and tests: in English and naming the key.
func TestUnknownKeyErrorMessage(t *testing.T) {
	msg := UnknownKeyError{Key: "foo.bar"}.Error()

	if !strings.Contains(msg, `"foo.bar"`) {
		t.Errorf("Error() = %q, want it to contain the quoted key", msg)
	}
}
