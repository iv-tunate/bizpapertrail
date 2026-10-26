package utils

import "strings"

func Tenary[T any](condition bool, res1, res2 T) T {
	if condition {
		return res1
	}
	return res2
}

func SafeString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func CanonicalEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	local, domain, ok := strings.Cut(email, "@")
	if !ok {
		return email
	}
	if i := strings.Index(local, "+"); i > 0 {
		local = local[:i]
	}
	if domain == "gmail.com" || domain == "googlemail.com" {
		domain = "gmail.com"
		local = strings.ReplaceAll(local, ".", "")
	}
	return local + "@" + domain
}
