package docs_test

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

// goDirective matches the language version the main module declares. The
// patch component is optional: go.mod may carry either form.
var goDirective = regexp.MustCompile(`(?m)^go (\d+\.\d+)(?:\.\d+)?$`)

// goRequirement matches the toolchain version the quickstart asks a reader
// to have before the first command.
var goRequirement = regexp.MustCompile(`You need Go (\d+\.\d+)\+`)

// TestQuickstartNamesTheGoVersionTheModuleRequires keeps the first sentence
// of the quickstart true.
//
// It said "Go 1.24+" from the initial public release until go.mod moved to
// 1.25 and nobody moved the sentence with it. Nothing caught it: the
// version badge at the top of the same file reads go.mod live, so the
// README disagreed with itself in two places a reader sees within one
// screen of each other, and the reader with the older toolchain is the one
// who finds out — either by downloading a toolchain they did not ask for,
// or, with GOTOOLCHAIN=local, by a build that stops before the quickstart's
// first step.
func TestQuickstartNamesTheGoVersionTheModuleRequires(t *testing.T) {
	module := goDirective.FindStringSubmatch(read(t, "go.mod"))
	if module == nil {
		t.Fatal("go.mod declares no go directive — this gate would pass vacuously")
	}
	stated := goRequirement.FindStringSubmatch(read(t, sourceDoc))
	if stated == nil {
		t.Fatalf("%s no longer says which Go version it needs; %s expects the form \"You need Go X.Y+\"",
			sourceDoc, "TestQuickstartNamesTheGoVersionTheModuleRequires")
	}
	if stated[1] != module[1] {
		t.Errorf("%s asks the reader for Go %s+, but go.mod requires %s — a build following the quickstart "+
			"verbatim needs the newer one", sourceDoc, stated[1], module[1])
	}
}

// toolchainDirective matches the toolchain line in go.mod: the exact Go
// release setup-go installs in every workflow, and so the one every
// release is built with.
var toolchainDirective = regexp.MustCompile(`(?m)^toolchain go(\d+\.\d+)\.\d+$`)

// TestModulePinsTheReleaseToolchain keeps a patched toolchain line in
// go.mod, on the go directive's own line.
//
// Without a toolchain line setup-go installs the go directive's version,
// which is the first release of its line. Through v0.37.0 every release
// was built that way, with go1.25.0, and every binary carried standard
// library vulnerabilities that 1.25 patch releases had already fixed.
// Nothing noticed: the vulnerability scan ran on the latest stable Go,
// which was not the toolchain anything shipped with.
//
// The line is held to the go directive's own minor version. CI then tests
// the oldest Go a source build may use, and the line cannot drift to a
// newer one without a decision. A go command that rewrites the line to
// its own version is one way that happens.
//
// Whether the pinned patch is still current is a question with no offline
// answer. The known-vulnerability scan answers it, on the toolchain this
// line names, on every pull request and before every release.
func TestModulePinsTheReleaseToolchain(t *testing.T) {
	mod := read(t, "go.mod")
	module := goDirective.FindStringSubmatch(mod)
	if module == nil {
		t.Fatal("go.mod declares no go directive — this gate would pass vacuously")
	}
	pinned := toolchainDirective.FindStringSubmatch(mod)
	if pinned == nil {
		t.Fatal("go.mod has no toolchain line in the form \"toolchain goX.Y.Z\" — setup-go would install the " +
			"go directive's version, the first release of its line, and build every release with it")
	}
	if pinned[1] != module[1] {
		t.Errorf("go.mod pins a Go %s toolchain under a go %s directive — the toolchain belongs on the "+
			"directive's own line, so that CI tests the oldest Go a source build may use", pinned[1], module[1])
	}
}

