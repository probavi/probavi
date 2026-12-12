package docker

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
)

// imageRecord is the part of `docker image inspect` the digest rule reads.
// Digest is podman's alone: docker's image record has no such member, and
// decoding leaves it empty there. Asking for the whole record rather than
// a template is what lets one call serve both, because docker refuses a
// template naming a member its record does not have.
type imageRecord struct {
	ID          string `json:"Id"`
	RepoDigests []string
	Digest      string
}

// registryDigest asks the runtime which registry digests it holds for the
// image a container was created from, and picks the one its reference
// resolved to (sandbox-providers.md §6.1). Any failure is an absence: the
// field is nullable, and a drill is never failed for a fact it could not
// read.
//
// The image is asked about by the reference the container recorded, not
// by its id, because podman's Digest answers differently for the two. By
// reference it named the platform manifest in every case measured on
// 2026-12-12, which is the entry pickRegistryDigest sets aside; by id it
// named the platform manifest for an image pulled that day and the index
// for one pulled twenty months earlier. A reference can name another
// image by the time it is asked about, so the answer counts only if its
// id is the container's.
func (s *Sandbox) registryDigest(ctx context.Context, imageID, reference string) *string {
	if imageID == "" || reference == "" {
		return nil
	}
	stdout, stderr, truncated, exit, err := s.p.run.Run(ctx, nil, nil, s.p.bin, "image", "inspect", reference)
	if err != nil || exit != 0 || truncated {
		s.p.logger.Debug("image digest unavailable", "id", s.id, "exit", exit,
			"truncated", truncated, "err", err, "stderr", firstLine(stderr))
		return nil
	}
	var records []imageRecord
	if err := json.Unmarshal(stdout, &records); err != nil || len(records) != 1 {
		// The record is not logged: it carries the image's own
		// environment, which is not this provider's to repeat.
		s.p.logger.Debug("image digest unreadable", "id", s.id, "err", err, "records", len(records))
		return nil
	}
	if !sameImage(records[0].ID, imageID) {
		s.p.logger.Debug("image digest unavailable: the reference names another image now",
			"id", s.id, "reference", reference)
		return nil
	}
	return pickRegistryDigest(reference, records[0].RepoDigests, records[0].Digest)
}

// sameImage compares two image ids the way both runtimes print them:
// docker with its sha256: prefix, podman without.
func sameImage(a, b string) bool {
	a, b = strings.TrimPrefix(a, "sha256:"), strings.TrimPrefix(b, "sha256:")
	return a != "" && a == b
}

// pickRegistryDigest chooses, from an image's RepoDigests, the digest the
// container's reference resolved to — or nil where the runtime's answer
// does not say which one that was.
//
// Only entries in the reference's own repository are candidates: the same
// bytes may also be held under another repository, and that one is not
// what this drill pulled. A reference that names a digest selects it, if
// the runtime holds it. Otherwise a single candidate is the answer.
//
// Several candidates are where the runtimes differ, measured 2026-12-12.
// Docker's classic store keeps every digest the image was ever pulled by,
// so a tag pulled after its platform manifest leaves both, and nothing in
// the record says which the tag resolved to: that is nil. Podman lists the
// platform manifest beside the index on an ordinary pull by tag, and —
// asked by that tag — names the platform manifest as the image's own
// Digest, so setting that entry aside leaves the index. That rests on a
// measurement of podman rather than a contract with it, which is why the
// podman workflow compares the result with the registry.
func pickRegistryDigest(reference string, repoDigests []string, own string) *string {
	repository, pinned := splitReference(reference)
	var candidates []string
	for _, entry := range repoDigests {
		name, digest, ok := strings.Cut(entry, "@")
		if !ok || !imageDigestPattern.MatchString(digest) || canonicalRepository(name) != repository {
			continue
		}
		if !slices.Contains(candidates, digest) {
			candidates = append(candidates, digest)
		}
	}
	if pinned != "" {
		if slices.Contains(candidates, pinned) {
			return &pinned
		}
		return nil
	}
	if len(candidates) > 1 {
		candidates = slices.DeleteFunc(candidates, func(d string) bool { return d == own })
	}
	if len(candidates) != 1 {
		return nil
	}
	return &candidates[0]
}

// splitReference returns the canonical repository a reference names and
// the digest it pins, if any. A tag is the part after the last colon that
// follows the last slash; a colon before that slash is a registry's port.
func splitReference(reference string) (repository, digest string) {
	name, digest, _ := strings.Cut(reference, "@")
	if i := strings.LastIndexByte(name, ':'); i > strings.LastIndexByte(name, '/') {
		name = name[:i]
	}
	return canonicalRepository(name), digest
}

// canonicalRepository spells a repository out in full, so docker's
// familiar "redis" and podman's "docker.io/library/redis" compare equal.
// The first path component is a registry when it could not be a
// repository path component — it carries a dot or a port, or is
// localhost, or has an upper-case letter — which is how docker itself
// tells the two apart; anything else is a repository on Docker Hub, whose
// single-component names live under library/.
func canonicalRepository(name string) string {
	domain, path, found := strings.Cut(name, "/")
	if !found || !isRegistryHost(domain) {
		domain, path = "docker.io", name
	}
	if domain == "index.docker.io" {
		domain = "docker.io"
	}
	if domain == "docker.io" && !strings.Contains(path, "/") {
		path = "library/" + path
	}
	return domain + "/" + path
}

func isRegistryHost(component string) bool {
	return strings.ContainsAny(component, ".:") || component == "localhost" ||
		strings.ToLower(component) != component
}

var imageDigestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
