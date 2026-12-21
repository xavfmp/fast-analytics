package auth

import (
	"context"
	"strings"
	"testing"
)

func TestLangFromHeader(t *testing.T) {
	for in, want := range map[string]string{"": "en", "fr-FR,fr;q=0.9": "fr", "en-US,en;q=0.9": "en", "de": "en", "FR": "fr"} {
		if got := LangFromHeader(in); got != want {
			t.Errorf("%q: got %s want %s", in, got, want)
		}
	}
}

func TestLangOfDefaultsToEnglish(t *testing.T) {
	if langOf(context.Background()) != "en" || langOf(WithLang(context.Background(), "fr")) != "fr" {
		t.Fatal("unexpected language")
	}
}

func TestMailsExistInBothLanguages(t *testing.T) {
	for _, lang := range []string{"fr", "en"} {
		for name, f := range map[string]func() (string, string){
			"changed": func() (string, string) { return passwordChangedMail(lang) },
			"reset":   func() (string, string) { return resetMail(lang, "https://x/#/r") },
			"already": func() (string, string) { return alreadyRegisteredMail(lang, "https://x") },
			"confirm": func() (string, string) { return confirmMail(lang, "https://x/#/v") },
		} {
			s, b := f()
			if s == "" || b == "" {
				t.Errorf("%s/%s empty", name, lang)
			}
			if name == "reset" || name == "confirm" {
				if !strings.Contains(b, "https://x/#/") {
					t.Errorf("%s/%s lacks the link", name, lang)
				}
			}
		}
	}
	if s, _ := resetMail("en", "l"); s != "Reset your password" {
		t.Fatalf("got %q", s)
	}
}
