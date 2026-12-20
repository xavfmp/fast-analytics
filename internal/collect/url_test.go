package collect

import (
	"strings"
	"testing"
)

func TestCleanURLStripsQueryAndFragment(t *testing.T) {
	p, utm, err := CleanURL("https://a.com/p?token=x&utm_source=nl&utm_medium=mail&utm_campaign=c1#h", "a.com")
	if err != nil {
		t.Fatal(err)
	}
	if p != "/p" || utm != (UTM{"nl", "mail", "c1"}) {
		t.Fatalf("got %q %+v", p, utm)
	}
}

func TestCleanURLEmptyPathBecomesSlash(t *testing.T) {
	p, _, err := CleanURL("https://www.a.com", "a.com")
	if err != nil || p != "/" {
		t.Fatalf("got %q %v", p, err)
	}
}

func TestCleanURLRejectsOtherHost(t *testing.T) {
	for _, u := range []string{"https://evil.com/x", "https://a.com.evil.com/", "ftp://a.com/", "not a url", ""} {
		if _, _, err := CleanURL(u, "a.com"); err == nil {
			t.Fatalf("expected error for %q", u)
		}
	}
}

func TestCleanURLAcceptsPortAndCase(t *testing.T) {
	if _, _, err := CleanURL("http://A.com:8080/x", "a.com"); err != nil {
		t.Fatal(err)
	}
}

func TestCleanURLTruncatesLongPath(t *testing.T) {
	p, _, err := CleanURL("https://a.com/"+strings.Repeat("é", 1000), "a.com")
	if err != nil {
		t.Fatal(err)
	}
	if len(p) > 512 {
		t.Fatalf("len %d", len(p))
	}
	if !strings.HasPrefix(p, "/") {
		t.Fatal("lost leading slash")
	}
}

func TestCleanReferrerIgnoresInternal(t *testing.T) {
	for _, r := range []string{"https://a.com/x", "https://www.a.com/", "", "garbage", "javascript:alert(1)"} {
		if h, p := CleanReferrer(r, "a.com"); h != "" || p != "" {
			t.Fatalf("%q -> %q %q", r, h, p)
		}
	}
}

func TestCleanReferrerStripsWwwAndQuery(t *testing.T) {
	h, p := CleanReferrer("https://www.Google.com/search?q=secret#x", "a.com")
	if h != "google.com" || p != "/search" {
		t.Fatalf("got %q %q", h, p)
	}
}
