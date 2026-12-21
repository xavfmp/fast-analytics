package auth

import (
	"context"
	"strings"
)

type langKey struct{}

// WithLang records the language of the request, used for e-mails.
func WithLang(ctx context.Context, lang string) context.Context {
	return context.WithValue(ctx, langKey{}, lang)
}

// langOf returns the language of the request: "fr" or "en", English when unknown.
func langOf(ctx context.Context) string {
	if l, _ := ctx.Value(langKey{}).(string); l == "fr" {
		return "fr"
	}
	return "en"
}

// LangFromHeader reads an Accept-Language value: French when it starts with
// French, English otherwise (including when absent).
func LangFromHeader(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	if strings.HasPrefix(h, "fr") {
		return "fr"
	}
	return "en"
}
