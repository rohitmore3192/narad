package server

import (
	"html"
	"net/http"
	"regexp"
	"strings"
)

var (
	scriptPattern = regexp.MustCompile(`(?i)<\s*script[^>]*>.*?<\s*/\s*script\s*>`)
	sqlPattern    = regexp.MustCompile(`(?i)(\b(select|insert|update|delete|drop|alter|create|exec|execute|union|truncate)\b)`)
	htmlTagPattern = regexp.MustCompile(`<[^>]*>`)
)

func SanitizeInput(input string) string {
	s := strings.TrimSpace(input)
	s = html.EscapeString(s)
	s = scriptPattern.ReplaceAllString(s, "")
	if len(s) > 10000 { s = s[:10000] }
	return s
}

func SanitizeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH" {
			ct := r.Header.Get("Content-Type")
			if ct == "" || strings.Contains(ct, "text/plain") {
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			}
		}
		if sqlPattern.MatchString(r.URL.RawQuery) {
			http.Error(w, `{"error":"invalid query"}`, http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}
