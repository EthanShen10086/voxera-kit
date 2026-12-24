package logger

import "strings"

// RedactedValue replaces the value of sensitive log fields.
const RedactedValue = "[REDACTED]"

// sensitiveKeyParts are substrings that mark a field key as sensitive.
var sensitiveKeyParts = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"authorization",
	"api_key",
	"api-key",
	"apikey",
	"private_key",
	"credential",
	"cookie",
	"session_id",
}

// IsSensitiveKey reports whether a log field key is likely to carry a secret.
func IsSensitiveKey(key string) bool {
	k := strings.ToLower(key)
	for _, part := range sensitiveKeyParts {
		if strings.Contains(k, part) {
			return true
		}
	}
	return false
}

// RedactFields returns a copy of fields where values of sensitive keys are
// replaced by [RedactedValue]. The input slice is not modified.
func RedactFields(fields []Field) []Field {
	if len(fields) == 0 {
		return fields
	}
	out := make([]Field, len(fields))
	for i, f := range fields {
		if IsSensitiveKey(f.Key) {
			f.Value = RedactedValue
		}
		out[i] = f
	}
	return out
}
