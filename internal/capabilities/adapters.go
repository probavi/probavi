package capabilities

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// adapters.go reads the two per-adapter sources of truth and refuses to
// let them disagree.
//
// The probe golden is the implementation: TestProbeGolden in each adapter
// writes it from the live probe payload through the real response encoder,
// so the adapter version, engine id, source kinds, and pitr capability
// here are the adapter's own answers, gated by CI. The manifest carries
// only what the probe physically cannot — the probe payload schema is
// closed (docs/schemas/adapter/probe-response.json), and widening it would
// be a protocol change.

const (
	// ManifestFile is the per-adapter manifest, next to the adapter it
	// describes.
	ManifestFile = "adapter.json"
	// probeGoldenFile is the adapter's committed probe response.
	probeGoldenFile = "testdata/probe_response.golden"
)

// AdapterManifest is adapters/<id>/adapter.json: the facts about an
// adapter that its probe response cannot carry.
type AdapterManifest struct {
	// ID must equal the adapter's directory name and the name its probe
	// declares.
	ID string `json:"id"`
	// Name is the adapter's display name.
	Name string `json:"name"`
	// Status is one of the capabilities maturity values.
	Status string `json:"status"`
	// Since is the release this repository first shipped the adapter in,
	// and null while it has not been released yet. It dates the adapter
	// rather than the engine: an engine already restorable through a
	// different adapter keeps the later release here, and the adapter's
	// README records the earlier coverage. internal/docs holds the value
	// to CHANGELOG.md.
	Since Release `json:"since"`
	// EngineName is the engine's display name; its id comes from the probe.
	EngineName string `json:"engine_name"`
	// ConformanceVerified records that CI drives this adapter through the
	// frozen protocol conformance suite. The conformance integration test
	// iterates the adapters that declare it, so it cannot be aspirational.
	ConformanceVerified bool `json:"conformance_verified"`
	// Docs is the repository-relative path to the adapter's README.
	Docs string `json:"docs"`
	// Verified lists the engine versions the integration suite restores
	// from. The suite reads Image from here, so a version listed but never
	// exercised is not possible.
	Verified []ManifestTarget `json:"verified"`
	// VerifiedChecks lists the built-ins among ListableChecks that the
	// integration suite runs to a pass. The suite holds it through
	// HoldVerifiedChecks, in both directions. Nil means the key is
	// missing, which the generator refuses; an adapter that runs none
	// says so with an empty list.
	VerifiedChecks []string `json:"verified_checks"`
	// VersionsChecked is the date a human last read the vendors' support
	// windows for the entries below, as YYYY-MM-DD. It is what makes a
	// null SupportedUntil a statement — "the vendor publishes no end date"
	// — rather than "nobody looked" (docs/engine-versions.md §1).
	VersionsChecked string `json:"versions_checked"`
	// Sources maps every source kind the probe declares to its display
	// name. Build fails on any mismatch in either direction.
	Sources map[string]string `json:"sources"`
}

// LoadAdapterManifest reads the manifest in an adapter's directory.
func LoadAdapterManifest(dir string) (*AdapterManifest, error) {
	path := filepath.Join(dir, ManifestFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read adapter manifest: %w", err)
	}
	m := &AdapterManifest{}
	if err := json.Unmarshal(raw, m); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return m, nil
}

// Release is the value of a manifest's since field. An absent key and an
// explicit null both leave no version behind, and they do not mean the
// same thing: one says the adapter has not been released, the other says
// nobody wrote it down. Only the first is a statement, so the key's
// presence is recorded rather than inferred (docs/capabilities.md §1.5).
type Release struct {
	// Stated reports that the manifest carried the key at all.
	Stated bool
	// Value is the release, or empty for an explicit null.
	Value string
}

// UnmarshalJSON records that the key was present, whatever it held.
func (r *Release) UnmarshalJSON(raw []byte) error {
	r.Stated = true
	if string(raw) == "null" {
		return nil
	}
	return json.Unmarshal(raw, &r.Value)
}