// workflowSteps is the part of a workflow file
// TestEveryWorkflowTakesItsGoFromTheModule reads.
type workflowSteps struct {
	Jobs map[string]struct {
		Steps []struct {
			Uses string         `yaml:"uses"`
			With map[string]any `yaml:"with"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

// setupGoStep is one actions/setup-go step: where it is, for a message,
// and its inputs.
type setupGoStep struct {
	where string
	with  map[string]any
}

// setupGoStepsIn returns every actions/setup-go step in one workflow file.
func setupGoStepsIn(t *testing.T, name string) []setupGoStep {
	t.Helper()
	var wf workflowSteps
	if err := yaml.Unmarshal([]byte(read(t, name)), &wf); err != nil {
		t.Fatalf("parse %s: %v", name, err)
	}
	var steps []setupGoStep
	for jobID, job := range wf.Jobs {
		for i, step := range job.Steps {
			if strings.HasPrefix(step.Uses, "actions/setup-go@") {
				steps = append(steps, setupGoStep{
					where: fmt.Sprintf("%s job %q step %d", name, jobID, i),
					with:  step.With,
				})
			}
		}
	}
	return steps
}

// TestEveryWorkflowTakesItsGoFromTheModule keeps the toolchain line the one
// place that says which Go a workflow runs.
//
// A setup-go step with a go-version of its own runs a Go that go.mod does
// not name. The known-vulnerability scan did exactly that until
// 2026-12-19: it ran on the latest stable Go while every release was built
// with go1.25.0, so it answered a question about software nobody shipped.
func TestEveryWorkflowTakesItsGoFromTheModule(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(repoRoot, ".github", "workflows", "*.yml"))
	if err != nil {
		t.Fatalf("list workflows: %v", err)
	}
	found := 0
	for _, file := range files {
		name, err := filepath.Rel(repoRoot, file)
		if err != nil {
			t.Fatalf("relative path of %s: %v", file, err)
		}
		for _, step := range setupGoStepsIn(t, name) {
			found++
			if v, ok := step.with["go-version"]; ok {
				t.Errorf("%s sets go-version %v — it would run a Go that go.mod does not name", step.where, v)
			}
			if v := step.with["go-version-file"]; v != "go.mod" {
				t.Errorf("%s reads its Go from %v, want go.mod", step.where, v)
			}
		}
	}
	if found == 0 {
		t.Fatal("no workflow sets up Go with actions/setup-go — this gate would pass vacuously")
	}
}

// ebuildPath is the Gentoo ebuild template every release renders. Gentoo
// builds from source with the system's Go, so the ebuild's floor is the
// one the build meets or fails on.
const ebuildPath = "packaging/gentoo/app-backup/probavi/probavi-9999.ebuild.tmpl"

// ebuildGoFloor matches the Go build dependency the ebuild declares. The
// patch component is optional, as in go.mod.
var ebuildGoFloor = regexp.MustCompile(`BDEPEND=">=dev-lang/go-(\d+\.\d+)(?:\.\d+)?"`)

// TestEbuildRequiresTheGoVersionTheModuleRequires keeps the ebuild's build
// dependency on the Go version go.mod requires.
//
// It is the quickstart's drift in a file nobody reads aloud: the ebuild
// asked Portage for Go 1.24 or newer while go.mod required 1.25, and
// nothing noticed when go.mod moved. Portage resolves the dependency
// before it builds anything, so a floor below the module's is satisfied by
// a toolchain the build then fails with, and the Gentoo user is the one
// who finds out, after the dependency resolver said everything was in
// place. The PKGBUILD names Go without a version, which Arch's rolling
// toolchain meets, so it has nothing to hold.
func TestEbuildRequiresTheGoVersionTheModuleRequires(t *testing.T) {
	module := goDirective.FindStringSubmatch(read(t, "go.mod"))
	if module == nil {
		t.Fatal("go.mod declares no go directive — this gate would pass vacuously")
	}
	stated := ebuildGoFloor.FindStringSubmatch(read(t, ebuildPath))
	if stated == nil {
		t.Fatalf("%s no longer declares a Go build dependency in the form BDEPEND=\">=dev-lang/go-X.Y\"",
			ebuildPath)
	}
	if stated[1] != module[1] {
		t.Errorf("%s asks Portage for Go %s or newer, but go.mod requires %s — the dependency resolves "+
			"and the build then fails", ebuildPath, stated[1], module[1])
	}
}

// linterPin matches the golangci-lint version a `go install` line names.
var linterPin = regexp.MustCompile(`golangci-lint@v(\d+\.\d+\.\d+)`)

// TestAgentsNamesTheLinterVersionCIInstalls keeps the contributor's linter
// and CI's linter the same one.
//
// The zero-warnings policy is only meaningful if everyone is reading the
// same list, and golangci-lint's findings move between releases: the
// version installed here reports nothing on this repository, while the one
// a developer happened to install six months earlier reports G602 five
// times against `head := make([]byte, 2)` indexed at 0 and 1 — in range by
// construction, and guarded by an io.ReadFull that has already refused a
// shorter read. That is the dangerous direction for a drift to run. A
// finding CI does not have cannot be resolved by fixing anything, so the
// obvious next move is a //nolint on correct code — suppressing a linter
// the project forbids suppressing, to silence a warning that was never
// real.
//
// So AGENTS.md tells a contributor which version to install, and this gate
// holds that sentence to the line CI actually runs.
func TestAgentsNamesTheLinterVersionCIInstalls(t *testing.T) {
	const (
		workflow  = ".github/workflows/ci.yml"
		agentsDoc = "AGENTS.md"
	)
	installed := linterPin.FindAllStringSubmatch(read(t, workflow), -1)
	if len(installed) == 0 {
		t.Fatalf("%s no longer installs a pinned golangci-lint — this gate would pass vacuously", workflow)
	}
	want := installed[0][1]
	for _, m := range installed[1:] {
		if m[1] != want {
			t.Errorf("%s installs golangci-lint at both v%s and v%s — there is no single version to document",
				workflow, want, m[1])
		}
	}
	stated := linterPin.FindAllStringSubmatch(read(t, agentsDoc), -1)
	if len(stated) == 0 {
		t.Fatalf("%s no longer names the golangci-lint version to install; this gate expects a "+
			"`go install …/golangci-lint@vX.Y.Z` line", agentsDoc)
	}
	for _, m := range stated {
		if m[1] != want {
			t.Errorf("%s tells a contributor to install golangci-lint v%s, but %s runs v%s — "+
				"the local run and the merge gate would report different findings",
				agentsDoc, m[1], workflow, want)
		}
	}
}

// changelogRelease matches the newest released heading of CHANGELOG.md.
// [Unreleased] carries no date and is skipped by the date requirement, so
// the first match is the version this repository currently claims to be.
var changelogRelease = regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+)\] - \d{4}-\d{2}-\d{2}$`)

// currentVersion is the newest version CHANGELOG.md declares released.
func currentVersion(t *testing.T) string {
	t.Helper()
	m := changelogRelease.FindStringSubmatch(read(t, "CHANGELOG.md"))
	if m == nil {
		t.Fatal("CHANGELOG.md declares no released version — this gate would pass vacuously")
	}
	return m[1]
}

// versionClaim is one place that must name the current release, and the
// pattern that finds it. Every capture group must equal that version.
//
// The list is deliberately narrow. A blanket search for version-shaped
// tokens would flag the things that must NOT move: the adapters' own
// adapterVersion numbers (postgres is at 0.3.0 quite independently), the
// contract versions probavi-adapter/1 and probavi-evidence/2, and the
// historical notes about v0.1.0's module path. Those are not claims about
// this release, and rewriting them would turn accurate history into a
// lie. What is listed here is only what goes stale.
type versionClaim struct {
	file    string
	what    string
	pattern *regexp.Regexp
}

var versionClaims = []versionClaim{
	{sourceDoc, "the Status line's release claim",
		regexp.MustCompile(`Released as \*\*v(\d+\.\d+\.\d+)\*\*`)},
	{sourceDoc, "the download example's tag",
		regexp.MustCompile(`\$ tag=v(\d+\.\d+\.\d+) `)},
	// Both package filenames, not just the core's. The narrower
	// `probavi_…` form matched only the first of the two the example
	// installs, and the adapter's stayed at 0.35.0 through the v0.36.0
	// bump — an apt line naming an asset that release does not carry.
	// This is the same shape docs/packaging.md is held to below.
	{sourceDoc, "the packaged install example",
		regexp.MustCompile(`probavi[-_](?:adapter-\w+[-_])?(\d+\.\d+\.\d+)_amd64\.deb`)},
	{"docs/docker.md", "the image tag",
		regexp.MustCompile(`ghcr\.io/probavi/probavi:(\d+\.\d+\.\d+)`)},
	{"docs/docker.md", "the reproduce-the-image build argument",
		regexp.MustCompile(`--build-arg VERSION=(\d+\.\d+\.\d+)`)},
	{"docs/packaging.md", "the release-download URLs",
		regexp.MustCompile(`releases/download/v(\d+\.\d+\.\d+)/`)},
	{"docs/packaging.md", "the install examples' version variable",
		regexp.MustCompile(`\$ ver=(\d+\.\d+\.\d+) `)},
	{"docs/packaging.md", "the package filenames",
		regexp.MustCompile(`probavi[-_](?:adapter-\w+[-_])?(\d+\.\d+\.\d+)[-_.]`)},
}

// TestDocumentedVersionsMatchTheChangelog keeps every install instruction
// on the version this repository says it is.
//
// A stale version in an install command is a special kind of wrong: it
// looks tested, it is copied verbatim, and it fails on the reader's
// machine with a 404 rather than in anyone's CI. Bumping a release means
// touching a dozen files across three documents, and the one that gets
// missed is always the one somebody runs.
func TestDocumentedVersionsMatchTheChangelog(t *testing.T) {
	want := currentVersion(t)
	for _, claim := range versionClaims {
		t.Run(claim.file+": "+claim.what, func(t *testing.T) {
			matches := claim.pattern.FindAllStringSubmatch(read(t, claim.file), -1)
			if len(matches) == 0 {
				t.Fatalf("%s no longer contains %s — this gate is watching a line that moved",
					claim.file, claim.what)
			}
			for _, m := range matches {
				if m[1] != want {
					t.Errorf("%s names version %s in %s, but CHANGELOG.md released %s",
						claim.file, m[1], claim.what, want)
				}
			}
		})
	}
}

// devVersion matches the version the binary stamps into itself.
var devVersion = regexp.MustCompile(`(?m)^var version = "(\d+\.\d+\.\d+)-dev"$`)

// TestBinaryVersionTracksTheChangelog holds `probavi version` to the
// release it belongs to.
//
// The stamp is what a drill records as env.probavi_version and what an
// auditor reads back out of a signed record, so a build claiming to be
// the previous release is not a cosmetic slip — it is a signed record
// naming the wrong software. It has drifted before: 0.2.0 shipped and the
// stamp stayed at 0.2.0-dev through everything that followed.
func TestBinaryVersionTracksTheChangelog(t *testing.T) {
	const source = "cmd/probavi/run.go"
	m := devVersion.FindStringSubmatch(read(t, source))
	if m == nil {
		t.Fatalf("%s no longer declares a `var version = \"X.Y.Z-dev\"` stamp", source)
	}
	if want := currentVersion(t); m[1] != want {
		t.Errorf("%s stamps %s-dev, but CHANGELOG.md released %s — a signed record would "+
			"name the wrong build", source, m[1], want)
	}
}

// verifierTag matches a published tag of the independent verifier module.
var verifierTag = regexp.MustCompile(`spec/evidence/v(\d+)\.(\d+)\.(\d+)`)

// verifierPin matches the version the documentation tells people to pin.
var verifierPin = regexp.MustCompile(`probavi-evidence-verify@v(\d+\.\d+\.\d+)`)

// newestVerifierVersion is the highest spec/evidence tag CHANGELOG.md
// names. Highest, not first: the entry announcing v0.2.0 sits above the
// one announcing v0.3.0, because both belong to the same release and the
// older one was written first.
func newestVerifierVersion(t *testing.T) string {
	t.Helper()
	var best [3]int
	var found string
	for _, m := range verifierTag.FindAllStringSubmatch(read(t, "CHANGELOG.md"), -1) {
		var v [3]int
		for i := range v {
			n, err := strconv.Atoi(m[i+1])
			if err != nil {
				t.Fatalf("unparseable verifier tag %q: %v", m[0], err)
			}
			v[i] = n
		}
		if v[0] > best[0] ||
			(v[0] == best[0] && v[1] > best[1]) ||
			(v[0] == best[0] && v[1] == best[1] && v[2] > best[2]) {
			best, found = v, m[1]+"."+m[2]+"."+m[3]
		}
	}
	if found == "" {
		t.Fatal("CHANGELOG.md names no spec/evidence tag — this gate would pass vacuously")
	}
	return found
}

// TestVerifierPinMatchesItsOwnNewestTag holds the documented `go install`
// of the independent verifier to the newest version of *that module*.
//
// It deliberately does not track the release version. spec/evidence is a
// separate Go module with its own tags precisely so it can move when the
// verifier changes and stay still when it does not — 0.3.1 fixes a
// container image and leaves the verifier untouched, so its pin must
// remain v0.3.0. Tying the two together would have forced a meaningless
// module tag on every release, and a wrong pin is worse than a stale one:
// the module proxy records a version permanently, so an install command
// naming a tag that was never cut cannot be repaired afterwards.
func TestVerifierPinMatchesItsOwnNewestTag(t *testing.T) {
	want := newestVerifierVersion(t)
	for _, file := range []string{sourceDoc, "spec/evidence/README.md"} {
		t.Run(file, func(t *testing.T) {
			matches := verifierPin.FindAllStringSubmatch(read(t, file), -1)
			if len(matches) == 0 {
				t.Fatalf("%s no longer shows how to install the independent verifier", file)
			}
			for _, m := range matches {
				if m[1] != want {
					t.Errorf("%s pins the verifier at v%s, but the newest tag CHANGELOG.md "+
						"names is v%s", file, m[1], want)
				}
			}
		})
	}
}
