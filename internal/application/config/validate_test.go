package config

import (
	"errors"
	"strings"
	"testing"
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

// The message is for logs and tests, so it is in English, names the key and
// explains which rule was broken: each rule has its own message.
func TestFieldErrorMessage(t *testing.T) {
	rules := []Rule{RuleOneOf, RuleTimeFormat, RuleRange, RuleAfterDayStart}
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
