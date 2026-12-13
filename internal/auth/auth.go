package auth

import (
	"crypto/subtle"
	"log"
	"net/http"
	"strings"
)

// ParseTokens splits a comma-separated token list (from the
// SYNC_WRITE_TOKENS env var), trimming whitespace and dropping empties.
func ParseTokens(raw string) []string {
	var tokens []string
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			tokens = append(tokens, t)
		}
	}
	return tokens
}

// RequireTokens rejects requests that don't carry a valid
// "Authorization: Bearer <token>" header matching one of tokens.
// It fails closed: with no configured tokens every request is rejected.
func RequireTokens(next http.Handler, tokens []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(tokens) == 0 {
			http.Error(w, "authentication not configured", http.StatusServiceUnavailable)
			return
		}

		got, ok := bearerToken(r.Header.Get("Authorization"))
		valid := false
		if ok {
			for _, token := range tokens {
				if subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1 {
					valid = true
				}
			}
		}
		if !valid {
			log.Printf("unauthorized %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(header, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return "", false
	}
	return token, true
}