// Published renders the field for docs/capabilities.json, where an absent
// value is null and never an omitted key.
func (r Release) Published() *string {
	if r.Value == "" {
		return nil
	}
	v := r.Value
	return &v
}

// ManifestTarget is one engine version in an adapter's manifest. It is the
// published VerifiedTarget plus the scheduling flag that decides when CI
// exercises it, which is a fact about this repository's pipeline rather
// than a capability — so it stays out of docs/capabilities.json.
type ManifestTarget struct {
	EngineVersion string `json:"engine_version"`
	Image         string `json:"image"`
	// EngineArtifact names the engine itself for an engine that ships as a
	// library rather than as an image — the URL a sandbox build fetches,
	// whose path carries the version (docs/engine-versions.md §1). Where
	// it is set, Image names only the base the sandbox is built from, and
	// the version is held against this field instead of the image tag.
	EngineArtifact string `json:"engine_artifact,omitempty"`
	// Baseline marks the one version every run restores from. The rest are
	// exercised by the scheduled version matrix and before a release tag
	// (docs/engine-versions.md §3).
	Baseline bool `json:"baseline,omitempty"`
	// SupportedUntil is the day the engine's vendor stops supporting this
	// version, as YYYY-MM-DD, and null where the vendor publishes no such
	// date — several do not, and SQLite states the opposite outright. Only
	// a date the vendor itself publishes belongs here: an aggregator and a
	// vendor disagreed about Redis 7.2 while this field was being filled
	// in, and the vendor was right.
	//
	// It is a fact about someone else's product rather than a capability,
	// so like Baseline it stays out of docs/capabilities.json. What it
	// drives is TestNoVerifiedVersionIsPastItsSupport: the day a listed
	// version falls out of support, the build says so.
	SupportedUntil *string `json:"supported_until"`
}

// BaselineImage returns the image every integration run restores from.
func (m *AdapterManifest) BaselineImage() (string, error) {
	for _, v := range m.Verified {
		if v.Baseline && v.Image != "" {
			return v.Image, nil
		}
	}
	return "", fmt.Errorf("adapter %s: manifest marks no verified entry as the baseline", m.ID)
}

// SandboxImage resolves the engine image an integration run must use.
//
// An empty request selects the baseline — the everyday case. A non-empty
// one comes from PROBAVI_IT_IMAGE, which the version-matrix workflow sets
// per job, and it is accepted only if the manifest lists it: a matrix that
// could name any image would let CI report a green run for a version this
// repository never claimed, which is the inverse of what the manifest is
// for (docs/engine-versions.md §2).
func (m *AdapterManifest) SandboxImage(requested string) (string, error) {
	if requested == "" {
		return m.BaselineImage()
	}
	for _, v := range m.Verified {
		if v.Image == requested {
			return v.Image, nil
		}
	}
	return "", fmt.Errorf("adapter %s: image %q is not one of its verified entries — "+
		"add it to %s before testing against it", m.ID, requested, ManifestFile)
}

// SandboxEngine resolves what an integration run builds its sandbox from:
// the base image, and — for an engine that ships as a library — the
// artifact to add to it (docs/engine-versions.md §1).
//
// An empty version selects the baseline, the everyday case. A non-empty
// one comes from PROBAVI_IT_ENGINE_VERSION, which the version-matrix
// workflow sets per job, and it is accepted only if the manifest lists
// it. Resolving by version rather than by image is what makes a
// library-shipped engine testable at all: several of its versions share
// one base, so the image alone cannot say which jar a job meant.
func (m *AdapterManifest) SandboxEngine(requestedVersion string) (image, artifact string, err error) {
	for _, v := range m.Verified {
		if requestedVersion == "" && v.Baseline || requestedVersion != "" && v.EngineVersion == requestedVersion {
			return v.Image, v.EngineArtifact, nil
		}
	}
	if requestedVersion == "" {
		return "", "", fmt.Errorf("adapter %s: manifest marks no verified entry as the baseline", m.ID)
	}
	return "", "", fmt.Errorf("adapter %s: engine version %q is not one of its verified entries — "+
		"add it to %s before testing against it", m.ID, requestedVersion, ManifestFile)
}

