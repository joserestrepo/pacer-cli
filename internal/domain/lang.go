package domain

// Lang is the code of a language pacer speaks. It is data, not user text:
// every check-in stores the language its question was asked in.
type Lang string

// Supported languages. The codes are persisted, so they must never change.
const (
	LangEN Lang = "en" // English, also the fallback
	LangES Lang = "es" // Spanish
)
