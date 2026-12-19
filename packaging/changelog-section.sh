#!/bin/sh
# Print one subsection of one release's CHANGELOG.md entry.
#
# The release notes carry a version's Security entry under their own
# heading, so that a reader of the release page sees it without following
# the link to CHANGELOG.md. The text is the changelog's, read here rather
# than written a second time: one statement of a security fix, in the file
# that already records it. v0.37.1 was the case that asked for this; its
# Security entry was added to the published notes by hand.
#
# Used by the release workflow when it drafts the notes. Run from the
# repository root:
#
#   packaging/changelog-section.sh 0.37.1 Security
#
# Arguments: <version, without the v> <subsection heading> [changelog path,
# CHANGELOG.md by default].
#
# Prints the subsection's body without its heading and without leading or
# trailing blank lines, and nothing when the release has no such
# subsection. Exits 2 when the changelog has no entry for the version at
# all: the notes would then lose their section without anyone noticing.
#
# POSIX sh and POSIX awk only: the runner's awk is not necessarily gawk.

set -eu

if [ "$#" -lt 2 ] || [ "$#" -gt 3 ]; then
	echo "usage: $0 <version> <subsection> [changelog]" >&2
	exit 64
fi

version="$1"
section="$2"
changelog="${3:-CHANGELOG.md}"

awk -v release="## [${version}]" -v heading="### ${section}" '
	# A release heading is "## [X.Y.Z] - date". Matching through the
	# closing bracket keeps 0.37.1 from matching 0.37.10.
	index($0, release) == 1 { inrelease = 1; found = 1; next }
	inrelease && /^## / { inrelease = 0; insection = 0 }
	inrelease && $0 == heading { insection = 1; next }
	insection && /^###? / { insection = 0 }
	insection { lines[n++] = $0 }
	END {
		if (!found) {
			printf "no \"%s\" entry in the changelog\n", release | "cat 1>&2"
			exit 2
		}
		first = 0
		while (first < n && lines[first] == "") first++
		last = n - 1
		while (last >= first && lines[last] == "") last--
		for (i = first; i <= last; i++) print lines[i]
	}
' "${changelog}"