// probeGolden is the committed probe response of an adapter, in the shape
// the adapter protocol's response and probe payload schemas define.
type probeGolden struct {
	OK      bool `json:"ok"`
	Payload struct {
		Name             string   `json:"name"`
		AdapterVersion   string   `json:"adapter_version"`
		ProtocolVersions []string `json:"protocol_versions"`
		Engine           struct {
			Name string `json:"name"`
		} `json:"engine"`
		Sources []struct {
			Kind         string `json:"kind"`
			Capabilities struct {
				PITR bool `json:"pitr"`
			} `json:"capabilities"`
		} `json:"sources"`
		// Checks holds the statements the adapter declares per built-in
		// (adapter protocol §6.1.1); only the keys are read here.
		Checks map[string]json.RawMessage `json:"checks"`
	} `json:"payload"`
}

func loadProbeGolden(dir string) (*probeGolden, error) {
	path := filepath.Join(dir, filepath.FromSlash(probeGoldenFile))
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read probe golden: %w", err)
	}
	g := &probeGolden{}
	if err := json.Unmarshal(raw, g); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if !g.OK || g.Payload.Name == "" {
		return nil, fmt.Errorf("%s: not a successful probe response", path)
	}
	return g, nil
}

// AdapterDirs lists the adapter directories of a repository, sorted. An
// adapter is a directory under adapters/ that carries a probe golden; a
// directory with a manifest but no golden is an error, not a silent skip.
func AdapterDirs(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "adapters"))
	if err != nil {
		return nil, fmt.Errorf("list adapters: %w", err)
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(root, "adapters", e.Name())
		hasGolden := exists(filepath.Join(dir, filepath.FromSlash(probeGoldenFile)))
		hasManifest := exists(filepath.Join(dir, ManifestFile))
		switch {
		case hasGolden:
			dirs = append(dirs, dir)
		case hasManifest:
			return nil, fmt.Errorf("adapter %s has %s but no %s: run its probe golden test",
				e.Name(), ManifestFile, probeGoldenFile)
		}
	}
	sort.Strings(dirs)
	return dirs, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// buildAdapter turns one adapter directory into a document entry, failing
// on any disagreement between the manifest and the adapter's own probe.
func buildAdapter(root, dir string) (Adapter, error) {
	name := filepath.Base(dir)
	golden, err := loadProbeGolden(dir)
	if err != nil {
		return Adapter{}, fmt.Errorf("adapter %s: %w", name, err)
	}
	m, err := LoadAdapterManifest(dir)
	if err != nil {
		return Adapter{}, fmt.Errorf("adapter %s: %w", name, err)
	}
	if err := checkAdapterIdentity(name, m, golden); err != nil {
		return Adapter{}, err
	}
	sources, pitr, err := buildSources(name, m, golden)
	if err != nil {
		return Adapter{}, err
	}
	if err := checkVerified(name, m); err != nil {
		return Adapter{}, err
	}
	verifiedChecks, err := buildVerifiedChecks(name, m, golden)
	if err != nil {
		return Adapter{}, err
	}
	if err := requireFile(root, m.Docs, fmt.Sprintf("adapter %s docs", name)); err != nil {
		return Adapter{}, err
	}
	return Adapter{
		ID:                  m.ID,
		Name:                m.Name,
		Status:              m.Status,
		Since:               m.Since.Published(),
		AdapterVersion:      golden.Payload.AdapterVersion,
		Engine:              Engine{ID: golden.Payload.Engine.Name, Name: m.EngineName},
		ProtocolVersions:    golden.Payload.ProtocolVersions,
		Verified:            publishedTargets(m.Verified),
		VerifiedChecks:      verifiedChecks,
		Sources:             sources,
		PITR:                pitr,
		ConformanceVerified: m.ConformanceVerified,
		Docs:                nullable(m.Docs),
	}, nil
}

