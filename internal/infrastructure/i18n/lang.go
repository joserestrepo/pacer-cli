// Package i18n holds pacer's user-facing text in English and Spanish and
// picks the language to show it in. It is presentation, so the domain and
// application layers never import it.
package i18n

import (
	"strings"

	"github.com/joserestrepo/pacer-cli/internal/domain"
)

// localeVars are the environment variables "auto" reads, in POSIX order of
// precedence.
var localeVars = []string{"LC_ALL", "LC_MESSAGES", "LANG"}

// Resolve maps the general.language setting to a language. "en" and "es"
// win over the environment. Any other value, normally "auto", takes the
// first non-empty of LC_ALL, LC_MESSAGES and LANG: a Spanish locale such as
// "es_CO.UTF-8" gives Spanish, and anything else, or nothing set, gives
// English.
//
// getenv is injected, usually os.Getenv, so tests never touch the real
// environment.
func Resolve(setting string, getenv func(string) string) domain.Lang {
	switch setting {
	case string(domain.LangEN):
		return domain.LangEN
	case string(domain.LangES):
		return domain.LangES
	}

	for _, key := range localeVars {
		if value := getenv(key); value != "" {
			if strings.HasPrefix(strings.ToLower(value), string(domain.LangES)) {
				return domain.LangES
			}
			return domain.LangEN
		}
	}
	return domain.LangEN
}
