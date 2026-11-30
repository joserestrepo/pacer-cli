package i18n

import (
	"testing"

	"github.com/joserestrepo/pacer-cli/internal/domain"
)

// fakeEnv returns a getenv backed by a map: unset variables read as empty,
// and the real environment is never touched.
func fakeEnv(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

// Spec: config-management, "Resolution table".
func TestResolveAutoFromLang(t *testing.T) {
	tests := []struct {
		lang string
		want domain.Lang
	}{
		{"es_CO.UTF-8", domain.LangES},
		{"es_ES", domain.LangES},
		{"es", domain.LangES},
		{"de_DE.UTF-8", domain.LangEN},
		{"en_US.UTF-8", domain.LangEN},
		{"C", domain.LangEN},
		{"POSIX", domain.LangEN},
		{"", domain.LangEN},
	}

	for _, tt := range tests {
		t.Run("LANG="+tt.lang, func(t *testing.T) {
			got := Resolve("auto", fakeEnv(map[string]string{"LANG": tt.lang}))

			if got != tt.want {
				t.Errorf("Resolve(auto, LANG=%q) = %q, want %q", tt.lang, got, tt.want)
			}
		})
	}
}

// Spec: config-management, "Precedence". The first non-empty of LC_ALL,
// LC_MESSAGES and LANG wins; empty variables are skipped.
func TestResolveAutoPrecedence(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want domain.Lang
	}{
		{"LC_ALL wins over LANG", map[string]string{"LC_ALL": "en_US.UTF-8", "LANG": "es_CO.UTF-8"}, domain.LangEN},
		{"empty LC_ALL is skipped", map[string]string{"LC_ALL": "", "LC_MESSAGES": "es_CO.UTF-8", "LANG": "en_US.UTF-8"}, domain.LangES},
		{"falls through to LANG", map[string]string{"LC_ALL": "", "LC_MESSAGES": "", "LANG": "es_CO.UTF-8"}, domain.LangES},
		{"all empty", map[string]string{}, domain.LangEN},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Resolve("auto", fakeEnv(tt.env)); got != tt.want {
				t.Errorf("Resolve(auto) = %q, want %q", got, tt.want)
			}
		})
	}
}

// Spec: config-management, "Explicit value overrides environment".
func TestResolveExplicitIgnoresEnvironment(t *testing.T) {
	tests := []struct {
		setting string
		lang    string
		want    domain.Lang
	}{
		{"es", "de_DE.UTF-8", domain.LangES},
		{"en", "es_CO.UTF-8", domain.LangEN},
	}

	for _, tt := range tests {
		t.Run(tt.setting, func(t *testing.T) {
			got := Resolve(tt.setting, fakeEnv(map[string]string{"LC_ALL": tt.lang, "LANG": tt.lang}))

			if got != tt.want {
				t.Errorf("Resolve(%q, LANG=%q) = %q, want %q", tt.setting, tt.lang, got, tt.want)
			}
		})
	}
}
