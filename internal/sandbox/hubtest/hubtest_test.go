package hubtest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const index = "sha256:ce81150802644ddfac1db4da9e63be6f2a3818aa6ee98a7a28838aeea65dc37a"

// fakeHub answers the two requests a pull begins with, and fails the test
// on any request a pull would not make.
type fakeHub struct {
	t            *testing.T
	tokenStatus  int
	tokenBody    string
	headStatus   int
	digestHeader string
}

func (f fakeHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/token":
		if got := r.URL.Query().Get("scope"); got != "repository:library/postgres:pull" {
			f.t.Errorf("token scope = %q, want repository:library/postgres:pull", got)
		}
		if got := r.URL.Query().Get("service"); got != "registry.docker.io" {
			f.t.Errorf("token service = %q, want registry.docker.io", got)
		}
		w.WriteHeader(f.tokenStatus)
		if _, err := w.Write([]byte(f.tokenBody)); err != nil {
			f.t.Errorf("write token answer: %v", err)
		}
	case r.Method == http.MethodHead && r.URL.Path == "/v2/library/postgres/manifests/16":
		if got := r.Header.Get("Authorization"); got != "Bearer t0ken" {
			f.t.Errorf("Authorization = %q, want the token the first request returned", got)
		}
		if got := r.Header.Get("Accept"); !strings.HasPrefix(got, "application/vnd.oci.image.index.v1+json") {
			f.t.Errorf("Accept = %q: without an index type first, a registry answers for one platform", got)
		}
		if f.digestHeader != "" {
			w.Header().Set("Docker-Content-Digest", f.digestHeader)
		}
		w.WriteHeader(f.headStatus)
	default:
		f.t.Errorf("unexpected request %s %s", r.Method, r.URL)
		w.WriteHeader(http.StatusTeapot)
	}
}

func TestDigestAsksTheWayAPullDoes(t *testing.T) {
	tests := []struct {
		name    string
		hub     fakeHub
		want    string
		wantErr string
	}{
		{"the index", fakeHub{tokenStatus: 200, tokenBody: `{"token":"t0ken"}`, headStatus: 200, digestHeader: index}, index, ""},
		{"no token issued", fakeHub{tokenStatus: 401, tokenBody: `{}`}, "", "401"},
		{"a token answer that is not JSON", fakeHub{tokenStatus: 200, tokenBody: `<html>`}, "", "token for library/postgres"},
		{"a token answer without a token", fakeHub{tokenStatus: 200, tokenBody: `{"access_token":""}`}, "", "carries none"},
		{"no such tag", fakeHub{tokenStatus: 200, tokenBody: `{"token":"t0ken"}`, headStatus: 404}, "", "404"},
		{"no digest named", fakeHub{tokenStatus: 200, tokenBody: `{"token":"t0ken"}`, headStatus: 200}, "", `named ""`},
		{"a digest that is not a sha256", fakeHub{tokenStatus: 200, tokenBody: `{"token":"t0ken"}`, headStatus: 200, digestHeader: "sha256:abc"}, "", `named "sha256:abc"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.hub.t = t
			srv := httptest.NewServer(tc.hub)
			defer srv.Close()
			h := hub{auth: srv.URL + "/token", registry: srv.URL, client: srv.Client()}

			got, err := h.digest(context.Background(), "postgres:16")
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("digest: %v", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("err = %v, want one mentioning %q", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("digest = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestDigestFailsWhereNothingAnswers: a registry that cannot be reached is
// an error, never an empty digest a suite could compare against.
func TestDigestFailsWhereNothingAnswers(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()
	h := hub{auth: srv.URL + "/token", registry: srv.URL, client: http.DefaultClient}
	if got, err := h.digest(context.Background(), "postgres:16"); err == nil || got != "" {
		t.Errorf("digest = %q, %v; want an error", got, err)
	}
	if _, _, err := h.ask(context.Background(), "BAD METHOD", srv.URL, nil); err == nil {
		t.Error("ask accepted a method no request can carry")
	}
}

// TestDigestFailsOnAnAnswerCutShort: a body that ends before the length
// its header promised is an error, not a shorter answer.
func TestDigestFailsOnAnAnswerCutShort(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		if _, err := w.Write([]byte(`{"token":`)); err != nil {
			t.Errorf("write the first part: %v", err)
		}
	}))
	defer srv.Close()
	h := hub{auth: srv.URL + "/token", registry: srv.URL, client: srv.Client()}
	if _, err := h.digest(context.Background(), "postgres:16"); err == nil || !strings.Contains(err.Error(), "read") {
		t.Errorf("err = %v, want a read error", err)
	}
}

// TestDigestRefusesWhatItCannotAskAbout: the public entry point checks the
// reference before it reaches the network, so these never leave the host.
func TestDigestRefusesWhatItCannotAskAbout(t *testing.T) {
	for _, reference := range []string{"quay.io/prometheus/node:1", "postgres", "postgres@" + index} {
		if _, err := Digest(context.Background(), reference); !errors.Is(err, ErrNotOnHub) {
			t.Errorf("Digest(%q) = %v, want ErrNotOnHub", reference, err)
		}
	}
}

func TestRepositoryAndTagReadsHubReferences(t *testing.T) {
	for reference, want := range map[string][2]string{
		"postgres:16":                         {"library/postgres", "16"},
		"docker.io/library/nginx:1.27-alpine": {"library/nginx", "1.27-alpine"},
		"docker.io/postgres:16":               {"library/postgres", "16"},
		"bitnami/redis:7":                     {"bitnami/redis", "7"},
	} {
		path, tag, err := repositoryAndTag(reference)
		if err != nil || path != want[0] || tag != want[1] {
			t.Errorf("repositoryAndTag(%q) = %q, %q, %v; want %q, %q", reference, path, tag, err, want[0], want[1])
		}
	}
	for _, reference := range []string{
		"postgres",                  // no tag
		"localhost:5000/redis",      // a port, not a tag
		"localhost:5000/redis:7",    // another registry
		"localhost/redis:7",         // another registry
		"quay.io/prometheus/node:1", // another registry
		"postgres@" + index,         // a digest, not a tag
		":16",                       // no repository
		"postgres:",                 // an empty tag
	} {
		if _, _, err := repositoryAndTag(reference); !errors.Is(err, ErrNotOnHub) {
			t.Errorf("repositoryAndTag(%q) = %v, want ErrNotOnHub", reference, err)
		}
	}
}
