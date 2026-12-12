// Package hubtest asks Docker Hub which digest an image reference names,
// for the integration suites that hold sandbox-providers.md §6.1: the
// digest a provider records must be the one the reference resolves to in
// its registry. It shares nothing with the runtimes those suites test —
// plain HTTP, the way a pull begins — which is what makes it a witness
// rather than a second copy of the code under test.
//
// It exists for tests and is imported only by them; it lives outside them
// because two provider packages need it, and a _test.go file cannot be
// imported.
package hubtest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

// ErrNotOnHub is returned for a reference this package cannot ask Docker
// Hub about: one on another registry, or one without a tag.
var ErrNotOnHub = errors.New("not a tagged Docker Hub reference")

// Digest returns the digest Docker Hub resolves reference to now — for a
// multi-platform tag, the index.
func Digest(ctx context.Context, reference string) (string, error) {
	return hub{
		auth:     "https://auth.docker.io/token",
		registry: "https://registry-1.docker.io",
		client:   http.DefaultClient,
	}.digest(ctx, reference)
}

// hub holds the two endpoints, so the tests can stand in for both.
type hub struct {
	auth, registry string
	client         *http.Client
}

// manifestTypes are what a pull accepts, an index first. Without the
// index types a registry answers for one platform's manifest instead.
var manifestTypes = strings.Join([]string{
	"application/vnd.oci.image.index.v1+json",
	"application/vnd.docker.distribution.manifest.list.v2+json",
	"application/vnd.oci.image.manifest.v1+json",
	"application/vnd.docker.distribution.manifest.v2+json",
}, ", ")

var digestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

func (h hub) digest(ctx context.Context, reference string) (string, error) {
	path, tag, err := repositoryAndTag(reference)
	if err != nil {
		return "", err
	}
	token, err := h.token(ctx, path)
	if err != nil {
		return "", err
	}
	header, _, err := h.ask(ctx, http.MethodHead, h.registry+"/v2/"+path+"/manifests/"+tag, http.Header{
		"Authorization": {"Bearer " + token},
		"Accept":        {manifestTypes},
	})
	if err != nil {
		return "", err
	}
	digest := header.Get("Docker-Content-Digest")
	if !digestPattern.MatchString(digest) {
		return "", fmt.Errorf("docker hub named %q as the digest of %s", digest, reference)
	}
	return digest, nil
}

// token asks for the anonymous pull token a public repository accepts.
func (h hub) token(ctx context.Context, path string) (string, error) {
	query := url.Values{"service": {"registry.docker.io"}, "scope": {"repository:" + path + ":pull"}}
	_, body, err := h.ask(ctx, http.MethodGet, h.auth+"?"+query.Encode(), nil)
	if err != nil {
		return "", err
	}
	var answer struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return "", fmt.Errorf("docker hub token for %s: %w", path, err)
	}
	if answer.Token == "" {
		return "", fmt.Errorf("docker hub token for %s: the answer carries none", path)
	}
	return answer.Token, nil
}

// ask makes one request and treats anything but a 200 as an error.
func (h hub) ask(ctx context.Context, method, target string, header http.Header) (http.Header, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("%s %s: %w", method, target, err)
	}
	if header != nil {
		req.Header = header
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("%s %s: %w", method, target, err)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	err = errors.Join(err, resp.Body.Close())
	if err != nil {
		return nil, nil, fmt.Errorf("%s %s: read: %w", method, target, err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("%s %s: %s", method, target, resp.Status)
	}
	return resp.Header, body, nil
}

// repositoryAndTag reads a Docker Hub reference — "postgres:16",
// "bitnami/redis:7", "docker.io/library/nginx:1.27-alpine" — as the
// repository path the registry API names and the tag.
func repositoryAndTag(reference string) (path, tag string, err error) {
	name := strings.TrimPrefix(reference, "docker.io/")
	i := strings.LastIndexByte(name, ':')
	if i < 0 || strings.Contains(name, "@") || strings.Contains(name[i:], "/") {
		return "", "", fmt.Errorf("%w: %s", ErrNotOnHub, reference)
	}
	name, tag = name[:i], name[i+1:]
	first, _, nested := strings.Cut(name, "/")
	if nested && (strings.ContainsAny(first, ".:") || first == "localhost") {
		return "", "", fmt.Errorf("%w: %s", ErrNotOnHub, reference)
	}
	if !nested {
		name = "library/" + name
	}
	if name == "library/" || tag == "" {
		return "", "", fmt.Errorf("%w: %s", ErrNotOnHub, reference)
	}
	return name, tag, nil
}
