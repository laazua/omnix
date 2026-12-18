package diagnosis

import "regexp"

var (
	privateKeyRe   = regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?(?:-----END [A-Z0-9 ]*PRIVATE KEY-----|$)`)
	authHeaderRe   = regexp.MustCompile(`(?i)\b(authorization|x-api-key|api-key|x-auth-token)\s*:\s*[^\r\n]+`)
	urlUserInfoRe  = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://[^\s/:@]+:)([^\s@/]+)(@)`)
	secretAssignRe = regexp.MustCompile(`(?i)(["']?(?:password|passwd|pwd|secret|token|api[-_]?key|access[-_]?key(?:[-_]?id)?|secret[-_]?key|private[-_]?key|client[-_]?secret|client[-_]?key[-_]?data|credential|auth[-_]?token|session[-_]?token)["']?)(\s*[:=]\s*)(?:"[^"\r\n]*"|'[^'\r\n]*'|[^\s,;]+)`)
	secretFlagRe   = regexp.MustCompile(`(?i)(--?(?:password|passwd|token|secret|api[-_]?key|access[-_]?key|secret[-_]?key)\s+)\S+`)
	knownTokenRe   = regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b|\bsk-[A-Za-z0-9_-]{20,}\b|\bgh[pousr]_[A-Za-z0-9]{20,}\b`)
)

// redactSensitive removes common credential forms from collected diagnostic
// output before it is persisted or sent to an external model.
func redactSensitive(s string) string {
	s = privateKeyRe.ReplaceAllString(s, "[REDACTED PRIVATE KEY]")
	s = authHeaderRe.ReplaceAllString(s, "${1}: [REDACTED]")
	s = urlUserInfoRe.ReplaceAllString(s, "${1}[REDACTED]${3}")
	s = secretAssignRe.ReplaceAllString(s, "${1}${2}[REDACTED]")
	s = secretFlagRe.ReplaceAllString(s, "${1}[REDACTED]")
	s = knownTokenRe.ReplaceAllString(s, "[REDACTED]")
	return s
}