// publishedTargets drops the scheduling flag: a consumer is told which
// engine versions CI restores from, not which of them ran on the last
// push. Order follows the manifest so the generated bytes stay stable.
func publishedTargets(targets []ManifestTarget) []VerifiedTarget {
	out := make([]VerifiedTarget, 0, len(targets))
	for _, t := range targets {
		out = append(out, VerifiedTarget{EngineVersion: t.EngineVersion, Image: t.Image, EngineArtifact: t.EngineArtifact})
	}
	return out
}

func checkAdapterIdentity(dirName string, m *AdapterManifest, golden *probeGolden) error {
	switch {
	case m.ID != dirName:
		return fmt.Errorf("adapter %s: manifest id %q does not match its directory", dirName, m.ID)
	case golden.Payload.Name != dirName:
		return fmt.Errorf("adapter %s: probe declares name %q, which is not its directory", dirName, golden.Payload.Name)
	case m.Name == "":
		return fmt.Errorf("adapter %s: manifest declares no name", dirName)
	case m.EngineName == "":
		return fmt.Errorf("adapter %s: manifest declares no engine_name", dirName)
	case m.EngineName == golden.Payload.Engine.Name && !engineNamedLikeItsID[dirName]:
		return fmt.Errorf("adapter %s: engine_name %q is the engine's id, which the probe already "+
			"declares as engine.id — state the engine's display name, or add the adapter to "+
			"engineNamedLikeItsID if its name really is spelled that way", dirName, m.EngineName)
	case !validStatus(m.Status):
		return fmt.Errorf("adapter %s: status %q is not one of %s", dirName, m.Status, strings.Join(Statuses(), ", "))
	case m.VersionsChecked == "":
		return fmt.Errorf("adapter %s: no versions_checked — state the date the vendors' support "+
			"windows below were last read (docs/engine-versions.md §1)", dirName)
	case !datePattern.MatchString(m.VersionsChecked):
		return fmt.Errorf("adapter %s: versions_checked %q is not a YYYY-MM-DD date",
			dirName, m.VersionsChecked)
	case !m.Since.Stated:
		return fmt.Errorf("adapter %s: no since field — state the release this adapter first shipped in, "+
			"or null while it has not been released", dirName)
	case m.Since.Value != "" && !releasePattern.MatchString(m.Since.Value):
		return fmt.Errorf("adapter %s: since %q is not a release of this repository (x.y.z); "+
			"an adapter that has not been released yet states null", dirName, m.Since.Value)
	}
	return nil
}

// releasePattern matches a release of this repository. The value is only
// checked for shape here — whether it is the *right* release is a question
// about CHANGELOG.md, which internal/docs answers.
// datePattern matches a calendar date. Shape only: whether the date is
// the right one is a question about a vendor's website, which no test can
// answer — which is why versions_checked records when a human did.
var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

var releasePattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// engineNamedLikeItsID lists the adapters whose engine really is spelled
// the way its id is.
//
// The check above exists because thirteen manifests once carried the
// probe's engine id in engine_name — each written by copying the manifest
// next to it — and the field reaches docs/capabilities.json as
// engine.name, where a consumer reads it as a display name. etcd is the
// one true match: the project spells its own name in lowercase, so
// capitalising it would be the same error in the other direction.
//
// The comparison is byte-for-byte on purpose. A display name that differs
// from the id only in capitalisation — "PostgreSQL" against the probe's
// "postgresql" — is a correct display name, not a copied id.
var engineNamedLikeItsID = map[string]bool{"etcd": true}

