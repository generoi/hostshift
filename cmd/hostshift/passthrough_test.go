package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPassthroughKeepsHostAndBody(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, r.Host+" "+r.URL.RequestURI()+" https://acme.ddev.site/")
	}))
	defer up.Close()
	side, err := newPassthrough("127.0.0.1:0=" + up.URL)
	if err != nil {
		t.Fatal(err)
	}

	w := httptest.NewRecorder()
	side.Handler.ServeHTTP(w, httptest.NewRequest("GET", "http://wt--acme.ddev.site:8026/api/v1/search?query=a", nil))

	// Nothing mapped: the hostname arrives as asked, and the mail is as sent.
	want := "wt--acme.ddev.site:8026 /api/v1/search?query=a https://acme.ddev.site/"
	if got := w.Body.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestPassthroughSpec(t *testing.T) {
	if side, err := newPassthrough(""); side != nil || err != nil {
		t.Errorf("unset: got %v, %v", side, err)
	}
	for _, bad := range []string{"0.0.0.0:8025", "=http://web:8025", "0.0.0.0:8025=web"} {
		if _, err := newPassthrough(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

// The ports the router sends to the service have to be the one it listens on.
func TestAddonRoutesMailpitToThePassthrough(t *testing.T) {
	b, err := os.ReadFile("../../ddev/docker-compose.hostshift.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"${DDEV_MAILPIT_PORT:-8025}:8025",
		"${DDEV_MAILPIT_HTTPS_PORT:-8026}:8025",
		passthroughEnv + ": 0.0.0.0:8025=http://ddev-${DDEV_SITENAME}-web:8025",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the compose file lacks %q", want)
		}
	}
}
