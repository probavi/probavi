package docs_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// changelogSectionScript prints one subsection of one release's changelog
// entry. The release workflow uses it to put a version's Security entry
// into the release notes.
const changelogSectionScript = "packaging/changelog-section.sh"

// changelogFixture has the shapes the script must tell apart: a section in
// [Unreleased], a release whose number starts with the one asked for, a
// section followed by another, a section that ends at the next release,
// and a release with no such section.
const changelogFixture = `# Changelog

## [Unreleased]

### Security

- an unreleased fix

## [1.2.10] - 2026-01-02

### Security

- the wrong release

## [1.2.1] - 2026-01-01

### Added

- a feature

### Security

- **first fix.** It spans
  two lines.

- second fix.

### Fixed

- a bug

## [1.2.0] - 2025-12-01

### Added

- an older feature

[Unreleased]: https://example.invalid/compare/v1.2.1...HEAD
[1.2.1]: https://example.invalid/compare/v1.2.0...v1.2.1
`

// runChangelogSection runs the script and returns what it printed and its
// exit code.
func runChangelogSection(t *testing.T, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command("sh", append([]string{filepath.Join(repoRoot, changelogSectionScript)}, args...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return stdout.String(), 0
	case errors.As(err, &exit):
		return stdout.String(), exit.ExitCode()
	default:
		t.Fatalf("run %s %v: %v: %s", changelogSectionScript, args, err, stderr.String())
		return "", -1
	}
}

// TestChangelogSectionPrintsOneReleasesSubsection pins what the release
// notes take from the changelog.
//
// The notes would fail quietly in either direction. Text from a neighbour
// would put a fix on a release that does not carry it: the section
// [Unreleased] holds, or one from 1.2.10 when 1.2.1 was asked for. And a
// section cut short would leave out part of a fix. A version with no entry
// at all is an error rather than an empty section, so the notes cannot lose
// their Security section to a heading that was mistyped.
func TestChangelogSectionPrintsOneReleasesSubsection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CHANGELOG.md")
	if err := os.WriteFile(path, []byte(changelogFixture), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	tests := []struct {
		name     string
		version  string
		section  string
		want     string
		wantExit int
	}{
		{
			name:    "the asked release only, to the next subsection",
			version: "1.2.1", section: "Security",
			want: "- **first fix.** It spans\n  two lines.\n\n- second fix.\n",
		},
		{
			name:    "a last subsection ends at the next release",
			version: "1.2.1", section: "Fixed",
			want: "- a bug\n",
		},
		{
			name:    "a release without the subsection prints nothing",
			version: "1.2.0", section: "Security",
			want: "",
		},
		{
			name:    "a prefix of a release number is not that release",
			version: "1.2", section: "Security",
			wantExit: 2,
		},
		{
			name:    "a version the changelog does not have is an error",
			version: "9.9.9", section: "Security",
			wantExit: 2,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, exit := runChangelogSection(t, tt.version, tt.section, path)
			if exit != tt.wantExit {
				t.Fatalf("exit %d, want %d (output %q)", exit, tt.wantExit, got)
			}
			if got != tt.want {
				t.Errorf("printed %q, want %q", got, tt.want)
			}
		})
	}
}

// TestChangelogSectionReadsTheRealChangelog runs the script on the file the
// release actually reads. v0.37.1 is the release whose Security entry asked
// for this, and the fixture cannot show the script handles every heading
// the real file has.
func TestChangelogSectionReadsTheRealChangelog(t *testing.T) {
	got, exit := runChangelogSection(t, "0.37.1", "Security", filepath.Join(repoRoot, "CHANGELOG.md"))
	if exit != 0 {
		t.Fatalf("exit %d reading v0.37.1's Security entry", exit)
	}
	if !strings.HasPrefix(got, "- **Release binaries are built with a patched Go") {
		t.Errorf("v0.37.1's Security entry reads %q, want the entry the changelog records", firstLine(got))
	}
}

// firstLine returns s up to its first newline.
func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return line
}

// securityNotes is how the release workflow reads a version's Security
// entry, and noteDownloads is the first section of the notes it writes.
const (
	securityNotes = `packaging/changelog-section.sh "${VERSION}" Security`
	noteDownloads = `echo "## What to download"`
)

// TestReleaseNotesCarryTheSecuritySection keeps the workflow reading the
// Security entry, and keeps it ahead of everything else the notes say.
//
// v0.37.1 fixed binaries that 36 releases had shipped with known
// vulnerabilities, and its generated notes said so only through a link to
// CHANGELOG.md. The section was added to the published notes by hand.
func TestReleaseNotesCarryTheSecuritySection(t *testing.T) {
	workflow := read(t, releaseWorkflow)
	draft := strings.Index(workflow, draftStep)
	extract := strings.Index(workflow, securityNotes)
	downloads := strings.Index(workflow, noteDownloads)
	switch {
	case draft < 0:
		t.Fatalf("%s no longer has a %q step; this gate cannot place against it", releaseWorkflow, draftStep)
	case extract < 0:
		t.Fatalf("%s no longer runs %s — a security fix would reach the release page only as a link",
			releaseWorkflow, securityNotes)
	case downloads < 0:
		t.Fatalf("%s no longer writes %s; this gate cannot place against it", releaseWorkflow, noteDownloads)
	}
	if extract < draft || extract > downloads {
		t.Errorf("%s reads the Security entry outside the draft step's notes, ahead of %q",
			releaseWorkflow, noteDownloads)
	}
}