// buildSources joins the probe's source kinds to the manifest's display
// names. A kind the adapter declares but the manifest does not name — and
// a name for a kind the adapter no longer declares — both fail: that is
// what makes adding a source kind a change the generator notices.
func buildSources(dirName string, m *AdapterManifest, golden *probeGolden) ([]Source, bool, error) {
	sources := make([]Source, 0, len(golden.Payload.Sources))
	anyPITR := false
	declared := map[string]bool{}
	for _, s := range golden.Payload.Sources {
		declared[s.Kind] = true
		display, ok := m.Sources[s.Kind]
		if !ok || display == "" {
			return nil, false, fmt.Errorf("adapter %s: source kind %q is declared by the probe but unnamed in %s",
				dirName, s.Kind, ManifestFile)
		}
		sources = append(sources, Source{ID: s.Kind, Name: display, PITR: s.Capabilities.PITR})
		anyPITR = anyPITR || s.Capabilities.PITR
	}
	for kind := range m.Sources {
		if !declared[kind] {
			return nil, false, fmt.Errorf("adapter %s: %s names source kind %q, which the probe does not declare",
				dirName, ManifestFile, kind)
		}
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].ID < sources[j].ID })
	return sources, anyPITR, nil
}

// SupportWindowClosed reports whether a vendor support window ending on
// until has closed by day. An empty until — the vendor publishes no end
// date — never closes.
//
// The comparison is by calendar day rather than instant: a vendor states
// a date, not a moment, and the last day of support is a day of support.
func SupportWindowClosed(until string, day time.Time) (bool, error) {
	if until == "" {
		return false, nil
	}
	end, err := time.Parse(dateLayout, until)
	if err != nil {
		return false, fmt.Errorf("parse support window %q: %w", until, err)
	}
	return day.UTC().Truncate(24 * time.Hour).After(end), nil
}

// dateLayout is how every date in a manifest is written.
const dateLayout = "2006-01-02"

// checkVerified pins the declared engine version to the image the
// integration suite actually pulls: the version must appear in the image
// reference, so a mislabelled version cannot reach the manifest.
func checkVerified(dirName string, m *AdapterManifest) error {
	if len(m.Verified) == 0 {
		return fmt.Errorf("adapter %s: manifest lists no verified engine version", dirName)
	}
	baselines := 0
	seenVersion := make(map[string]bool, len(m.Verified))
	seenEngine := make(map[string]bool, len(m.Verified))
	for _, v := range m.Verified {
		if v.EngineVersion == "" || v.Image == "" {
			return fmt.Errorf("adapter %s: verified entry needs both engine_version and image", dirName)
		}
		if v.SupportedUntil != nil && !datePattern.MatchString(*v.SupportedUntil) {
			return fmt.Errorf("adapter %s: verified entry %s has supported_until %q, which is not a "+
				"YYYY-MM-DD date; state null where the vendor publishes no end date",
				dirName, v.EngineVersion, *v.SupportedUntil)
		}
		// Whichever field carries the engine is the one the version must
		// agree with and the one that must be unique: the image tag for an
		// engine shipped as an image, the artifact URL for one shipped as
		// a library, where several versions share a base
		// (docs/engine-versions.md §1).
		field, engine := "image tag", imageTag(v.Image)
		if v.EngineArtifact != "" {
			field, engine = "engine_artifact", v.EngineArtifact
		}
		if !strings.Contains(engine, v.EngineVersion) {
			return fmt.Errorf("adapter %s: verified engine_version %q does not appear in %s %q",
				dirName, v.EngineVersion, field, engine)
		}
		// Two entries for one version would make a matrix job's result
		// ambiguous, and two for one engine would run the same job twice
		// under different claims.
		if seenVersion[v.EngineVersion] {
			return fmt.Errorf("adapter %s: engine version %q is listed twice", dirName, v.EngineVersion)
		}
		if seenEngine[engine] {
			return fmt.Errorf("adapter %s: %s %q is listed twice", dirName, field, engine)
		}
		seenVersion[v.EngineVersion], seenEngine[engine] = true, true
		if v.Baseline {
			baselines++
		}
	}
	// Exactly one baseline: none would leave every run with nothing to
	// restore from, and several would make "what the last push proved"
	// depend on manifest order.
	if baselines != 1 {
		return fmt.Errorf("adapter %s: %d verified entries marked baseline, want exactly 1", dirName, baselines)
	}
	return nil
}

// imageTag returns the tag half of an image reference, or the whole
// reference when it carries none.
func imageTag(image string) string {
	if i := strings.LastIndex(image, ":"); i >= 0 {
		return image[i+1:]
	}
	return image
}
