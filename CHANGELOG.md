# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Pre-1.0, minor versions may contain breaking changes; every one of them is
recorded here. The adapter protocol and the evidence schema carry their own
versions, independent of the binary (see `docs/`); changes to either are
always called out explicitly.

## [Unreleased]

### Changed

- **A release's notes carry its Security entry.** The generated notes
  pointed to `CHANGELOG.md` for everything a release changed, so a
  security fix reached the release page only as a link. v0.37.1's
  Security section was added to its published notes by hand. The
  release workflow now reads the version's own `### Security` subsection
  from `CHANGELOG.md` with `packaging/changelog-section.sh` and puts it
  under a Security heading ahead of the download instructions. The text
  is the changelog's, so the fix is stated once. A release without a
  Security entry gets no section, and a release whose version has no
  changelog heading fails before it drafts.

## [0.37.1] - 2026-12-19

### Changed

- **Building from source needs Go 1.26.** `go.mod` moves from 1.25 to
  1.26, because govulncheck is a tool dependency pinned in `go.mod` and
  every `golang.org/x/vuln` release after 1.7.0 requires Go 1.26. Holding
  1.25 would have frozen the vulnerability scanner at 1.7.0. Go 1.25
  left upstream support when Go 1.27 shipped. Installing a release needs
  no Go; the quickstart, the AUR `PKGBUILD` and the Gentoo ebuild build
  from source and now need 1.26. Release binaries are built with the
  toolchain `go.mod` pins, go1.26.12 (see Security).
  The ebuild now asks Portage for Go 1.26 or newer. It had asked for
  1.24, below even the 1.25 `go.mod` already required, and a test now
  holds it to `go.mod`, as one already holds the quickstart.

### Security

- **Release binaries are built with a patched Go, and a release refuses
  a binary with a known vulnerability.** v0.7.0 through v0.37.0 were
  built with go1.25.0, the first release of the Go 1.25 line. The
  release workflow took its Go from the `go` directive in `go.mod`,
  which setup-go reads as an exact version, and nothing pinned a newer
  one. Every
  archive and every `.deb`, `.rpm` and `.apk` of those releases therefore
  carries the standard library vulnerabilities fixed in later Go patch
  releases. govulncheck in binary mode reports 65 against the v0.37.0
  core binary, most of them in `net/http`, `crypto/x509`, `crypto/tls`
  and `html/template`. `go version <binary>` prints the toolchain a
  binary was built with. The container image is unaffected: it is built
  in its own Go 1.27 stage. v0.1.0 through v0.6.0 were built with
  go1.24.13. Upgrading replaces the binaries.

  `go.mod` now carries `toolchain go1.26.12`. setup-go installs that
  version in every workflow, so CI tests with the Go a release ships with,
  and `git checkout <tag> && go build` reproduces it. The release
  workflow runs govulncheck in binary mode over every binary it is about
  to publish, before it checksums, attests or drafts anything, and stops
  on a finding. The known-vulnerability scan on every pull request now
  runs on that toolchain instead of the latest stable Go. It had answered
  a question about software nobody shipped, and it now fails when Go
  publishes a security release, until the toolchain line moves. Tests
  hold all three in place: the toolchain line on the `go` directive's own
  minor version, every workflow taking its Go from `go.mod`, and the
  binary scan between the build and the draft.

## [0.37.0] - 2026-12-12

### Added

- **`docs/capabilities.json` says which built-in checks each adapter is
  verified to run.** `adapters[].verified_checks` lists the built-ins
  among `table_exists`, `row_count` and `freshness` that the adapter's
  integration suite runs, against its baseline image, to a pass. It is
  read the way `verified` is: a kind that is absent has not been shown to
  work there, which is not a statement that it cannot. `freshness` is
  the one that reaches past its own result — a record carries
  `backup.newest_data_at` only from a drill that ran it — so the list is
  also where a reader learns on which adapters a drill can be expected to
  fill that field.

  Seventeen adapters list at least one kind today. postgres lists all
  three: it declares no statement of its own, so its suite runs the
  core's own composition — quoted identifiers, `count(*)`, `max()` over a
  `timestamptz` — and the version matrix runs that on every image the
  adapter is verified against. The other fifteen list none, mysql,
  mariadb, mssql and clickhouse among them: their integration suites run
  none of the three, so nothing published may say the built-ins work
  there until one does.

  The list is held in both directions. Each suite that runs a built-in
  calls `capabilities.HoldVerifiedChecks` on the same run, which fails on
  a listed kind that did not pass and on an unlisted kind that did, and a
  `freshness` pass counts only where it read an instant. A unit test fails
  a suite that runs one of the three without calling the hold, and the
  generator refuses a probe that declares a statement for a kind the list
  omits. The field is an addition within `probavi-capabilities/1`
  (`docs/capabilities.md` §2).

- **`docs/capabilities.json` says which record facts each sandbox
  provider fills.** `sandbox_providers[].facts` carries `image_digest`,
  `memory_bytes` and `cpus_milli` — `sandbox.image_digest` and the two
  members of `sandbox.resources` — and, unlike `verified_checks`, is exact
  in both directions: `false` means every record the provider writes
  carries null there, `true` means the provider reads the value back from
  its runtime. A null in a record can therefore be read for what it is:
  from a provider declaring `false`, *this provider cannot say*; from one
  declaring `true`, *nothing was applied* or *the runtime did not answer
  that time*. docker and Kubernetes fill all three; the bare host fills
  both limits and never an image digest, because it runs from no image.

  Each `Descriptor` declares its facts, and the provider's own tests hold
  the declaration. Its unit tests run `sandbox.HoldUnfilledFacts` over
  every answer they fabricate, which fails on a fact declared `false` that
  came back with a value; its integration suite runs `sandbox.HoldFacts`
  on a sandbox created with `memory` and `cpus` set, which also fails on a
  fact declared `true` that came back null. A unit test fails a provider
  whose unit tests or integration suite skip their hold. The field is an addition within
  `probavi-capabilities/1` (`docs/capabilities.md` §2).

### Changed

- **The docker sandbox provider records the image's registry digest in
  `sandbox.image_digest`.** It used to record the container's image id,
  which names one image three ways: the configuration digest on docker's
  classic image store, the index digest on its containerd image store,
  and under podman a bare hex the provider discarded, leaving null. It now
  reads the image's `RepoDigests` and reports the digest the image
  reference resolved to in its registry — the index, for a multi-platform
  tag — which is what `docs/sandbox-providers.md` §6.1 has asked of every
  provider since 2026-12-10, and what a Kubernetes node that pulls the
  image records. A drill on a classic store or under podman therefore
  records a different value than before for the same image, and one a
  registry can look up. Records already signed are unchanged and remain
  conforming; `env.probavi_version` says which rule wrote them.

  The record is null where the runtime cannot say which digest the
  reference resolved to: an image with no registry digest (built or
  loaded locally) on the classic store; a classic store holding several
  digests in the reference's repository, which a tag pulled after its
  platform manifest leaves; and a reference that names a different image
  by the time it is asked about. The residual §6.1 states is reported
  rather than filtered: a local build on the containerd store or under
  podman, and a podman `load`, come back under a digest no registry holds.
  The integration suite compares the provider's answer with Docker Hub's,
  under docker and under podman.

- **The kind node in CI pulls its image from a registry, and the
  Kubernetes suite checks the digest it records.** The integration job
  used to import postgres:16 into the node from a `docker save` archive,
  and a node that imports names a digest of the archive — the residual
  `docs/sandbox-providers.md` §6.1 states — so the value the Kubernetes
  provider recorded in CI was one no registry holds. The step now copies
  the image into a registry container on kind's network with
  `docker buildx imagetools create`, which keeps the index digest, and
  points the node's containerd at it for docker.io with no fallback; the
  node records Docker Hub's index, as a cluster that pulls does. A new
  test compares the provider's answer with Docker Hub's, and fails with
  the archive digest if the image is ever imported again. The copy carries
  every platform of postgres:16, 1.1 GB, because an index with one
  platform is a different index.

- **What a sandbox provider "reads back" is now defined, and one reason
  given for the isolation-class decision is withdrawn.**
  `docs/sandbox-providers.md` §6.1's first rule — a provider reports what
  it read back, never what it was asked for — now says what reading back
  means: the runtime's own state once the sandbox exists, a pod as the
  API server stores it after admission included, which a `LimitRange`
  default or a mutating webhook can make differ from what the provider
  wrote. The Kubernetes provider's applied limits are read exactly that
  way, so nothing in any record changes.

  §6.2 had argued that only docker could record an isolation class,
  because a pod's `runtimeClassName` is read back out of the spec that
  requested it. Under the rule as now written that is a read-back, so the
  argument is withdrawn. The decision itself stands — a parameter naming
  an isolation class is configuration, never evidence — on the reason that
  remains: recording the class would be `probavi-evidence/4` for a
  parameter nobody has asked for.

## [0.36.4] - 2026-11-24

### Changed

- **The docker provider says how podman resolves an unqualified image
  reference.** docker resolves `image: nginx:1.27-alpine` against Docker
  Hub. podman takes it from an image already in its store, from a
  short-name alias, or from a single `unqualified-search-registries`
  entry, and refuses the sandbox otherwise: measured on podman 6.1.4
  both with none of those configured and with two search registries
  under enforcing short-name mode, where podman would prompt and a drill
  has no terminal to answer it. A drill that works under docker can
  therefore fail at sandbox creation under podman until its registry is
  spelled out. The provider keeps passing `image` verbatim, because
  rewriting it would put a reference into the signed record that the
  drill was never asked for; the descriptor and the README now say so.
  The same measurement ran the provider suite — lifecycle, orphan sweep
  and both resource caps — against rootless podman 6.1.4 on cgroup v2
  with the systemd cgroup manager, a major beyond the 5.7.0 the podman
  workflow's runner now carries, and all three pass. Nothing the
  provider does changed.

### Fixed

- **The IoTDB adapter no longer needs curl in the sandbox image.**
  `apache/iotdb:2.0.11-standalone` was rebuilt under the same tag on
  2026-11-20, on Ubuntu 22.04 and without the curl the earlier build
  carried. The adapter read the engine's REST service through curl, so
  every drill against that image waited out the five-minute readiness
  budget and failed as `engine_not_ready` while the engine was serving
  (measured). It now speaks HTTP through bash's own `/dev/tcp`, which
  asks nothing of the image beyond bash, coreutils and awk; the password
  still reaches no argument list. An image that lacks one of those is
  refused before the transfer, as `invalid_request` naming what is
  missing, instead of as an engine that never started. Adapter version
  0.2.0.
- **Five more adapters refuse an image without their HTTP client before
  the transfer.** The prometheus, questdb, solr, tdengine and
  victoriametrics adapters read the restored engine through the image's
  own `curl` or `wget`, and none of them asked whether it was there. An
  image without it was found out only once the engine could not be
  asked whether it was ready: after the readiness budget, as
  `engine_not_ready` — marked retryable in prometheus, tdengine and
  victoriametrics — and in prometheus, questdb and victoriametrics only
  after the artifact had been transferred. Each now asks first and
  refuses with `invalid_request`, saying the image cannot read the
  engine and naming the missing tool. The couchdb, elasticsearch,
  opensearch and weaviate adapters already asked. Every verified image
  carries its client (measured), so no supported drill changes. Adapter
  versions: prometheus 0.7.0, questdb 0.3.0, solr 0.8.0, tdengine 0.7.0,
  victoriametrics 0.4.0.

## [0.36.3] - 2026-11-15

### Changed

- **The VictoriaMetrics sandbox recipe takes `promtool` from Prometheus
  3.13.2 instead of 3.5.5.** `promtool` is the drill's query client, not
  an engine anyone verifies, but the image it came from belonged to an LTS
  line whose support ended on 2026-07-31, and the README recommended it to
  every operator building the wrapper. The recipe and the integration
  suite now copy it from the same Prometheus LTS line the prometheus
  adapter verifies. Nothing the runner reads moved: against a
  VictoriaMetrics 1.150.0 server, both versions printed byte-identical
  output for every shape the runner's filter accepts and every empty
  result (measured 2026-11-15), so the adapter is unchanged.

### Removed

- **PostgreSQL 14 is no longer a verified version.** Its vendor support
  ended on 2026-11-12 with the final 14.x minor release, and
  `docs/engine-versions.md` §1 lists only versions the vendor still
  supports. `TestNoVerifiedVersionIsPastItsSupport` failed on the first
  build after that date, which is what it was written to do: the claim
  went stale on a date, not on a commit. The adapter refuses nothing about
  a 14 cluster, so a drill against one may still pass, but no CI job
  restores from `postgres:14` any more and nothing here proves it. The
  PostgreSQL rows are now 15, 16, 17 and 18 plus the three variant
  images; the baseline stays at 16.

### Fixed

- **The Prometheus adapter README named a version it no longer verifies.**
  Its sandbox recipe built the wrapper `FROM prom/prometheus:v3.5.5` and
  called the result "verified against Prometheus 3.5", but 3.5 left the
  `verified` list on 2026-08-27, when its LTS year ended, and the suite
  has built the same two-line wrapper from `prom/prometheus:v3.13.2` ever
  since. The removal changed the manifest and not the prose beside it, so
  an operator copying the recipe got an image past its vendor's support
  and a claim nothing in CI backed. The recipe, the sentence and the
  example image tag now name 3.13 — the image the suite actually builds
  from.

## [0.36.2] - 2026-10-31

### Changed

- **A MongoDB readiness timeout now says what the engine answered.** The
  verdict named the budget — `engine did not answer ping within 2m0s` —
  and nothing else, which is the one thing an operator already knows: a
  drill that waited two minutes says so by having waited. It now carries
  the last attempt's exit code and the engine's own first line, through
  the same credential scrub every other diagnostic in this adapter uses,
  because this string reaches a signed record through the drill's outcome
  (evidence schema §8). Measured 2026-10-30 against `mongo:8.0` with
  nothing listening on the port: mongosh exits 1, writes nothing to
  stdout, and puts `MongoNetworkError: connect ECONNREFUSED
  127.0.0.1:27017` on stderr — so stderr is preferred, with stdout the
  fallback for a server that answers but not with `1`.

  The integration fixture gained the same obligation: a seed engine that
  never becomes ready now reports its last probe and the tail of what
  mongod itself wrote, read through the docker CLI. That is what the
  `mongodb 8.0` matrix job had needed since 2026-10-20, and the first run
  with it answered in one line — `mongod` refusing to start on the
  runner's kernel, which is the entry below.

### Fixed

- **The MongoDB 8.0 kernel requirement was stated more widely than the
  engine's own refusal, and CI could not say so at all.** `mongod` 8.0
  declines to start on a window of Linux kernels — upstream's deliberate
  refusal, [SERVER-121912](https://jira.mongodb.org/browse/SERVER-121912),
  closed as *Gone away* with no fix version — and the adapter README has
  said so since 2026-08-27. What it said had since become too wide:
  measured 2026-10-30, the same `mongo:8.0` tag (8.0.34) starts normally on
  kernel 7.2.3, where it refused on 7.1.9 in August, because upstream
  exempted the top of the window (SERVER-125742). The README now states the
  window as a window, with both measurements and their dates, and says what
  an operator meeting an `engine_not_ready` verdict should read first —
  MongoDB 7.0 is unaffected (7.0.45 on the same kernel the same day).

  The integration suite no longer spends 855 seconds discovering this. It
  asks the engine once, and if the engine refuses, skips with the engine's
  own refusal line as the reason. Because `go test` exits 0 when every test
  skips — and, without `-v`, discards a passing package's output altogether,
  measured — the job goes green and its log says nothing, so the suite writes
  the refusal to the job's summary page, the one channel that does not pass
  through `go test`. Without it a skip would be indistinguishable from a pass
  from outside. The skip cannot outlive its reason: it records no kernel version, no tag and
  no date, matches only the engine's own structured log id, and fails open
  on anything it cannot interpret, so a slow engine or an unreachable
  provider stays exactly as red as before. The rule it follows is normative
  in `docs/engine-versions.md` §2, and a listed version a host refuses is
  explicitly *not* a refreshed claim.

- **A compressed restore hung forever on a sandbox image whose coreutils is
  uutils rather than GNU's.** The scripts that replay a compressed dump tap
  the stream to keep its last bytes, so the dump can be proved whole
  without inflating it twice, and they did that by redirecting a fifo onto
  `tail`'s stdin. Measured 2026-10-30: Ubuntu 26.04 ships uutils coreutils
  0.10.0 in place of GNU's, and its `tail -c N < fifo` never returns, while
  `tail -c N -- fifo` returns the same bytes GNU does — a pipe or a regular
  file on stdin is fine either way, so only the fifo form is affected. With
  no reader the `tee` feeding it blocked on opening the fifo for writing,
  and the restore sat until the drill's context expired: no diagnosis, no
  verdict, no record. The fifo is now `tail`'s operand in all four scripts
  that tap one (`mysql` twice, `mariadb`, `postgres`), and each adapter's
  script tests assert the invocation rather than the outcome, because a GNU
  host cannot tell the two forms apart.

  The hang reached a drill only on an image built from a distribution that
  ships uutils, which Ubuntu does from 25.10. What found it was CI: GitHub's
  `ubuntu-latest` moved from 24.04 to 26.04 between 2026-10-23 and
  2026-10-24, the script tests run against the host's own tools, and six of
  them timed out.

- **The integration job could not preload its image into the kind node.**
  `kind load docker-image` is `docker save` piped into
  `ctr images import --all-platforms`, and when the host's Docker keeps its
  images in a containerd store the archive is an OCI index whose other
  platforms' manifests are absent, so the import fails with
  `ctr: content digest sha256:… not found` — measured on the ubuntu-26.04
  runner, and not a pin problem: kind v0.33.0 issues the same command as the
  pinned v0.32.0, and `docker save` has no platform flag to narrow what it
  writes. The step now runs kind's own import without `--all-platforms`, so
  ctr resolves the node's platform and ignores the manifests that are not
  in the archive.

- **A damaged Solr backup was reported as a failed restore rather than a
  corrupt source.** The adapter reads the Collections API's own `msg` to
  tell a backup it cannot read from a drill that asked for something
  impossible, and the marker it looked for was `Could not restore core`.
  Measured 2026-10-30: the `solr:10` tag moved to 10.1.0 (image built
  2026-10-29), which answers the same two artifacts — a damaged index, and
  a backup with its `shard_backup_metadata` removed — with HTTP 500 and
  `Could not restore shard`. Both wordings are now markers, because
  `solr:10` moves and an operator may hold either. The drill failed either
  way; what was wrong is the diagnosis an operator acts on, which said the
  restore had failed for engine reasons where the backup was the problem.

  The shard wording does not reach a refusal that is not about the
  artifact: measured the same day on 10.1.0, a location that does not exist
  answers with its own sentence, while restoring into a collection that
  already exists and asking for a replicationFactor the cluster cannot
  place both succeed. Within the 500s the body offers nothing else to key
  on — empty `metadata`, identical `errorClass` and stack trace — so the
  unit table now pins the location refusal to `restore_failed` beside the
  two corrupt wordings.

- **A `barman` drill could not restore a catalogue whose WAL kept the
  modes PostgreSQL wrote.** `restore_command` runs as `postgres`, and
  PostgreSQL writes WAL segments `0600`; `put_file` sets a mode on the top
  directory only, so the segments arrived in the sandbox owned by root and
  closed to the one process that had to read them. Every `restore_command`
  failed, the server stopped at "could not locate required checkpoint
  record", and the drill reported a restore failure against a catalogue
  that was perfectly healthy. The adapter now hands the staged catalogue to
  `postgres` before recovery starts — the same line the `walg` kind has
  carried since it shipped, for the reason it measured then. An operator's
  copy therefore needs no `chmod`, which the adapter README now says. The
  integration fixture used to `chmod -R a+rX` the catalogue open, and that
  is why the gap shipped at all: it now asserts that the archived segments
  arrive closed to everyone but their owner, the way a mode-preserving copy
  delivers them
  ([#428](https://github.com/probavi/probavi/issues/428)).
- **A restored cluster that failed to start reported `pg_ctl`'s line
  instead of the server's.** `pg_ctl` writes "could not start server"
  before the server log the adapter tails, so the one line that explains
  nothing was the one that reached the signed evidence record, while the
  `FATAL` naming the actual cause sat further down the same stderr. A failed start
  now carries the server's own diagnostic — the first line marked `ERROR:`,
  `FATAL:` or `PANIC:` — and falls back to the first line of all when no
  marker matches, which is what a cluster reporting in a language other
  than English still produces. The point-in-time verdict ("recovery ended
  before the requested target time") continues to outrank both, because it
  is a statement about the backup rather than about a line of output. This
  affects every physical source kind: `pgbackrest`, `barman` and `walg`
  ([#428](https://github.com/probavi/probavi/issues/428)).

- **The mysql adapter's `xtrabackup_with_binlogs` kind now names the tool a
  stock image does not have, before the restore rather than after it.** The
  replay runs `mysqlbinlog`, and the official server images do not ship it:
  measured 2026-10-30, neither `mysql:8.4` (the baseline) nor `mysql:9.7`
  carries the binary, which the adapter README had claimed the official
  client tooling does. The absence surfaced from inside the replay — after
  a restore that can run for minutes — as `restore_failed`, a code that
  reads as an engine or backup fault when neither was at fault. The adapter
  now asks the sandbox for `mysqlbinlog --version` before anything is
  transferred and refuses the drill as `invalid_request`, the way the
  postgres adapter already refuses an image without wal-g. The plain
  `xtrabackup` kind is unaffected: it has nothing to replay. The README
  carries the measured table and the measured Dockerfile in place of the
  claim ([#429](https://github.com/probavi/probavi/issues/429)).

- **A `verified` row read as a statement about every source kind an adapter
  declares, and for the mysql adapter it is not one.**
  `docs/engine-versions.md` §2 says a listed version is exercised, and the
  mechanism behind that is each suite resolving its sandbox image from the
  manifest. A suite that *builds* its image can depart from it: measured
  2026-10-31, eleven of the twelve image builds in the adapter suites key
  off the listed image, while `adapters/mysql`'s XtraBackup fixture builds
  `FROM mysql:8.0-debian`, a constant — so the physical source kinds have
  drilled `percona/percona-server:8.4.10` and neither `mysql:8.4` nor
  `mysql:9.7`, though the logical kinds run on all three. §2 now states the
  rule and what a row therefore covers, and the adapter's README says which
  listed images each recipe has drilled. No claim is withdrawn and no code
  changed: what was wider than the measurement was the reading the document
  invited.

## [0.36.1] - 2026-10-01

### Fixed

- **The release could not be built: upstream retired the APT suite one
  matrix image installs pgBackRest from.** `apt.postgresql.org` dropped
  its Debian 11 "bullseye" suite, measured as gone on 2026-10-01 — the
  repository now carries bookworm, trixie, forky, jammy, noble and sid,
  and `dists/bullseye-pgdg/Release` is a 404. `postgis/postgis:17-3.5` is
  bullseye-based and the only such image in the version matrix, so
  `apt-get update` inside the pgBackRest tool image reported "does not
  have a Release file", the `&&` kept the install from running, and four
  `TestPgBackRest*` tests failed. That stopped the first attempt to tag
  this release: the version-matrix gate failed, so the build-and-draft job
  never ran and the tag was moved here once the cause was fixed.

  Nothing in this repository had changed — the same job passed at
  `v0.36.0` twenty-three hours earlier, and nothing between the two
  releases touches an adapter at all. The existing waiver could not cover it
  either: `Acquire::Check-Valid-Until=false` forgives an *expired*
  Release file, and this one is absent.

  Two routes were measured and rejected. There is no bookworm-based
  `postgis/postgis` image — the repository publishes none, so the
  non-Alpine PostgreSQL 17 tags are bullseye or nothing. And Debian's own
  pgbackrest is 2.33, which refuses a PostgreSQL 17 cluster outright:
  `ERROR: [046]: unexpected control version = 1700 and catalog version =
  202406281`.

  A retired suite's last packages stay on `apt-archive.postgresql.org`,
  which still serves bullseye and carries `2.59.1-1.pgdg11+1` — the exact
  pgbackrest this build has always installed. The tool image now prefers
  the live repository and falls back to the archive only when the first
  `apt-get update` fails, so an image whose suite is current is
  unaffected: verified both ways, `postgres:16` keeps installing
  2.59.2-1.pgdg13+1 from `apt.postgresql.org` with its sources untouched.

### Fixed

- **The README's packaged-install command named an asset no release
  carries.** The v0.36.0 bump moved the core package to
  `probavi_0.36.0_amd64.deb` and left the adapter beside it at
  `probavi-adapter-postgres_0.35.0_amd64.deb`, so the one `apt install`
  line a reader copies asked for a file the release does not have —
  measured against the published assets of v0.36.0, which carry
  `probavi-adapter-postgres_0.36.0_amd64.deb` and nothing named 0.35.0 at
  all.

  The gate that exists to prevent exactly this missed it by one
  character: it matched `probavi_<version>_amd64.deb`, which is the core
  package alone, while the same gate's rule for `docs/packaging.md`
  already covered both filenames. The README is now held to that wider
  rule, which fails on the stale version before the fix is applied.

### Fixed

- **`sandbox.resources.cpus_milli` was null in every bare-host record**
  ([#419](https://github.com/probavi/probavi/issues/419)). The provider
  asked systemd for `CPUQuota` — the name of the *setting*, which is what
  a unit file and `systemctl set-property` take and what the provider
  writes — while the manager exposes the quota it holds as
  `CPUQuotaPerSecUSec`. Asked for a property it does not know,
  `systemctl show` prints nothing for it and still exits 0, so the answer
  arrived one value short and the positional read left the CPU limit
  absent beside a filled `memory_bytes`.

  Null never failed a drill and the schema allows it, so nothing broke.
  What was lost is the field's meaning: `docs/sandbox-providers.md` §6.1
  gives null the sense "the provider cannot read back what it set, or
  nothing was applied", and here it could and a limit was. A reader of a
  `remotehost` record concluded that no CPU limit held.

  The quota is now read from `CPUQuotaPerSecUSec` and converted from the
  span of CPU-per-second systemd prints it as — `1s` is 1000 thousandths,
  `1.500000s` is 1500, `500ms` is 500, and a large quota arrives in
  several components (`1min 40s`) which are summed. **The answers are also
  read back by name rather than by position**, which is the half of this
  that was structural: with `--value` one unknown property silently
  shifted every value after it, and measured on systemd 257 and 261 the
  manager returns the properties in its own order anyway. A percentage is
  deliberately not accepted, so the wrong property name cannot look right
  again.

  Evidence records written before this carry `cpus_milli: null` and stay
  exactly as signed; nothing is rewritten. No schema change — the field
  has existed since `probavi-evidence/3` and was always nullable.

### Added

- **The README's YAML examples are now loaded by the loader that reads
  them** (`internal/docs/readmeyaml_test.go`). `internal/config` refuses an
  unknown field and a duplicate key, so a renamed configuration key breaks
  every drill file in the field at once — and left the document a
  newcomer's first drill is copied from untouched.
  `examples/drill.example.yaml` has been held to the loader since Phase 1;
  the README's six blocks were held by nothing, and the last measurement of
  them was by hand at `v0.1.0`.

  Every fenced block is classified by what it declares rather than by how
  it is fenced, and handed to `config.Load` or `config.LoadGameDay`; a
  fragment documenting one section is composed onto a minimal skeleton the
  same loader validates. Keying it on the fence was tried and measured
  wrong: respelling five of the six fences removed them from the gate while
  it still reported success. Thirteen mutations of the document were
  measured against the finished gate: ten fail it — among them a renamed
  `sign_key`, a duplicated `path`, a dropped `sandbox.timeout` and a
  deleted game-day example — and three correctly change nothing, including
  respelling the fences.

### Fixed

- **The release and downloads badges rendered "invalid" in every README.**
  Both needed shields.io to fetch the whole releases list, and it cannot:
  measured 2026-09-30, this repository has 38 releases carrying **367
  assets each — 7827 in total**, so the full list is **12.8 MB** against
  612 KB for `/releases/latest`. Every release adds 367 more assets, so it
  gets less servable rather than more.

  The release badge carried `sort=semver`, which makes shields fetch and
  sort all releases where the default reads `/releases/latest` alone.
  Dropping it costs nothing: this project releases linearly from `main`, so
  latest-by-date *is* highest-by-semver, and GitHub's own
  `/releases/latest` already excludes drafts and prereleases. It now reads
  `release: v0.36.0`.

  The downloads badge is **removed** rather than narrowed to the latest
  release. `…/latest/total` does work, but it reads `0` for days after
  every release while being labelled "downloads", and a number that means
  one thing and says another does not belong on the front page of a trust
  product.

  Every other badge was measured rather than assumed: `license:
  Apache-2.0`, `go: v1.25.0`, `platform: linux | macOS`, `openssf
  scorecard: 7.8`, `openssf best practices: passing`, `codecov: 87%` — all
  render. And `TestNoBadgeNeedsTheWholeReleaseList` now refuses either
  fragment in any README, in all five languages, because neither failure
  looks like a mistake in the URL and the alternative to an assertion is
  noticing by eye.

## [0.36.0] - 2026-09-30

### Changed

- **`exec.env` may not carry a secret, and the core says so when one does.**
  A clarification within `probavi-adapter/1` — no message, verb, field or
  error code changes, which is what §8 permits inside a frozen version.

  Adapter-protocol §2.5 has always said secrets travel only in environment
  variables and never inside a JSON payload. Nothing said it of the one
  field where an adapter could break it: `exec.env` is a JSON object of
  values, and `put_file` is confined to the drill's backup source, so
  `exec.env` was the only route a secret could take into a sandbox. §4.1
  now closes it outright, and states what that buys — **no protocol
  message ever contains a secret**, so a trace of one is safe to attach to
  a bug report.

  §4.1 also names the confusion the rule invites, because §2.5 says secrets
  travel *in environment variables* and this is one. The distinction is who
  writes it down: an adapter **is** given the values of the variables the
  drill declared in `source.credential_env` — that is how it reads an
  encrypted backup at all — and may use them. It may not put one in a
  message, where a reader of the conversation sees it.

  **A measured consequence, now written where it will be read:** no adapter
  in the catalogue references `PROBAVI_SANDBOX_PASSWORD`, not even by name.
  §2.5's `SHOULD` about setting the restored engine's password to it cannot
  be met without sending the value, so meeting the `SHOULD` breaks the
  `MUST`. That is why `couchdb`, `mssql` and `neo4j` ship publicly
  documented constants, and §4.1 now says that is sound rather than a
  concession: a sandbox that publishes no ports and defaults to no network
  leaves the credential protecting nothing reachable. The core still uses
  the ephemeral secret itself, substituting it into `sql_runner.env` for
  checks.

  The rule is detectable rather than only written: the core logs a warning
  when an `exec.env` value equals a secret it holds, naming the variable
  and never the value. **A warning and not a refusal** — refusing would
  fail the drill of an operator who cannot fix someone else's adapter, for
  a value that reaches no record and no log by this route, so the report
  goes to the party that can act on it.

  §11.2 records the two shapes that would open the route in a later
  version — `exec.env_from`, and a `probe` declaration naming the variable
  under which the core injects the ephemeral password at sandbox creation —
  and why neither ships: no adapter needs either, and an argument added
  against no demand is one every adapter author reads forever.

### Changed

- **The drill host is not a sandbox target without an isolation boundary.**
  The third and last of the sandbox doors
  (`docs/sandbox-providers.md` §7) is answered: **no provider may place
  restored production data on the drill host without a boundary between it
  and the ed25519 signing key.** New §4.1 is the rule.

  The question's own premise needed correcting first. It was written as
  *"every provider today puts the restored copy of production data on a
  machine other than the one holding the signing key"* — and that is not
  so: the docker provider drives a **local** daemon unless `DOCKER_HOST`
  says otherwise, which is the README's first example. The commonest
  deployment already keeps the restored copy and the key on one machine.
  The axis is therefore not which machine but **which boundary**.

  Local Docker is unaffected, and now has a stated reason where before it
  had none: §4's defaults are why that arrangement is acceptable — a
  container, `none` networking, no published ports, ephemeral storage,
  forced teardown. `systemd-nspawn` and Incus/LXD are unaffected too; a
  namespace boundary is a boundary. What the rule refuses is a provider
  that starts the restored engine as an ordinary process beside the key,
  which is the **local systemd provider** — moved from the catalog's
  "needs a decision" list to "recommended against", with the reasoned
  answer this catalog exists to give instead of a backlog entry.

  **One residual, and deliberately no gate for it.** The bare-host
  provider has no boundary by design and its target is an environment
  variable, so `PROBAVI_SSH_TARGET=drill@localhost` is the forbidden
  arrangement one variable away. No mechanical check separates it from the
  permitted one: this repository's own integration suite runs that
  provider against `127.0.0.1` on purpose — a CI runner has no second
  machine, a throwaway key and no production data — while an operator's
  `drill@backup-box` that happens to resolve home would pass any loopback
  test. The rule therefore lives where the operator meets it: the
  provider's published constraints in `docs/capabilities.json`, which now
  say the drill host is never an acceptable target, plus
  `docs/sandbox-bare-host.md` §1 and §6.

  With this, all three sandbox doors are answered, and the catalog's
  remaining candidates wait on a demand signal rather than on a decision.

### Changed

- **A sandbox parameter naming an isolation class is configuration, never
  evidence.** The second of the three sandbox doors
  (`docs/sandbox-providers.md` §7) is answered, and the narrower branch
  was taken: such a parameter — `runtime: runsc`, `runtimeClassName: kata`
  — may ship, and **no surface may describe it as evidence of isolation**.
  `sandbox.params` records what was *requested*, never what ran; what a
  record says about a sandbox is what §6.1 asks a provider to read back,
  and an isolation class is not in that set.

  §6.2 states why the other branch was not taken rather than only that it
  was not. Reading the class back would be `probavi-evidence/4` for a
  claim only one of the two candidate surfaces can honestly make: the
  docker CLI reports the runtime a container ran under, while a Kubernetes
  pod's `runtimeClassName` is read back out of the spec that *requested*
  it — which §6.1's first rule forbids reporting as a fact. A schema
  version spent to record one provider's answer and the other's null, for
  a parameter nobody has asked for yet, is a one-way door taken early.
  Nothing in the narrow answer needs undoing if a runtime later becomes
  readable back on both: a parameter documented as configuration can gain
  a fact beside it without contradicting anything already signed.

  Two consequences are recorded with it. The `runsc`/`kata` parameter is
  no longer blocked by this door — what remains in front of it is the
  ordinary one-way door of a new config key, and the per-engine table it
  still owes, because an isolation class changes the syscall surface an
  engine runs against and `docs/capabilities.md` forbids widening
  "verified against" into "supports". And the podman/provider-id question
  — an operator running podman through its docker-compatible shim gets
  records reading `provider: docker` — stops waiting on this door and
  stands on its own, with one of its two answers now constrained to a
  §6.1 fact read back from the runtime.

### Added

- **An endpoint is not a parameter — now enforced, not only written.**
  `docs/sandbox-providers.md` §5 and `docs/drill-config.md` §3.4 both say
  that `sandbox.params` is copied into the signed record verbatim and
  unfiltered, so no connection detail and nothing secret may be declared
  there. Nothing checked it: a provider declaring `host` or `endpoint`
  would have compiled, validated, and signed it.

  `internal/sandbox/registry` now reads every shipped descriptor and fails
  the build gate on a declared parameter whose name carries an endpoint
  word (`host`, `endpoint`, `url`, `socket`, `target` and their kind) or a
  credential word (`password`, `token`, `key`, `secret` and theirs).
  Matching is over whole segments of the key, so `keyspace` and `network`
  pass while `repo.host` and `daemon_socket` do not, and the matcher has
  its own table test — a gate that recognises nothing passes just as
  quietly as the rule it replaces.

  This answers the first of the three sandbox doors in §7, in the
  direction all three shipped providers already take: the endpoint lives
  in the environment (`DOCKER_HOST`, `KUBECONFIG`, `PROBAVI_SSH_TARGET`).
  It does not decide that an endpoint may never be configured — it decides
  that acquiring one means removing a word from a named list, with a
  reason, in a pull request, which is what a one-way door asks for.

  **What the gate cannot reach is stated where it matters** rather than
  left implied: it reads what a provider *declares*, not what an operator
  *writes*, and the `env.` family accepts any key, so `env.PGPASSWORD`
  still reaches a record verbatim. No inspection tells that from an
  ordinary string.

### Security

- **The drill's secrets are masked out of everything a record carries.**
  `docs/evidence-schema.md` §8 has required the core to pass every
  adapter-originated string bound for a record through a redactor that masks
  the values of all secrets it holds, and `docs/sandbox-providers.md` §5
  tells a provider author that the redactor covers exactly those strings.
  Neither was true: one log line in `internal/checks` masked one secret —
  the ephemeral sandbox password — and nothing masked anything reaching a
  record.

  The gap becomes a leak the moment `source.credential_env` carries what
  encrypted backups need it to carry: the passphrase that decrypts the
  artifact. An engine quoting its own configuration back at a failure is
  ordinary behaviour, not misbehaviour, and an adapter is an external
  process anybody may write. An evidence log is append-only and signed, so
  a credential that reaches one can be rotated, never removed.

  `internal/redact` holds the closed list — the values the drill named in
  `source.credential_env`, plus the password the core generated itself —
  and masks each wherever it appears in `error.message`, a `checks[].detail`
  or the drill host's log. Secrets are ordered longest first: masking a
  shorter one that sits inside a longer one would leave the remainder of the
  longer one in the text.

  **Masking runs before the byte caps**, which is what §8 already said and
  the only order that holds twice over — a cut applied first slices a
  passphrase in half and leaves a head no later replacement will match, and
  masking lengthens text, so the cap has to be last. `checks[].detail` is
  capped inside `internal/checks`, so the masking moved there rather than
  sitting at the record boundary beside the error message.

  It is defence in depth and not permission: a value an engine hex-encoded
  or wrapped across lines passes straight through, and adapter-protocol
  §2.5 still binds adapters. `docs/backup-staging.md` §7.4 gains it as the
  fourth rule keeping key material out of a record, with the operator
  consequence that a *non*-secret declared in `source.credential_env` is
  masked too — so that list should hold credentials and nothing else, or
  the diagnostics you need stop being readable.

### Changed

- **`ProcessAlive` refuses a number too wide to be a pid.** Its own comment
  says that signalling a wildcard *is not a question this function may ever
  ask* — and it guarded zero and the negatives while the same wildcard was
  reachable from the other end: `kill(2)` takes a `pid_t`, 32 bits wide, so
  `math.MaxInt64` arrived as `-1`, which means *every process the caller may
  signal*. Measured before the fix, it answered **alive**.

  Unreachable today — `OwnerAlive` is the only caller and refuses such an id
  first — so this was a latent hazard behind an exported function rather
  than a live defect. Fixing the function rather than narrowing its doc
  comment keeps it correct for any caller; unexporting it would have moved
  the guarantee to the package boundary, where a second in-package caller
  reintroduces the hazard silently.

  The rule is `representableAsPid`, a function rather than a condition,
  because **the kernel hides its answer**: a number this refuses would be
  refused by the kernel too, for its own reasons, so the only place the rule
  can be read is where it is written. Both its edges are asserted there.
  `gosec` reads the direct expression — whether the number survives `int32`
  — as the overflow rather than the check for one, so the `pid_t` width is
  named instead of silencing the linter on correct code.

- **A pull request that moves a ceiling and nothing else now measures the
  package whose ceiling moved.** The per-pull-request job selects packages
  by the directory of each changed file, and `.mutation-budget` sits at the
  repository root — so a change to it alone pointed at no package and
  measured nothing. A ceiling lowered past what its package measures would
  have passed the pull request and failed a week later, which is the exact
  latency the job was added to remove.

  The fix is not the full sweep: **a ceiling line that moved names its own
  package.** The job now reads the file twice — the list for which packages
  are declared, the diff for which ceilings changed — and measures the
  union. A comment edit selects nothing; a new package joining selects
  itself.

  Exercised end to end on a throwaway branch: lowering `internal/cli` from
  2 to 1 and changing nothing else selects `internal/cli` and the tool exits
  1, naming both survivors.

- **A key write that could not happen is asserted, and
  `internal/evidence`'s mutation ceiling goes from 6 to 5** — leaving the
  first declared package with **nothing assertable left in it**: every
  remaining survivor is a change no input can distinguish.

  `writeExclusive` syncs only when the write succeeded, and the order
  matters more than it looks. Reversed, a failed write has its error
  replaced by the sync's — and syncing a file nothing was written to
  **succeeds** — so the function reports success and keeps the empty key
  file. A signing key that is not the key is worse than no key: the records
  naming its id already exist, so it cannot be rotated away from and nobody
  can verify what it signed.

  This was recorded as unreachable and was not. The file is opened
  `O_CREATE|O_EXCL` at a path the caller names, and no ordinary filesystem
  fails the write that follows — but **the failure does not have to come
  from the filesystem**. `RLIMIT_FSIZE` is the process's own limit on how
  large a file it may write, and at zero every write to a regular file is
  refused with `EFBIG` while open, sync and close all still succeed. No
  seam, no injection, no parameter that exists for a test.

  Both decisions `.mutation-budget` carried are now settled, and neither
  went the way the question was framed. The directory-sync tolerance was a
  condition wearing no name; this one really was about making a write fail.
  What they share is how they came to be called unreachable: by looking at
  the filesystem and stopping there.

- **The directory-sync tolerance has a name, and `internal/evidence`'s
  mutation ceiling goes from 7 to 6.** A directory fsync is how this package
  promises that the *name* pointing at a fsynced file survives a crash, and
  exactly one failure is forgiven: `EINVAL`, which is what a filesystem that
  does not implement the operation answers. Everything else is a promise it
  cannot make.

  The condition had no test and could not have had one where it sat, because
  no ordinary filesystem answers a directory fsync with anything but success
  or `EINVAL`. The open question was a seam or a permanent survivor, and the
  answer turned out to be neither: what could not be reached was **a
  condition, not a filesystem**. It is now `durabilityUnknown(err)`, a
  function with the reasoning as its doc comment, and a test calls it with
  the errors themselves — nothing added to the production path, nothing
  injected, no parameter that exists for a test.

  The wrapped cases are the ones that earn their place. `os.File.Sync`
  reports through a `*fs.PathError`, so a comparison against the bare errno
  would pass over nothing at all, and every host without directory fsync
  would fail its drills.

- **`internal/sandbox/remotehost` joined the mutation run**, at a ceiling of
  4 — the last of the six packages the scope measurement queued. Every
  package that decides what a signed record says, or whether a sandbox
  holding production data is destroyed, is now measured. It had 101 mutants
  with 18 survivors; seven assertions closed fourteen.

  **The systemd floor is a floor at both ends.** A target running exactly
  the minimum supported version was never accepted by a test — only one
  below and one well above were — and the version line was only ever fed in
  its chatty form. `systemctl --version` omits the bracketed release on
  stripped builds, and two fields is all the rule needs, so the shorter line
  is the one a parser gets wrong and the one nothing exercised.

  The rest are the twins of what the docker and Kubernetes providers gave:
  an exec timeout of zero meaning *no bound asked for* rather than *a bound
  of zero*; a slice answering with fewer fields than the script asked for
  being a missing field rather than a panic; the smallest reported limit
  still being a limit, in bytes and in the percentage systemd reports a CPU
  quota as; a suffix that does not repeat; facts that stay absent when the
  target did not answer; and the cleanup log line that is the only trace of
  a slice and a workspace left behind on a host Probavi does not otherwise
  touch.

- **`internal/sandbox/k8s` joined the mutation run**, at a ceiling of 4. It
  measured 96 mutants with 16 survivors, and nine assertions closed twelve.

  **Requests are set equal to limits so that a pod holding restored
  production data is not evicted under node pressure** — and the guard that
  decides whether to emit them at all accepted waiting for a *second* limit.
  A drill configured with only memory, or only cpus, would have landed in
  the burstable class, where the eviction the code was written to prevent is
  exactly what happens.

  **An empty namespace is no namespace.** A drill naming `namespace: ""`
  says the same thing as one naming none, and taking it literally sends the
  Job to `-n ""` — not the default namespace but no namespace at all.

  **`Facts` stays absent when kubectl did not answer.** The existing case
  could not see this: its failing call printed nothing, so a failure that
  was believed parsed to the same emptiness. A non-zero exit that still
  printed a perfectly good pod is what distinguishes them.

  Also: a pod answering with fewer fields than the jsonpath asked for is a
  missing field rather than a panic; the smallest quantity that survives
  the conversion to thousandths is kept while one that rounds away stays
  absent; `Ti` joined the quantity table, which covered five of the eight
  suffixes; and the same exec-timeout, stdin-flag, suffix-uniqueness and
  cleanup-log statements the docker provider gained.

- **`internal/sandbox/docker` joined the mutation run**, at a ceiling of 3.
  It measured 74 mutants with 12 survivors, and six assertions closed nine.
  The provider turns what the runtime reports into two record fields and
  enforces the isolation defaults.

  **`positiveOrNil` is where docker's reported limits become
  `sandbox.resources` in a signed record.** Zero means *no limit applied*
  and has to stay absent rather than become a limit of zero, which its
  comment says. The other end was the gap: a value too large to parse comes
  back from `ParseInt` **clamped to the largest int alongside its error**,
  so a guard reading the error and the sign the wrong way round records a
  limit nobody set.

  **An exec timeout of zero means no bound was asked for**, not a bound of
  zero — attaching one gives every exec a context that has already expired.
  And a bound the guard steps past is a command the drill's own clock cannot
  reach. Both ends are asserted now, through the runner fake, which records
  whether the context it was handed carried a deadline.

  **A single byte of stdin still opens it.** `docker exec` delivers stdin
  only when asked with `-i`, so a guard that steps past one byte drops the
  smallest input there is while the caller believes it was fed.

  Also: `Facts` stays absent when `inspect` did not answer — a non-zero exit
  is not an error by the Runner contract, so a check reading only `err`
  believes whatever was printed on the way to failing — and the log line
  naming a container leaked by a create that could not be undone, which is
  the only trace of an id nothing outside the call knows.

- **`internal/cli` joined the mutation run**, at a ceiling of 2. It measured
  39 mutants with 3 survivors, and one assertion closed one.

  `Match.Group` was never asserted — only `Match.Word` was — and the group
  word is what `cmd/probavi` looks up to choose the diagnostic an unknown
  subcommand gets. A Match naming the subcommand as its own group finds no
  entry in that table and falls back to *unknown command*, so
  `probavi evidence sign` would answer with a plausible sentence about the
  wrong thing, **in all twenty-three locales**, with every other test green.
  The group is now asserted for every case in the table, the empty ones
  included, so that a resolution with no group carries none rather than
  whatever happened to be in argv.

  Both survivors widen `isGroup`'s bound to admit a one-word command, and
  `Resolve` has already returned for any word that names one before
  `isGroup` is reached — no argument list can tell the two apart.

- **Three tests that skipped where they should have failed now assert.** A
  mutation run found the shape in `internal/sandbox`, and the same question
  asked of the other 85 `Skip` sites in the tree found two more. The rest
  are honest preconditions — running as root, a binary not on PATH, no
  symlinks, an image without an extension, an integration suite behind an
  environment variable — and were left alone.

  **`internal/tools/mutate`** had the worst of them. The whole body of
  `TestModuleRootRefusesAPathOutsideAnyModule` was a skip: it skipped when
  `moduleRoot` answered and passed without a single check when it did not,
  so a `moduleRoot` that stopped refusing anything would have been reported
  as tested. Whether the temporary directory sits inside a module is now
  established by looking for a `go.mod` above it, and the refusal is
  asserted.

  **`adapters/aerospike`** had one that could never assert.
  `TestABackupStillBeingWrittenIsRefused` waited for its fixture writer to
  finish before calling the code under test, so the artifact was always
  settled by the time it was observed — the refusal never happened, the case
  skipped on **every** run, and it spent the whole settle window each time
  to prove nothing. The writes now land inside that window, and the test
  fails if the settle check is broken.

  **`internal/sandbox`** had one introduced the day before, in the very
  change that fixed two others: a skip on `ProcessAlive(1)` guarding an
  assertion about `OwnerAlive("1")`. It is now written without a skip at
  all — the two functions are compared, which says the thing that matters
  however the host is arranged.

- **`internal/sandbox` joined the mutation run**, at a ceiling of 4. It
  measured 26 mutants with **11 survivors** — the worst rate of the fifteen
  packages now declared — and it decides whether a sandbox holding restored
  production data is destroyed or left behind. Seven assertions closed
  seven.

  **The largest find was a guard that looks redundant and is not.**
  `OwnerAlive` refuses an id that is *unparseable or not positive*, and the
  first half appears covered by the second, since `strconv.Atoi` returns
  zero for a name. It is not covered: **Atoi clamps on overflow**, returning
  the largest int alongside its error, so a number too wide to be a pid is
  positive — and a pid that wide truncates to `-1` on its way into
  `kill(2)`, the wildcard meaning *every process the caller may signal*.
  Measured, `ProcessAlive` answers **true** for it. Without that half, a
  sandbox labelled with such a number has a living owner forever and no
  sweep ever reclaims it.

  **Pid 1 owns its sandbox**, which is not a corner: a drill running inside
  a container *is* pid 1, so a guard one step stricter would make every
  sandbox such a drill creates look orphaned — and the next sweep would
  destroy one whose owner is still restoring into it.

  **The start token distinguishes rather than merely exists.** A parse
  landing one field early reads `itrealvalue`, which is zero for every
  process alive, and a token every process shares is the pid rule with extra
  steps. The stat parse was split from the read of `/proc` to make the
  hostile-comm defence its comment describes testable at all — no pid
  produces a name like `(evil) 1 2 3` on demand.

  Two existing tests were **skipping where they should have failed**, which
  is how two of these survived a suite that appeared to cover them. Both now
  establish the precondition first and assert afterwards.

- **`internal/sandbox/cli` joined the mutation run**, at a ceiling of 2. It
  measured 9 mutants with **6 survivors** — the worst rate of the fourteen
  packages now declared — and it is `limitedWriter` plus the subprocess
  plumbing every provider that shells out shares. Four assertions closed
  four:

  **A single environment entry reaches the child.** Those entries exist so a
  secret can reach a CLI without appearing in argv, where every local user
  could read it out of the process list, and every case before this passed
  nil — so nothing said a non-nil one arrives. The mutant that dropped
  exactly one entry dropped the common case of exactly one secret.

  **A run the context ended is identifiable as one, and a command that never
  started names its own cause.** The second is asserted through
  `errors.Unwrap` rather than a message substring: an error naming no cause
  is one a caller can only match on wording.

  **Both edges of the capture cap.** A write that exactly fills it lost
  nothing, and the last byte of room is still used. Every case before this
  crossed the cap in a single oversized write — the one shape that never
  leaves one byte of room and never fills it exactly.

  One sharp edge was found and **written down rather than changed**: a
  deadline that expires *while* the command runs kills it, so `cmd.Run`
  reports an `ExitError` and `Runner`'s documented contract turns that into
  an exit code with no error at all. The caller consults its own context,
  which is what `internal/core` does. It is now asserted instead of being a
  thing to discover.

- **`internal/sandbox/registry` joined the mutation run** at a ceiling of 0,
  and the six packages measured beside it are queued rather than declared.

  The open question was whether any package never named in `.mutation-budget`
  earns a ceiling. It was carrying a hypothesis — that these packages drive an
  external process the tests fake anyway, so a ceiling would measure the fake
  — and the measurement says that is **false**. At 999 ceilings, so nothing
  was refused: `internal/sandbox/cli` 9 mutants / **6 survivors**,
  `internal/sandbox` 26 / 11, `internal/sandbox/docker` 74 / 12,
  `internal/sandbox/k8s` 96 / 16, `internal/sandbox/remotehost` 101 / 18,
  `internal/cli` 39 / 3, `internal/sandbox/registry` 1 / 0.

  Reading the survivors is what settles it. They sit in `limitedWriter`'s
  output cap, in the orphan sweep's liveness decision, in `positiveOrNil` —
  which turns docker's reported limits into `sandbox.resources` in a signed
  record, and whose `<= 0` guard exists precisely so that docker's "no limit"
  does not become a limit of zero — and in a Kubernetes namespace parameter.
  All are pure functions of inputs the tests already control.

  Cost is not the objection either: all seven added about two minutes to a
  sweep that takes twenty-seven. The cost is assertions, sixty-six of them,
  so each package joins in its own change, in `ROADMAP.md` in order of
  consequence per unit of work. `internal/sandbox/registry` joins here
  because a lookup table with one caught mutant needs no work to join.

- **Where a mutation ceiling sits is decided: at the measurement, with no
  slack** — and deliberately not the way `.coverage-floor` works, whose
  sentence in `AGENTS.md` §3.1 had said the two files behave the same way.

  The difference is in what the two count. A coverage floor sits just under
  what its area measures because coverage is a percentage over thousands of
  statements, and a refactor that improves the code moves it for reasons
  that are not a missing test; the slack absorbs that noise. A mutation
  ceiling counts named things — one mutant, at one line, with its reason
  written beside the number — so there is nothing for slack to absorb, and
  the one source of noise that did exist now fails the workflow on its own
  terms rather than hiding inside the number.

  The raise rule follows from that: legitimate for a mutant shown to be
  unobservable, with its reason written down, and **never to absorb a
  survivor nobody has looked at** — that survivor is a missing assertion,
  and the number is the only thing that will say so.

  The cost of no slack is latency rather than noise, and it is named rather
  than argued away: #354 met this ceiling exactly and a feature took it past
  by one, four days later, reported a week after the merge. Slack would not
  have fixed that — it would have hidden the missing assertion permanently
  rather than for a week, and the assertion was that a probe goes out at the
  protocol floor. Whether the gate should also run per pull request for the
  packages a change touches is now its own open question in `ROADMAP.md`.

- **The mutation tool says whether a survivor is stable.** Every survivor is
  now re-run three more times, and a mutant refused on one of those runs
  **fails the workflow on its own terms** rather than as an over-budget
  verdict: the ceiling was met, and what is in doubt is the number behind
  it. The test that refuses the mutant only sometimes is flaky with respect
  to it, so the fix is that test and never a number in `.mutation-budget`.

  The week this was written produced two such mutants by hand, on trees
  where nothing was wrong with the code: one sat in two identical branches a
  race chose between, and one was reached only for some of the permutations
  a map's iteration order produces — **caught 21 times in 25 runs**, which
  is one run in six answering differently. Neither is visible from a single
  run, and the number drifts with no name attached to the drift.

  The check is one-sided on purpose. Rechecking every mutant costs a
  multiple of the mutants, which is hours; rechecking only the survivors
  costs a multiple of the survivors — the full sweep went to 25m16s locally,
  against a CI job that takes roughly twenty-three minutes and is allowed
  sixty. It finds the instability on the run where it presented as a
  survivor, which is the run where it would otherwise have failed the gate
  for no stated reason.

  Measured on the current tree: **all thirty survivors across the seven
  declared packages are stable.**

- **`internal/core` joined the mutation run**, at a ceiling of 1 — and with
  it, every package that decides what a signed record says is now measured.
  It assembles every record a drill signs, which makes it the last package
  that should have been outside the gate. **80 mutants, 9 survivors on the
  way in**; four tests closed eight of them.

  What the measurement found:

  **The backstop behind `docs/evidence-schema.md` §7 recognised one of its
  three sentinels in tests.** It fires when the store refused a record for
  what it contains rather than because writing failed, and the two
  untested sentinels are the ones a real drill reaches — a record over the
  size limit, and a number the canonical form cannot represent. A backstop
  that recognised one in three would leave a drill that ran with no
  evidence at all, which is the outcome it exists to prevent.

  **A sandbox-creation failure overwrites the verdict only when that verdict
  means "we do not know".** A drill that ran out of wall clock while
  creating its sandbox has a verdict already, and it is not the sandbox's —
  a wider guard puts a signed record on the log blaming the provider for the
  clock.

  **`env.host_id` hashes the host that answered.** It is how an auditor
  tells two drill hosts apart in one log, and it is a hash, so a wrong one
  looks exactly like a right one: a reversed guard gives every host in a
  fleet the same id, with the records still valid and still signed.

  **The three cleanup paths say what they could not clean.** Nothing
  downstream changes when a sweep, a teardown or a destroy fails — the
  verdict is decided and the record composed — so the log line is the whole
  of what an operator gets. That is enough here on purpose: a sandbox that
  will not go away holds production data until some later sweep reaches it,
  and a sweep that itself failed silently is how a leak becomes permanent
  without anyone deciding that it should.

  The single survivor is a map's capacity hint, which Go treats as advice
  and no program can observe.

- **`internal/config` joined the mutation run**, at a ceiling of 4. It
  measured 145 mutants with **14 survivors** on the way in, and joining cost
  six tests closing ten of them rather than a line in `.mutation-budget`.
  The package decides which checks run and against what, so a change it
  accepts is a drill proving something other than what was configured.

  What the measurement found, in descending order of consequence:

  **`row_count`'s bounds had no accepting test at their edges.** A minimum of
  zero is what a table allowed to be empty says, and a minimum equal to its
  maximum is the most precise count a drill can assert — the two
  configurations a user is most likely to write, and a validator one step
  stricter would have refused both while every existing test stayed green.

  **A webhook URL the notifier cannot post to was refused by no test.** Not
  by scheme — `ftp://`, `mailto:` — and not by having no host at all, which
  only a URL the scheme condition accepts can reach. The drill would learn
  this at the moment it had something to report, which is the moment a
  notification exists for.

  **No game-day test had a dependency chain of three.** Database, then
  application, then cache is the ordinary shape of one, and a walk that
  queued a member on the wrong count would have called it a cycle. Also
  unasserted: that the cycle diagnostic names only the stuck members (a
  condition listing everyone still contains the right answer, so it is
  asserted in both directions), and that two members naming one evidence log
  by a relative and an absolute spelling collide — the case the guard
  resolves paths for, where every earlier test used identical spellings.

  All four remaining survivors are provably equivalent, and two of them are
  so because of a guard elsewhere: a member naming itself is refused by its
  own rule before the cycle walk runs, so the stuck set is never smaller
  than a cycle of two.

- **`Close`'s choice of failure is asserted, and `internal/evidence`'s
  mutation ceiling goes from 8 to 7.** `Store.Close` releases two things and
  can fail at both, and which failure it then reports is a choice the code
  makes silently: it keeps the log file's error and drops the lock's. Nothing
  asserted the rule — the existing test covers only the case where the lock
  is the sole failure — so the condition accepted being reversed.

  The rule is worth keeping the right way round. A lock that will not release
  leaves a stale lock file, which the next run resolves on its own terms. A
  log file that will not close is the evidence itself, with a tail whose
  durability is now unknown, and an operator told about the lock instead
  would be told the harmless half of what went wrong.

  The assertion goes through the `*os.PathError` rather than the message,
  because both failures render the same sentence and differ only in the file
  they name — a substring matching one matches the other and asserts nothing.

- **The damaged-line warning is asserted in both directions, and
  `internal/evidence`'s mutation ceiling goes from 10 to 8.** A log carrying
  crash artifacts reopens successfully on purpose — the chain continues from
  the last valid record rather than refusing to append ever again — so this
  warning is the only thing telling an operator that the file is not what it
  was, and which lines to go and look at. Nothing asserted it, so both ways
  of getting it wrong were accepted.

  Warning about a log with nothing wrong is not harmless noise: it teaches an
  operator to skip the line, which costs the warning its meaning for the log
  that does have damage. Staying quiet about a single damaged line hides the
  commonest case there is — one interrupted append, which is exactly what a
  crash leaves behind.

  This is the shape `.mutation-budget`'s header excuses as an error check
  that only decides whether a debug line is logged, and it is worth saying
  why this one is not that: the message is a documented operator signal about
  the integrity of the evidence log, not a diagnostic aid for whoever is
  reading the source.

- **The bound on the walk back to a rune boundary is asserted, and
  `internal/evidence`'s mutation ceiling goes from 11 to 10.** `TruncateLine`
  walks back from the cut until it finds a byte that starts a rune, bounded
  by `cut > 0`. Every byte of a Go string can be a UTF-8 continuation byte,
  and the walk then reaches offset 0 with nothing else to stop it: without
  the bound it indexes `s[-1]` and **panics** inside the helper that builds
  `checks[].detail` and `error.message`. Nothing asserted it — every existing
  case, the sweep over every budget included, feeds valid UTF-8, where some
  byte always starts a rune.

  This is a promise to the next caller rather than a live defect, and which
  one it is was worth establishing. No shipped caller can deliver such a
  string today, and every mechanism that prevents it belongs to someone
  else: `internal/checks` composes its details from ASCII and keeps engine
  output out of them by the redaction rule, adapter-supplied text arrives
  through `encoding/json`, and `sanitizeMessage` runs `strings.Map` — and
  both of those coerce an invalid byte to U+FFFD rather than passing it on.
  Measured, not assumed.

  It stays asserted because of what the two outcomes cost. A field the record
  layer rejects leaves a drill that failed for a stated reason; a panic
  leaves no record at all, which is the one result this project does not
  accept — a failed drill still signs.

  The tests also state the boundary of what the helper offers: it refuses to
  split a rune, and it does not repair input that was never valid. A cut
  landing on a lone lead byte keeps that byte. That was true before and
  undocumented, which made it something to discover rather than rely on.

- **The canonical property-name comparison is pinned at its boundaries, and
  `internal/evidence`'s mutation ceiling goes from 12 to 11.** The scheduled
  Mutation workflow reported 13 survivors against 12 on a tree where a local
  run of the same sweep had measured 12. The difference was one mutant, in
  the loop bound of `lessUTF16` — the RFC 8785 ordering the signed bytes
  depend on — and it was neither the machine nor the tree.

  The ordering was asserted through `Canonicalize`, with four property
  names. That is the right assertion for the ordering and cannot reach the
  boundary on purpose: the sort decides which name is the comparison's first
  argument and which its second, and the order the names reach the sort in is
  a map's iteration order, which Go randomises. Measured with the second
  bound mutated and the package run 25 times: **caught 21, survived 4.** A
  gate that answers differently one run in six is not reporting.

  Getting a bound wrong is not a misordering — it indexes one past the end of
  a slice, which panics inside the canonicalizer, the signing path. A record
  whose `sandbox.params` name two keys where one is a prefix of the other
  would intermittently produce no record at all, and those keys come from
  user configuration, which is why the schema requires the RFC rule for them
  rather than assuming ASCII identifiers.

  The same table closes a second survivor: comparing a name with itself must
  be false, or the comparator is not the strict order `sort.Slice` is defined
  against. **The independent verifier already had this test** — both
  implement the same paragraph, and the one that ships as the reference was
  the stricter of the two.

- **`internal/adapter` is back under its mutation ceiling, and the ceiling
  is 10 rather than 15.** The ceiling had no margin: the scheduled run of
  2026-09-21 met it exactly, fifteen survivors against fifteen allowed.
  Protocol negotiation (#354) then added the branch that sends the probe at
  the floor, nothing asserted the version on the wire, and the count went
  to 16 — so the next scheduled run was heading for red. Six of the
  survivors were missing assertions:

  **The version a request carries.** The adapter protocol sends the probe
  at the floor — it is the one request made before anything is known about
  the adapter — and everything after it at what negotiation chose from the
  probe's answer (`docs/adapter-protocol.md` §8). Sending every request at
  the floor, or a probe at whatever was last negotiated, left `Protocol()`
  correct and the adapter receiving the wrong version, and no test could
  see it: every fake adapter in the suite declared the floor alone, so the
  two versions were the same string.

  **An adapter killed to reach EOF on stderr.** When the adapter exits
  cleanly and leaves a child holding the pipe, its exit status reports
  success — the process that had to be killed was not the one the core
  waited for. Dropping the verdict there signs a record for a drill whose
  adapter never finished speaking, and the reason a drill failed is
  usually the last thing written to that pipe.

  **The stderr line cap, at both ends.** A truncated line lost its last
  byte when the cap fell one byte past a read boundary, and a line whose
  text exactly filled the cap was reported truncated although nothing was
  dropped. Also: an environment entry naming no variable at all, which
  `exec` passes to the kernel as it stands, and a grace period the caller
  set being replaced by the default.

  115 mutants, **105 caught**, ten left. All ten are unobservable: seven
  error checks that decide nothing but whether a debug line is logged, a
  channel buffer where both paths receive exactly once, a `> 0` widened to
  `>= 0` where the branch it then takes does what the branch it skipped
  would have done, and a constant whose mutated form is the same number
  once the integer division truncates.

- **The adapter session reaches its lingering verdict in one place.** The
  stderr drain and the reap share one deadline, so a drain that used the
  grace period up leaves the reap none, and which of the two notices first
  is decided by timing. The sentence "a killed adapter that exited cleanly
  still failed" was written once per branch, so a test could only pin the
  copy that happened to run — the same tree reported 16 surviving mutants
  on one run and 17 on the next, differing by exactly that line, and CI
  caught on 2026-09-21 what this machine did not. Behaviour is unchanged;
  the verdict now has one site, reached either way.

- **`internal/checks` joined the mutation run**, and joining it cost three
  assertions rather than a line in `.mutation-budget`. The package decides
  every verdict a record carries, and it had been outside the scheduled
  gate, where coverage says a line ran and nothing says a change to it
  would have been noticed.

  What the measurement found, in descending order of consequence:
  `DialectFrom` — the conversion that carries an adapter's declared
  statements and quoting into a check — had **no direct test at all**,
  because the suite built `Dialect` values by hand. A defect there does
  not produce a wrong answer; it produces an adapter's declarations
  silently never taking effect, with the core going on composing its own
  statements and every check still passing.

  `row_count`'s bounds were never tested at their inclusive edges, so a
  count exactly equal to `min` or `max` could have been refused without a
  test noticing — and `max: 1000` against a table holding exactly 1000
  rows is the commonest configuration there is. The `freshness` clamp for
  a timestamp *ahead* of the drill host's clock was unasserted, as was the
  log line naming which program a failed runner was.

  68 mutants, 58 caught before, **64 after**. The ceiling is 4, and all
  four are unobservable: the future-timestamp clamp's boundaries vanish
  under the detail's truncation to seconds, and an empty environment map
  behaves like a nil one.

### Added

- **The mutation gate now runs per pull request**, scoped to the declared
  packages the branch touched (`Mutation (touched packages)`). The weekly
  sweep stays as the complete answer.

  This is what makes the ceiling policy work in practice. A ceiling that
  sits at the measurement is spent by the next change that adds a survivor,
  and a survivor reported a week after the merge is one whose author has
  moved on — at which point the tempting fix is the number rather than the
  assertion.

  **The cost is far more lopsided than the question assumed.** Measured:
  the whole sweep is about 26 minutes and two packages are **65%** of it —
  `internal/adapter` at 737s and `internal/evidence` at 294s, then
  `internal/manifest` 255s and `internal/config` 144s. The other **ten are
  50 seconds down to nothing**. Cost tracks tests that spawn processes and
  wait on clocks rather than the mutant count: `internal/sandbox/k8s` has
  more mutants than `internal/manifest` and takes 19 seconds to its 255. A
  pull request touching any of ten declared packages pays seconds.

  It is a narrowing, not a replacement, and `AGENTS.md` §3.1 says so: a
  mutant of package P runs against P's own tests, so a change elsewhere can
  still move P's number through a package P imports, and only the weekly
  sweep sees that.

  The job reads its scope from `.mutation-budget` rather than carrying a
  copy, so a package added there is measured on pull requests from the
  moment it is added. Its name is fixed and its condition is true on every
  pull request, because a skipped check reports **success** to a branch
  rule — the trap the version-matrix gate was built around, with a test in
  `internal/docs` holding both.

- **A gate for a test that asserts nothing but a skip**
  (`internal/docs/skiponly_test.go`). It parses every `_test.go` in both
  modules and reports a test, fuzz target or benchmark that reaches a `Skip`
  and nothing that could fail it — asserting directly, or through a helper
  the repository's own convention names `assert*`, `must*`, `require*` or
  `want*`. A helper outside the convention reports its caller, and both ways
  out are improvements: rename it, or assert in the test that owns the claim.

  A test that skips on a false answer cannot tell *this platform cannot do
  that* from *the thing under test stopped working*, and the worst of the
  three found in this repository had a skip guard for its entire body: it
  skipped when the function it was named for answered, and passed without a
  single check when it did not.

  What the gate deliberately does not catch is the other two shapes — a skip
  whose condition calls the function under test where the rest of the
  function does assert, and a skip sitting in front of an assertion it makes
  unreachable. Neither is mechanically distinguishable from a legitimate
  precondition, so it closes the class that can be closed and the package's
  doc comment says exactly that.

- **A fuzz target for `internal/manifest`** (`FuzzCheck`). Four packages
  carried one — `internal/config`, `internal/evidence`, `internal/adapter`,
  `spec/evidence` — and they are exactly the packages that read a document
  somebody else wrote. The backup manifest is the one document in a drill
  that Probavi does not write: a backup job produces it beside its backup,
  and this package decides from it whether the drill proceeds at all.

  Survival is the least of what it asserts. An expectation a manifest
  carries reaches `internal/checks`, where `Satisfied` and `String`
  dereference `rows_min` and `rows_max` **without checking them**, on the
  strength of this package's validation and nothing else. So every
  expectation that survives is exercised against the promise that makes
  those dereferences safe — exactly one form, both bounds together, neither
  negative, and a range that is one. The row count it is tested against is
  computed from the expectation rather than fixed, because an expectation
  nothing can satisfy is a table that can never reconcile: a drill failing
  for a reason its operator did not write.

  Two properties beside it. A fault carries a code and a message, since it
  becomes a record's error object. And the verdict never contradicts the
  fault — no hash without a manifest, no verdict about a manifest that was
  never read, no agreement beside a fault — because an append-only log may
  not carry a sentence its neighbour denies.

  16.5 million executions locally over three minutes, no crasher. The weekly
  workflow discovers targets by listing them, so it needed no edit.

- **What the checks do not read** (`docs/drill-config.md` §3.5, and the
  measured half in `adapters/postgres/README.md`). Two limits that were
  invisible from a passing record:

  A check reads only what it names. `row_count` on `orders` reads
  `orders`; a cluster with two hundred relations and three checks leaves
  a hundred and ninety-seven unread, and no built-in reads an index at
  all — a count is a sequential scan.

  What the engine verifies on read is the engine's setting, not
  Probavi's. Measured on PostgreSQL with one byte changed inside tuple
  content in a physical copy: with `data_checksums` **on**, `row_count`
  fails with `ERROR: invalid page in block 3`; with it **off**,
  `row_count` passes and returns the right number while a row reads
  `mmmmmmmmmmZmmm…` where every character should be `m`. It is **off**
  on the official `postgres:14`, `16` and `17` images and on from 18, and
  a physical restore inherits the source cluster's setting.

  What closes that gap is one line at the source — `initdb
  --data-checksums`, or `pg_checksums --enable` offline — and the
  postgres README now says so where a reader of the physical kinds meets
  it.

### Changed

- **There will be no `integrity` check**, and the ROADMAP item closes on
  the measurement rather than on an opinion. Where an engine verifies
  pages on read, a check that reads a damaged page already fails; where
  it does not, no instrument can answer at all — `pg_checksums` refuses
  because checksums are not enabled, and `amcheck` passes when the
  damaged column is not indexed. A check that cannot answer in the only
  case it exists for is not a check. What the decision costs is stated
  with it: the coverage breadth across relations no check names, and
  indexes, is documented rather than closed.

### Added

- **A gate for the CHANGELOG's own link references.** Every `## [X.Y.Z]`
  section must have a matching `[X.Y.Z]:` reference at the foot of the
  file, `[Unreleased]` must compare from the newest release, and no
  reference may name a section that does not exist.

  It exists because the thing it checks had already gone wrong three times:
  0.33.0, 0.34.0 and 0.35.0 each shipped without their reference, and
  `[Unreleased]` still compared from `v0.32.0` four releases later. Nothing
  noticed, because a missing reference does not break a build — it only
  makes a heading a reader cannot click, in the file that *is* the release
  record. All four references are added with this release.

## [0.35.0] - 2026-09-27

### Added

- **How to drill an encrypted backup** (`docs/backup-staging.md` §7).
  Probavi holds no key of its own and decrypts nothing, so the documented
  path is to decrypt while staging: the cron entry that copies also
  decrypts, and the drill sees an ordinary artifact. The key never enters
  a Probavi configuration, protocol message or record, and a rotated key
  stops the cron entry with the tool's own message rather than showing up
  in a signed record.

  The cost is written down rather than glossed: a decrypted copy exists on
  the drill host for as long as it is kept. Hence a `tmpfs` where the
  memory allows, and deletion in the same cron entry rather than by a job
  that can stop without anyone noticing.

  §7.2 states what an encrypted artifact meets **today**, measured, and
  the three shipped answers differ — ArangoDB recognises the `ENCRYPTION`
  marker and refuses by name, DuckDB fails its opening read with the
  engine's own words, and an encrypted pgBackRest manifest cannot be read
  so `backup.created_at` is null rather than guessed. None silently
  passes. No shipped adapter decrypts, which is the state of the catalogue
  rather than an oversight; the shape one would use needs nothing new from
  the core, because `source.credential_env` is already defined as the
  names of the variables an adapter needs in order to *read* the backup.

  Two boundaries stated as deliberate: there is no `source.decrypt`,
  because a key naming a command would be code execution driven from the
  file whose bytes `drill.config_hash` signs; and decrypting inside the
  sandbox means your own pinned image, because `age` and `gpg` are absent
  from most engine images and the sandbox has no network by default.

  One consequence worth knowing before it bites: a backup manifest's
  checksum is over the bytes the drill is handed, so a manifest written
  over the ciphertext can never match a plaintext artifact.

### Added

- **`--witness <command>` in both verifiers**: a party other than the
  operator can attest the chain head, and one run now reports both
  whether the log is intact and whether it was attested. Specified and
  implemented on 2026-09-27 (`docs/evidence-schema.md` §9.2).

  The gap it closes: the chain and the signature defend the log against
  everyone who does not hold the signing key, and not against whoever
  does — that party can rebuild the log with any content, re-sign it from
  record 1, and nothing in the format dates the result. A party other
  than the operator attesting the head at a moment closes it for every
  reader, not only for whoever kept the anchor.

  **`--witness <command>`, not `--witness <receipt>`.** The verifier runs
  `<command> <head>` and reads the exit status; the cryptography stays
  outside. Parsing an RFC 3161 token would bind every implementation of
  the format document to one witness technology and put a certificate
  chain, a trust store and a revocation question inside the tool an
  auditor runs on a log they do not trust.

  Three exit statuses rather than two: `0` attested, `1` not attested
  (INVALID, exit 2, by §9.1's no-new-status rule), and anything else is a
  failure to run rather than a verdict — a verifier that turned "the
  timestamp authority is down" into INVALID would teach an operator that
  INVALID sometimes means nothing.

  `docs/evidence-witness.md` is the operator's half, and deliberately
  picks no default between a private timestamp authority and a public
  transparency log: the second publishes that this organisation runs
  drills and how often, which is a disclosure a default would make on
  someone's behalf.

  The five vectors of §9.2.5 run in both implementations, which share no
  code, and need no timestamp authority and no network — two committed
  scripts and the published example log are enough. The attesting script
  refuses any head but the one it was armed with, so the vector that
  passes is also the assertion that the verifier passed the right argv.

  Because that verifier changed, its module moves: **`spec/evidence/v0.6.0`**
  — `Witnessed`, the `Witness` type, `witness` in the JSON result, and the
  `--witness` flag — and the documented install pin moves with it. Nothing
  that already called `Verify` or `VerifyAnchored` breaks: both keep their
  shapes, and a v0.5.0 verifier still accepts every log a v0.6.0 one does,
  it simply cannot be asked the witnessed question.

  No record byte changes and no schema version moves. A witness is an
  input to verification, exactly as an anchor is.

## [0.34.0] - 2026-09-27

### Fixed

- **A published evidence-schema version is now held to its worked
  example by a test**, not by remembering to extend a list.
  `internal/spec` validated the golden logs against a hand-written set of
  versions, and `probavi-evidence/3` was published without being added to
  it — so `log_v3.jsonl` went unvalidated against the very schema that
  had just grown to accept it. The set is derived from the schema's own
  `oneOf` branches now, and a second gate refuses a published version
  with no vector beside the others. Both were confirmed to fail before
  they were relied on.

### Added

- **The backup manifest reads `probavi-manifest/2`, and a `baseline`
  check reconciles it.** The manifest gains one optional object,
  `baseline`: what the backup job counted, per table, either exactly
  (`rows`) or as a range (`rows_min`/`rows_max`).

  ```json
  {
    "schema": "probavi-manifest/2",
    "expected_size_bytes": 4182016,
    "baseline": {
      "orders":    {"rows": 100000},
      "customers": {"rows_min": 4980, "rows_max": 5020}
    }
  }
  ```

  ```yaml
  checks:
    - builtin: baseline
  ```

  **It takes no parameters**, and that is the design: the manifest is the
  list of what to reconcile, so naming the tables in the drill config as
  well would let a table added to the backup job and not to the drill go
  silently unreconciled — the gap the check exists to close, one level
  up. One entry produces one result per declared table, named
  `baseline:<table>`, in sorted order.

  **What it adds over `row_count`** is who owns the number. A `row_count`
  bound is written by whoever wants the drill to pass, so a restore that
  lands ninety per cent of the rows passes a loose one. A baseline is
  recorded at backup time by the job that counted — and it is pinned:
  `backup.manifest_hash` reaches every record, so a range that widened
  between two drills is visible in the append-only log. That is also why
  the uncertainty is a range in the manifest rather than a tolerance in
  the drill config (§9.3 of `docs/backup-manifest.md`). A job that can
  state no honest bound states none, and the table is simply not
  reconciled.

  **Both versions are read**, and `docs/capabilities.json` now publishes
  `contracts.backup_manifest.readable_versions` beside the version: the
  other party to this contract is a backup job outside this repository,
  and the newest version alone would read as a requirement to move. A
  manifest with nothing to count stays on `/1`.

  Neither contract below it moved. The count is the adapter's declared
  `row_count` statement or the core's own composition, so `baseline` runs
  on exactly the engines `row_count` runs on; and each reconciliation
  reaches the record as an ordinary check result, which the evidence
  schema has carried since v0. Declaring a `baseline` statement in a
  probe response is refused by conformance check 16, because the core
  would never read it.

  Two configurations are refused rather than run: `builtin: baseline`
  with no `target.source.manifest` (at load, before anything exists), and
  a manifest that declares no baseline (`invalid_request`, where the
  message can say what the file says). The reverse is deliberately not an
  error — a manifest declaring a baseline no drill reconciles is the
  drill deciding what it proves.

- **The published JSON Schema accepts both manifest versions**, and
  `internal/spec` holds it to both halves of the contract: the shapes a
  backup job may write, and the ones it may not. That gate did not exist
  before — the backup manifest is the one published schema whose
  instances this repository does not produce, so nothing here could have
  caught a permissive version of it.

## [0.33.0] - 2026-09-26

### Added

- **Records are `probavi-evidence/3`**, carrying six nullable fields the
  earlier versions had no room for. One bump rather than four, which is
  what the ROADMAP gathered them for.

  `backup.manifest_hash` and `backup.manifest_match` say which backup
  manifest a drill believed and whether the artifact agreed — the
  expectation itself stays out, because it is not comparable to the
  adapter's `backup.checksum` beside it.

  `backup.newest_data_at` is the newest instant found **in the restored
  data**, and it is a measurement rather than a claim: neither
  `backup.created_at` nor a manifest's `created_at` may populate it. The
  core does not go looking on its own — which table and column hold a
  drill's notion of *newest* is exactly what a `freshness` check is
  configured to say, so the field is that check's by-product, and null
  for a drill that ran none. A drill asserting freshness over several
  tables records the newest of them, because that is what bounds the
  loss.

  `sandbox.image_digest` and `sandbox.resources` say what the sandbox
  **actually was**. `sandbox.params.image` holds a tag, which points at
  different bytes over time; nothing until now identified the engine that
  performed the restore. All three providers answer from the runtime
  rather than from the parameters they were handed, and each narrows its
  claim where it must — docker and Kubernetes report what their runtime
  recorded, which is not the cgroup as the kernel holds it, and a bare
  host has no image at all. **Zero is not a limit**: docker writes 0 and
  systemd writes `infinity` for "nothing applied", and both read back as
  null, because a record stating a memory cap of zero would state
  something nothing applied.

  `env.clock_synchronised` is whether the host **believed** its clock was
  synchronised. Nearly everything else in a record rests on that clock —
  `ts`, `backup.created_at`, `drill.pitr_target`, every duration — and a
  log whose whole value is *this happened on this date* rested it on a
  fact it never attested. It attests a belief and not a time: a lying
  time source produces the same `true`, which is why it must never be
  described as doing the outside witness's work.

  Every one is nullable and every read failure records null rather than
  failing a drill — the rule v2 set for the build digests, applied to a
  clock, an image and a pair of limits. v0, v1 and v2 records stay valid
  forever and are never rewritten; `log_v2.jsonl` joins the byte-frozen
  vectors and `log_v3.jsonl` is published beside it, carrying both shapes
  §3 allows.

### Added

- **All three generating built-ins now work against InfluxDB**
  (`adapters/influxdb` 0.6.0), declared as Flux. None applied before: the
  core composed SQL and InfluxDB 2.x has none. `table` names a
  **bucket**, and `column` the field whose newest point `freshness`
  reads.

  ```yaml
  checks:
    - builtin: row_count
      table: metrics
      min: 1
    - builtin: freshness
      table: metrics
      column: usage
      max_age: 24h
  ```

  `table_exists` and `row_count` are one query, and **it floors the count
  at zero**. A bucket that does not exist fails it outright with *"could
  not find bucket"*, which is what `table_exists` reads; a bucket that
  exists but holds nothing would otherwise answer no rows at all, which
  is not a number the core can read — so `max: 0`, asserting a bucket is
  empty, works rather than failing as unparseable output. The floor does
  not swallow the missing bucket: that still fails, measured.

  `freshness` takes the **maximum `_time`**, not `last()`. `last()`
  answers per series and a bucket holds many; the maximum across all of
  them is the instant the check is about.

  **No identifier quoting is declared**, and that is deliberate: the
  core's SQL-standard default is exactly what Flux wants around a bucket
  name, so `from(bucket:{{table}})` arrives already correct. This is the
  one engine in the catalogue where the relational default happens to fit
  a language that is not SQL.

### Added

- **`table_exists` and `row_count` now work against Valkey**
  (`adapters/valkey` 0.6.0), declared as Lua with `table` read as a **key
  prefix** — the same two statements the redis adapter carries, but
  measured against this engine rather than assumed from that one, at
  **both ends of the verified range**: 7.2.14 and 9.1.1.

  The statements use `redis.call`, which is the portable spelling.
  Valkey also exposes `server`, but `redis` works on every verified
  version — 9.1.1's own `redis_version` still reads 7.2.4 — and a
  statement that only worked on the newest would fail the version matrix
  rather than an operator's drill, which is the better place for it but
  still the wrong answer.

  As for redis: every declared statement is free of spaces, because the
  runner expands a check's text by word splitting; `row_count` answers 0
  for an empty prefix rather than failing, so `table_exists` is a
  different statement that asserts the first key; `KEYS` reads the whole
  keyspace, and `SCAN` needs a loop that needs spaces; and `freshness` is
  not declared, because a TTL says when a key will go, not when its value
  arrived.

### Added

- **`table_exists` and `row_count` now work against Redis**
  (`adapters/redis` 0.7.0), declared as Lua, with `table` read as a **key
  prefix** — the check asks about the keys under `<table>:`, which is the
  naming convention Redis itself documents. Neither applied before: the
  core composed SQL and Redis has none.

  ```yaml
  checks:
    - builtin: row_count
      table: probavi      # the keys under probavi:
      min: 1
  ```

  **Every declared statement is free of spaces, and that is not style.**
  The runner expands a check's text by word splitting, so a Lua script
  carrying a space arrives as several arguments and the engine answers
  `ERR value is not an integer or out of range` (measured on 7.2.15).
  That is why the count reads `return#redis.call(...)` and the failure
  message is `no_keys_under_this_prefix`. The same constraint applies to
  a raw check written by hand, which the README now says.

  `row_count` answers **0** for a prefix holding nothing rather than
  failing — a count of zero is a legitimate answer to compare against a
  bound — which is why `table_exists` is a different statement: it
  asserts the first key and fails with its own message when there is
  none. **`KEYS` reads the whole keyspace**, so on a large restore this
  is the expensive check in the set; `SCAN` needs a loop and a loop needs
  spaces, so it is the only form the runner can carry. `freshness` is not
  declared: Redis dates nothing per key — a TTL says when a key will go,
  not when its value arrived.

### Fixed

- **The etcd README gave the wrong reason for its built-ins not
  applying.** Yesterday's wording said a key-value store has nothing for
  `table` to name. Measuring says otherwise: a key prefix serves
  perfectly well, and the redis adapter reads one. The reason is
  `etcdctl`, and it is now stated with what was measured on 3.5.21 —
  `--count-only` is accepted only with `--write-out=fields`, which prints
  six header lines before the count, so no invocation answers the bare
  number `row_count` parses; and a prefix holding nothing answers
  `"Count" : 0` and **exits 0**, so a declared `table_exists` would pass
  for every prefix, asserting *the table exists* on the strength of a
  command that cannot fail.

### Fixed

- **Five adapter READMEs cited MongoDB as an engine whose generating
  built-ins do not apply.** They have applied there since it declared its
  own statements, so `couchdb`, `etcd`, `redis`, `valkey` and `influxdb`
  were each pointing at a sibling for a property it no longer has — a
  claim my own change made false, in five files at once.

  Each now says what is still true of itself. Having no SQL stopped being
  the reason when `probavi-adapter/1` let an adapter declare its own
  statement; for the key-value stores the reason is that there is nothing
  for `table` to name, and `influxdb` simply has not declared any yet.

- **CouchDB's README said the built-ins did not apply because "this
  runner takes a path".** That was the dialect argument, which the
  protocol bump answered. The real reason is structural and is now stated
  with what was measured: a database is already the unit a check reads,
  and below it CouchDB has only documents by id and — on a database
  created `partitioned=true` — partitions. Declaring `table` as a
  partition would answer 400 `database is not partitioned` on every
  ordinary database (measured on 3.5.2), which is a trap rather than a
  mapping.

### Added

- **`table_exists` and `row_count` now work against Chroma**
  (`adapters/chroma` 0.3.0). Neither applied before: the core composed SQL
  and Chroma has none, so an operator wrote request paths for questions
  every other adapter answers with a built-in. `table` names a
  **collection**.

  Both are declared as the same request, because the engine answers both
  from it. A collection that exists resolves to its id and answers a bare
  number, which `row_count` reads; one that does not fails the resolution
  with *"no collection named X in the restored database"* and a non-zero
  exit, which is what `table_exists` reads — and that message says more
  than a status code would.

  **`freshness` is deliberately not declared.** Chroma stores documents,
  embeddings and metadata and has no aggregation over a dated field, so
  no request answers *the newest instant in this collection*. A check
  that needs one is a filtered query written by hand, which is what the
  raw form is for.

  The adapter declares no quoting at all — a declaration rather than an
  omission, since a collection is a path segment.

### Fixed

- **`docs/capabilities.json` said `table` meant "Table, optionally
  schema-qualified", which had stopped being true.** Five adapters now
  declare their own statements for the generating built-ins, so `table`
  names a collection on MongoDB, a label on Neo4j and a class on
  Weaviate — and "optionally schema-qualified" is not merely vague on
  those three, it is false: a qualified name raises a syntax error, which
  each README states. The manifest is the only permitted source of
  capability claims for downstream surfaces, so a claim that drifted
  there is the drift it exists to prevent.

  The parameter now reads as what it is — a table, collection, class,
  label or key prefix depending on the engine, with the adapter deciding
  what it names — and `docs/drill-config.md` says the same at length,
  including the part that does **not** move: the verdict. `row_count`
  returns one integer and compares it against the bounds whatever the
  engine counted, so a record from any of them says the same thing.

### Added

- **The generating built-in checks now work against Weaviate**
  (`adapters/weaviate` 0.3.0), declared as GraphQL. They did not apply to
  this adapter at all before: the core composed SQL and Weaviate has
  none. `table` names a **class**.

  `table_exists` and `row_count` are the same `Aggregate` query, because
  the engine answers both from it — a class that exists yields a count,
  and one that does not yields a GraphQL error the adapter's existing
  fence turns into a failed check. `freshness` aggregates the property's
  `maximum`, which Weaviate renders as an RFC 3339 instant the core
  already reads.

  The adapter declares **no quoting at all**, which is a declaration
  rather than an omission: a class is named bare in GraphQL, so the core
  must not wrap it in the SQL-standard quotes it applies by default.

  One line of the adapter's check script changed with it — the engine's
  answer is now reduced to `"maximum"` as well as `"count"`. That is the
  same work the script already did: undecorating output into the row the
  runner contract requires, which is the runner's job. It is not the
  other thing, recognising a statement in order to rewrite it, which is
  what `probavi-adapter/1` exists to remove and which this script has
  never done.

### Fixed

- The ArangoDB adapter's README claimed its built-ins were "more than the
  MongoDB adapter can offer, where they do not apply at all". MongoDB's
  built-ins have applied since it declared them, so the sentence had
  become untrue about a sibling adapter. It now says what is still true:
  ArangoDB needed no declaration for any of the three.

- **`row_count` and `freshness` now work against Neo4j**
  (`adapters/neo4j` 0.3.0), declared as Cypher. They did not apply to this
  adapter at all before: the core composed SQL and Neo4j has none, so an
  operator wrote raw Cypher for questions every other adapter answers
  with a built-in. `table` names a **node label**.

  The adapter also declares the backtick quoting Cypher takes, rather
  than the SQL-standard double quote the core applies by default.

  **`table_exists` is deliberately not declared, and the reason is the
  engine.** Cypher has no construct for raising a condition: an absent
  label makes `MATCH` return zero rows rather than an error, and the only
  expression that does fail is integer division by zero — which would put
  *"/ by zero"* in front of an operator who asked whether a label exists.
  Nor is one needed: a label exists only while some node carries it, so
  *is this label present* and *did this data restore* are the same
  question, and `row_count` with a `min` answers it and says by how much.

### Fixed

- **A `freshness` check could fail on a round minute and pass every other
  time.** Neo4j renders a datetime as ISO 8601 and omits components that
  are zero, so an instant landing on a whole minute prints as
  `2026-09-24T18:30Z` while every other instant prints with seconds
  (measured on 5.26). The core's timestamp list read only the second
  form, so the check would have passed for weeks and then failed —
  worse than one that never works. Both minute-precision spellings are
  now in the list, which is where a rendering of a timestamp belongs; an
  adapter reformatting its engine's output to suit the core would be the
  core's gap moved rather than closed. A test also holds the widening
  narrow: a bare date is still not an instant.

- **The generating built-in checks now work against MongoDB**
  (`adapters/mongodb` 0.7.0) — `table_exists`, `row_count` and
  `freshness`, which did not apply to this adapter **at all** until now.
  The core composed SQL and MongoDB has none, so an operator could only
  write raw mongosh expressions and the three built-ins every other
  adapter offers were simply absent here.

  ```yaml
  checks:
    - builtin: row_count
      table: orders
      min: 1
    - builtin: freshness
      table: orders
      column: ts
      max_age: 24h
  ```

  The adapter declares each one as a mongosh expression
  (`probavi-adapter/1` §6.1.1, which is explicit that a declared
  statement need not be SQL). **What the adapter chooses is how to ask;
  what the answer means stays the core's** — so a record from a MongoDB
  drill says the same thing as a record from any other engine, and this
  is the first adapter to show that on an engine with no SQL at all.

  Three things, each measured against MongoDB 7.0. `table_exists`
  **raises** rather than returns, because Mongo answers a query against a
  missing collection with null instead of an error. `freshness` sorts by
  the field and takes the first, which is that field's **maximum** — not
  the value in the newest document, which is a different instant; the
  fixture's timestamps run backwards against insertion order so a check
  would catch the difference. And the two ways `freshness` can be asked
  wrongly — an empty collection, a field that is not a date — both raise
  and exit non-zero, so a number is never turned into an instant.

  Raw `sql` expressions still work exactly as before.

- **The second adapter declares `probavi-adapter/1`** (`adapters/cassandra`
  0.6.0), and it is the first to declare a *statement* rather than
  quoting.

  `table_exists` is the one built-in CQL cannot be asked in the core's
  words. The core composes `SELECT count(*) FROM <table> WHERE 1=0`, and a
  CQL `WHERE` clause must name a column, so cqlsh answers
  `SyntaxException`. The adapter declares `DESCRIBE TABLE {{table}}` for
  that built-in — the engine's own way to ask the question, answered from
  the schema, and carrying no row of restored data back.

  The runner used to perform that substitution itself, matching the whole
  statement against the grammar the core generates and rewriting it with
  `sed`. **The declaration produces the identical statement** — the core
  substitutes the same quoted identifier — and deletes the recognition,
  which leaves the runner two lines long. A check of your own reaches
  cqlsh byte for byte, and now nothing there could do otherwise.

  **No identifier quoting is declared, and that is the point of the
  declarations being independent:** CQL quotes identifiers exactly as the
  core does, so this adapter says nothing about it. An adapter states only
  what is true of its engine, and a test holds it to declaring just the
  one built-in.

- **The first adapter declares `probavi-adapter/1`** (`adapters/tdengine`
  0.6.0), and what it declares deletes code rather than adding it.

  TDengine takes bare or backtick-quoted names and refuses the
  SQL-standard form outright — `SELECT count(*) FROM "power"."meters"` is
  error 9728, `syntax error`. The adapter now declares that quoting, so
  the core composes backticks itself, and **the statement rewriting this
  adapter used to do is gone.**

  The rewrite is worth remembering for what it cost. It could not be
  positional, because TDengine also accepts `"a"` as a *string literal*:
  a check of the operator's own carrying a double-quoted string would
  have become a different query, answering a different number, into a
  signed record. So the guard was a regular expression matching the whole
  statement against the grammar the core generates — an adapter
  recognising its own core's SQL in order to correct it. Declaring the
  dialect removed the correction and the guard together, and with them
  that risk. A `sql` check of your own now reaches the engine **byte for
  byte**, which the README had always promised and the rewrite had
  quietly made untrue for statements that happened to match.

  `freshness` still runs through the adapter's script, and the reason is
  the boundary of what a declaration can do: TDengine's `max()` refuses a
  TIMESTAMP argument with backticks exactly as with quotes, and the fix
  depends on what the column *is*, which only the engine knows at run
  time. A static statement cannot ask.

  Nothing else in the catalogue moved. The other adapters speak the floor
  and are driven exactly as before — `docs/capabilities.json` now shows
  one adapter speaking two versions and the rest speaking one, which is
  what per-adapter migration looks like.

- **The adapter protocol moves to `probavi-adapter/1`** — three optional
  `probe` declarations, and no message, verb, error code or required
  field changed. **Every existing adapter keeps working unchanged**: the
  core speaks both versions, probes at the floor and picks the highest
  the adapter declares, and v0 is never deprecated. Migration is per
  adapter and opt-in; mixed fleets are the expected state, not a
  transition.

  ```json
  "identifier": {"open": "`", "close": "`", "separator": "."},
  "checks": {"row_count": {"statement": "SELECT COUNT(*) FROM {{table}}"}}
  ```

  `checks` lets an adapter declare the statement for a named built-in in
  its **own engine's language** — it is explicitly not required to be
  SQL. Until now the core composed `SELECT count(*) …` and
  `SELECT max(…) …` as text and handed it to `sql_runner`, which is the
  core writing SQL for engines that have none or have their own, and four
  built-ins written that way produced four engine-specific failures
  across the catalogue. What the adapter chooses is *how to ask*, never
  *what the answer means*, so a record still says the same thing for
  every engine.

  `identifier` moves quoting to the adapter that knows the dialect. The
  core keeps the guarantee it already had — each part of an identifier
  validated against a fixed pattern before substitution, so a drill
  configuration cannot inject a statement and no declared quoting rule
  can make it able to — and gives up the one it should never have had.

  `sources[].capabilities.select` lets a drill that names a selection
  policy against a kind choosing no backup end at the probe gate, before
  a sandbox exists, instead of inside one. Same code, same verdict, no
  container.

  A record now states the version the drill actually spoke, and
  `docs/capabilities.json` publishes `spoken_versions` beside the
  version, because a consumer reading one value could not tell that the
  floor is still driven. The conformance suite grew checks 16–17,
  appended after v0's frozen fifteen: an adapter declaring nothing passes
  both, and a misspelled check kind is refused there rather than
  silently ignored at drill time.

- **A drill can refuse a backup that is not the one the backup tool
  wrote** (`target.source.manifest`, `internal/manifest`,
  `probavi-manifest/1`). A record already carries the checksum, size and
  creation time the adapter measured on the source; nothing carried what
  those values were *meant* to be. So a drill proved that the file it was
  handed restores, not that the file the backup job produced restores —
  and a truncated copy, a half-finished `rsync`, a download that returned
  zero bytes with exit status 0, or a retention job that swapped in a
  different night's artifact all passed honestly and in full.

  ```yaml
  target:
    source:
      kind: pgdump
      path: /backups/pg/nightly.dump
      manifest: /backups/pg/nightly.manifest.json
  ```

  ```json
  {
    "schema": "probavi-manifest/1",
    "expected_checksum": "sha256:9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
    "expected_size_bytes": 4182016
  }
  ```

  The check runs after the evidence log is open and **before the sandbox
  exists**, so a disagreement fails the drill before the restore and still
  leaves a signed record. The checksum rule is the core's own, computed on
  the drill host: SHA-256 over a regular file's bytes, or a canonical tree
  hash for a directory, stated to the byte in `docs/backup-manifest.md`
  §3. It is **not** the adapter-defined `backup.checksum` a record
  carries, and the two are not comparable — that one answers *what did
  this drill restore* and is only produced during provision, which is too
  late for a check whose whole point is to answer first.

  **No `probavi manifest write` ships, and that is the decision rather
  than the omission** (§9.1). A manifest has to be written at backup time,
  beside the backup, before it is copied anywhere, so such a helper would
  run on a host where Probavi is otherwise not installed. What the
  deferral pays for instead is a documented shell recipe (§3.1) that a
  test executes against the rule on every build, reading it out of the
  specification rather than copying it: a hand-written tree hash framed
  differently would not disagree occasionally, it would disagree on every
  drill forever, and each disagreement would sign a `fail` naming a backup
  that is fine.

  **What is wrong with the manifest is the configuration's problem; what
  disagrees with it is a verdict about the backup.** A manifest that is
  missing, unreadable, not JSON, of an unknown schema, or asserting
  nothing records `invalid_request` with outcome `error` — a drill must
  never write "the backup is the problem" into an append-only log about an
  artifact it never looked at. A genuine disagreement records
  `source_corrupt` with outcome `fail`, and the message names what the
  artifact is and what the manifest expected.

  It catches corruption, not tampering: whoever can rewrite the backup can
  rewrite the manifest beside it, and `docs/backup-manifest.md` §6 says so
  rather than leaving a reader to assume otherwise. The key reaches no
  adapter — the check has happened by the time one runs, and `params` is a
  namespace adapters own. Not yet shipped, and specified as such: the two
  record fields `backup.manifest_hash` and `backup.manifest_match` ride on
  the single `probavi-evidence/3` bump the ROADMAP gathers four items
  into.

- **wal-g repositories, with point-in-time recovery**
  (`adapters/postgres` 0.19.0, source kind `walg`). The Phase 2 promise was
  WAL replay through wal-g *or* pgBackRest and shipped only the second;
  `barman` followed, and this closes the item. A base backup is fetched and
  PostgreSQL replays the archive — to `target.pitr` when the drill names
  one, to the end of the archive when it does not.

  **Only the filesystem backend, deliberately.** wal-g's home is object
  storage, and a drill's sandbox starts with no network at all — the
  isolation default, not a setting. Opening it to the internet to prove a
  backup would trade the guarantee for the convenience, so
  `WALG_FILE_PREFIX` is the backend that works on the terms a drill already
  holds: the archive is staged on the drill host, the adapter moves it into
  the sandbox, nothing reaches out.

  **The image carries a pinned binary.** wal-g ships in no distribution, so
  the sandbox image needs a release binary — the adapter refuses an image
  without it by name rather than letting `command not found` surface from
  inside a restore script, and the README gives the Dockerfile with the
  digest checked in the build, because a pinned tag alone would still let
  the bytes change under a re-tag.

  The repository's own sentinels are the catalogue, measured against v3.0.9
  and PostgreSQL 16: `FinishTime` orders the backups and answers a target,
  and `PgVersion` is `server_version_num`, which is what lets the
  major-version pairing a physical restore can never survive be refused
  **before a byte moves**. A prefix without `wal_005/` is refused — base
  backups with no archive cannot recover past the instant of a backup,
  which is not what this kind declares — and a target before every backup
  is refused naming the oldest backup's own finish time, because recovery
  only rolls forward. A half-written sentinel is passed over rather than
  refused: wal-g writes it last, so one is a backup still in progress.

  The backup is chosen host-side rather than left to wal-g's `LATEST`, so
  `state.backup_id` names what the drill proved rather than a word that
  means something else tomorrow.

- **A drill can prove a recovery to a point in time, not only to the
  backup** (`adapters/mysql` 0.16.0, source kind `xtrabackup_with_binlogs`).
  A full backup proves one moment. Everything written after it — the hours
  an incident actually spans — was outside the drill, and a recovery
  run-book that ends at the full is not the run-book anyone follows at 3am.

  ```yaml
  target:
    source:
      kind: xtrabackup_with_binlogs
      path: /backups/mysql/2026-09-25
      params:
        backup: full
        binlogs: binlogs
    pitr:
      target_age: 6h
  ```

  The full is restored as before, the server is started, and then the
  binary logs are replayed onto it — in that order, because `mysqlbinlog`
  produces SQL and a server has to be up to accept it, which is also the
  order an operator follows.

  **Both members live in one source directory.** The core hands an adapter
  only files belonging to the drill's configured source (adapter protocol
  §4.2), so a server's live binary log directory is not something a drill
  can point at; an archive copies the logs beside the full they follow.
  Both are named explicitly in `params`, so renaming a directory cannot
  silently change what a drill proves.

  **Where the replay starts is the backup's own answer**:
  `xtrabackup --backup` writes `xtrabackup_binlog_info` naming the log file
  and position the server had reached, so there is no overlap to re-apply
  and no gap to guess at. A backup that carries none was taken from a
  server with the binary log switched off, and is refused with that said.

  **Two refusals rather than a best effort.** A missing first log means the
  chain has no beginning. A gap in the middle is worse: the replay would
  succeed, stop early, and leave a signed record claiming a recovery that
  skipped whatever the missing log held. Both fail the drill by name.

  Two honesty points, both in the README. Binary log event timestamps are
  **second-granular** while a drill's target is an absolute instant in
  milliseconds, so the point actually reached can be earlier and coarser
  than the point requested — `drill.pitr_target` records the instant
  *requested* and never claims otherwise. And the replay runs under
  `TZ=UTC` with the target converted to UTC, because `--stop-datetime` is
  read in the client's local zone: left to the image's zone, the same drill
  config would stop at a different point on a differently configured host.

  The replay's seconds count toward `restore_seconds` rather than a phase
  of their own — every one of them is time before the database is usable,
  which is what the RTO trend is for — and `state.mode` reads
  `physical+binlog`, because it is a different proof from a full-only
  restore.

  **`adapters/mariadb` 0.6.0** follows on the same shape, with the source
  kind `mariadb_backup_with_binlogs` and one real difference rather than a
  copy: MariaDB renamed the `xtrabackup_*` metadata files at 11.0, so the
  binlog coordinate is read under either `mariadb_backup_binlog_info` or
  `xtrabackup_binlog_info` — the same pair this adapter already accepts
  for the checkpoints file. Measured: 10.11 writes
  `xtrabackup_binlog_info` and 12.3 writes
  `mariadb_backup_binlog_info`, both carrying the same `file` TAB
  `position` line. Its tooling is its own throughout (`mariadb-binlog`,
  the `mariadb` client), and the official images ship all of it, so this
  kind needs no image built for it.

- **`target.source.select` is a drill-config key, not only an adapter
  parameter.** The rollout above put the policy in `source.params`, which
  the core hands an adapter uninterpreted — the reversible order, chosen so
  the semantics could settle across 26 adapters before anything was fixed
  in the core schema. They have, so the key is promoted:

  ```yaml
  target:
    source:
      kind: pgdump_dir
      path: /backups/pg
      select: oldest        # newest (default) | oldest | random
  ```

  The loader validates the **value** — one of the three, and nothing else —
  so a typo fails at load with exit code 3 and no evidence record, rather
  than inside a sandbox that was created for nothing. Setting it both ways,
  as `select` and as `params.select`, is refused too: two places saying
  which backup a drill proves is one place too many.

  What the core deliberately does **not** validate is whether the source
  *kind* chooses a backup at all. That is engine knowledge the core does
  not hold and must not start holding, and every adapter that implements
  the parameter already refuses it by name, with a message naming what the
  kind restores instead. Validating it in the core would need a
  probe-declared capability, and the adapter protocol's v0 is frozen
  (§11) — a major version bump buying a worse diagnostic than the one that
  exists.

  So the promotion costs nothing downstream: the key reaches the adapter as
  `source.params.select`, no adapter changes, no protocol version, and no
  evidence field — `backup.checksum` and `backup.created_at` already name
  what was proved, and `drill.config_hash` covers the file that asked for
  it. A drill that already set `params.select` keeps working untouched.

- **A drill can prove the oldest backup in the retention window, not
  only last night's** (`adapters/postgres` 0.18.0, `source.params.select`).
  Every directory kind restored the newest member and nothing else was on
  offer, so a drill running every night proved the newest backup every
  night and said nothing whatever about the oldest one still in the
  window — which is the one an incident reaches for, once it is clear the
  damage predates yesterday. A rotated encryption key, bit rot on colder
  media, a format the current tooling no longer reads: none of them are
  visible from the newest end.

  `select` takes `newest` (the default, and what every existing drill
  keeps doing), `oldest` or `random`, on `pgdump_dir`,
  `timescaledb_dump_dir` and the two `with_globals` kinds when
  `params.dump` does not name the member outright. It is a
  `source.params` value rather than a core config key on purpose: what
  "newest" means is engine knowledge — a dump header here, an LSN
  elsewhere — so selection is adapter behaviour, and params is what the
  core hands an adapter uninterpreted. No core config key, no adapter
  protocol version, no evidence schema change, and no adapter obliged to
  implement it.

  Two properties are worth stating. `oldest` is not `newest` turned
  around: a dump this adapter cannot date loses under **both** policies,
  because being undatable is not a clock. And `random` is not
  reproducible and is not asked to be — it draws from the dumps that
  carry their own clock, and what it restored is still in the record,
  since `backup.checksum`, `backup.size_bytes` and `backup.created_at`
  name the artifact while `source.params` never reaches a record at all.
  Asking a kind that selects nothing to select — `pgdump`, `pgbackrest`,
  `barman`, or a `with_globals` source that already names its `dump` —
  is refused rather than ignored.

  Rolling out across the catalogue on those semantics: **`adapters/mysql`
  0.15.0** (`mysqldump_dir`, and `mysqldump_with_users` without
  `params.dump`) and **`adapters/mariadb` 0.5.0** (`mariadb_dump_dir`);
  then the four adapters whose artifacts record no clock at all —
  **`adapters/etcd` 0.5.0**, **`adapters/mongodb` 0.6.0**,
  **`adapters/sqlite` 0.2.0** and **`adapters/duckdb` 0.2.0**. There the
  order is file modification time, so `oldest` is exactly as strong as
  the timestamps in the directory are, and each README says so rather
  than leaving it to be discovered; `precedes` really is `beats` turned
  around in those four, which is the difference from the adapters above
  and is stated in each. Each adapter carries its own copy of the policy,
  which is what the protocol boundary costs and buys: no adapter is
  obliged to implement it, and none can break another's.

  Then the six whose candidate is a **subdirectory** rather than a file,
  dated from its own manifest: **`adapters/cassandra` 0.5.0**,
  **`adapters/scylladb` 0.3.0**, **`adapters/prometheus` 0.6.0**,
  **`adapters/victoriametrics` 0.3.0**, **`adapters/weaviate` 0.2.0** and
  **`adapters/solr` 0.7.0**. Five of them rank by what the candidate
  states about itself — a Cassandra or ScyllaDB `manifest.json`, a
  Prometheus block's `meta.json`, a VictoriaMetrics or Weaviate metadata
  file — so `oldest` there is exactly as strong as `newest` already was;
  `adapters/solr` orders by directory time, and its README says so in the
  same words the four above use. One policy changed more than an ordering,
  in `adapters/weaviate`: its refusal of a newer failed or in-progress
  attempt guards `newest`, where proving an older backup would let the
  record imply the newest, and it does not apply under `oldest` or
  `random`, where the operator has named which end of the window the drill
  is about — otherwise one failed backup job would make that far end
  undrillable, which is the only thing `oldest` exists to reach. A
  directory holding no completed backup is still refused under every
  policy.

  Then **`adapters/mssql` 0.9.0**, alone, because it is the one adapter
  that had to answer the question twice. `bak_dir` and `bak_with_logins`
  choose an *artifact*, and only the engine can say what a file holds — so
  the ranking happens in the sandbox over what `RESTORE HEADERONLY`
  reported for every candidate, and the datedness rule survives inversion
  there exactly as it does in `adapters/postgres`. `bak_chain` chooses a
  *chain*, and the policy picks which full backup it is anchored on,
  ordered by the checkpoint log sequence number the engine itself assigns;
  everything after the anchor follows from that full's own checkpoint, so
  an older full brings its own differentials and its own logs and the
  chain ends where the next full begins. That makes `select: oldest` on a
  chain directory the strongest form this feature takes anywhere in the
  catalogue: it proves the far end of the retention window still replays
  forward, which is the recovery an incident actually performs. There is
  no datedness rule to preserve on a chain — a full whose checkpoint
  cannot be read is refused rather than ranked, under every policy — so
  `oldest` there really is `newest` turned around.

  Then the last four whose artifacts state their own instant:
  **`adapters/arangodb` 0.2.0** (a dump's own `dump.json`),
  **`adapters/influxdb` 0.5.0** (the timestamp stem `influx backup` writes
  into each manifest's file name), and **`adapters/redis` 0.6.0** and
  **`adapters/valkey` 0.5.0** (the `ctime` field in an RDB header).
  `oldest` is exactly as strong as `newest` on all four, because a copy's
  file time cannot make an artifact look like either end of the window.
  Three of them keep the rule that does not invert — a candidate that
  states an instant outranks one that states none, under `oldest` too —
  and `adapters/influxdb` needs no such rule at all, because a
  subdirectory holding no timestamped manifest is not an `influx backup`
  output and never became a candidate.

  Then **`adapters/clickhouse` 0.4.0**, **`adapters/couchdb` 0.2.0**,
  **`adapters/firebird` 0.2.0** and **`adapters/neo4j` 0.2.0**. Three of
  those order by file time, and each README says so rather than leaving it
  to be discovered — for `adapters/firebird` that is a decision rather
  than an absence: a gbak header carries the wall clock of the host that
  took it with no offset, so it is not an instant two artifacts may be
  ranked by, and the ordering must not depend on a zone being declared.
  `adapters/clickhouse` is the one that dates itself, by the backup time
  each archive's own manifest records, so `oldest` there is as strong as
  `newest` already was; its refusal of a newer *unreadable* archive guards
  `newest` and does not apply under `oldest` or `random`, the same scoping
  `adapters/weaviate` applies to its own newer-attempt refusal and for the
  same reason.

  Then **`adapters/h2` 0.2.0** (both its directory kinds),
  **`adapters/qdrant` 0.2.0** (both of its) and **`adapters/questdb`
  0.2.0**, all three ordering by file time — directory time for
  `adapters/questdb`, whose candidate is a data root rather than a file —
  and each README saying so rather than leaving it to be discovered.

  And finally **`adapters/tdengine` 0.5.0**, which completes the rollout —
  **35 kinds across 26 adapters** — and is the one that needed its ordering
  corrected rather than extended. It used to substitute a directory's
  modification time for a missing recorded instant and compare the two
  against each other, which are different clocks: when the backup was taken
  *there* against when the file was written *here*, the comparison
  `adapters/clickhouse` refuses in as many words. A dump freshly copied in
  and recording nothing could therefore outrank the genuinely newest dump.
  The two facts are now kept apart in the shape the postgres and cassandra
  adapters already use, so **`newest` may pick a different member than
  before in a directory that mixes dated and undated dumps** — deliberately,
  and toward the backup a record can say something true about.

  `adapters/aerospike`'s `asbackup_dir` takes no policy and never will:
  `asbackup -d` splits a single backup across the files of one directory,
  so the directory is the artifact and there is nothing to select.

- **A release now runs the binaries it publishes.** Everything else in
  this repository proves the source tree: the unit suite, the integration
  suite and the version matrix all build from the working directory, and
  the release workflow built the archives, checksummed them, attested
  them and drafted a release without ever executing one. Two things were
  only provable that way. The archives are built with flags no other
  build uses — `-trimpath`, `-s -w`, and the `-X main.version` that
  stamps the identity every signed record carries as
  `env.probavi_version` — and `-X` against a symbol that has moved is
  silent by design, so a failed stamp would have put the wrong build into
  an auditor's record. And the binaries are meant to run where there is
  no Go, no build tree and no glibc, which is what `CGO_ENABLED=0` is
  for.

  `packaging/drill-from-archives.sh` unpacks the published archives in a
  musl container holding nothing but the docker CLI, checks them against
  the release's own `SHA256SUMS`, asserts no toolchain is present, and
  completes a real drill — a live `pg_dump` restored into a real sandbox,
  `service_healthy` and `row_count`, then the log verified offline by the
  same released binary. The version is read back twice: from
  `probavi version` and from the signed record. The release workflow runs
  it over its own `dist/` **before it drafts anything**, and CI runs it on
  every pull request on **amd64 and arm64**, natively. Two gates hold the
  order and the coverage, because a drill after the draft reports on a
  release instead of stopping one.

- **Barman backups drill, with point-in-time recovery** (`adapters/postgres`
  0.17.0, source kind `barman`). The point-in-time item in Phase 2 promised
  *WAL replay via wal-g or pgBackRest* and shipped only the second; of
  thirty-two adapters exactly one declared `pitr`, and within it exactly
  one source kind carried it. This is the second.

  Barman's own restore is server-side — `barman recover` runs where the
  catalogue lives and ships files over rsync or ssh — which is not a shape
  a drill has. Its *layout* is, and that is what the adapter reads,
  measured against Barman 3.20.0: `meta/<id>-backup.info` for the
  metadata, `base/<id>/data/` for the cluster as `pg_basebackup` wrote it,
  and `wals/<first sixteen>/<segment>` for plain uncompressed WAL. So the
  adapter places the cluster, points `restore_command` at the WAL tree,
  and lets PostgreSQL recover.

  **It needs nothing the official postgres image does not already ship.** A
  real Barman backup restores in stock `postgres:16`, promotes, and carries
  both the rows inside the base backup and the rows written after it and
  replayed from archived WAL — that is the difference from the `pgbackrest`
  kind, which needs its tool in the sandbox image. Both need an idle
  sandbox, because both replace the data directory.

  Refused before the transfer, as `pgbackrest` now is: the ancestor chain
  through `parent_backup_id`, the chosen backup's own WAL endpoints, and a
  point in time no backup finished before. One refusal is Barman's own
  vocabulary — a backup whose status is `WAITING_FOR_WALS` is not restored
  from, because Barman means by it that the WAL making the backup
  consistent has not arrived. Three settings the restored configuration
  gets: `archive_mode` off, because the configuration in the backup
  addresses a Barman server the sandbox has no business reaching;
  sandbox-local trust auth; and a `restore_command` whose WAL directory is
  derived with `cut`, because PostgreSQL rejects any `%` escape it does not
  recognise.

- **A pgBackRest repository with a hole in its chain is refused before
  the transfer** (`adapters/postgres` 0.16.0). A physical restore is a
  chain: a differential or incremental is meaningless without the full it
  was taken against, and no backup reaches consistency without the WAL
  written while it ran. Measured against pgbackrest 2.59.1 and PostgreSQL
  16, neither absence said so usefully. With the restored backup's stop
  segment removed from the archive, `pgbackrest restore` **exits 0** and
  the failure appeared only when the server would not start — the adapter
  reported `restored cluster failed to start: pg_ctl: could not start
  server`, naming nothing — after the whole repository had been copied
  into the sandbox. With the prior full's directory removed, the restore
  failed naming a relation file inside the backup that was gone.

  The repository is now read host-side first, beside the version
  pre-check, and refused with `source_not_found` naming what is absent:
  the ancestor chain walked through `backup-prior`, the chosen backup's
  own archive-start and archive-stop segments, and — with `pitr` — that
  some backup finished before the requested instant at all, since
  recovery rolls forward and never back. This is the behaviour
  `adapters/mssql` already had for a log-sequence gap, carried to the
  other engine that has a chain.

  Three limits are stated rather than left to be found. Only the chosen
  backup's **own** WAL range is required: deleting the full's archive
  segment was measured to leave a differential restore working end to
  end, so demanding the whole chain's WAL would refuse repositories whose
  older segments have legitimately expired. Only that range's
  **endpoints**, because a repository records no WAL segment size and the
  names between two segments therefore cannot be enumerated from it. And
  a repository this code cannot read — encrypted manifest, unfamiliar
  layout, absent archive — is not judged at all: a pre-check that
  declines to answer costs a late failure, while one that answers wrongly
  refuses a good backup, which is what issue #327 was.

- **Translations now say where they came from, where they are read.**
  `docs/i18n.md` has always required a linguistic review before merge,
  dates the full review of every shipped catalog and README translation,
  and invites native-speaker corrections — but all of that lived in the
  specification, and a reader opening `README.de.md` learned none of it
  and had nowhere obvious to send a fix. The person who can improve a
  German sentence is reading the German file, not the i18n spec.

  The notice each translation already carries is extended with it: made
  inside this project, passed the review §5 requires, read natively only
  where a maintainer reads that language — Hungarian today — and how to
  send a correction. Stated uniformly across the four translated READMEs
  and, for the twenty-three catalogs, in the Localization section of
  `README.md`, since a catalog is a flat JSON map with nowhere to put a
  note. An `i18n-native-review` pin is the machine-readable half, gated
  so the claim cannot quietly vanish from one file during an edit.

  Deliberately not a draft label and not a gate blocking new languages
  until reviews arrive. A label saying *do not trust this yet*
  discourages the reader most able to fix it, and a gate whose green
  depends on an outside volunteer appearing cannot be satisfied by doing
  better work — which is what every other gate here asks of whoever
  trips it.

- **The engine catalogue moved to `docs/engine-catalog.md`.** It was 109 KB
  of `ROADMAP.md`'s 184 — two thirds of a plan given over to something
  that is not one. The catalogue is a measurement and refusal record: what
  an engine costs, what was measured on the day it was read, and why a
  refusal is a refusal, for 43 surveyed engines of which most have no
  adapter and may never have one, so there is no adapter README to carry
  the notes. It moved whole rather than as one file per engine, because
  the DB-Engines lens and the four groupings are a single argument that
  splitting by engine is exactly what destroys.

  Every entry travelled unchanged — the 52 checkbox lines are the same 52
  — and the four group paragraphs became headings. What stays in the plan
  is the rate it runs at and a pointer. `ROADMAP.md` is now 77 KB and
  reads as a plan; `docs/engine-licensing.md` and `docs/backup-staging.md`
  point at the catalogue rather than at a file that no longer holds it.

- **The one-engine-per-release rule is now a gate.** AGENTS.md §2.4 closes
  the non-goals with *"No more than one new engine per release cycle"*,
  `ROADMAP.md` repeats that list, and the engine catalogue restates it in
  its own preamble — while `docs/capabilities.json` deliberately carries
  no entry for it, because a release cadence is not a capability. The
  rule therefore lived only in prose, in a repository where nearly every
  other claim is machine-checked, and the pressure against it is a
  catalogue of dozens of engines whose adapters are each cheap to write.

  Two gates, because two different doors are open. `since: null` is
  already this repository's spelling of *shipped in no release yet*, so
  counting the nulls catches a second adapter before it ships — no git
  history, no tag lookup, the same files the neighbouring `since` gate
  already reads. And no release from **0.8.0** onward may be named by
  more than one adapter's `since`, which closes the one route the first
  gate cannot see: a pull request that adds an adapter *and* dates the
  changelog would carry a `since` naming that brand-new release and never
  be null at all. The floor is 0.8.0 because 0.1.0, 0.2.0 and 0.7.0 each
  shipped more than one and `since` records what happened; the
  twenty-five releases since have shipped exactly one apiece.

### Fixed

- **Three CI container steps had been passing without running anything.**
  `docker run` without `-i` gives the container an empty standard input,
  so `sh -eus` fed by a heredoc reads end of file, executes nothing and
  exits 0 — a green step whose log shows the image being pulled and not
  one line after it. The package jobs that install the `.deb`, `.rpm` and
  `.apk` into Debian, Fedora and Alpine and ask the core to resolve an
  adapter — the check that catches a package putting a binary where the
  `PATH` lookup will never find it — did exactly that from the commit
  that introduced them on 2026-08-05 until this one. Every release since
  shipped packages CI claimed to have installed and probed. The flag is
  added, and `TestContainerHeredocsReachTheShell` now fails any workflow
  or packaging script that feeds a heredoc to a shell reading standard
  input without it, with its own reversed test proving the gate can fail.

- **A ScyllaDB archive drill no longer calls a good backup corrupt**
  (`adapters/scylladb` 0.2.0, issue #327). `scylladb_snapshot_tar`
  unpacks inside the sandbox with `tar`, and the only image the manifest
  verifies — `scylladb/scylla:2026.3.1` — ships **no tar at all**: no
  `tar`, no `bsdtar`, no `busybox`, anywhere on its filesystem. The exec
  therefore never started a process, and the adapter mapped every
  non-zero exit to `source_corrupt` — "source read but rejected by the
  engine tooling". Nothing had read the source. An operator got a failed
  drill, exit code 1, and a signed record saying their backup was
  corrupt, for a backup that restores whole.

  Two things are fixed, and they are independent. The unpack step now
  uses whatever the image has: `tar` when present, otherwise Python's
  `tarfile`, which this image does ship. Extraction is filtered
  (`filter="data"`), since a backup file is attacker-controlled input,
  and a Python too old to offer that filter is not used at all rather
  than used unfiltered. And an image that can run no extractor now fails
  with **`invalid_request` naming what was missing**, never
  `source_corrupt`: a tool the sandbox cannot run says nothing about the
  backup, and the message points at the two source kinds that restore
  the same snapshot on the same image with no extractor at all.

  The gap was a missing test, not a missing thought: the archive kind was
  exercised only against a fake sandbox, and `integration_test.go` never
  provisioned it. It does now, against the verified image, and that test
  fails on the code this release fixes.

  Checked across the repository rather than only where it was reported:
  the seven other adapters that unpack an archive in the sandbox all find
  `tar` in their own verified baseline image.

## [0.32.0] - 2026-09-20

### Added

- **ArangoDB adapter** (`adapters/arangodb` 0.1.0) — the thirty-second
  engine, and the third in a row whose measurement day ran before a line
  of it was written. Restores an `arangodump` output in three shapes
  (`arangodb_dump`, `arangodb_dump_tar`, `arangodb_dump_dir`), verified
  against 3.12. The licence reading that unblocked it is in
  `docs/engine-licensing.md` and the adapter README; two of the
  measurements corrected assumptions that would otherwise have shipped
  silently.

  **Issue #166 resolves to the suspend, not the fence** — the better
  outcome, and not the one the Cassandra family could manage. A TTL index
  is deleted by a background thread rather than filtered on read, and
  `--ttl.frequency 0` turns that thread off entirely. Measured on a dump
  of 200 documents each already an hour past a 60-second TTL: with the
  default they were all gone 40 seconds after the restore, and with the
  flag every one survived. **Suspend, never rewrite** — the restored
  collection still carries its TTL index with the `expireAfter` the
  operator declared, so a check that reads it sees what the backup held.

  **The restore's exit code is not the verdict.** Pointed at an empty
  dump directory `arangorestore` reports `Processed 0 collection(s)` and
  exits 0, and so it does for a directory holding only `dump.json`. What
  the restored database holds is the verdict.

  **A damaged dump's error quotes the restored documents.** The tool's
  message carries the request payload — hundreds of production documents
  — so it is deliberately kept out of the evidence record and sent to the
  drill host's log instead; a record must be shareable as it stands.

  **The core's three generating built-ins apply**, which is more than the
  MongoDB adapter can offer. Getting there needed one measured trap
  designed around: this engine's option parser collapses `@@` into `@` in
  an option value, because `@file` is its own syntax — and an AQL
  collection bind is written `@@coll`. A statement passed as an option
  value arrives mangled, so the declared runner takes it as its own
  argument and exports it, and a JavaScript file reads it from the
  environment.

  `dump.json` dates the backup exactly (RFC 3339, literal `Z`), so
  `backup_timezone` is refused rather than ignored, and it names the
  database the restore goes into — with no default invented, because
  restoring into a database the backup never mentioned proves nothing.
  It carries no list of collections, so completeness is a pairing check:
  every collection needs both its definition and its data file, which is
  safe to require because `arangodump` writes both even for a collection
  with no documents (measured). An encrypted dump is recognised by its
  own `ENCRYPTION` marker and refused by name.

  **Conformance is 12 of 15, and `conformance_verified` is `false`** —
  stated rather than quietly omitted. Check 9 provisions 64 KiB of random
  bytes and expects a restore; this adapter's artifact is a dump whose
  `dump.json` names the database to restore into, a random file names
  none, and inventing one would restore into a database nobody backed up.
  The other two failures are that one's cascade.

- **The sandbox provider contract is written down**
  (`docs/sandbox-providers.md`, normative). `docs/sandbox-bare-host.md`
  was one provider's design spec; the rules *every* provider satisfies
  were spread across five places — the adapter protocol's §4,
  `internal/sandbox/descriptor.go`, the `Provider` and `Sandbox`
  interfaces in `internal/core`, `AGENTS.md` §2.2, and the three
  providers that ship. A fourth had nothing general to be written
  against, which is how a guarantee quietly changes: the next provider
  would either repeat one provider's reasoning or invent the general
  rules again.

  It states the two verbs and their caps, and whose rule the `put_file`
  containment is — the core's, so a provider receives an already-resolved
  path and must not widen it. It states cleanup as the load-bearing
  promise, because a sandbox holds a restored copy of production data:
  forced teardown on every path, an orphan sweep that can tell its own
  leftovers from a concurrent drill's, and an external backstop where the
  runtime offers one. It states the two isolation properties that are not
  negotiable — **no published ports, ever**, which several adapters' public
  sandbox credentials depend on rather than merely benefit from, and a
  stated network default.

  And it states what a signed record may say about a sandbox:
  `sandbox.params` records what was *requested*, never what ran, which is
  right for an image or a memory cap and not obviously right for a
  parameter naming an isolation class. The provider id has the same
  property — podman through its docker-compatible shim produces records
  reading `provider: docker`, because the id names the code path and not
  the runtime. Both are open doors, restated here as doors rather than
  left as observations, alongside the third: whether a drill may run on
  the host that signs its record.

  The rate limits move here too, out of the roadmap entry that held them:
  at most one new provider per release cycle, and none while a shipped
  provider is still `experimental` — all three are.

## [0.31.0] - 2026-09-20

### Added

- **ScyllaDB adapter** (`adapters/scylladb` 0.1.0) — the thirty-first
  engine. Restores a collected `nodetool snapshot` in three shapes
  (`scylladb_snapshot`, `scylladb_snapshot_tar`, `scylladb_snapshot_dir`),
  verified against 2026.3, conformance 15/15 on the first run. The
  licence reading that unblocked it is in `docs/engine-licensing.md` and
  the adapter README; the measurement day that preceded a line of code
  corrected the entry's own premises, three of them in ways a port of the
  Cassandra adapter would have got wrong.

  **It is not a Cassandra variant.** That adapter restores with
  `sstableloader` and gates on the binary being present; ScyllaDB ships
  neither it nor a `cassandra` binary, because its restore path is
  `nodetool refresh` against the table's own `upload/` directory. The
  sstable component names differ too (`Partitions.db`, `Rows.db`,
  `Scylla.db`).

  **The sandbox runs the engine, and `sleep infinity` breaks it.** Where
  the official Cassandra images pass a non-engine command through their
  entrypoint, this one *appends* the container command to the server's own
  argv: with `sleep infinity` the server exits with `too many positional
  options` before it serves anything. The drill config passes the engine's
  own flags instead (`--smp 1`), and below about 2 GiB the server aborts
  on startup — both stated in the README and in the adapter's own
  readiness message, because a drill that times out there is almost always
  one of the two.

  **The node serves on 127.0.0.2, not 127.0.0.1**, which the image pins
  and the other address refuses. That value reaches the evidence record,
  so the record states where the drill really talked.

  **Refresh is not the verdict.** Pointed at an empty upload directory it
  loads nothing and exits 0, so an empty stage is refused before refresh
  is asked and every restored table is read back afterwards. A damaged
  sstable is loud by contrast: the engine validates compressed chunks as
  it reads them and names the file and offset.

  **The manifest is the completeness gate.** This engine writes one
  sstable per tablet and `manifest.json` names every set, with an epoch
  `created_at` beside them — so `backup.created_at` is exact with no
  timezone to declare (`source.params.backup_timezone` is refused rather
  than ignored), and a copy that lost a tablet's files is refused on the
  host before a byte is transferred.

  **Tablet shape need not match.** A snapshot from a 16-tablet table
  restores whole into a table the drill created with 2, with a plain
  refresh. A production source has many nodes and a drill sandbox has one,
  so without this there would be no adapter.

  Issue #166 resolves to the **fence**, as it does for Cassandra: TTL is
  applied on read, none of the engine's 352 options suspends it, and a
  restored table that returns no rows fails the drill when the artifact's
  own sstables declare a time-to-live. Measured on a real expired
  snapshot, with two healthy tables in the same artifact as the control.

- **Mutation testing, as a weekly gate with a committed budget**
  (`internal/tools/mutate`, `.github/workflows/mutation.yml`,
  `.mutation-budget`). Coverage says a line ran, not that anything would
  have failed had it behaved differently, and the gap was not theoretical:
  at 97% coverage `internal/evidence` accepted a signature-length check
  inverted, and `internal/adapter` accepted a drill's declared source
  parameters replaced by empty ones. Both are asserted now.

  The tool makes one small change to a package's source — a comparison
  swapped, a negation dropped, a `0` turned into a `1` — runs that
  package's own tests, and reports what nothing noticed. It is stdlib
  only, writes through `os.Root` so a mutant cannot land outside the
  package it belongs to, refuses to start on a dirty tree because it
  edits sources in place, and the workflow proves the tree came back
  unchanged whether the run passed or failed.

  It found **21 missing assertions** across the trust core and the
  independent verifier, each now a test: a timestamp outside the recorded
  form, every environment field required on its own, zero as a
  measurement where negative is not, a record exactly at the size limit, a
  signature of the wrong length, a one-byte torn tail, canonical ordering
  where one key is a prefix of another, the request reaching the adapter
  as the drill declared it, `put_file` needing both its paths, a timing
  exactly at the limit, a log line kept to its cap, and every way a pipe
  closes. The survivors that remain are budgeted per package — 12, 15 and
  1 — and lowering a budget is welcome while raising one is argued for in
  the pull request, exactly as `.coverage-floor` works.

  Weekly rather than per pull request: a full run mutates every operator
  in a package and runs that package's tests once per mutant, which costs
  minutes per package. The two scheduled gates are not substitutes for
  each other, and `AGENTS.md` §3.1 now says why.

- **This project's position on engine licences is written down**
  (`docs/engine-licensing.md`, normative). One group of the engine
  catalogue is held by licensing and registration rather than by
  engineering, and every entry under it had been read from scratch,
  because the position itself survived only as half a sentence above the
  list. It now states whose question a licence is — the operator's, by
  default, since Probavi ships no engine and a drill starts the image the
  operator named, on their machine, against their backup — and the two
  places it becomes this project's: an image that will not start without
  an acceptance token, and CI having to run an engine in order to publish
  a verified claim about it.

  Every mechanism it names already ships, one per shape the problem takes.
  An acceptance is a constant the adapter sends, with the README saying
  plainly that configuring the image is what accepted it — the
  `ACCEPT_EULA` path `adapters/mssql` has carried since its first version,
  for the largest EULA in the catalogue. A licence key is secret-shaped,
  so it is a credential and travels as `credential_env`, where the schema
  keeps even its name out of the record. Anything else engine-specific is
  `options`, which the core hands over uninterpreted. Nothing here adds a
  drill-configuration key, and no licence assertion reaches an evidence
  record: `sandbox.params` is copied into the signed record verbatim, and
  a signature vouching for a legal claim the software cannot verify is not
  what an auditor should be handed.

  The rule with teeth is the last one. A claim CI cannot repeat is not a
  claim — the version matrix runs on `pull_request`, and a workflow
  triggered by a fork's pull request is not given the repository's
  secrets, so an engine needing a held EULA, registration key or licence
  file cannot be listed at all. Otherwise "listed means exercised" would
  be true for maintainers and quietly false for every contributor, which
  is the drift the manifest-drives-the-job design exists to prevent.

### Fixed

- **A VictoriaMetrics backup is no longer refused for being older than
  today** (`adapters/victoriametrics` 0.2.2, issue #299). The census that
  refuses an empty restore read `/api/v1/status/tsdb`, which counts only
  the series seen on the current UTC day. Every backup passed on the day
  it was taken and failed from the next midnight on, as `source_corrupt` —
  a verdict about the backup, on bytes that restore whole. All three
  source kinds shared it. The census now asks the restored index for any
  label at all, over a window stated at both ends: without a `start` the
  endpoint answers for the last day again, and without an `end` it stops
  at now, which refuses a backup of a source whose clock ran ahead. The
  issue's suggestion of the backup's own day refuses an instance that
  last wrote the day before its snapshot, and the other candidates each
  fail on 1.150: the series listing past 30000 series, the series count on
  a server emptied by `delete_series`, which it still counts. The
  integration suite now drills a backup whose newest sample predates the
  run's day and one whose samples all lie ahead of its clock; both failed
  before this change, and a backup of an empty server is still refused.
- **A gzip-compressed TDengine archive is restored, not recorded as
  corrupt** (`adapters/tdengine` 0.4.0). The `taosdump_tar` kind reads its
  archive on the host before the drill starts, and that reader took
  gzip bytes for a damaged tar header: a `tar -czf` of an intact dump
  failed as `source_corrupt`, a verdict about the backup. The compression
  is now read from the archive's first bytes, never its name, and a gzip
  archive is read through gzip; the sandbox's own `tar` already unpacks
  one under the name the archive is staged as (measured on 3.3.6.13 and
  3.3.5.8). A bzip2, xz or zstd archive is refused as
  `unsupported_source`, naming the compression, rather than as a corrupt
  one. The integration suite restores the same dump from a plain and a
  gzip archive, both named `dump.tar`.
- **A Solr backup location holding ten or more backups is dated by the
  one that is restored** (`adapters/solr` 0.6.0). The adapter reads
  `startTime` from the highest `backup_N.properties` in the location, and
  compared the ids as names: past the ninth backup, `backup_9` sorted
  after `backup_10`. The drill names no backup id, so the engine restores
  the latest backup the location holds — and the evidence record would
  have carried an older backup's `backup.created_at` beside a restore of
  the newest. The id is now read as a number, and a file name the engine
  did not write is not read as a backup's record at all. Found while
  covering source resolution in tests.

## [0.30.0] - 2026-09-16

### Added

- **Apache IoTDB** (`adapters/iotdb` 0.1.0), restoring the offline copy of a
  standalone node — its data directory copied with the node stopped, or the
  target of the vendor's `tools/ops/backup.sh` — or a tar archive of one.
  The kinds were chosen by a measurement day run before the adapter was
  written: of IoTDB's five backup forms only this one and the tree
  dialect's TsFile export restored identical, and only this one carries
  TTLs, table attributes and schema settings. The SQL and CSV exports lose
  data with exit code 0.

  **A count proves nothing on this engine.** `count(*)` and `sum` are
  answered from chunk statistics: twelve single-byte changes to a TsFile
  all loaded as success with both identical to the source, while reading
  every row refused eight of them and returned other values for four. So
  the verdict is a full read — `count(cast(… as TEXT))` of every tree
  database and every table column, which the engine can only answer by
  decoding every value, compared with the statistics — and a change that
  still decodes is stated in the README as the residual no engine read can
  see. Six changes to a data file inside an offline copy, and a truncated
  one, all failed that read.

  Four measured traps shape the rest. **Credentials:** a copy keeps the
  node's users and passwords, so `root`/`root` is refused by a copy whose
  password was changed; the drill names the password with
  `options.password_env`, and it reaches curl on standard input, never an
  argument list. **TTL** travels in the copy and hides rows when a query
  runs, with no switch that suspends it, so a drill is refused where a TTL
  hides every row of a scope. **Node addresses** are recorded in the copy:
  a node named by host starts once the name maps to loopback, and one on a
  routable IP address cannot start and is refused by name. **Memory** is
  set by the region count — each data region reserves a WAL buffer, which
  the sandbox's configuration pins to 4 MiB — and 1.3 sizes its heaps from
  the host, so the adapter writes the size from the sandbox's limit.

  Checks run over the engine's REST service in either dialect:
  `options.database` selects the table dialect, where the generating
  built-ins apply as the core composes them. The CLI's bordered output was
  measured and not used — it splits a value holding `|`, trims spaces, and
  prints NULL and `null` alike. A 2.0 copy never serves under 1.3 and is
  refused before the engine starts; a 1.3 copy restores identical under
  2.0. Conformance 15/15. Verified against 2.0.11 and 1.3.7.

- **`timescaledb_dump_with_globals`** (`adapters/postgres` 0.15.0, issue
  #278): the cluster globals loaded first, then the framed TimescaleDB
  restore — `pgdump_with_globals` for a hypertable database. It is the two
  behaviours composed and nothing more, which is what made the case for it:
  every TimescaleDB policy is a row whose `owner` column is a `regrole`,
  written out as the role's name inside a catalog COPY, so a dump from a
  database owned by an application role could not be drilled without giving
  the sandbox that role — and never at all when the jobs were owned by
  several. With the globals in the source, a stock `timescale/timescaledb`
  image restores a cluster whose every policy belongs to a role that image
  never had, and the jobs come back owned by exactly the roles the backup
  gave them.

### Changed

- **The timescaledb kinds say that every job's owner role must exist in the
  sandbox** (issue #278). A policy is a row in the restored catalog whose
  `owner` column is a `regrole`, written out as the role's name — data, not
  an `ALTER … OWNER TO` statement, so `pg_restore --no-owner` cannot reach
  it. A dump from a database owned by an application role, which is the
  ordinary shape, stopped at `COPY failed for table "bgw_job": ERROR: role
  "app" does not exist` and recorded `restore_failed`: a drill blaming a
  backup that restores perfectly once the role is there. Nothing said so.
  The README now names the dependency, shows the sandbox configuration that
  satisfies it, and states the case it does not cover — jobs owned by
  several roles, and points at `timescaledb_dump_with_globals` as the way to
  bring them with the backup. The suite's fixture was seeded by `postgres`, a role every
  image has, which is why it never met this; a second fixture is owned by an
  application role, and the drill asserts both that the plain configuration
  fails naming the role and that the documented one restores the same dump.

- **`docs/adapter-protocol.md` §6.2 states what `scratch_dir` is for**: the
  only writable path an adapter may rely on, and the one every working path
  is composed from. The requirement is not new — the bare-host spec carried
  it from the other side — but nothing said it where an adapter author
  reads.

- **The bare-host provider's requirements include an adapter that starts its
  own engine** (issue #285). `docs/sandbox-bare-host.md` §2 said the adapter
  starts and owns the engine as a description of the provider; it is a
  requirement on the adapter, and an adapter written against a sandbox whose
  image boots the engine has nothing to wait for there. Both the spec and
  the README's remotehost requirements now say so, and say to prove one
  drill per adapter against a target before scheduling it.

### Fixed

- **`freshness` works on TDengine** (`adapters/tdengine` 0.3.0, issue #293).
  The built-in reads `max(<column>)`, and TDengine's `max()` refuses a
  TIMESTAMP argument, so the check failed on every drill however the names
  were quoted; the README said so and offered a hand-written check instead.
  The runner now asks the engine's catalogue what the column is and, for a
  TIMESTAMP column, takes the maximum of its integer form and casts it back
  — exact to the digit in databases of every precision, measured on both
  verified versions. Not `last()`, which the obvious translation reaches
  for: it reads the column in the newest row, and for any TIMESTAMP column
  other than the primary one that is a different instant, which a signed
  record would then call the newest. A column of any other type is left
  alone, so an integer is still reported as unreadable rather than turned
  into a time. The suite now proves all three generating built-ins, with a
  second timestamp column that runs backwards so a `last()` translation
  would fail it.
- **Three adapters now prove the built-in claim their READMEs make**
  (firebird, duckdb, sqlite). Each said the core's generating built-ins
  apply, and no test ran one: the suites asserted hand-written SQL beside a
  comment saying it was "exactly as internal/checks would run the generating
  built-ins", which it was not — the core quotes the identifiers it composes
  and those statements named the table bare, so the one thing that could
  differ was the one thing untested. That is how the same claim came to be
  false in three other adapters this release. All three prove out; the
  firebird case also asserts the README's own case-sensitivity sentence from
  both sides, because a claim about case that tests one case proves nothing
  about the other.
- **The CouchDB README no longer reads as if the built-ins apply.** Its
  check section is unambiguous — CouchDB speaks HTTP, a check is a path —
  but a later sentence, "the core has generating built-in checks for exactly
  this", could send an operator to `builtin: row_count`, which composes SQL
  this runner would post as a URL path. It now says plainly that the
  built-ins do not apply, the way the mongodb, redis and etcd adapters do.
- **An engine an adapter starts on a bare host outlives the `exec` that
  started it** (`remotehost`, issue #292). Each `exec` is a transient unit
  that ends with its command, and a unit's default on ending is to kill
  everything left in its cgroup — so a server daemonized by one `exec` was
  gone before the next asked whether it was ready, and every adapter that
  starts an engine met a readiness timeout on this provider. The unit now
  kills only its own command; what the command started stays in the slice,
  under the slice's caps, until the sandbox is destroyed, as it does in a
  container. Stopping a slice does not reach those processes, so `Destroy`,
  the orphan sweep and the deadline backstop now kill the slice before
  stopping it. Measured on a Debian 13 target with systemd 257: the redis
  and etcd drills that ended in `engine_not_ready` pass, and nothing of
  theirs is left on the target afterwards.

- **A restore that dies on a missing role says which source kind carries
  the roles** (same change). The advice existed only on the plain-SQL path;
  a custom-format archive — which is what `pg_dump -Fc` writes, and what the
  TimescaleDB failure above produces — reached the evidence record as
  `pg_restore failed: … role "rig" does not exist`, with nothing an operator
  could act on. Both paths now name the kind that fits the drill's own
  source, and say nothing when the source already carried globals: a role
  still missing after a globals script ran is a gap in that script, and
  recommending the kind already in use would be advice to do what was done.
  Nothing asserted these messages before, which is how the gap opened.

- **Cassandra's `table_exists` works** (`adapters/cassandra` 0.4.0, issue
  #277). The core probes existence with `SELECT count(*) FROM <table> WHERE
  1=0`, and CQL has no such predicate — a `WHERE` clause must name a column,
  so cqlsh answers `SyntaxException: no viable alternative at input '1'` and
  the check failed on every drill while the README said the built-ins work.
  The runner now sends `DESCRIBE TABLE <table>` for that probe: the engine's
  own way to ask the question, answered from the schema rather than by
  scanning, non-zero for a table that is not there, and — because its output
  carries no separator line for the filter to key on — returning nothing at
  all, so an existence probe no longer puts a row of restored production
  data on stdout. The rewrite is guarded by the whole statement, so a check
  the operator wrote reaches cqlsh exactly as written.
- **`freshness` reads a timestamp whose offset has no colon** (issue #277,
  found while fixing it). `internal/checks` accepted the extended (`+00:00`)
  and hours-only (`+00`) ISO 8601 offsets but not the basic one (`+0000`),
  which is what cqlsh prints — so freshness failed as "timestamp column
  returned unparseable output" on every Cassandra drill, against a value the
  runner had delivered correctly. The format list is where a rendering of a
  timestamp belongs, and it now carries all three spellings; an adapter
  rewriting its engine's offset to suit the core would have moved the gap
  rather than closed it. Fourteen adapters' READMEs claim `freshness` works,
  and all of them read this list.
- **The integration suite runs Cassandra's built-ins** (same change). It
  exercised none — the only mention was a comment — which is why two of the
  three documented built-ins were broken in every release that shipped the
  adapter. The end-to-end drill now runs `table_exists` (present and
  absent), `row_count` (a bound the data meets and one it does not) and
  `freshness` (inside an hour, outside a millisecond) through
  `internal/checks`, and the fixture gains the timestamp column that makes
  the last of those possible.

- **Four adapters compose their working paths from `sandbox.scratch_dir`**
  (`adapters/redis` 0.5.0, `adapters/valkey` 0.4.0, `adapters/etcd` 0.4.0,
  `adapters/chroma` 0.2.0, issue #287). They rooted their data directories
  and logs at `/` instead — `/probavi-redis/data`, `/probavi-etcd/data`. The
  docker provider hid it completely: its commands run as root on a
  disposable filesystem, so a directory at the root costs nothing. The
  bare-host provider runs every payload as the drill user in a workspace it
  owns, and the drills died before the restore — redis with `mkdir: cannot
  create directory '/probavi-redis': Permission denied`, etcd with
  `etcdutl snapshot restore --data-dir /probavi-etcd/data`.
  `docs/sandbox-bare-host.md` §4 already stated the rule from the other
  side, so these were outside the spec and the provider was what let it
  pass. Chroma's engine log moves too, for a second reason: it sat in `/tmp`,
  which a bare host does allow but shares, so two drills on one host wrote
  the same file.
- **A gate refuses an adapter that roots a path at `/`** (same change). The
  rule is not a list: a `/probavi` literal is allowed only where it is
  appended to something, because that something is the scratch directory the
  provider named. A literal standing alone is a path the adapter chose for
  itself. Engine-owned paths — a package's configured data directory, a
  tool's install path — are untouched by it, having nothing to do with the
  project's own namespace. Six adapters already composed correctly and the
  gate passes them unchanged; the report that prompted this named ten, but
  the grep behind that number matched the appended half of exactly those six.

- **A readiness timeout says whether there was an engine to wait for**
  (`adapters/postgres` 0.15.1, issue #285). The logical source kinds restore
  into a running engine and start none — under docker the image's entrypoint
  has already started it. The bare-host provider establishes a slice and a
  workspace and starts nothing, so the whole drill was this wait, ending in
  "engine did not accept TCP connections within 2m0s": a sentence blaming an
  engine for not accepting connections when there was no engine to accept
  them, which sent operators to look at a server that was never there. The
  two cases are now told apart by `pg_isready`'s own exit code — 2 is
  "nothing answered", 1 is a server answering that it is still starting — and
  the message names which happened, and what a sandbox for these kinds has
  to provide.

- **`AGENTS.md` names the linter version CI installs.** It said
  `golangci-lint run` and left the version to whatever the reader happened
  to have, while the merge gate installs a pinned one — so the local run and
  the gate were only the same check by coincidence. The direction the drift
  runs in is the dangerous one: the pinned version reports nothing on this
  repository, and an older gosec reports `G602` five times against the
  two-byte gzip sniff in the cassandra, influxdb, mongodb, opensearch and
  prometheus adapters, where the buffer is two bytes long by construction
  and `io.ReadFull` has already refused a shorter read. A finding CI does
  not have cannot be resolved by fixing anything, so the obvious next move
  is a `//nolint` on correct code — suppressing the linter the project
  forbids suppressing, to silence a warning that was never real. A gate now
  ties the documented version to the line CI runs, and fails if either side
  moves or stops naming one.
- **TDengine's `table_exists` and `row_count` work** (`adapters/tdengine`
  0.2.0, issue #276). The core composes its generating built-ins with
  SQL-standard quoted identifiers, and TDengine refuses them: `SELECT
  count(*) FROM "rig"."events"` answers error 9728, `syntax error`. The
  README claimed all three built-ins applied and the adapter did nothing to
  make them, so every built-in check failed on every drill of this engine.
  The runner now translates the core's generated statement into the engine's
  backtick form — the dialect absorbed in the declaration, as protocol §6.1
  intends, and as the mysql and mariadb adapters do with a session
  `sql_mode` that TDengine has no equivalent of.
  The translation is guarded by the whole statement rather than by position,
  because TDengine also reads `"a"` as a string literal (measured): a check
  the operator wrote could carry a double-quoted string that a positional
  rewrite would turn into an identifier — a different query, answering a
  different number, into a signed record. A statement that is not one of the
  core's own reaches the engine byte for byte as written.
- **`freshness` is documented as not applying to TDengine** (same change).
  It reads `SELECT max(<column>) FROM <table>`, and the engine's `max()`
  refuses a TIMESTAMP argument — error 10242, `Invalid parameter data type :
  max` — with bare, quoted and backtick-quoted names alike, so no wording of
  the built-in's query works. The README says so and shows the check to
  write instead: `last()` does take a timestamp, and the comparison fits an
  `expect`.
- **The integration suite runs the built-ins** (same change). It exercised
  none, which is why a claim that was false in every release went unnoticed.
  The end-to-end drill now runs `table_exists` and two `row_count` checks
  through `internal/checks` — one bound the data meets and one it does not,
  so a refused statement cannot be mistaken for a comparison — and asserts
  that a statement with a double-quoted string literal is not rewritten.
- **QuestDB freshness checks — and any check expecting text — can pass**
  (`adapters/questdb` 0.1.1, issue #275). The engine's CSV endpoint answers
  RFC 4180: CRLF line endings, a value quoted when it contains a comma or a
  quote, and a quote inside a value doubled. The runner trimmed that as
  text, and each part of the markup reached a check as if it were data.
  `sed 's/"$//'` never matched, because the line ends in the carriage
  return rather than the quote, so a timestamp arrived as
  `2026-09-14T18:21:08.718148Z"` and every `freshness` check failed as
  "timestamp column returned unparseable output" — while `row_count` passed,
  numbers being unquoted, which is why the gap looked like nothing. Two more
  the same trim caused, both measured on the baseline image and neither
  reported: a value containing a quote arrived with the doubling intact,
  which is a different value; and a second column arrived separated by a
  comma, which a value containing a comma is indistinguishable from and
  which §6.1 asks to be a tab. The runner now reads the answer as CSV.
- **The integration suite runs the built-ins it documents** (same change).
  It exercised no `freshness` check, so the README's claim that all three
  generating built-ins work was never tested. The end-to-end drill now runs
  `table_exists`, `row_count` and two `freshness` checks through
  `internal/checks` — bounds drawn around the fixture's own newest row, one
  the data is inside and one it is not, so the test proves the instant is
  read *and* compared, and does not expire.
- **InfluxDB custom checks can pass** (`adapters/influxdb` 0.4.0, issue
  #274). The README documented `expect: "500"` against a Flux query, and no
  check written that way could ever match: the declared runner was `influx
  query` with no `--raw`, and the CLI draws a table — a `Result:` line, a
  `Table:` line, a header, a rule, and only then the value. The core
  compares `expect` against the runner's whole trimmed stdout, so every
  custom check on this adapter failed, on every kind, in every release that
  shipped it. The runner now asks for annotated CSV and reduces it to the
  result: annotations, header and the two bookkeeping columns dropped, CRLF
  removed, rows one per line with tab-separated columns as the protocol
  requires. The fields are read as CSV rather than split on commas, because
  a value containing a comma arrives quoted and splitting it would turn one
  value into two.
- **The integration suite compares checks the way the core does** (same
  change). `assertCheck` asserted `strings.Contains`, which the drawn table
  satisfied while the core's equality could not — which is why the suite
  stayed green through every release in which no custom check could pass. It
  now compares the whole trimmed output for equality. The README's example
  gains `keep(columns:["_value"])` and says why: a bare `count()` still
  carries `_start` and `_stop`, and `expect` is written for what the query
  actually returns.
- **The pgbackrest kind honours `options.user` and `options.database`**
  (`adapters/postgres` 0.14.0, issue #273). The README documented both
  options without restricting them to the logical kinds, and the physical
  path read neither: it connected as `postgres` to `postgres`, always. Two
  consequences, both measured. A cluster bootstrapped with a different
  `POSTGRES_USER` has no `postgres` role at all, so the restore succeeded,
  recovery finished in under a second, and the drill then polled a role that
  was never in the backup until the readiness budget expired — recording
  `engine_not_ready`, "recovery did not finish within 2m0s", a message that
  blamed recovery for a name the drill config had chosen. And because
  PostgreSQL cannot query across databases, the checks could only ever read
  the `postgres` database, whatever the config said — a physical restore
  brings back every database, and a drill could validate none of the others.
  Both options now apply to every kind, and the README says which role and
  database a pgbackrest drill needs: ones the backup holds, since the
  adapter creates neither.
- **A refused connection ends the wait instead of timing out** (same
  change). `pg_isready` answers 0 for a role that does not exist, so the
  server looked ready and the refusal surfaced only in `psql`. The wait now
  stops on psql's exit code 2 — the one signal here that carries no
  language, the server's own text being translated by the restored
  cluster's `lc_messages` — and reports `invalid_request` naming the role,
  the database and the engine's own words, because no amount of waiting
  creates a role the backup does not contain.
- **The k8s provider no longer reports a truncated transfer as a success**
  (issue #272). `put_file` streams the backup as the stdin of `kubectl
  exec -i`, and that stream can be torn down when local stdin reaches EOF,
  before the pod's `cat` has drained what is in flight: the copy ends at a
  buffer boundary and still exits zero. `BytesCopied` was the host file's
  own `stat`, so nothing noticed — the adapter then judged a truncated
  artifact and the drill recorded `source_corrupt` against a backup that
  was intact, with a verdict that changed from run to run. The pod now
  counts what landed, the count is compared with what was sent, a short
  copy is retried and then refused as a sandbox error, and `BytesCopied`
  reports the verified number. The transfer needs `wc` in the sandbox image
  alongside the `sh` and `chmod` it already used; an image that cannot
  answer with a count fails loudly instead of being taken on trust. The
  integration suite's fixture grew from 13 bytes — which fitted in a single
  frame and could never have caught this — to 512 KiB transferred three
  times, each verified by size and digest inside the pod.

## [0.29.0] - 2026-09-13

### Added

- **Chroma is the twenty-ninth engine** (`adapters/chroma` 0.1.0), restoring
  a persistence directory or a tar archive of one — the copy taken with the
  server stopped, which is the whole artifact an operator can hold, because
  Chroma has no backup command.

  **The measurement day contradicted the plan three times, and one of the
  contradictions is the reason this adapter exists.** The persistence
  directory is a SQLite file plus one directory per vector segment, and the
  second is derived from the first only while the write queue still covers
  it — Chroma purges that queue once the segments catch up
  (`{"automatically_purge": true}`; a 2000-record write collapsed a
  200-entry queue to 1). After the purge, a backup that lost a segment
  directory **starts, reports every record present, reads every document
  back, and logs nothing** — while a nearest-neighbour query returns zero
  of the five asked for. A drill that checked a record count would have
  recorded a green restore of a vector store that can no longer search. So
  the verdict is not a count: the adapter takes one embedding out of each
  collection, queries that collection with that same vector, and requires
  as many neighbours back as it asked for.

  The other two contradictions were smaller and both reached the README.
  The catalogue expected the sqlite adapter's fences to apply verbatim;
  they do not. Chroma's SQLite runs in rollback-journal mode
  (`journal_mode` reports `delete`, header bytes 18 and 19 are both 1), so
  there is no WAL sidecar to refuse — `-journal` is the file that betrays a
  torn copy, and a `-wal` pair means something this adapter has not
  measured and says so rather than restoring past it. And
  `PRAGMA integrity_check` cannot run in this sandbox at all: the official
  image carries no `sqlite3`, no `curl`, no `python3` and no `jq`.

  That last absence shaped the adapter. Its entire HTTP client is bash's
  own `/dev/tcp`, which the image's bash 5.2.37 supports, so the drill
  brings its client with it as text and the sandbox needs nothing added.
  What the sandbox does need is a two-line wrapper clearing the entrypoint,
  because `chroma` is a CLI that reads its arguments as subcommands and a
  sandbox `command: sleep infinity` arrives as `chroma sleep infinity` —
  the prometheus precedent, and the recipe is in the adapter README.

  No newest-in-a-directory kind, and `backup.created_at` is null:
  nothing inside a persistence directory dates the backup, and ranking by
  file time would date the copy rather than the data. No version fence
  either, and the reason is worth recording — nothing states the engine
  version. The image tag says 1.5.9, `chroma --version` answers `1.4.4`
  (the CLI), `/api/v2/version` answers `"1.0.0"` (the API), and a 1.5.9
  artifact restored cleanly under 1.4.1 when measured, so no refusal is
  asserted where no evidence could support one. Checks are API requests
  rather than SQL (the mongodb precedent), and the runner resolves a
  collection's name to the id Chroma's read endpoints demand so a drill
  config never carries a UUID. Conformance 15/15. Verified against 1.5.9
  and 1.4.1.

- **The READMEs carry a row of engine badges**, one per adapter, each
  carrying that engine's logo on that brand's own colour and linking to the
  adapter that restores it. The logo slugs and colours come from
  simple-icons — the catalogue shields.io resolves `?logo=` against, so a
  slug here is one it can actually draw and a colour is the one that
  catalogue records rather than one picked by eye. Eight engines have no
  entry there, several because the brand asked for its icon to be removed;
  they take a neutral colour that belongs to nobody rather than a guessed
  one. The logo colour is chosen per badge by the brightness rule
  shields.io uses for its own text, so a white mark never lands on
  ClickHouse yellow. Like the engine table
  below it, the row is generated from `docs/capabilities.json` rather than
  kept by hand, so it cannot name an engine the manifest does not declare
  — and it is written into every translation, because engine names and
  links say the same thing in every language. A translation showing a
  shorter list than the English README would read as neither a translation
  lag nor a capability difference, which is the worst of both.

  The two blocks are ordered differently on purpose. The table follows the
  manifest's own order, the adapters sorted by id; the badge row follows
  the name printed on the badge, because a row is scanned for one name and
  a name is looked up under its own first letter — `SQL Server` under S
  rather than where `mssql` would file it. Neither order ranks anything.

### Changed

- **CI refuses a committed key.** A Probavi signing seed is 64 lowercase hex
  characters on a line, which is what `probavi evidence keygen` writes —
  for the public half too, since on disk the two are indistinguishable.
  GitHub's secret scanning is now enabled on this repository and cannot
  help with it: that shape matches no provider's pattern, and the
  non-provider patterns that would catch an adjacent accident are a paid
  tier. What stood between a seed and a public push was `*.key` and `*.pem`
  in `.gitignore`, and `keygen` writes wherever the operator points it. The
  gate reads every file the ignore rules do not cover and refuses a bare
  key line or a PEM private key, with an allow-list that records why each
  published key is public — today only the conformance vectors' `signer.pub`,
  which exists to be read by everyone. It cannot stop a push; nothing in CI
  can. It stops the merge, and it says rotate rather than delete, because
  by then the bytes are published rather than merely committed.

- **The coverage ratchet measures the whole repository.** It read
  `-coverpkg=./internal/...` and was understood as measuring what ships:
  11.7k of the 56k lines that do, leaving `adapters/` — 79% of the
  production code — with no floor at all, and the newest adapter 36 points
  below the gated core with nothing in CI to say so. `.coverage-floor` now
  holds one minimum per area (`adapters` 82.5, `cmd` 87.0, `internal` 96.0,
  each just under what the area measures today), and `internal/tools/coverage`
  checks each against a profile of `./...`. Every package must fall under a
  declared area, so a new top-level directory arrives with a decision about
  its floor attached instead of arriving unmeasured. Areas are matched by
  whole path segments with the longest winning, so a stricter floor can be
  declared inside a broader one. The comparison moved from an `awk`
  one-liner in the workflow into a tested tool, for the reason the workflow
  already gives about shell: it holds a decision, and nothing could reach it.

- **The version matrix reports one status check a branch rule can
  require.** Every check it reported was named from the manifest at run
  time, so no rule could name one in advance, and the run behind every
  engine-version claim this repository publishes sat outside the merge
  gate. The new `Version matrix gate` job fails whenever a job in that
  workflow failed, was cancelled, or never ran.

### Removed

- **The Phase 0 spike (`poc/`) is gone.** It was a throwaway by its own
  declaration — "none of this code is production code", to be deleted once
  `internal/` existed — and it outlived that by six weeks in a tree where
  everything else is gated: 177 lines with no tests by design, compiled and
  linted on every pull request, exercised by nothing. All seven of its
  findings are in the shipped design, which is what it was for, and
  `ROADMAP.md` now says which is which in place of pointing at a deleted
  file. Nothing imports it and no published artifact contained it.

### Fixed

- **The quickstart asks for the Go version the module actually requires.**
  It said 1.24 from the first public release; `go.mod` moved to 1.25 later
  and the sentence did not follow, while the version badge higher up the
  same README reads `go.mod` live — so the document disagreed with itself
  within a screen, and a reader with the older toolchain was the one who
  found out. A gate now ties the sentence to the directive.

- **`.gitignore` covers every binary a build can drop.** Three were not:
  the `enginetable` tool, the independent verifier's binary under
  `spec/evidence`, and the in-place build of every main package outside
  `adapters/`. A 4.5 MB adapter binary reached version control once through
  this hole, and the list that let it through was kept by hand; it is now
  checked against the main packages in the tree.

- **`SHA256SUMS` covers the Homebrew formulae too.** v0.28.0 published 323
  assets and checksummed 292: the 29 `.rb` formulae had no line in the
  file, while the `PKGBUILD` and the ebuild — build recipes of the same
  kind, which also carry a checksum of their own — did. The reason was
  ordering rather than intent: a formula pins checksums read *from*
  `SHA256SUMS`, so none exists when the file is written. A second pass
  after rendering closes it. The only asset still outside the file is
  `provenance.intoto.jsonl`, a sigstore bundle that verifies itself, and
  a checksum line for it would restate less strongly what it already
  proves. `docs/packaging.md` promised "covering every artifact of a
  release" throughout; that sentence is now true.

## [0.28.0] - 2026-09-12

### Added

- **TDengine is the twenty-eighth engine** (`adapters/tdengine` 0.1.0),
  restoring what `taosdump` writes — one output directory, the newest of a
  directory of them, or a tar archive of one.

  **The tool's exit code is 0 in every case worth telling apart**, and
  that is what shaped the adapter. Measured on 3.3.6.13: a whole restore
  prints `OK: 250 row(s) dumped in!`; a backup with one truncated avro
  file prints `OK: 125 row(s) dumped in!` *and* `ERROR: 1 failures
  occurred to dump in!`; pointed at the directory `-o` was given it
  restores nothing and creates no database; asked before the server is
  ready it prints `Retry to connect` and stops. All four exit 0.

  So the verdict is what the tool said, held against what the artifact
  claims: the dump's own `# total row count:` has to match the rows the
  restore reports, a failure line is a corrupt backup, and a run that said
  nothing about restoring rows is a restore that did not happen. Output
  carrying none of taosdump's own markers is left alone — the conformance
  suite's simulated sandbox answers every command with a stand-in, and
  judging that would refuse a drill on the strength of nothing — with the
  engine-facing gate still required to find tables.

  **The outer directory resolves to the payload**, by the `CREATE
  DATABASE` line rather than by a directory name, so a drill may name
  either level; an outer directory holding several dumps is refused rather
  than guessed at. An archive is read host-side in one streaming pass, so
  it says the same things about itself a directory does.

  Issue #166 is the **fence** shape. TDengine's retention is `KEEP`,
  enforced on write — a row outside the window is refused with `Timestamp
  data out of range` (measured, error 1547) — and it travels inside the
  backup, because taosdump writes the operator's own `CREATE DATABASE`
  line. There is nothing to suspend and nothing that may be widened
  without rewriting what a check is entitled to read, so a dump older than
  its own `KEEP` is refused up front, naming both numbers: every row in it
  is outside the window before the restore starts, and restoring an empty
  database would be the green this project exists to prevent.

  Sandbox notes, all measured, and the first four were CI's corrections
  rather than the measurement day's: **two names are mapped to loopback and the
  engine is pinned to it**, because in a zero-ingress sandbox neither is
  guaranteed to resolve: Docker writes no `/etc/hosts` line for the
  container's own hostname, which leaves the image's entrypoint stopped at
  `taosd -C | grep dataDir` with that process alive and never returning
  (podman does write the line, which is why this took five rounds of CI
  and a local Docker daemon to see); and an image can carry a configured
  name that means nothing here — 3.3.5.8 ships `fqdn buildkitsandbox`, the
  hostname of the machine that built it, and the engine refuses to start
  on it with "failed to get ip from fqdn … dnode can not be initialized"; **the sandbox starts idle and
  the adapter starts the engine**, because the image's own entrypoint does
  not always finish — on CI's runners, twice, on both images, the container's
  trace stopped where the entrypoint reads its data directory, with only
  that config-dump process alive, while the same image serves in 0.6 s on
  a development machine. And **readiness decides, never the presence of a
  process** — the entrypoint's own taosd can be alive and already dying,
  and an adapter that stood back for it waited three minutes for a server
  that was never coming. Nothing is killed to make room for the one this
  adapter starts, either: clearing the sandbox first took the container
  down with it, because the entrypoint is the first process on some hosts
  and the taosd it spawned is its child (measured, and worse than the
  problem it was fixing). And both processes are **detached with every
  standard descriptor closed**: a background process that keeps the exec's
  own output open keeps the call open with it, which on CI's runtime meant
  a twenty-minute wait and a sandbox destroyed under it, where the same
  script returned at once here. Readiness itself is **a node the cluster calls
  ready**, not a query that answers: `SHOW DATABASES` answers and
  `SERVER_STATUS()` reads 1 at t+338 ms while `CREATE DATABASE` — the
  first thing a restore does — still fails with "Out of dnodes", and the
  node reports ready at t+1006 ms, exactly when the create succeeds. The
  restore runs at 256 MiB; and
  `dump_result.txt` lands in the directory taosdump runs in rather than
  the one `-o` names, which is why the README's example changes directory
  first — that file is how a dump dates itself. Conformance 15/15,
  verified against 3.3.6.13 and 3.3.5.8, and a 3.3.6.13 artifact restores
  into 3.3.5.8.
### Fixed

- **Every name in `SHA256SUMS` is written the same way.** The release
  globbed the Gentoo ebuild as `./*.ebuild`, and `sha256sum` echoes the
  argument it was given, so one line of v0.27.0's 282 read
  `./probavi-0.27.0.ebuild` while the other 281 carried no prefix.
  Verification was never affected — `sha256sum -c` resolves both spellings
  to the same file, measured against the published release — but a
  checksum file is read by people and by strict tooling, and one line
  spelled differently from the rest is a question nobody should have to
  answer.

## [0.27.0] - 2026-09-11

### Added

- **QuestDB is the twenty-seventh engine** (`adapters/questdb` 0.1.0),
  restoring the data root a checkpoint leaves behind — one copy, the newest
  of a directory of them, or a copy taken with no checkpoint at all, each
  under a kind that claims exactly what it is.

  **A row count proves less here than anywhere else in the catalogue, and
  that is the headline.** A column file truncated from 16 MiB to 64 bytes
  restores into a server that answers `count(*)` with the full 250 while
  `sum(id)` answers 36 — eight real values — and says nothing about it in
  the log or the response. QuestDB serves what the transaction metadata
  claims and reads the column file underneath it without checking that the
  two agree. The adapter README says so and says what to write instead (an
  aggregate over a value column, or a filter that has to read one), and an
  integration test pins the behaviour against the engine so the
  documentation cannot drift from it.

  The artifact states its own provenance, which is what makes three kinds
  honest rather than two: `.checkpoint/db` is populated while `CHECKPOINT
  CREATE` is in force and empty after `CHECKPOINT RELEASE`, so
  `questdb_checkpoint` can refuse a copy of a live data root and name
  `questdb_data`, the kind that promises nothing, in the refusal. Both
  restore identically; the record says which one ran.

  The measurement corrected the roadmap entry twice. The statements are
  `CHECKPOINT CREATE`/`RELEASE`, not `SNAPSHOT PREPARE`/`COMPLETE`, on both
  verified lines; and *recovered on startup* does not happen — the engine
  logs `skipping recovery from checkpoint` unless the instance that took
  the copy had an id configured, and the copy restores correctly anyway,
  WAL and non-WAL tables both measured.

  Issue #166 is the **guard** shape. TTL enforcement drops whole partitions
  when a table is written — `ALTER TABLE … SET TTL 1 HOUR` dropped four of
  six rows immediately — and a drill only reads: a nine-day-old backup
  whose table declares a one-hour TTL restores whole and holds every row
  five seconds later. There is nothing to suspend (`cairo.ttl.use.wall.clock=false`
  changed no outcome that could be produced), so an integration test keeps
  the property and the operator's declaration is left as they wrote it.

  Sandbox notes, all measured: the sandbox must be idle (`command: sleep
  infinity`) because the adapter replaces the data root, and one already
  serving is refused with that parameter named; 640 MiB restores while
  512 MiB does not; the engine answers 2.0–2.1 s after start under
  `--network none`; telemetry is switched off (ADR 0018); and there is no
  archive kind because the image carries no `tar`. A data root is 328 MB
  for 250 rows — every column file is preallocated — so the README says
  what a copy actually costs. Conformance 15/15, verified against 10.0.1
  and 9.4.3, which restore each other's artifacts in both directions.

- **How to drill a backup that lives on another host** (`docs/backup-staging.md`).
  A drill restores what is already on its own filesystem, and the two sandbox
  verbs are why: `put_file` copies a host path, and a 4 MiB message cap rules out
  streaming bytes through `exec`. So staging is the operator's step — and it had
  no page, which left everyone to invent the same four patterns (push, pull,
  a shared mount, an object-store copy) with the trade-offs undocumented.

  The document recommends **push**, and says why the direction is the point: the
  drill host already holds production data and the signing key, so giving it
  credentials to every production host as well concentrates three things that do
  not belong together. It carries the worked `rrsync -wo` key restriction and the
  `--partial-dir` rule that keeps a half-copied file from being read as a corrupt
  backup.

  Two hazards are named because neither is obvious. A hung **hard NFS mount**
  reads uninterruptibly, so no context deadline or `sandbox.timeout` can end the
  drill — it stops past its own limit and leaves no record, the one outcome this
  software treats as severe; `soft` with a bounded `timeo`, or a FUSE mount, keeps
  a read failing rather than hanging. And a **stalled copy passes**: a `*_dir`
  source kind selects the newest artifact present, so the restore succeeds and
  every check agrees while the backup silently ages. Neither the exit code nor
  `probavi_last_success_timestamp_seconds` sees it. The `freshness` check does,
  which is why the page calls it mandatory in a staged topology rather than
  optional.
  
- **The drill configuration has a specification of its own**
  (`docs/drill-config.md`), and it is the normative one: every key of
  `drill.yaml`, the value types, what the loader accepts and refuses, and
  — the part no example can carry — where a mistake surfaces and what it
  costs. A wiring error (unknown adapter, unreadable signing key, a locked
  evidence log) ends the run before it starts, with exit 3 and no record;
  a source kind the adapter does not declare is caught by its probe and
  *recorded*, signed, as `unsupported_source`. That difference is the
  contract a scheduled drill is read by, and it lived only in the code.

  Two mappings are written down for the first time: which config values
  reach the adapter (protocol §6.2) and which reach the signed record.
  They are what makes the rule about `sandbox.params` legible rather than
  folklore — those parameters are recorded verbatim, which is why a Docker
  endpoint or an SSH target belongs in the environment and never in the
  file, while `source.path`, `source.params` and `target.options` never
  enter a record at all.

  `probavi run` was the only command whose entry in the capabilities
  manifest had no document to point at; it now points here, and the
  manifest gate holds the path to a file that exists.

### Changed

- **The conformance suite can drive an adapter whose artifact is a
  directory.** It provisions from a temporary file, which suits an adapter
  whose backup is one file and cannot suit one whose backup is a tree — so
  an adapter may now commit `testdata/conformance-source`, and the suite
  provisions from that instead. Refusing a file for a directory-shaped kind
  is correct behaviour, and it was reading as a conformance failure.

### Fixed

- **The pgBackRest tool image builds again on the PostGIS variant.** The
  `postgres 17-3.5` matrix job failed at `apt-get update` with exit 100,
  and nothing about the image, the package or this repository had changed
  — the clock had. Measured 2026-09-10: `postgis/postgis:17-3.5` is
  Debian 11, whose security suite stopped being refreshed, so its Release
  file expired ("invalid since 2d 22h") and `apt-get update` refuses it;
  the `&&` then kept the install from running at all. Run on its own, the
  install still works — pgbackrest comes from the PostgreSQL project's
  own repository, current at `2.59.1-1.pgdg11+1`.

  The build now waives the expiry check for that one `apt-get update`.
  The suite is left in the image rather than deleted: waiving says out
  loud that a base image outlived its distribution's support, where
  removing the entry would hide it, and this image is a throwaway the
  drill never ships. Both pgBackRest tests, including the point-in-time
  one, pass against the variant again.
- **A drill no longer fails because the Elasticsearch node wrote its own
  logs into the cluster it was restoring into** (`adapters/elasticsearch`
  0.3.0). The restore refused with

  ```
  cannot restore index [.ds-.logs-elasticsearch.deprecation-default-…]
  because an open index with same name already exists in the cluster
  ```

  and the drill recorded `restore_failed` against a backup that is
  perfectly restorable. Caught by the version matrix on an unrelated pull
  request, on the 9.5.2 line only.

  **The node does it to itself, unprompted.** Measured: a 9.5.2 node that
  runs no query at all creates
  `.ds-.logs-elasticsearch.deprecation-default-<date>-000001` about ten
  seconds after it answers, and `.ds-ilm-history-<n>-<date>-000001` about
  ten seconds after that — the second because the first arrives under a
  lifecycle policy for ILM to act on. An idle 8.19.20 node creates
  neither, which is why one verified line was red and the other green.
  Both are ordinary hidden data streams rather than system indices, so a
  production snapshot taken with `indices: *`, or with the API's default,
  carries them — and restoring one into a node that has been up ten
  seconds collides with the copy the node just made.

  Whether it happened at all was a race between the node's startup and the
  restore, which is how it stayed hidden: the job last ran green two days
  earlier, and the same suite passed locally while CI was failing.

  The launch now pins `cluster.deprecation_indexing.enabled=false` as a
  node setting — in force before the node answers, since a cluster-level
  PUT afterwards would race the stream it is meant to prevent — and reads
  it back through the cluster settings API beside the lifecycle pin,
  refusing a node that reports anything else rather than letting the drill
  blame the backup. Both verified lines accept the setting. Nothing about
  the artifact changes: measured, the same snapshot restores whole with
  0 failed shards and the engine's own streams among the six backing
  indices that come back.

  Two things are pinned by tests rather than by hope: an integration test
  builds a fixture that carries the engine's own stream and drills it, and
  asserts the setting read back off the node — the collision is a race, so
  a green provision alone would prove only that the restore won it this
  time (measured, with the pin removed: a run where the drill passed and
  the node still reported the setting `true`). The lifecycle fixture's own
  assertion was counting every `.ds-` index on the node, the engine's
  included, and now counts the two data streams it built.

- **The Solr restore gate waits for the restored index, not for the first
  number the collection produces** (`adapters/solr` 0.5.0). A drill could
  report `fail` against a backup that had restored perfectly: the first
  check read `0` rows and the next three, against the same collection,
  answered correctly. Caught in CI on an unrelated documentation pull
  request, which is the second time this window has surfaced there.

  0.3.0 fixed the outer half of it — the gate asked `LIST` whether the
  collection existed while `/select` still answered 404 — and this is the
  same instant one layer in. Measured on `solr:10` with cold sandboxes
  restoring a 40,000 document backup: for **100–140 ms after `RESTORE`
  returns**, the collection answers `200` with `numFound` 0 while
  `admin/cores` already reports the full count **1 ms in**. Two of six
  cold runs answered 0; the rest answered 404 for the same window, which
  the gate already handled — so which failure a run got was a coin toss,
  and only one of the two faces was covered.

  **Both obvious fixes were measured and neither works.** The engine's own
  completion signals do not mean the data is visible: `waitForFinalState=true`
  left the window in four of six runs, and `async` with `REQUESTSTATUS`
  in six of six — its extra round trip lands inside the window rather than
  after it. The artifact cannot settle it either: `backup_N.properties`
  carries `indexFileCount`, `indexSizeMB`, `indexVersion` and the two
  timestamps, and no document count anywhere.

  What does work is asking the cores. The gate now reads what the sandbox's
  cores hold and waits until the collection's own query path — the same
  query a check runs — answers at least that much: 8 of 8 cold runs now
  hand the first check the full 40,000, at a cost of one readiness poll,
  about half a second against a restore measured in minutes. The
  comparison is against the largest single core rather than the sum,
  because a collection's `numFound` is the sum over its shards, so its
  biggest shard is a number the query must reach and can never exceed
  whatever the replication factor multiplies the cores by. A restore that
  holds nothing passes on the first answer, and a core status that will
  not answer leaves the older gate rather than refusing a drill over a
  status endpoint. The refusal that ends the budget now names which wait
  ran out — a collection that never answered, or one answering less than
  the engine restored.

## [0.26.0] - 2026-09-05

### Added

- **Aerospike is the twenty-sixth engine** (`adapters/aerospike` 0.1.0),
  restoring what `asbackup` writes — one `.asb` file, or the directory
  `asbackup -d` filled — into a sandbox the adapter starts and configures
  itself. Measured before a line of it was written, and the measurement
  corrected the roadmap entry that scheduled it: the tooling does not live
  in a separate image, because `aerospike/aerospike-server` already carries
  `asbackup`, `asrestore`, `asinfo` and `aql`.

  **The drill is refused when a backup's data has expired, and that is the
  headline.** A record's time to live travels inside the artifact as an
  absolute instant rather than a duration, so a backup of data with a TTL
  stops being restorable once that instant passes: `asrestore` drops every
  such record and exits 0. Measured — three records backed up with a
  20-second TTL and restored after it had gone by gave `Expired 3 :
  inserted 0` against an empty namespace. Nothing on the engine did it, so
  there is nothing to suspend, and the one switch that would restore them
  moves the operator's own recorded expiry forward, which *suspend, never
  rewrite* forbids. The adapter refuses on that counter and says how many
  records were dropped.

  For the drill's own duration the engine removes nothing: the namespace
  runs with `nsup-period 0` and `allow-ttl-without-nsup true`, the second
  because the server otherwise refuses every write carrying a TTL once its
  reaper is off. It does not make an expired record readable, and nothing
  does — Aerospike applies expiry when a record is *read*, so a namespace
  can report `objects=1` while a scan returns nothing and a read by key
  answers `AEROSPIKE_ERR_RECORD_NOT_FOUND`. That is why the restore's
  verdict is a record a reader can see, never the count the engine reports.

  **Readiness is not what it appears** either: `asinfo -v status` answers
  `ok` 0.04 s after launch while a client is still refused, and
  `cluster-stable:` turns over at the instant a client can work, 1.47 s.
  Measuring the memory floor against the first signal gave 144 MiB; against
  the real one, and requiring the restore to finish and the engine to
  survive it, the floor is 384 MiB — at 352 MiB `asrestore` exits 0 while
  the engine is OOM-killed and nothing is left.

  The sandbox starts idle and the adapter writes the configuration, because
  the image's own asks for a cluster whose heartbeat seed does not exist
  and for 15000 file descriptors where a container is given 1024 — that
  last one, and not any need of the server's, is what made the engine look
  as though it needed a raised limit. Under `--network none` the node id
  and a loopback address for fabric and heartbeat have to be pinned; with
  them, one configuration serves 8.1 and 7.2 alike, and all four backup ×
  restore combinations across those two majors restore completely.

  An `.asb` header is three lines — the format version, the namespace, and
  a marker on the file `asbackup` wrote first — with no timestamp, no
  engine version and no record count. So `backup.created_at` is always
  empty, `source.params.backup_timezone` is refused rather than ignored,
  and a file without that marker is refused as one part of a split backup.
  A well-formed zero is refused by name: an empty namespace backs up to a
  valid 42-byte artifact that restores with a zero exit code.

  Checks run through `aql`, with `info:` for the questions it cannot
  answer: `SELECT count(*)` is not a statement it parses, so the core's
  generating built-in checks have no form here and a count is asserted as
  `info:sets/<ns>/<set> objects`. The runner is a wrapper rather than the
  bare client because `aql` exits 0 for an invalid namespace and for a
  statement it cannot parse at all.

  `conformance_verified` is false, and stated rather than quietly omitted.
  The frozen §10 check 9 provisions 64 KiB of random bytes and expects a
  restore; `asrestore` refuses a file without the header this adapter
  reads the namespace from, so that check cannot pass honestly. Twelve of
  the fifteen do.

- **Fuzz targets for the config loaders and every adapter reader that
  decodes an artifact** — 24 of them, across `internal/config` and fifteen
  adapters. The suite had them for evidence verification, canonicalization
  and the adapter message reader — the trust core — and nothing for the two
  places that read what an operator hands the drill: the config it is
  configured with, and the backup file itself.

  Each asserts what the parser promises its caller, not that it survived
  the input: that a refusal and a success stay distinguishable, that a
  reported value is one the caller may act on, and that what a walk retains
  out of an archive is bounded — a tar entry is a 512-byte header that
  compresses to almost nothing, so without that last one a small file
  chooses how much memory the drill host spends.

  The weekly fuzz workflow discovers targets rather than listing them, so
  these joined it by existing — and it now fans out one job per package
  instead of looping over all of them in one, because a single job's wall
  clock was on its way to deciding how much fuzzing each target is worth.
  Every target keeps the same budget whatever the suite grows to.

  Seven defects came out of writing them, listed under Fixed above. Two
  further failures were the assertion being wrong rather than the code, and
  the decoder behaviours behind them are kept as named cases rather than as
  opaque corpus files: Go matches JSON object keys without regard to case,
  and replaces invalid UTF-8 in a string with U+FFFD.

- **The docker sandbox provider is verified against podman**, which the
  packaged Arch optional dependency and Debian suggestion have told
  operators all along without anything checking it — a capability claim
  living outside the manifest that is supposed to be their only source.
  `.github/workflows/podman.yml` now runs the provider's own integration
  suite against rootless podman through the docker-compatible CLI that
  `podman-docker` installs, so the docker descriptor's `verified_against`
  states it and `docs/capabilities.json` carries it. It is a separate
  workflow on the paths that can invalidate the claim plus a weekly run,
  for the version matrix's reason: it re-earns a claim about an
  environment this repository does not otherwise run in, and that does
  not belong on every pull request's wall clock.

  Measured, on podman 4.9.3, rootless, cgroup v2 with the systemd cgroup
  manager: the full lifecycle, the orphan sweep, and both resource caps.
  The caps were the open question, because a runtime that accepted
  `--memory` and quietly dropped it would leave a signed record stating a
  limit that never held; here `memory` and `cpus` reach the container's
  cgroup exactly as they do under docker. What is verified is the
  provider and not every engine: adapters are exercised under docker
  only, and the descriptor says so rather than letting "verified against"
  widen into "supports". A host without cgroup v2 delegation is outside
  what is measured, and the constraint says that too.

- **The integration suite asserts that configured resource caps are in
  force** (`TestResourceCapsApply`), under whichever runtime answers the
  docker CLI. Nothing checked this before, and it is an evidence question
  rather than a scheduling one: sandbox parameters are copied verbatim
  into the signed record, so a dropped cap would be a record claiming a
  limit the drill never ran under.

### Changed

- **The lint configuration is in golangci-lint's v2 format**, and CI pins
  v2.12.2 — the newest release that builds with the Go version `go.mod`
  names, which is the constraint that picks it. The committed
  `.golangci.yml` was v1-format against a pinned
  v1.64.8, so a contributor with a current install got `can't load config:
  unsupported version of the configuration` and then no lint at all —
  which reads like a clean run. `CONTRIBUTING.md` names the version and
  the install line now.

  What the gate enforces was measured across the move rather than assumed.
  A corpus carrying one deliberate violation per enabled linter reports the
  same findings under both: all 21 of v1's linters still fire, with
  gosimple's arriving under `staticcheck`, which is where v2 folds it. Two
  of them are only visible with `uniq-by-line` off, because gocyclo lands
  on the same line as gocognit and goimports on the same line as gofmt.

  Stricter in two places, deliberately. `staticcheck` runs everything it
  has except the QF category — so the six ST checks the tool disables by
  default are on, and the repository passes them — while QF stays off: a
  quickfix is something an editor offers, not something a gate demands, and
  v1 never ran those either. The newer bundled gosec found a real traversal
  in the Solr fence, fixed above, and one path it cannot see through in a
  `go:generate` tool, suppressed at that site rather than in the config.
  G703 stays enabled: it is the rule that would catch an archive entry's
  own name joined onto a directory.

### Fixed

- **The Solr fence reads only the artifact it was pointed at**
  (`adapters/solr` 0.4.0). Before a byte is transferred, the adapter walks a
  directory artifact for a `solrconfig.xml` that enables document expiration
  — the configuration that makes a restore report success and the collection
  empty itself seconds later. The walk read every file of that name with
  `os.ReadFile`, so a `solrconfig.xml` that was a symlink had the fence read
  whatever it pointed at, anywhere the drill user can read, and read all of
  it however large it was.

  A backup is unvetted input by this repository's own threat model. The walk
  is scoped to the artifact with `os.Root` now and reads regular files only,
  bounded to the same 4 MiB the archive pass already applied to the same
  file. That pass had always skipped an entry that is not a regular file, so
  one backup handed over as a directory and as a tar got two answers; they
  agree now.

  Found by `gosec`'s G122 while migrating the lint configuration to
  golangci-lint v2 — the rule flags exactly this shape, a filesystem
  operation on a path handed to a `WalkDir` callback.

- **A malformed config file no longer kills the process.** A YAML tag on an
  empty node — `checks: !000000 ` in a drill config, `depends_on: !000000 `
  in a game-day — made the decoder dereference a nil node and take the
  binary down with a SIGSEGV. What an operator saw was a stack trace and an
  exit code that says the program died, where the whole point of that read
  is to name the file and the mistake in it.

  The bug is in `goccy/go-yaml` v1.19.2, which is the newest release, so
  both loaders now decode behind a boundary that turns a panic into the
  error the caller was going to get anyway: `parse config <path>: …`. The
  boundary also covers our own unmarshalers, which is where the next one
  of these would come from.

  Found by `FuzzLoadGameDay` within four seconds of first running, and
  reproduced on `config.Load` immediately afterwards — the loaders had no
  fuzz target until this release.

- **Five adapters' host-side artifact readers fail closed on a file that
  states the impossible.** All five read an operator's backup on the drill
  host, before anything is transferred, and each acted on what it read; a
  backup file is unvetted input by this repository's own threat model, and
  every one of these was found by a fuzz target asserting what the reader
  promises its caller rather than merely that it survived.

  `adapters/postgres` 0.13.1 — a plain-SQL dump's `-- Started on` line was
  parsed with no plausibility gate, while the custom-format header path had
  one. That clock ranks the candidates in a directory drill, so a corrupt
  line dated in the year 9999 outranked every real dump present and chose
  what the drill restored; with `backup_timezone` declared it also reached
  the record as `backup.created_at`. Both paths now apply the same gate,
  and the first *plausible* match wins.

  `adapters/victoriametrics` 0.2.1 — two. The artifact's own `created_at`
  was ungated although this adapter acts on it three times: it ranks the
  candidates, dates the record, and is the instant the series census
  evaluates the restored engine at. The epoch is the sharpest case, because
  every caller spells "this artifact does not date itself" as zero, and
  `1970-01-01T00:00:00Z` parses to exactly that. Separately, the names in
  `parts.json` were joined onto the partition directory and stat'ed without
  checking that they name something inside it — so a truncated copy could
  satisfy the completeness fence by pointing at a directory the backup does
  not contain, the fence talked past by the thing it fences.

  `adapters/opensearch` 0.4.1 — the version parser accumulated digits into
  an `int` without bound, so a version long enough to overflow compared as
  a small one. That parse gates the refusal of a snapshot written by a
  server newer than the sandbox's, which is the one direction it must not
  be wrong in. A component is now refused whole, and a refused parse
  returns nothing rather than the fields it had filled so far.

  `adapters/h2` 0.1.1 — the MVStore header's `format` field was quoted
  verbatim into a refusal telling the operator their file "states MVStore
  format %s", whatever bytes followed the key, terminal escapes included.
  It reads a format number or nothing, which is what the sentence claims —
  the sibling `adapters/duckdb` had already settled the rule, in a comment
  saying header noise must not reach a refusal message.

  `adapters/clickhouse` 0.3.1 — a manifest timestamp that parsed to the
  zero time came back as a success, and both callers read a zero time as
  "this archive says nothing about when it was taken". No server writes
  year 1; a manifest that does is corrupt, which is what the reader's own
  error already means.

  No evidence schema, canonical byte or protocol change; each adapter
  carries its version bump into `docs/capabilities.json`.

- **Two drills writing one Prometheus textfile no longer share a temporary
  file.** `WriteTextfile` wrote `<path>.tmp` — the same name for every
  drill writing the same file, and nothing stops two: the game-day config
  guards a shared evidence log and says nothing about a shared textfile.
  They wrote that one temporary at once and published whichever finished
  last, possibly still holding the other's bytes. Each writer now creates
  its own name in the destination's directory, and every failure removes
  it rather than leaving a `.tmp` in a directory the collector scrapes.

  The published mode stays 0644: `os.CreateTemp` makes a file 0600, and
  the collector usually runs as somebody else, so the mode is set before
  the rename and the file is never briefly published unreadable.

  Deliberately still no fsync. The rename is what the collector's contract
  needs — a reader never sees a half-written file — and this is an
  observability artifact the next drill rewrites, not a record anybody has
  to reconstruct: losing it to a crash costs one scrape of staleness. The
  evidence log, which cannot be rewritten, does fsync.

- **Three adapters pass sandbox paths as arguments rather than as script
  text** (`adapters/mysql` 0.14.0, `adapters/mariadb` 0.4.0,
  `adapters/opensearch` 0.4.0). They folded a path into a shell script
  with `Sprintf`. For the docker and k8s providers that path is a
  constant and nothing came of it, but the bare-host provider builds
  `scratch_dir` from the operator's `workspace_root`, which is checked
  only for a leading slash: a space there broke the restore, and a shell
  metacharacter reached the shell as script rather than as a path.

  The paths are positional parameters now, which is how the sandbox
  providers have always passed them and how the elasticsearch adapter
  passes its own. Each adapter has a test driving a provision whose
  scratch directory carries a space, a quote and a command substitution.

- **A build for a platform without `flock` now says why**, and the README
  says which platforms the build instructions cover. `internal/evidence`
  took the evidence log's single-writer lock with `syscall.Flock` and no
  build constraint, so a cross-compile stopped at `undefined:
  syscall.Flock` — a symbol the reader never wrote — while the release
  notes offered `GOOS=<os> GOARCH=<arch>` without qualification.

  The lock moved behind a constraint that matches where the primitive
  actually exists, measured platform by platform: every Unix-like `GOOS`
  Go supports builds, including illumos (which needed the constraint
  written carefully, since its build tag implies solaris), while Windows,
  Solaris, AIX and plan9 stop with a named reason pointing at the file
  that explains it.

  Not made to compile with a no-op lock, deliberately. Two processes
  appending to one log interleave records and break the hash chain, so a
  build that could not take the lock would be one that cannot honestly
  write evidence — removing the guarantee without removing the claim. A
  test now pins that a second writer is refused.

  None of this restricts verifying: the independent verifier in
  `spec/evidence` has no dependencies, takes no lock, and builds
  everywhere Go does, Windows included — which is what an auditor handed
  a log and a public key uses, and the README now says so.

- **The signing key is read through one open descriptor, and a generated
  key's directory entry is made durable.** Two gaps in the same handful of
  lines, both in the path that decides what signs every record.

  Loading stat'd the path and then read it — two lookups of one name, so
  what was permission-checked need not be what was read. The file is
  opened once now and every question asked of the descriptor. The open is
  non-blocking and the mode is checked, which also closes two failures
  reachable by a typo in one config field: a FIFO made the read wait for a
  writer that never comes (measured — ten seconds and still waiting,
  where the drill would have waited forever), and a character device like
  `/dev/zero` made it read until the host ran out of memory. Neither is a
  key, and both are now refused by name. What is read is bounded.

  Generating a key pair fsynced the key file and not the directory holding
  its name. A crash between the two loses the whole file, fsynced bytes
  and all — and for a signing key that is worse than losing a log: the
  records naming that key id already exist, so it cannot be rotated away
  from and nobody can verify what it signed. The store had solved this for
  the evidence log, with a comment explaining why; that function now
  serves both callers and names which one failed.

  No record, schema or canonical byte changes.

- **The orphan sweep separates drill hosts by machine id as well as
  hostname**, so two hosts sharing a runtime no longer risk removing each
  other's running sandboxes. The sweep decides "mine" by comparing a host
  label and then asks the *local* kernel whether the owner pid is alive;
  two hosts sharing that label ask the wrong kernel about the wrong pid.
  Measured: with the owner id written by another host, the answer is
  `alive=false` whether or not the pid exists locally, so the sandbox is
  swept — and the start-token work made that likelier rather than less,
  because a coincidental pid match used to spare it (`alive=true` without
  a token against `alive=false` with a foreign one, same live pid).

  Both halves of the identity are needed, and both were measured. A
  hostname alone collides on cloned virtual machines and on minimal
  images defaulting to `localhost`; a machine id alone collides inside
  containers, where `/etc/machine-id` is empty in every image tried while
  the hostname is a distinct container id. Together they separate both,
  and both survive a reboot — which a boot id would not, leaving the
  orphans of a crashed run unreclaimable.

  What remains is a virtual machine cloned without regenerating its
  machine id, which keeps the hostname too; systemd requires regenerating
  it on clone, and the README says what to do if yours has not.

  Two consequences worth stating. Sandboxes created before this release
  carry the old label, so the first sweep after upgrading leaves them
  behind rather than reclaiming them — the safe direction, and the k8s
  and bare-host providers have target-side backstops that still collect
  them; a docker host with orphans from before the upgrade can clear them
  with `docker rm -f $(docker ps -aq --filter label=com.probavi.sandbox=1)`
  while no drill is running. And an evidence record's `env.host_id` is
  **unchanged**: it is specified as SHA-256 of the hostname and is signed,
  the two derivations only ever looked alike, and a test now says so.

- **The ClickHouse adapter refuses a restore that produced no table**
  (`adapters/clickhouse` 0.3.0). `RESTORE ALL` prints `RESTORED` for an
  archive holding nothing — for both the structure pass and the data pass
  — and leaves a server with nothing in it, so the restore script's status
  gate held twice and the drill reported success. Measured on ClickHouse
  26.3: `BACKUP` of a database with no tables, restored, `RESTORED` twice,
  zero tables afterwards.

  The script now finishes by counting the non-system tables the server
  holds, and fails the drill on zero with the number on stderr. The count
  goes in the script rather than beside it for the reason the file already
  gives about its other verdicts: one reached inside the sandbox cannot be
  softened while reading output. `default` is deliberately not excluded —
  a backup may restore into it, and the image ships it empty — and the
  sandbox starts empty, so everything counted came out of the archive.

  Proven end to end on both verified lines with a fixture that is a
  genuine `BACKUP` of a genuine database that happens to hold no table, so
  the engine is entirely happy with it and only the count is not.

- **The etcd adapter refuses a restore whose keyspace came back empty**
  (`adapters/etcd` 0.3.0). A snapshot of a server holding no keys is a
  valid snapshot: `etcdctl snapshot save` writes it, the integrity hash
  this adapter checks is intact, `etcdutl` restores it with exit 0, and
  the drill reported success — for the engine whose line in ROADMAP.md is
  that an unrestorable snapshot is a Kubernetes cluster that does not come
  back. That cluster coming back empty was green.

  After the restore, once the leases are held open, the drill now asks the
  server what it serves and refuses a keyspace with nothing in it. The
  number is taken there rather than from the snapshot for a measured
  reason: `etcdutl snapshot status` reports `totalKey` **6** for an empty
  snapshot on etcd 3.5.21, counting keys the store keeps for itself, and
  **0** for the same thing on 3.6.0. A threshold tuned on one line would
  be a magic number on the other, and the artifact's claim answers the
  weaker question anyway — what the backup carried, never what came back,
  which also leaves a restore that lost its keys uncaught.

  Proven end to end on both verified lines, with a fixture that is a
  genuine `snapshot save` of a healthy empty server, so the refusal is
  earned rather than asserted.

- **The Solr adapter's restore gate asks the collection to answer a query,
  not the Collections API whether it is listed** (`adapters/solr` 0.3.0).
  Those answer at two different instants: a collection appears in `LIST`
  while a node is still answering Solr's 404 page for `/select`. The gate
  read the listing, so provision could return while the collection was
  not yet servable, and whatever ran first — a check, in a drill whose
  config does not start with `service_healthy` — failed against a restore
  that was perfectly good. Caught in CI on an unrelated pull request,
  where the first check failed and the next three, against the same
  collection, passed moments later.

  The function was named `assertServing` and asserted listing; it asserts
  serving now, using the query the healthcheck already made, so the two
  agree by construction on what the word means. The listing keeps a job
  that suits it better: a collection missing from it after a synchronous
  `RESTORE` reported success is not late but absent, so that refusal stays
  immediate and keeps its message. Only the newly understood window is
  waited out, bounded by a minute — separate from the readiness budget
  because the server is already answering by then, and what is left
  measured sub-second everywhere it was looked at.

  A false red rather than a false green, and still wrong: a drill is a
  verdict, and a nondeterministic one is worth less than a slow one.


- **The orphan sweep no longer fails a drill over a container that is
  already gone**, when the runtime words its refusal in lower case.
  A container can vanish between the sweep's list and its inspect — a
  concurrent drill's teardown finishing first — and that is nothing to
  sweep rather than an error. The test for it matched docker's
  `No such object` literally, so podman's `no such object` (measured,
  exit 125) fell through to the error path, and the sweep runs at every
  drill start. Both that check and the teardown's own are now
  case-insensitive.

## [0.25.0] - 2026-09-03

### Added

- **Weaviate is the twenty-fifth engine** (`adapters/weaviate` 0.1.0),
  rank 67 of the DB-Engines lens under the September 2026 reading — the
  first uncovered system that reading found held by nothing. It restores
  filesystem-backend backups as one directory (`weaviate_backup`), a tar
  archive of one (`weaviate_backup_tar`), or the newest of a directory of
  them (`weaviate_backup_dir`, ranked by the completion instant each
  backup's own metadata claims — never file times). Conformance 15/15 on
  the first run, zero core changes, and the fifth engine in a row whose
  measurement day ran before a line of it was written.

  **The stock image cannot idle, and that is a measured fact rather than
  an entrypoint quirk**: the image pins `/bin/weaviate` as its entrypoint
  and the binary ignores unknown positional arguments, so
  `command: sleep infinity` starts a serving engine on defaults — no
  backup module, telemetry on. The drill sandbox therefore runs the
  two-line wrapper the adapter README documents (`ENTRYPOINT []`, nothing
  else changed), the Prometheus precedent, and the integration suite
  builds the same wrapper from the manifest's listed image. Inside it the
  adapter owns the engine's whole lifetime: the backup tree is placed
  under the filesystem backend's root, the engine starts with the module
  enabled, and the engine's own restore API is driven with busybox
  `wget` — the HTTP client the Alpine image actually carries (no `bash`,
  no `curl`). Two environment pins came out of measurement: under
  `--network none` the memberlist layer finds no private IP and refuses
  to start, so `CLUSTER_ADVERTISE_ADDR` is pinned to loopback; and the
  engine refuses another node's backup outright (HTTP 500), so
  `CLUSTER_HOSTNAME` is pinned to the node the backup's own metadata
  names.

  **The artifact is fenced end to end, half by the engine and half by its
  own manifest.** The engine judges content: a chunk truncated anywhere,
  a flipped byte and a missing file all fail the restore with the
  engine's own words, and a failed restore leaves the class absent rather
  than short (measured). The backup's node manifest names every chunk, so
  a file lost in a copy is refused on the host before a byte moves, and a
  `backup_config.json` reporting `FAILED` or an in-progress status is
  refused as what it is — not yet an artifact; a directory of backups
  refuses a newer failed or in-progress attempt by name rather than
  silently proving an older backup. What remains is the well-formed zero
  — an empty class restores green with count 0 (measured) — so the
  restore's verdict is the restored class's object count, with zero
  refused. `backup.created_at` is exact: the backup states its completion
  instant in RFC 3339 UTC with the zone attached, so no timezone
  declaration exists here, and passing one is refused rather than
  ignored.

  Issue #166 lands in the **guard** shape, the qdrant and OpenSearch
  precedent: no TTL, no expiry, and the vector index's tombstone cleanup
  reclaims only what was already deleted — measured stable across several
  cleanup windows with the cleanup demonstrably running, and proven by a
  test rather than assumed. `DISABLE_TELEMETRY=true` on every start (ADR
  0018 as an environment variable): without it the engine POSTs to
  telemetry.weaviate.io at startup (measured) — the drill's
  `--network none` would stop the packet, but an environment that states
  it is worth more than a network that happens to prevent it. Checks are
  written in what the engine answers to: bare GraphQL text, or a path
  with an optional JSON body, with the HTTP status as the verdict and a
  200 carrying a GraphQL `errors` array refused (measured; Weaviate
  answers semantic errors that way).

  All nine cross-version combinations of {1.37.15, 1.38.13, 1.39.2}
  backup × engine restored the fixture completely, downgrades included;
  the manifest still records only what CI restores from. Verified against
  1.39.2 (baseline) and 1.38.13; the vendor supports the latest three
  minor lines as a rolling policy and publishes no end-of-life dates, so
  `supported_until` is null. Deliberately not shipped, reasons in the
  README: copies of the persistence directory (refused by the absence of
  the one file every real backup has, with a message naming the backup
  API), the cloud backup backends (staging stays the operator's job), and
  multi-node backups (refused by name — the filesystem backend and a
  drill sandbox are both single-node). Restores at `--memory 128m`.

## [0.24.0] - 2026-08-30

### Added

- **Qdrant is the twenty-fourth engine** (`adapters/qdrant` 0.1.0), rank 59
  of the DB-Engines lens and the last system the August reading left. It
  restores a collection snapshot (`qdrant_snapshot`, `qdrant_snapshot_dir`)
  and a whole-storage snapshot (`qdrant_full_snapshot`,
  `qdrant_full_snapshot_dir`). Conformance 15/15, zero core changes.

  **The engine restores its own snapshots**, which decided the design:
  `qdrant --snapshot` and `qdrant --storage-snapshot` read the artifact at
  startup, so the restore is one process launch and not a single HTTP
  call. That matters here more than it would elsewhere, because the
  official image carries **no HTTP client at all** — no `curl`, `wget`,
  `nc` or `python3` — which would otherwise have made a restore
  impossible to drive. It does carry `bash`, so the healthcheck and the
  checks speak to the engine over `/dev/tcp`, and Qdrant answers with
  `content-length` rather than chunked encoding, which makes one read the
  whole body. The sandbox therefore starts idle and the adapter owns the
  engine's whole lifetime, as it does for CouchDB.

  **A damaged snapshot does not restore at all**, and that is new. Qdrant
  validates what it reads and exits 101 without ever listening —
  measured at truncations of 25%, 50%, 75%, 90% and 99%, and on a 4 KB bit
  flip inside a structurally valid archive. There is no equivalent of the
  h2 adapter's silently recovered empty database or the couchdb adapter's
  shorter one, so a drill that passes here restored the whole snapshot.
  Above that sits a second fence the engine supplies itself: every
  snapshot gets a `.checksum` sidecar holding its SHA-256, matching to the
  byte, and when the operator copied it too the adapter verifies the
  artifact against it before anything crosses into the sandbox. What
  remains is the well-formed zero — an empty collection has a valid
  snapshot and comes back green with `points_count: 0` — so the restore's
  verdict is the restored point count, the h2 and victoriametrics
  precedent.

  **Checks are written in what Qdrant answers to**: a path, optionally
  followed by a space and a JSON body, which turns the request into the
  `POST` that asks the engine its most useful question — an exact and
  filterable point count. A path that does not begin with `/` is relative
  to the restored collection. The runner takes the HTTP status as the
  verdict and reduces the body to `count` or `points_count`.

  **Issue #166 is the guard shape**, the OpenSearch precedent rather than
  CouchDB's suspend. Qdrant has no TTL and no expiry; the only thing that
  runs unbidden is the optimizer, whose vacuum reclaims points that were
  already soft-deleted and that a point count therefore never counted.
  Measured: a snapshot holding 300 deleted points of 1000 restores as 700
  and is still 700 after the optimizer's window, with optimization on and
  with it off. Suspending a mechanism that cannot subtract would be
  theatre, so the adapter proves the property with a test instead.

  Two smaller decisions are worth naming. The engine is started as
  `/qdrant/qdrant` rather than through the image's `entrypoint.sh`, whose
  purpose is to restart it in *recovery mode* after an OOM — an engine
  deciding on its own to serve something other than what the backup held.
  And `--disable-telemetry` is passed on every start and is not
  configurable: Qdrant ships with `telemetry_disabled: false`, and ADR
  0018 has no exceptions. Qdrant needs no credential at all, so unlike the
  couchdb, neo4j and mssql adapters this one puts no secret on the wire.

  **A copy of Qdrant's storage directory is deliberately not a source
  kind.** It restores, and it is a terrible artifact: for a thousand
  points the tree measures 593 MB apparent against 924 KB real, a forest
  of 32 MB sparse files, so a copy made with anything that does not
  understand holes writes hundreds of megabytes of zeroes per drill. The
  snapshot API is the vendor's answer to exactly that.

  Verified against 1.19.0 and 1.18.1; the project publishes no end-of-life
  dates, so `supported_until` is null.

### Changed

- The **cross-version note in the Qdrant catalogue entry was wrong** and is
  corrected. It said a restore was only safe within a minor, which would
  have made the version matrix unusually tight; measured, all nine
  combinations of {1.17.0, 1.18.1, 1.19.0} snapshot against engine restore
  completely, downgrades included. The manifest still records only what CI
  restores from — "verified against" is never widened into "supports".

## [0.23.0] - 2026-08-30

### Added

- **CouchDB is the twenty-third engine** (`adapters/couchdb` 0.1.0), rank 58
  of the DB-Engines lens and the highest-ranked reachable system left
  uncovered. It restores a `couchbackup` file (`couchbackup`,
  `couchbackup_dir`) and a copy of CouchDB's own data directory
  (`couchdb_data`, `couchdb_data_tar`). The official image needs no
  wrapper — it already carries a POSIX shell and `curl`, which is all the
  adapter drives the engine with — and a drill runs under `--network none`
  with nothing published. Conformance 15/15, zero core changes.

  **The sandbox must start idle**, and that is a measured requirement
  rather than a preference: CouchDB reads its database registry once at
  startup and caches it, so a data directory placed under a *running*
  server is invisible — the shards sit on disk and the database answers
  HTTP 404. The adapter therefore places the artifact first and starts the
  engine itself, supplying the administrator account at that moment. The
  password is a documented public constant, the CouchDB equivalent of the
  postgres adapter's `pg_hba` trust overwrite: CouchDB 3.x refuses to run
  without an administrator, and the core's ephemeral secret cannot be used
  for one, because its value would have to cross the protocol (§2.5).

  **Checks are written in what CouchDB answers to**: a path with a query
  string, relative to the restored database — `_all_docs?limit=0` for a
  document count, a view or a keyed range for anything else. The runner
  takes the HTTP status as the verdict, because `curl` exits 0 for a 404
  as readily as for a 200, and reduces the body to the one number CouchDB
  states where it states one.

  **No CouchDB artifact declares how much it should hold**, and the
  adapter says so rather than implying a fence it lacks. A `.couch` shard
  truncated at its tail is opened without complaint — its header sits at
  the end, so the engine falls back to the last valid one and serves an
  older database: measured at HTTP 200 with 280 documents of 500. A
  `couchbackup` file cut between two lines is simply a shorter backup. So
  the restore's verdict is the restored document count and a well-formed
  zero is refused, and the README points at the drill's own row-count
  check for the rest. Two gaps do close: a `couchbackup` cut *inside* a
  line has no final newline, so the batches are counted before the
  transfer and the replay is held to that number, and a data directory
  without `_dbs.couch` is refused because CouchDB serves nothing from one.

  **Issue #166 is the suspend shape**: CouchDB's compactor (`smoosh`) runs
  unbidden, and compaction is exactly what drops old revisions and the
  bodies of deleted documents. Every engine start empties its `db_channels`
  and `view_channels`. It is a suspension and not a rewrite — an explicit
  `_compact` still works, because what a drill must not do is let the
  engine decide.

## [0.22.0] - 2026-08-30

### Added

- **H2 is the twenty-second engine** (`adapters/h2` 0.1.0), and the first
  whose engine is a library rather than an image. It restores what H2's own
  `BACKUP TO` writes (`h2_backup`, `h2_backup_dir`) and a copy of a closed
  database file (`h2_db`, `h2_db_dir`), embedded — no server, no port, no
  password prompt, no listener, the SQLite and DuckDB pattern with a real
  relational engine. Conformance 15/15, zero core changes to the adapter
  protocol.

  **The measurement day moved the plan three times, and one of the moves
  removed a source kind the catalogue had promised.** A `SCRIPT TO` SQL
  artifact truncated *at a statement boundary* replays with exit 0, no
  error of any kind, and an arbitrary amount of data missing — measured at
  162 rows of 1000 — and H2 writes no end-of-script marker to fence it
  with. SQLite's `.dump` is fenceable because it ends in `COMMIT;`; this
  does not, so the kind is refused and the adapter README says why. A
  truncated archive is refused by its own zip container, host-side before
  a byte moves.

  Two more measured facts shaped the code. H2's `Shell` **does not exit
  non-zero on a SQL error** — it prints `Error: ...` on stdout, mid-stream,
  and returns 0 — so the declared check runner is a script that turns the
  tool's own words into an exit code and strips its decoration, which is
  the only way it meets the runner contract of adapter protocol §6.1. And
  pointed at a path holding no database, H2 **creates one** and answers
  queries against it, so every URL the adapter builds carries
  `IFEXISTS=TRUE`: without it, a drill whose restore silently produced
  nothing would check a fresh empty database and pass.

  The storage format is the version fence. The MVStore header states it
  (`format:1` for 1.4, `format:3` for every 2.x), so an H2 1.x database is
  refused by name rather than by the engine's own message, which names
  neither side; within the 2.x line a database written by 2.2, 2.3 or 2.4
  opens in any of the others, both directions (measured).

  The `.mv.db` form needed a verdict the host-side measurements had not
  suggested, and the integration suite is what found it: **MVStore does not
  refuse a damaged file.** It reconstructs whatever consistent state the
  remaining bytes describe and opens that one, so a truncated database
  opens as an older database — at every truncation of the suite's fixture,
  one with no tables at all, while the engine reported success and a
  `SELECT 1` passed against it. The restore's verdict is therefore the
  restored table count, and a well-formed zero is refused, which is the
  victoriametrics precedent applied to a second engine.

  What that cannot catch is a truncation that leaves the tables and loses
  rows — and that is the same property a copy of a running database has,
  measured at 0 rows against a real 3,000,000. Nothing distinguishes either
  from a sound backup: no lock file, `clean:1` in both headers, a valid
  chunk footer in both, exit 0 from the engine for both. The README states
  that in those words and points at `BACKUP TO`, which is consistent by
  construction and whose archive *is* fenceable. Nothing in the issue #166 class:
  an H2 trigger needs a Java class on the classpath, the sandbox's
  classpath is the jar alone, so a backup's own trigger fails the checks
  against its table instead of quietly deleting rows.

- **PostGIS joins the verified list — as a variant of the PostgreSQL
  adapter, not as a twenty-second engine.** `postgis/postgis:17-3.5`
  (PostGIS 3.5.2 on PostgreSQL 17.5) gets its own matrix job beside the
  pgvector and timescaledb ones, and no adapter code moved: `pg_dump`
  records `CREATE EXTENSION IF NOT EXISTS postgis WITH SCHEMA public`, so
  the existing `pgdump` kinds restore a spatial database unchanged. Rank
  28 of the DB-Engines lens covered without a new adapter to keep green,
  and without spending the one new engine a release allows.

  Listed means exercised, so the new drill covers what makes the variant a
  variant: a `geometry(Point, 4326)` column under a GiST index, dumped,
  restored, and then a bounding-box query, an `ST_DWithin` distance query
  and an index-definition query answered through the probe-declared
  runner. It also reads the query plan, because a restored index the
  planner will not touch is a slower recovery than the backup promised and
  no row count would notice. The entry is load-bearing rather than
  decorative: the same dump against a plain `postgres` image fails with
  `extension "postgis" is not available`.

  Measuring the engine before writing anything moved the plan twice. The
  hazard that was expected does not exist — PostGIS registers
  `spatial_ref_sys` with a filter, so its ~8500 built-in rows never enter
  a dump and only operator-added SRIDs travel, which is both a collision
  that cannot happen and a property now asserted in the drill. The hazard
  that does exist was not on the list: the image pre-installs the
  extension into the default database, so a dump that keeps PostGIS in a
  schema of its own restores into a no-op — `IF NOT EXISTS` does not
  reconcile the schema — and `postgis_topology` and
  `postgis_tiger_geocoder` collide harder still, because their `topology`,
  `tiger` and `tiger_data` schemas reach a dump as plain `CREATE SCHEMA`,
  which has no `IF NOT EXISTS` at all. Both fail loudly and neither can
  report a green; the adapter README states them, with the workaround, in
  preference to the adapter growing a config key for them.

  The shared seed helper now clears the whole postgis family, not just
  timescaledb, so a plain fixture states only what its test claims on
  every variant image. Nothing in the issue #166 class was found: no event
  trigger, no background worker beyond stock PostgreSQL, no scheduler
  extension, an empty `shared_preload_libraries` — there is nothing here
  to suspend. The project publishes no forward end-of-life date, its
  policy being relative, so the entry carries `supported_until: null` with
  `versions_checked` recording the reading; PostgreSQL's own five dates
  were re-read the same day and match what the manifest already stated.

- **`probavi evidence verify` answers for records deleted from the end of a
  log.** The chain proves what a file holds, never what was removed past its
  end: a valid prefix of a log is itself a valid log, so both verifiers
  returned VALID for a truncated one — correctly, and uselessly against the
  attacker who deletes the drill that just failed. The previous change
  stated that limit; `docs/evidence-schema.md` §9.1 then specified what
  closes it, and this is that code.

  Two halves. Every verification now prints `head` — the highest `seq` with
  the SHA-256 of that record's stored line — in its machine-readable result,
  with or without an anchor, so each run yields the anchor for the next one.
  And `--anchor <seq>:sha256:<hex>` takes one back. Because an anchor *is* a
  head, and the walk passes through every head the log has ever had, the
  check is a single equality asked once; the three outcomes fall out of it.
  The anchor holds, and a longer log is a log that has grown. The log ends
  before that `seq`, which is truncation. Or the head at that `seq` differs,
  which is the shape a log truncated and then grown again takes. The last
  two are INVALID and exit 2 — a log shorter than its anchor is not the log
  that anchor was taken of, the same class of finding as a record removed
  from within the sequence, and a softer verdict would invite a script to
  treat it as less than a failure. An anchor that does not parse is a usage
  error (exit 3) and never a verdict: a value that cannot be read says
  nothing about the log.

  Nothing about the format moves — no field, no record byte, no
  serialization rule, and the schema stays `probavi-evidence/2`. Nothing new
  is signed either: a head signed with the log's own key would add nothing,
  since the attacker the threat model assumes is the one holding that key.
  The core keeps no anchors; it prints the value and stops. Where one lives
  is the operator's, and §9.1 names the shapes — a `probavi push` receiver
  that retains what it was sent, a ticket, a mail, a commit in a repository
  the drill host cannot write to.

  The chain's test list grows from four attacks to five. Beside the
  modified, removed, reordered and forged-signature cases, both
  implementations now cover a log truncated at its end, and the core adds
  the attack that truncation is really for: a log rewound to one record and
  grown back to full length by real, signed appends through the product's
  own writer — nothing hand-forged. It verifies VALID on its own, exactly as
  §9 says it will, and every anchor taken before the rewind refuses it, each
  at its own `seq`. The three conformance vectors §9.1 publishes run in the
  independent verifier against the already-frozen example logs, so neither
  implementation is checked against the other's code.

  Because that verifier changed, its module moves: **`spec/evidence/v0.5.0`**
  — `VerifyAnchored`, the `Head` type, `head` in the JSON result, and the
  `--anchor` flag — and the documented install pin moves with it. `Verify`
  keeps its two-argument shape and delegates, so nothing that already called
  it breaks. The schema is untouched: a v0.4.0 verifier still accepts every
  log a v0.5.0 one does, it simply cannot be asked the anchored question.

### Changed

- **The verified list can name an engine that ships as a library.**
  `docs/engine-versions.md` §1 held every engine version against the tag of
  an image CI pulls, which is right for an engine distributed as an image
  and impossible for one distributed as a jar: H2 is not inside any image
  until somebody puts it there, and the only versioned community image was
  measured and rejected (two release lines behind, Java 11, and carrying
  neither `grep` nor `sed`, which the check runner needs).

  Such an entry now states the two facts separately — `image` names the
  base a sandbox is built from, `engine_artifact` the engine itself as the
  URL the build fetches — and the generator holds the version against the
  artifact, with uniqueness moving to whichever field carries the engine so
  that several versions may share one base. `AdapterManifest.SandboxEngine`
  resolves a run by version rather than by image, because for a
  library-shipped engine the image alone cannot say which jar a job meant.
  Additive within `probavi-capabilities/1` (§2 permits added fields), so no
  contract version moves, and every other adapter's entries are unchanged.

### Security

- **A failed check recorded the engine's own error message in the signed
  evidence record.** The core took the first line of the sql_runner's
  stderr and put it in the check's `detail`, which is signed into the
  record. Engines quote row data in error text as a matter of course —
  PostgreSQL answers a violated unique constraint with `DETAIL: Key
  (email)=(…) already exists.` — so a record meant to be handed to an
  auditor as it stands could carry a value out of the restored database.
  `docs/evidence-schema.md` §8 forbade both "result rows or any per-row
  data" and "adapter stderr content"; the everyday case sat between the
  two, and `runSQL` had already refused to record the returned *value* for
  exactly this reason.

  A failed check now records that its runner failed and with which exit
  code — `count query failed: sql_runner exited 1` — and the engine's
  message goes to the drill host's log, where an operator debugs from.
  The whole diagnostic is logged rather than its first line, because an
  engine puts the actionable part below the summary, and the ephemeral
  sandbox password is masked out of it first: a diagnostic that echoes a
  connection setting must not put a credential in a log either. §8 now
  names engine diagnostics explicitly.

  No schema change: `checks[].detail` is the same field with the same
  limits, carrying less. Records already written keep whatever they were
  given — the log is append-only, and nothing rewrites them.
- **A crafted backup archive could exhaust the drill host's memory.** The
  adapters that read what an archive states about itself kept one entry per
  distinct name with no bound on how many. A tar entry is a 512-byte header
  that compresses to almost nothing, so a small archive can carry any number
  of them, and several of those entries are read into memory at up to 8 MiB
  each: measured with a faithful replica of the opensearch loop, a 1.2 MB
  crafted `.tar.gz` holding 150 zero-filled `index-N` members left 1.26 GiB
  resident — about 1094×, so a ~120 MB archive would reach ~126 GB.
  `SECURITY.md` names a backup file as attacker-controlled input, and the
  consequence is not only availability: the process dies *during* a drill,
  and a drill that leaves no evidence record is the severest failure this
  project defines (`docs/evidence-schema.md` §7).

  Every archive walk now carries a retention bound and refuses with
  `source_corrupt` past it rather than reading on: `opensearch` and
  `elasticsearch` (generation members), `influxdb` (member names and
  manifest bodies), `cassandra` (table file names, TOCs, manifests and
  digests), `prometheus` (block metadata, whose compaction parents stay
  raw), and `solr` (collection and configuration names). The bound counts
  what a walk *keeps*, not what it reads, so a large legitimate archive
  full of entries a pass ignores still drills; each adapter's limits are
  set against the shape of a real backup for that engine, and each refusal
  says what there was too much of. The remaining walks were audited and
  need no bound: `clickhouse` and `victoriametrics` retain nothing per
  entry, `mariadb`, `mysql` and `postgres` stream through a fixed buffer.
  The directory kinds are not bounded either — their bookkeeping is
  proportional to files that already exist on the operator's own disk,
  with no archive in between to multiply them.

  Adapter versions move accordingly (`cassandra` 0.3.0, `elasticsearch`
  0.2.0, `influxdb` 0.3.0, `opensearch` 0.3.0, `prometheus` 0.5.0, `solr`
  0.2.0), and each adapter's README records the new refusal.
### Changed

- **The evidence specification defines the anchor that closes tail
  truncation.** The previous change stated the limit; this one specifies
  the way past it. `docs/evidence-schema.md` gains §9.1: an anchor is the
  chain head — the highest `seq` together with the SHA-256 of that
  record's stored line, written `<seq>:sha256:<hex>` — taken from an
  earlier verification and kept where the log's writer cannot rewrite it.
  A verifier reports `head` on every run, so that each verification yields
  the anchor for the next one, and accepts one as an optional `--anchor`
  input with three outcomes: the anchor holds, and a longer log is simply
  a log that has grown; the log ends before that `seq`, which is
  truncation; or the line at that `seq` hashes differently, which is the
  shape a log truncated and then grown again takes. The last two are
  INVALID and exit 2 — the `0`/`1`/`2` vocabulary does not move, because a
  log shorter than its anchor is not the log that anchor was taken of, and
  a softer verdict would invite a script to treat it as less than a
  failure.

  No schema version bump and no record byte changes: the anchor is an
  input to verification rather than a part of the format, and without one
  a log plus a public key remain sufficient for everything the chain alone
  can prove. Nothing new is signed either — a head signed with the log's
  own key would add nothing, since the attacker §1 assumes is the one
  holding that key; the anchor's strength is entirely in where it is kept,
  which is why §9.1 says where one may live and that the core keeps none
  of them. Conformance vectors for all three outcomes are given against
  the already-published example logs, so an independent implementation can
  check itself without generating anything.

  The specification moves before the code, as a change to it must:
  `probavi evidence verify` and `spec/evidence` implement §9.1 in the
  change that follows this one, and §9's usage line gains the flag with
  them.
- **The evidence specification now states the one removal its chain cannot
  see.** Deleting the newest N lines of a log leaves records 1…M whose
  sequence still starts at 1 and whose chain is unbroken, so both verifiers
  return `VALID` with M records and exit 0 — correctly, since no algorithm
  reading only the file can distinguish a truncated log from a shorter one.
  The behaviour is unchanged and no byte of the format moves; what changes
  is that the documents say so.

  `docs/evidence-schema.md` §9's security note listed modification,
  deletion, reordering and appended garbage and read as exhaustive. It now
  names truncation, explains why the file cannot answer for it, and records
  that a later drill appends onto the shortened chain, so the removal leaves
  no trace afterwards either. §1's first goal is narrowed to match — it
  promised a third party could verify from the file alone that "nothing was
  altered or removed", which held for every removal except the one at the
  end. Both implementations already pinned parts of this in tests;
  `internal/evidence` now pins it too, next to the four-attack suite where
  removal from *within* the sequence is covered.

  Two anchors already available are written down rather than left to be
  discovered: a `probavi push` receiver that retains what it was sent can
  see a log shrink (every push carries the whole file), and the `records`
  count `probavi evidence verify` reports never decreases for an
  append-only log. Neither is a substitute for a signed head, and the
  anchor that would close the gap is a schema decision not taken here.
  `SECURITY.md` marks tail truncation as answered so a report can aim past
  it.

### Security

- **An adapter's argv could become `systemd-run` options on the bare-host
  provider.** `internal/sandbox/remotehost` built every command as
  `systemd-run … -p User=<drill user> -p WorkingDirectory=<workspace>`
  followed directly by the argv the adapter sent — with no `--`, so
  `systemd-run` kept reading options where the payload began. Confirmed on
  systemd 260: with two `-p WorkingDirectory=` properties the later one
  wins, so an argv beginning `-p User=root` overrode the drill user the
  provider sets, and `--slice=` would have moved the payload out of the
  slice `Destroy` stops — past the mediated sandbox verbs, which
  SECURITY.md names as in scope.

  The prefix now ends in `--`, so every argv element is an argument of the
  command and never an option of the unit. Only this provider was
  affected: the k8s provider already terminates its `kubectl exec` args,
  and the docker CLI refuses option-shaped argv on its own. Pinned by a
  test that renders the remote command for an option-shaped argv, in both
  the plain and the environment-carrying branch; `docs/sandbox-bare-host.md`
  §6 states the requirement.

- **A symlink inside a backup source walked through the `put_file`
  allow-list.** The core's guard compared `filepath.Clean`ed strings, and
  Clean is purely lexical: with a symlink `link -> /etc` inside the drill's
  configured backup source, an adapter asking for `<source>/link/hostname`
  passed the check, and the provider — which opens the path afterwards —
  read the file outside the source. `..` traversal was refused correctly;
  only the symlink route worked. `docs/adapter-protocol.md` §4.2 has always
  stated the guarantee ("the core only permits source paths that belong to
  the drill's configured backup source"), and it did not hold.

  Containment is now decided by resolving the request inside an `os.Root`,
  so every symlink component is followed under the source directory and one
  that leads out is refused. Two consequences worth knowing: an absolute
  symlink inside the source is refused even when it points back inside —
  telling it from an escape needs the string comparison this replaces — and
  a path *beneath* the source that resolves to nothing is now
  `invalid_request` instead of reaching the provider and failing there. The
  configured source path itself is unchanged: it is the operator's own
  choice and may be a symlink. The guard stats rather than opens, so a
  named pipe in a backup tree cannot block a drill.

  One residual gap is documented rather than hidden (§4.2): the core
  resolves the path and the provider opens it again, so a process able to
  write inside the backup source could swap a component in between. Closing
  it means handing the open file to the provider instead of its path, which
  changes the sandbox interface and how the docker provider copies; it is
  not taken here. Nothing changes for adapters — same arguments, same
  value, same error codes — and the protocol version does not move.

## [0.21.0] - 2026-08-28

### Added

- **A Firebird adapter** (`adapters/firebird` 0.1.0), the twenty-first
  engine and the one the DB-Engines lens put next at rank 34 (ROADMAP.md,
  Phase 2). It restores a `gbak` transportable backup — one file
  (`firebird_gbak`) or the newest of a directory of them
  (`firebird_gbak_dir`) — and checks are ordinary SQL. Zero core changes,
  conformance 15/15, verified against Firebird 5.0.4 and 4.0.7.

  **The sandbox starts nothing.** `isql` against a plain file path uses
  Firebird's embedded engine, so a drill runs with no listener, no port
  and no credential — measured on the project's own image under
  `--network none`. It is the cheapest sandbox in the catalog: the sqlite
  and duckdb pattern with a real relational engine.

  **One measured hazard is the reason to read the adapter's README before
  pointing a drill at Firebird.** An `ON CONNECT` database trigger travels
  inside the backup and is restored with it. Measured end to end: a backup
  of three rows restores with exit 0 and all three present, and the *first
  ordinary connection* fires the trigger and deletes two, irreversibly.
  Every connection the adapter makes carries `-nodbtriggers`, the check
  runner included — suspended, never rewritten, so a check reading
  `RDB$TRIGGERS` still sees what the operator declared.

  **And one false green is closed.** A truncated backup and one corrupted
  mid-file both make `gbak` exit 1 while leaving behind a database that
  opens and answers queries holding every row. Anything judging by whether
  the restored database responds would call a broken backup proven, so the
  verdict is `gbak`'s exit code alone and the database file does not
  survive the failure that produced it. Two smaller measurements shape the
  same step: `gbak` writes everything to stdout and nothing to stderr, and
  it *prompts* on a damaged volume, so its stdin is closed rather than
  left to wait for an answer nobody is there to give.

  Identifiers follow the Oracle precedent: the core quotes them the
  standard way and Firebird honours that case-sensitively, so name tables
  as the dictionary stores them (`table: ORDERS`). `isql` has no delimiter
  setting, so a multi-column custom check returns its own column layout
  rather than tab-separated fields; single-value results — every
  generating built-in — are exact. The backup's own clock reaches
  `backup.created_at`, and because `gbak` stamps a wall clock with no
  offset, `source.params.backup_timezone` anchors it or the field stays
  null.

## [0.20.0] - 2026-08-27

### Added

- **An Apache Solr adapter** (`adapters/solr` 0.1.0), the twentieth engine
  and the one the DB-Engines lens put next (ROADMAP.md, Phase 2). It
  restores a Collections API backup — as a directory (`solr_backup`), the
  newest of a directory of them (`solr_backup_dir`), or a tar archive of
  one (`solr_backup_tar`) — into the official `solr:10` image, and checks
  are Solr query strings. Zero core changes, conformance 15/15.

  **The ROADMAP's premise did not survive contact with the image, and the
  entry has been corrected.** It expected standalone cores through the
  replication handler; `solr:10` starts in SolrCloud mode with an embedded
  ZooKeeper, so the working path is the Collections API. The two current
  lines do not even agree with each other: `solr:9.10` starts in `std`
  mode with no ZooKeeper, where that API answers HTTP 400. Only 10.x is
  listed under `verified`, and a drill against a standalone server is
  refused with that reason rather than left to puzzle over a 400.

  **One backup shape is refused outright, and it is the reason to read the
  adapter's README before pointing a drill at Solr.** A backup carries its
  collection's configset, so a collection using
  `DocExpirationUpdateProcessorFactory` brings the document deleter with
  it. Measured end to end: a backup taken while three documents were live
  restores with status 0 and holds nothing seconds later. The restore
  reports success and the collection empties itself — a green that proves
  nothing, or a count check that blames an intact backup. Nothing can be
  suspended without rewriting the operator's own configuration, which is
  what the data-lifecycle rule forbids, so the drill is refused — before a
  byte is transferred, for archives as well as directories, because the
  configset is a file in the artifact.

  Three smaller measurements shaped it. Solr serves under `--network none`
  in about two seconds, so the sandbox needs no idle command and the
  adapter starts nothing. A backup may only be read from inside
  `SOLR_HOME`, so the adapter asks the sandbox where that is rather than
  assuming — the lesson PostgreSQL 18 taught this catalog a day earlier.
  And Solr's CSV writer emits documents and nothing else, so a counting
  check answers with a header and no rows: the runner asks again for
  `numFound`, which makes `q=*:*&rows=0` answer a number and a query
  matching nothing answer `0` rather than nothing.

- **etcd 3.7 is verified** (`quay.io/coreos/etcd:v3.7.1`), the last
  addition from the 2026-08-27 engine-version sweep and the only one that
  needed no fix: the suite passed against it first time, and against 3.5
  and 3.6 unchanged. etcd publishes no end-of-life dates — its policy is
  relative, "the current version and previous release" — so the entry
  carries `null` and `versions_checked` dates the reading.

  Adding it made two measured claims in the adapter's README stale, and
  they are re-measured rather than reworded. Auto-compaction is off by
  default in all three listed versions, read from each server's own
  startup log. The lease flags, though, moved: 3.7 has dropped the
  `--experimental-enable-lease-checkpoint` pair exactly as 3.6 announced,
  and adds `FastLeaseKeepAlive` (BETA, on by default). Neither change
  pins a lease, so the adapter's client-side refresh is still the only
  mechanism available — but the README no longer says the checkpoint pair
  is all there is.

- **MongoDB 8.0 is verified** (`mongo:8.0`, supported by its vendor until
  2029-10-31), the third addition from the 2026-08-27 engine-version
  sweep and the one that closed the widest gap: 8.0 has been generally
  available since October 2024, and this repository listed 7.0 alone.
  The adapter needed no change — the 8.0 image ships the same tools 7.0
  does, and the whole suite passes against both.

  The oplog fixture needed one change, and it is a test-only one. It made
  the dump/write race deterministic with the `waitInFindBeforeMakingBatch`
  fail point, which MongoDB 8.0 does not register — the 8.0 server answers
  `waitInFindBeforeMakingBatch not found`, and reading each `mongod`
  binary's fail-point registrations confirms it is the one Find/Batch fail
  point 7.0 has and 8.0 does not. The fixture now uses
  `waitAfterCommandFinishesExecution`, which blocks until switched off the
  same way and is registered in both.

  `adapters/mongodb/README.md` gains what the sweep turned up beside it:
  **`mongod` 8.0 refuses to start on Linux kernels 6.19 and newer**
  (SERVER-121912), so a drill on a recent kernel host ends as
  `engine_not_ready` with no explanation available to the adapter — the
  engine writes its refusal to the container's own output, which the
  protocol gives an adapter no way to read, and there is nothing left to
  exec against once the engine has exited. Measured on kernel 7.1.9,
  where 7.0 starts and 8.0 does not. This is why the 8.0 entry was proven
  by CI rather than on a developer machine.

- **MySQL 9.7 LTS is verified** (`adapters/mysql` 0.13.0), the second
  addition from the 2026-08-27 engine-version sweep and the second one to
  find a bug rather than just a version. Oracle publishes no support end
  date this repository can cite, so the entry carries `null` — the
  platform page confirms 9.7 and 8.4 are the two current LTS lines, and
  the lifetime-support document is not fetchable.

- **PostgreSQL 18 is verified** (`adapters/postgres` 0.13.0), supported by
  its vendor until 2030-11-14. It is the first addition from the
  2026-08-27 engine-version sweep, and it did not go in quietly.

### Fixed

- **The mysql adapter could not restore a stored-plain dump on MySQL 9.**
  It fed the dump through the client's own `source` command, which worked
  from 0.1.0 and stops working at 9: the 9.7 client passes
  `source <file>` to the server as SQL, and the server answers
  `ERROR 1064 … near 'source /tmp/probavi-restore.sql'`. Measured against
  both — 8.4 accepts the old form and the new one, 9.7 only the new one.

  The dump is now redirected into the client on stdin, which is what the
  compressed path has always done; that is why only the stored-plain path
  was affected. A revert would pass every unit test and the 8.4 baseline
  and fail only in the version matrix, so the form is pinned by a test
  with the measurement written next to it.

- **The postgres adapter restored physical backups into a directory
  PostgreSQL 18 does not use.** The official image moved the cluster —
  `PGDATA` is `/var/lib/postgresql/data` through 17 and
  `/var/lib/postgresql/18/docker` in 18 (measured against both images) —
  and the adapter held the pre-18 path in a constant.

  What makes this worth the entry is the shape of the failure rather than
  its size. It does not announce itself: `pgbackrest` restores into
  whatever `pg1-path` names, the server then starts on a directory the
  backup never touched, and the drill reports a green. A restore
  verification tool that returns a false green is worse than one that
  crashes, and this is the only such path the suite has caught.

  The adapter now asks the sandbox — `$PGDATA` where the image sets it,
  the pre-18 path where it does not — and refuses anything that is not a
  plain absolute path rather than pasting it into a shell. It also creates
  the directory, which on 18 does not exist in an idle container. The same
  assumption was in the integration fixture, where it surfaced as
  `chown: cannot access '/var/lib/postgresql/data'` and is what led to the
  adapter bug behind it.

- **Two engine versions had outlived their vendors' support, and nothing
  noticed.** `docs/engine-versions.md` §1 says a version past end-of-life
  must not be listed, and until now the only thing enforcing it was a
  human remembering to look. A sweep of all nineteen engines against their
  vendors' own pages on 2026-08-27 found Prometheus 3.5, whose LTS year
  ended 2026-07-31 — and which was the baseline every pull request
  restored from — and VictoriaMetrics 1.120, which is neither the current
  release nor one of the two supported LTS lines. Both are removed and the
  Prometheus baseline moves to 3.13, supported until 2027-07-31.

  The rule now has a mechanism. Each `verified` entry carries
  `supported_until`, and `TestNoVerifiedVersionIsPastItsSupport` fails the
  build the day a window closes — on a date rather than on a commit, which
  is how a claim like this goes stale in the first place. The next one to
  fire is PostgreSQL 14 on 2026-11-12.

  Only dates a **vendor publishes** are recorded. Eighteen of the
  forty-nine entries have one; the rest carry `null` because their vendors
  state a relative policy ("the last three minor releases") or, for
  SQLite, the opposite of an end date — and the new `versions_checked`
  field dates the reading, so a null says "the vendor publishes none"
  rather than "nobody looked". The distinction is not academic: an
  aggregator reported Redis 7.2 as unmaintained while Redis's own table
  gives it until 2029-12-01, and a sweep trusting the aggregator would
  have withdrawn a true claim. Both fields are manifest-local — a third
  party's support calendar is a fact about their product, not a capability
  of this one — so `docs/capabilities.json` changes only by the two
  removed entries.

- **Thirteen adapter manifests carried an engine id where a display name
  belongs.** `engine_name` is documented as the engine's display name and
  reaches `docs/capabilities.json` as `engine.name`, but `cassandra`,
  `duckdb`, `elasticsearch`, `influxdb`, `neo4j`, `opensearch`, `oracle`,
  `prometheus`, `redis`, `sqlite`, `valkey` and `victoriametrics` all
  repeated the probe's lowercase id — each one written by copying the
  manifest next to it. The values are corrected, and a build failure now
  refuses a manifest whose `engine_name` equals the id its own probe
  declares. `etcd` is the single exception, stated in code with its
  reason: the project spells its own name in lowercase, so capitalising it
  would be the same error in the other direction. The comparison is
  byte-for-byte, because a display name that differs from the id only in
  capitalisation — `PostgreSQL` against `postgresql` — is a correct
  display name and not a copied id.

  This is not a contract change and needs no new manifest version: the
  field's meaning is unchanged, thirteen of its values were wrong. Nothing
  in this repository rendered them, and the core README's engine table is
  untouched because it reads `adapters[].name`.

- **Two documents said an evidence record names an `engine`.** It does
  not, and never has: a record identifies what performed a restore by
  `adapter.name` — the adapter's id, `mariadb` or `mysql` — and carries no
  engine field at all (`docs/evidence-schema.md` §3). The claim appeared
  in the README's engine-table caption and twice in
  `adapters/mariadb/README.md`, in each case making the right point about
  a real distinction under a field name that does not exist. Corrected to
  `adapter.name`. The changelog entries that first used the shorthand are
  left as they were written; history is not rewritten to look better.

- **The release notes deleted the file names they were quoting.** The
  workflow escaped a backtick inside a double-quoted `echo` as `` \\` ``
  rather than `` \` ``, so the shell read a literal backslash followed by
  an *unescaped* backtick and opened a command substitution — swallowing
  everything up to the next one. The published 0.18.0 notes therefore read
  "\\, \\ and \\ for amd64 and arm64" where `.deb`, `.rpm` and `.apk`
  belong, and "\\ (Arch) and \\ (Gentoo)" instead of `PKGBUILD` and the
  ebuild — the words a reader of that section is there for. The 0.19.0 run
  logged it plainly as `.deb\: command not found`. Ten escapes across
  two lines are corrected, and a gate in `internal/docs` fails on the
  sequence, because this is a defect nothing in the repository could see:
  the notes are assembled on a runner and read on the releases page, and
  neither is a place a test was looking.

## [0.19.0] - 2026-08-26

### Added

- **A Neo4j adapter** (`adapters/neo4j` 0.1.0), the nineteenth engine and
  the next by rank in the DB-Engines lens this catalog is worked through
  (ROADMAP.md, Phase 2). It restores one
  `neo4j-admin database dump` archive (`neo4j_dump`) or the newest of a
  directory of them (`neo4j_dump_dir`) into the official
  `neo4j:5.26-community` image, and checks are Cypher through
  `cypher-shell`. The sandbox idles under `command: sleep infinity` and
  the adapter starts the engine itself, because a dump loads only into a
  database no server has mounted ("The database is in use. Stop database
  'neo4j' and try again.") and the initial password only takes effect
  before the first start — both measured. Three more measurements shaped
  it. (1) Neo4j will not boot in a host that cannot resolve its own name,
  which is precisely a `--network none` container: the JVM dies with
  "Configuration is invalid. See log for more info." and writes nothing to
  any log, and `server.default_advertised_address=localhost` does not help.
  The adapter adds `127.0.0.1 <hostname>` to the sandbox's `/etc/hosts`
  only when the name does not already resolve, so zero ingress survives
  intact and a bare host is never touched. (2) A dump loaded under a name
  Community Edition cannot mount lands on disk and is silently never
  served: the load reports success, the server starts, `SHOW DATABASES`
  never lists it, and every check then runs against the empty default
  database. The adapter therefore refuses to call a restore successful
  until the engine itself reports the restored database `online`, and the
  refusal names what the server does serve; a database that is mounted but
  stopped fails the same way, while only states a database leaves on its
  own are waited out. (3) `cypher-shell` has no undecorated mode — even
  `--format plain` prints a header, quotes strings and joins columns with
  `", "` — so the declared `sql_runner` absorbs the dialect, dropping the
  header and splitting rows outside the quoting, and runs checks with
  `--access-mode read`: a check may read what the drill restored and may
  not change it. Neo4j Community is the rare engine with no data lifecycle
  to suspend — no TTL, no expiry, no scheduled deletion — so the
  integration suite guards that instead, failing the day the image grows a
  setting or a plugin that could take rows away mid-drill. `created_at` is
  always null: the engine's own reader for the artifact reports the
  database, the format and the file and byte counts, and no timestamp, and
  a config declaring `backup_timezone` is refused rather than ignored.
  Only the 5.26 LTS line is listed as verified — Neo4j supports exactly
  one calendar release at a time, so naming one would be a claim with a
  shelf life of weeks. Zero core changes, conformance 15/15.

- **`probavi push`: an evidence log can leave the host that wrote it over
  one outbound HTTPS request** (protocol `probavi-evidence-push/1`, spec
  `docs/evidence-push.md`). The two usual answers to "get the log
  somewhere else" — a filesystem both sides can reach, or an object store
  with credentials on every host — are exactly what a machine behind NAT,
  in a DMZ, at another site, or in an organisation that will not run a
  shared filesystem does not have; one outbound request is what it does
  have. Evidence that cannot leave the machine that produced it is
  evidence nobody outside that machine can check, so moving it is
  something the core does freely, for anyone, on the reasoning that keeps
  `evidence verify` here. The command sends **the whole file, unchanged**,
  as `application/x-ndjson` with `Content-Length`, POSTed to
  `<--to>/<--path>` — the path defaults to the log's base name and is
  stable across runs, because a receiver handed a new path per push
  accumulates copies instead of a history. Authentication is a bearer
  token read from `PROBAVI_PUSH_TOKEN` (`--token-env` names another
  variable), and `--secret-env` adds the same `X-Probavi-Signature-256`
  HMAC a notification carries, so a receiver already verifying webhooks
  verifies pushes with the code it has. Sending everything every time is
  what removes the state: no cursor file, no "last pushed" marker, and
  whatever an earlier push missed the next one repairs — at 1–2 KB per
  record, a daily drill for a year is under a megabyte. A push is a copy:
  the log is opened read-only, is never modified or deleted, and no flag
  offers otherwise. Delivery follows the notification rules unchanged
  (three attempts, 10 s each, 1 s/2 s backoff, redirects never followed,
  2xx is success), with a test pinning those constants to
  `internal/notify`'s so two things the docs call identical cannot drift
  apart; a refusal that names a reason — out of licence, log too large,
  path not accepted — is printed as it arrives, bounded and stripped of
  control characters, because the receiver is untrusted and that line is
  what an operator reads in a cron job's mail. Exit codes keep the
  established shape: 0 accepted, 2 delivery failure, 3 usage,
  configuration or I/O error — a delivery failure is deliberately distinct
  from anything a drill reports, and the recommended arrangement is a
  timer of its own. Sending without a token requires
  `--allow-unauthenticated`, spelled out in full: were the token merely
  optional, one mistyped variable name would be enough to send evidence
  unauthenticated to a public address. No receiver is defined, endorsed,
  or required, and there is no default destination; the bytes on the wire
  are the log, so whoever receives it runs the same verification anyone
  else would, against a public key the receiver never holds.

- **`adapters[].since` in the capabilities manifest**, and a README engine
  table generated from it. The README's Status section named every engine,
  its source kinds and its release state inside one prose sentence — the
  last public claim in this repository that was written by hand rather
  than generated, which is the drift `docs/capabilities.json` exists to
  prevent. It is now one row per adapter, written into a marked block by
  `go generate ./...` and covered by the CI gate that already fails on a
  dirty tree after generation. The table is generated **from the manifest**
  rather than from the code, so this repository's own README is a consumer
  of that file on the same terms as any other: it cannot name an engine, a
  version, a release or a source kind the manifest does not carry.

  Three columns already existed. The fourth is new: `since` is the release
  an adapter first shipped in, or `null` while it has not been released.
  This is an added field within `probavi-capabilities/1`, not a new
  version — `docs/capabilities.md` §2 permits additions — and consumers
  that ignore it are unaffected. It dates the **adapter**, never the
  engine: MariaDB reads 0.7.0, the release from which a MariaDB drill
  records `engine: mariadb`, and the earlier `mysqldump` coverage through
  the mysql adapter is recorded in `adapters/mariadb/README.md`. Every
  value is held to `CHANGELOG.md` by a gate in `internal/docs`: a release
  that never happened, a release whose entry does not mention the adapter,
  a release later than the one the adapter first appeared in, and a `null`
  that a release has left behind are each a build failure. The last of
  those is the point — the release that turns `[Unreleased]` into a
  version fails until the field is filled in, so an adapter cannot quietly
  ship without a date.

  A rank column was considered and dropped rather than shipped
  unverifiably: DB-Engines rank values, read 2026-08-26, carry a copyright
  notice and no statement permitting republication. The fourth column is
  the source kinds instead — the values `source.kind` takes in a drill
  config, which is what that table is read for.

### Fixed

- **The docker provider's orphan-sweep integration test assumed it was the
  only sweeper on the machine.** It planted a dead-owner container labelled
  with this host's id and asserted that its own `SweepOrphans` removed it —
  but a sweep is host-scoped, not process-scoped, every probavi process on
  one machine derives the same host id from the hostname, and every drill
  sweeps at startup. The drills `cmd/probavi`'s integration tests run
  against the same daemon therefore reap the planted orphan whenever the
  two packages overlap, leaving the test's own sweep with nothing to find
  (`sweep did not remove the orphan … (removed: [])`). It turned red on
  main while the identical tree had passed twice on its branch. Reproduced
  locally by running the test beside a loop that sweeps with the machine's
  real host id — same failure, every time — and fixed by scoping the test
  to a host id nothing else can derive, which keeps every assertion it
  makes; three consecutive runs pass with that loop still hammering the
  daemon. The product behaviour is untouched and was never wrong: an
  orphan belongs to whoever finds it.

## [0.18.0] - 2026-08-22

### Added

- **An Oracle Database adapter** (`adapters/oracle` 0.1.0), the
  eighteenth engine and the top of the DB-Engines ranking. It imports
  one Data Pump dump file (`oracle_datapump`, the output of an `expdp`
  schema, table or tablespace export) into the pluggable database of the
  official `container-registry.oracle.com/database/free` image, which
  pulls anonymously and idles under `command: sleep infinity`; the
  adapter starts the image's prebuilt instance itself from a parameter
  file that references the spfile and never rewrites it. Three measured
  facts shaped it. (1) The instance refuses a loopback-only host at its
  IPC layer (`ORA-00600 [ksipc: no private ips avail for use]`, unchanged
  by any parameter), so this is the first adapter that cannot run under
  the docker provider's `--network none`: the sandbox joins an internal
  Docker network, and zero ingress is restored on the other side — the
  listener is never started and the dispatchers are off, so no TCP
  socket listens at all (measured, and read back by the integration
  suite after every restore). (2) A `DBMS_SCHEDULER` job travels in a
  dump enabled and runs the moment it lands: a purge job deleted every
  imported row before the first read while `impdp` reported five rows
  imported and success (measured) — the data-lifecycle rule of issue
  #166 in its purest form. The pins are `job_queue_processes=0` and
  `aq_tm_processes=0` at launch, read back through the engine; the job
  stays `ENABLED` with zero runs, suspended and never rewritten, proven
  from both sides by an integration test with an unpinned control
  instance. (3) A dump damaged mid-file passes the header check and hangs
  the import client forever on a job whose state reads `UNDEFINED`
  (measured, over ten minutes), so the import runs under a watchdog that
  polls `DBA_DATAPUMP_JOBS` and turns the hang into `source_corrupt`.
  The dump's header is read through the engine's own
  `DBMS_DATAPUMP.GET_DUMPFILE_INFO` — file type, writing version,
  encryption flags, the export's wall clock (no zone, so
  `source.params.backup_timezone` applies) — never by parsing the bytes
  on the host; `impdp`'s exit codes are the verdict, and an import that
  completed with errors is `restore_failed`, never green. The check
  runner is SQL*Plus over the bequeath adapter in the restored pluggable
  database, CSV markup with a tab delimiter, the session's NLS formats
  set so the core's `freshness` parses, `NLS_LANG` set so non-ASCII data
  survives; the core's generating built-in checks apply (identifiers
  named as the dictionary stores them). Verified against
  `database/free:23.26.3.0`; the `-lite` variant is refused because it
  cannot run Data Pump (measured). The memory floor is 3 GiB (at 2 GiB
  the instance mounts and is killed while opening), and the image is
  10 GB on disk. Zero core changes; conformance 15/15. RMAN backups,
  full-database dumps with remapping, multi-file dump sets and encrypted
  dumps are listed under the README's "deliberately not here".

### Fixed

- **The engine-version matrix enforced a limit no file declared.** Its
  restore jobs state `timeout-minutes: 30`, but `go test` stops a package
  at its own default of ten minutes, so the declared clock never applied.
  The Oracle suite, which pulls a 10 GB image before its first container
  starts, ran 574 s on one hosted runner and was killed mid-test on the
  next. The jobs now pass an explicit 25-minute `-timeout`, leaving the
  workflow's own limit as the only gate.

## [0.17.0] - 2026-08-21

### Added

- **An Elasticsearch adapter** (`adapters/elasticsearch` 0.1.0), the
  seventeenth engine. It restores fs snapshot repositories as a
  directory (`elasticsearch_repo`) or a zip archive
  (`elasticsearch_repo_zip`) — zip rather than tar because the official
  9.x image is UBI-based and ships no tar, gzip, python3 or jq at all
  (measured; `unzip` it has, on both lines). The newest snapshot by its
  own claimed instant is restored with `*` — regular indices and data
  streams with their `.ds-` backing indices, the cluster state left in
  the artifact — and the verdict is read from the shard counts and the
  cluster health, never the HTTP status: damaged blobs return 200 with
  every shard failed (measured), and a directory that is no repository
  registers silently and lists nothing, which is why the repository's
  own `index-N` is read host-side first. The data-lifecycle rule from
  #166 was designed in before the first line of code, and the engine
  needed it twice over: a restored index keeps its `index.lifecycle.name`
  while a fresh node ships 47 built-in ILM policies for it to name, and a
  data stream's retention travels inside its own metadata — measured
  with polling accelerated, a backup older than its retention lost a
  generation eight seconds after a restore that reported 4/4 shards
  successful. ILM is stopped through its own switch and verified
  STOPPED; the data stream lifecycle has no switch, so its poll interval
  is pinned to a hundred years as a launch setting and read back.
  Suspended, never rewritten: the retention still reads `1d` in the
  drill, and an integration test proves the pin from both sides against
  an unpinned control node. Two more engine facts shaped the adapter.
  Under `--network none` the 8.x line dies at startup resolving its own
  hostname where 9.x tolerates it, and the image cannot edit `/etc/hosts`
  as uid 1000 — so the JDK is pointed at a hosts file of the adapter's
  own. And the writing version is an integer index version (8537000,
  9111000), not a release string, so the pairing pre-check compares the
  integers the repository and `_nodes` state. A bonus: the dialect takes
  SQL-standard quoted identifiers and answers `max()` of a date as RFC
  3339, so the core's generating built-in checks apply — the first
  non-relational engine in the catalog where they do. Zero core changes,
  conformance 15/15, verified against Elasticsearch 8.19.20 and 9.5.2.

### Fixed

- **An OpenSearch drill no longer judges a sound restore by one instant**
  (`adapters/opensearch` 0.2.0). The health gate read `_cluster/health`
  once, right after the restore call returned — and that call returns
  when its own bookkeeping completes, while the shards' started events
  land asynchronously after it. On a slower host the gap is wide enough
  to read, and a primary still initializing from a snapshot is reported
  *yellow*, not red, so the gate refused a restore that was seconds from
  green. The sibling Elasticsearch adapter, which shares this code
  path's lineage, hit exactly that on a hosted runner before it shipped;
  this adapter had only the timing to thank. The gate now waits through
  the engine's own primitive, `wait_for_status=green` with a bounded
  timeout, and reads the verdict from the body: a wait that expires
  answers HTTP 408 with the current status (measured on 2.19), so that
  curl runs without `-f` — with it the body would be discarded and the
  gate would fall silent exactly when it matters.

- **Custom checks work again on the Prometheus and VictoriaMetrics
  adapters** (`adapters/prometheus` 0.4.0, `adapters/victoriametrics`
  0.2.0). Both declared `promtool query instant` as their check runner,
  and promtool prints an annotated sample — `{} => 45886 @[1787113801]` —
  while the core compares a check's `expect` against the runner's whole
  trimmed output. No custom check could pass, and none could be written
  that ever would: the line ends with an evaluation instant that changes
  with every backup. §6.1 of the adapter protocol requires a runner to
  print result rows "with no decoration", so this was an adapter defect
  rather than a missing protocol affordance. The runners now print the
  sample value alone, one line per series, reading a scalar and a vector
  sample the same way and unmoved by a label value containing the
  separator; output of any other shape fails the check loudly instead of
  reaching the core as if it were a value. Both READMEs' check examples
  now run as written.

- **An etcd drill no longer lets the backup's leases expire under it**
  (`adapters/etcd` 0.2.0). A key attached to a lease exists only while
  somebody renews it, and on restore the lessor re-arms every lease with
  its full time to live — so the countdown starts again when the sandbox
  starts and runs out *during* the drill. Measured on both verified
  versions: 100 keys attached to a twenty-second lease were gone
  twenty-seven seconds after a restore that reported success, while the
  plain keys beside them were untouched. The drill now refreshes the
  snapshot's leases for as long as the sandbox lives, leaving their
  declared time to live exactly as the backup recorded it. Auto-compaction,
  the mechanism this engine was surveyed for, turned out not to be the
  problem: it is off by default in both versions and removes superseded
  revisions rather than live keys. Ninth engine of the class opened by the
  Prometheus report in 0.16.0.

- **A MySQL or MariaDB drill no longer runs the backup's own scheduled
  jobs** (`adapters/mysql` 0.12.0, `adapters/mariadb` 0.3.0). A dump taken
  with `--events` carries the operator's `CREATE EVENT` statements, and a
  purge event deletes rows in the drill exactly as it does in production:
  measured, an artifact of ten rows and one such event held two rows five
  seconds after the restore, the event arriving `ENABLED`. Whether it runs
  is a default the two families disagree about — `mysql:8.4` and Percona
  ship `event_scheduler=ON`, MariaDB ships it off, and MySQL turned it on
  in 8.0 after years of the opposite — so the drill now pins it rather
  than trusting the answer: `SET GLOBAL event_scheduler = OFF` before a
  logical restore, a startup flag for the physical kind where a statement
  would race the scheduler, and a refusal if the engine will not comply. A
  server started with `--event-scheduler=DISABLED` is left alone. The
  events keep the definitions and status the backup recorded, so checks
  reading `information_schema.events` still see the operator's own
  schedule. Eighth engine of the class opened by the Prometheus report in
  0.16.0.

- **A Redis or Valkey drill no longer reports a successful restore of an
  empty server** (`adapters/redis` 0.4.0, `adapters/valkey` 0.3.0). Both
  engines store an absolute instant with every expiring key, so a backup
  drilled after those instants serves none of them — measured on all nine
  verified images, an artifact of 100 permanent and 100 expiring keys
  served 100 either way: dropped as the RDB is read (the engine reports
  `rdb_last_load_keys_expired`), or removed by the ordinary expiry cycle
  seconds after an append-only load, where the counters report nothing at
  all. Neither adapter ran a key census, so nothing said so. There is no
  setting to suspend it, and the one shape that skips the discard — a
  replica — is worse: it reports `DBSIZE 200` while every read misses.
  The drill now reads the engine's own account of the load and fails when
  the artifact carried keys and the restored server serves none. Seventh
  engine of the class opened by the Prometheus report in 0.16.0.

- **A Cassandra drill no longer reports a table proven when it reads
  nothing** (`adapters/cassandra` 0.2.0). Cassandra filters TTL'd cells at
  read time, so a snapshot drilled after its own time-to-live serves less
  than it holds: measured on the baseline image, a table with
  `default_time_to_live = 60` went from 100 rows in the snapshot to 0 in
  the drill, and one whose rows were half written `USING TTL 60` to 50 —
  while `sstabledump` shows the artifact itself intact, every partition
  present and marked expired. Unlike the four engines before it, this one
  offers no policy to suspend: of the 358 `cassandra.*` system properties
  the jar names, none makes a read return expired data. So the
  post-restore probe, which used to accept an empty answer, now fails the
  drill when the artifact's own sstables declare a time-to-live — a table
  nobody ever wrote (no sstable) and a table whose rows were all deleted
  (`TTL max: 0`) are both still accepted, measured. Fifth engine of the
  class opened by the Prometheus report in 0.16.0.

- **InfluxDB drills no longer let the sandbox enforce the backup's own
  retention** (`adapters/influxdb` 0.2.0). `influx restore` restores a
  bucket's retention period along with its data, and the restored server
  then applies it to what it has just been handed. Measured on the
  baseline image: a one-hour bucket holding seven points spread over three
  hours kept three of them one retention check after the restore, while a
  control bucket with infinite retention was untouched — and the adapter's
  bucket census saw all five buckets throughout, because a bucket that
  lost every point it had is still a bucket. The enforcer runs on a
  thirty-minute ticker by default, so whether a drill saw the loss
  depended on how long it took. The sandbox instance now starts with
  `--storage-retention-check-interval` set past any drill's life; the
  buckets' declared retention is unchanged, so checks reading it still see
  the operator's own policy. Fourth engine of the class opened by the
  Prometheus report in 0.16.0.

- **ClickHouse drills no longer let the sandbox expire the artifact they
  are proving** (`adapters/clickhouse` 0.2.0). A `TTL` clause states what
  a running server should keep; a backup that spent a night in storage
  holds rows that were inside their TTL when it was taken and are past it
  by the drill, and the restored server deletes them exactly as production
  would. Measured on both verified images: a table whose rows had all
  expired went from 60 rows to 0, one where some had from 200 to 146, a
  `TTL … GROUP BY` rollup from 60 to 10, and a column TTL blanked its
  payload while leaving the row count untouched — the quiet case a census
  would not catch. `RESTORE ALL` reported success for every one of them.
  The restore now runs in two passes with `SYSTEM STOP TTL MERGES`
  between them, because the lock only covers tables that already exist and
  the restore is what creates them; a sandbox that refuses the statement
  fails the drill instead of recording a database that deleted part of
  itself. Third engine of the class opened by the Prometheus report in
  0.16.0.

## [0.16.0] - 2026-08-18

One field report set the whole cycle's direction. A Prometheus drill
refused a healthy backup, and the cause turned out not to be the census
that refused it but the sandbox behind it: the restored server was
applying its own fifteen-day retention to data it had just been handed.
The fix is small. The question it raised is not — *which other engines
quietly enforce a policy about what a running server should keep, on an
artifact a drill is supposed to prove?* — and this release is the first
two answers, both yes. MongoDB deletes expired documents about a minute
after the sandbox starts, so what a drill proved depended on how long the
restore took. TimescaleDB is worse: a restored retention policy runs in
the same second the restore frame closes, deterministically, taking half
the rows with it. Both are now held back, and both refuse the drill
rather than record a database that deleted part of itself.

The cycle's new engine arrived with that lesson already applied.
VictoriaMetrics keeps one month by default, and the adapter pins retention
off before its first release rather than after a bug report — one of four
fences that came out of measurement, the sharpest being that a copy of a
live storage directory starts and serves every sample in a quiet moment,
which is exactly why it must be refused by name.

### Added

- **A VictoriaMetrics adapter** (`adapters/victoriametrics` 0.1.0), the
  sixteenth engine. It restores `vmbackup` outputs in three forms: one
  backup directory (`victoriametrics_backup`), a tar archive of one
  (`victoriametrics_backup_tar`, plain or gzip), or the newest of a
  directory of them (`victoriametrics_backup_dir`, ranked by the instant
  each backup's own metadata states rather than by file times a copy
  would reset). Four measured fences carry it. A copy of a live
  `-storageDataPath` is refused by name — it carries the server's lock
  and scratch directories, and it is the dangerous artifact precisely
  because it starts and serves every sample in a quiet moment. A backup
  without the `backup_complete.ignore` marker vmbackup writes last is
  refused, without reaching for the `-skipBackupCompleteCheck` flag the
  tool itself offers. A part named in a partition's `parts.json` but
  absent from the artifact is refused host-side, before a byte is
  transferred, with the engine's own startup check as the backstop for an
  archive the host could only walk for markers. And the restored server's
  own series count refuses a well-formed zero, because `vmrestore`
  restores a truncated backup silently (measured). The sandbox pins
  `-retentionPeriod=100y`: the engine keeps one month by default, so a
  restored 90-day history would otherwise serve 48 of its 89 samples with
  nothing reporting the loss — the survey in #166 applied to a new engine
  before its first line of code. Checks are MetricsQL through `promtool`
  as a query client, travelling as one argv element, because a
  form-encoded query decodes `.+` as `. ` and answers zero on a populated
  server (measured). A drill needs the server, `vmrestore` and a client in
  one image and VictoriaMetrics ships them apart, so the README documents
  a four-line wrapper that also ties their versions together. Zero core
  changes, conformance 16/16, verified against VictoriaMetrics 1.150 and
  1.120.

### Fixed

- **A Prometheus drill no longer inherits the server's default
  retention** (`adapters/prometheus` 0.3.0, #165). Started without
  retention flags, the sandbox server applies its 15-day default when the
  TSDB opens and *deletes* every block lying wholly outside that window
  from the restored copy — so a snapshot covering more than 15 days, the
  ordinary shape of a monitoring history kept for compliance, failed the
  block census as a partial restore; and had the census not caught it,
  every check would have read less than the backup holds. The drill now
  starts the server with retention pinned off in both dimensions
  (`--storage.tsdb.retention.time=100y --storage.tsdb.retention.size=0`),
  the right trade for a disposable sandbox: retention states what a
  running server should keep, while a drill proves what the backup
  holds — and the operator's real policy is already expressed in which
  blocks the snapshot contains. Measured on both verified versions, where
  the trigger turned out to be the snapshot's own span rather than its
  age: a snapshot taken a minute ago loses blocks if it covers more than
  the window, while a year-old one covering two days does not.

- **A MongoDB drill no longer lets the sandbox expire the artifact**
  (`adapters/mongodb` 0.5.0, #166). MongoDB deletes documents past a TTL
  index's expiry from a background thread whose first pass lands about a
  minute after mongod starts, so a backup restored later than its own TTL
  window — an hour-long session expiry in yesterday's archive, a
  ninety-day audit collection in one older than that — arrived intact and
  emptied itself mid-drill while `mongorestore` reported every document
  restored successfully. Measured on the verified image: 500 of 500
  expired documents gone in a single pass, a collection without a TTL
  index untouched, and this adapter runs no document census, so nothing
  would have reported the loss. Worse than the loss was what it depended
  on: the pass fires on the server's clock, not the drill's, so a small
  backup that finished inside the first minute saw its data and a
  production-sized one did not. The adapter now disables the monitor
  before the restore, and refuses the drill with `invalid_request` if the
  engine will not let it — a record whose content depends on how long a
  restore took is not evidence. First verdict of the survey in #166.


- **A TimescaleDB drill no longer lets the restored database trim itself**
  (`adapters/postgres` 0.12.0, #166). `timescaledb_post_restore()` does
  not merely release the background workers: a restored retention policy
  runs in the same second it returns, because `bgw_job_stat` is absent
  from the dump and a job with no `next_start` is due immediately.
  Measured on a hypertable holding 200 days under a 90-day policy: 15 of
  29 chunks and 52% of the rows gone before the frame closed, with the
  restore reported successful — deterministic, not a race. The framed
  kinds now park every job in the restored catalog
  (`next_start => 'infinity'`) inside the window the frame already owns,
  and fail the restore if they cannot. The lever is `next_start` rather
  than the job's `scheduled` flag on purpose: the dump carries
  `scheduled` but not the statistics row, so the pin fills a field the
  restore left empty and overwrites nothing the backup held — checks
  reading `timescaledb_information.jobs` still see the policies the
  backup carried, they simply never run. Second verdict of the survey in
  #166.

## [0.15.0] - 2026-08-17

The standing cadence holds — InfluxDB, the fifteenth engine — but this
cycle's character is consolidation: three adapters gained the halves
their first releases deliberately deferred. Redis and Valkey now restore
the append-only directory beside the RDB snapshot, each with the
manifest as its completeness contract, and the postgres adapter frames
TimescaleDB restores with the procedure the extension mandates, earning
a variant image of its own. The cycle's one field report is fixed with
them: a Prometheus snapshot taken during a compaction window is a
healthy backup, and the block census now applies the server's own
exclusion rule instead of counting directories.

### Added

- **An InfluxDB adapter** (`adapters/influxdb` 0.1.0), the fifteenth
  engine. It restores InfluxDB 2.x `influx backup` outputs in three
  forms: one tar archive (`influx_backup_tar`, plain or gzip), one
  backup directory (`influx_backup` — a reused target directory
  restores its newest set by the stems the backups named themselves),
  or a directory of them (`influx_backup_dir`). The manifest is the
  contract: a partial copy is refused by the member it lost before a
  byte reaches the sandbox, and after `influx restore` the bucket
  census compares the restored organization's own listing against the
  manifest's — a partial restore is never green. No credential from
  the backup is ever needed (measured): the sandbox instance is
  initialized with documented public constants and a plain restore
  creates the backup's organizations itself; `--full` is deliberately
  not used, so the drill never locks itself out behind the backup's
  tokens. The 1.x portable format is refused by name as the migration
  it is — host-side, from a recovered manifest, and on the engine side
  alike — the ROADMAP mandate for this engine. Zero core changes,
  conformance 15/15, verified against InfluxDB 2.7.12, 2.8.0, and
  2.9.1.

- **TimescaleDB source kinds on the postgres adapter**
  (`adapters/postgres` 0.11.0, new kinds `timescaledb_dump` and
  `timescaledb_dump_dir`, verified against
  `timescale/timescaledb:2.29.1-pg17`): the restore is framed with the
  extension's mandated `timescaledb_pre_restore()`/
  `timescaledb_post_restore()` procedure, and every framing second is
  part of the measured restore. The frame is not ceremony — measured: a
  production-shaped dump (compressed chunks, continuous aggregate,
  retention policy) restored unframed aborts partway with "could not
  find hypertable", while a trivial one happens to work, so the
  outcome depends on the backup's shape. Both directions are fenced:
  the plain logical kinds now refuse a TimescaleDB dump by name on
  positive evidence (the archive's own table of contents, or the
  extension statement in a script's bounded head), pointing at the
  framed kind — the gzip-compressed archive form stays unfenced,
  deliberately, since it offers no exact probe and fails loudly either
  way — and the framed kind on an image without the extension names
  the image as the fix. The variant matrix job runs the whole logical
  suite on the timescale image plus a hypertable drill that proves
  compressed chunks, the continuous aggregate, and the retention
  policy all survive.

- **Valkey append-only restores** (`adapters/valkey` 0.2.0, new source
  kind `valkey_aof`), the mirror of the redis half below: a copy of the
  append-only directory Valkey kept from Redis 7 — manifest, base,
  incremental segments — replayed in full, with the same
  manifest-completeness gate and the derived `--appendfilename` that
  stops an unmatched name from silently starting an empty set. The
  in-sandbox integrity gate is member-by-member — the base through
  `valkey-check-rdb`, each incremental segment through
  `valkey-check-aof` — because the tool's manifest mode misreads the
  `VALKEY`-magic base a 9.x rewrite writes as a RESP base and rejects
  the healthy set the server itself produced (measured); a gate
  stricter than the engine would fail restorable backups. The base
  RDB's header feeds the valkey version pre-check and the Redis-dialect
  fence — a Redis-saved base, or one carrying the post-fork format
  floor, is refused toward the redis adapter, both header layouts read
  (`REDIS` through 8.x, `VALKEY` from 9.0). `backup.created_at` stays
  deliberately null. Integration-proven on real servers: a rewritten
  base plus a post-rewrite tail both replay.

- **Redis append-only restores** (`adapters/redis` 0.3.0, new source
  kind `redis_aof`): a copy of the Redis 7+ append-only directory —
  manifest, base, incremental segments — is replayed in full. The
  manifest is the completeness gate this artifact needs most: a copy
  taken mid-rewrite loses members, and a manifest naming a file the
  backup does not hold is refused as an incomplete copy before a byte
  reaches the sandbox. In the sandbox `redis-check-aof` vets the whole
  set, and the server reads the staged manifest by its own derived
  `--appendfilename` — an unmatched name would silently start an empty
  set, exactly the false green a drill must not produce. The base RDB's
  header feeds the existing version pre-check and Valkey dialect fence;
  `backup.created_at` stays deliberately null (the base's ctime dates
  the last rewrite, not the backup). The integration suite proves a
  rewritten base plus a post-rewrite tail both replay, measured against
  real servers.

### Fixed

- **The Prometheus block census no longer refuses compaction-window
  snapshots** (`adapters/prometheus` 0.2.0, #155). A snapshot taken
  while compaction sources still sat on disk legitimately holds both a
  compacted block and the parents it replaced; the server skips a block
  named in another present block's `compaction.parents` — deduplication,
  not a failed load (measured). The census now expects present blocks
  minus present-and-superseded ones, mirroring the server's own rule, so
  a healthy compaction-window snapshot passes while a block that truly
  failed to load still refuses the drill. Parent lists are read
  tolerantly (objects or bare ULID strings), metadata claiming every
  block supersedes another is refused as damage, and the count of
  skipped sources is logged with each drill.

## [0.14.0] - 2026-08-16

The standing cadence holds: exactly one new engine in this cycle —
OpenSearch, the fourteenth — the first built on the sysctl decision's
measured no-privilege design, with the census and shard-gate fences an
engine forgiving in both directions demanded. The verified matrix also
gains its first two variant images, pgvector and Percona Server, each
earning its listing by exercising exactly what makes it a variant.

### Added

- **An OpenSearch adapter** (`adapters/opensearch` 0.1.0), the
  fourteenth engine — the first shipped on the sysctl decision's
  measured design, and the proof the dilemma was dissolved rather than
  postponed. It restores `fs` snapshot repositories in two forms: one
  repository directory (`opensearch_repo`, the `location` of a
  registered `fs` repository) or one tar archive of it
  (`opensearch_repo_tar`, plain or gzip, the repository at the root or
  under one wrapping directory). A repository holds every snapshot ever
  taken into it, so the drill restores the one whose own metadata
  claims the newest instant (`end_time_in_millis` — also `created_at`,
  epoch-exact), refuses it by name if its state is not `SUCCESS`, and
  refuses the version pairing before the transfer when the metadata
  names a writing engine newer than the sandbox (snapshots do not
  restore on older engines; the engine's own refusal is mapped to the
  same answer when the metadata is silent). The node starts *before*
  the transfer — `path.repo` is a static setting — in exactly the
  loopback dev mode the decision measured: single-node discovery, the
  security plugin off, `node.store.allow_mmap: false`; no sysctl, no
  privilege, and no wrapper image (the official
  `opensearchproject/opensearch` images idle under `command: sleep
  infinity`, entrypoint pass-through measured). Checks are OpenSearch
  SQL through the bundled SQL plugin, its raw format absorbed
  declaratively in the runner template; the generating built-in checks
  do not apply (the plugin rejects SQL-standard quoted identifiers,
  measured — the same trade the mongodb, etcd and prometheus adapters
  document). System indices are excluded from the restore: they belong
  to the running node and collide with it by name (measured). Zero
  core changes; conformance 15/15; verified against OpenSearch 2.19.6
  (the baseline) and 3.8.0. Deliberately absent, with reasons in the
  README: remote repositories (S3/Azure/GCS — a zero-ingress sandbox
  cannot reach them by design), system indices and cluster state, and
  Elasticsearch snapshots (a different engine's artifact; the pairing
  refusal names the mismatch).
- **The census and the shard gate, fences against an engine that is
  forgiving in both directions** — measured, OpenSearch registers a
  directory that is no repository at all without a word and simply
  lists zero snapshots, and a restore from damaged repository data
  returns HTTP 200 with failed shards and the cluster red. Neither is
  callable green here: host-side, the repository's own files
  (`index.latest`, the `index-<gen>` it names) must parse and claim at
  least one snapshot before a byte is transferred — for the archive
  kind judged from the tar stream in one pass, without unpacking — and
  the engine's post-registration listing is compared against that
  claim; sandbox-side, the restore verdict is read from the shard
  counts and a green-cluster gate (replicas forced to the single
  node's honest zero), never from the HTTP status. The API calls run
  `curl` without `-f` deliberately, because an HTTP error's body is
  where the engine states its reason in its own words. Raw
  data-directory copies (and tars of them) are refused by their own
  markers (`nodes`, `_state` — never in an `fs` repository), teaching
  the repository workflow in the message.
- **pgvector joins the postgres adapter's verified matrix** — the first
  variant-image entry, under the rule added to
  `docs/engine-versions.md` §1: a variant may be listed only when the
  suite exercises what makes it a variant. The `pgvector/pgvector`
  image's matrix job seeds a vector column under an HNSW index, dumps
  it, restores it through the drill, proves the index was rebuilt, and
  answers a nearest-neighbour query through the declared runner — a
  plain dump restoring on the image would have said nothing about
  vectors. Zero adapter-code changes. The README records the two
  operational truths the ROADMAP line predicted: the extension's
  version comes from the sandbox image, not the backup (`pg_dump`
  records `CREATE EXTENSION` without one), and HNSW/IVFFlat rebuilds
  are part of the measured restore, so a vector-heavy drill's RTO trend
  tracks index build time.
- **Percona Server joins the mysql adapter's verified matrix** — the
  second variant-image entry (`percona/percona-server:8.4.10`, the 8.4
  LTS line), zero adapter-code changes. The variant job runs the whole
  logical suite on the Percona image — the drop-in claim, exercised on
  every run — and adds the physical pairing the ROADMAP line named: a
  backup taken by XtraBackup 8.4 *from* Percona Server, restored *into*
  Percona Server. The official image ships no XtraBackup, so the suite
  assembles the mysqld+xtrabackup+gosu contract from official Percona
  parts (a measured recipe — XtraBackup 8.4's binaries with their
  private-library layout — which the README ships for operators
  wanting the same in-sandbox prepare on Percona).

## [0.13.0] - 2026-08-16

The standing cadence holds: exactly one new engine in this cycle —
Apache Cassandra, the thirteenth — with the census and digest fences its
never-say-no restore tooling demanded, on measured facts.

### Added

- **An Apache Cassandra adapter** (`adapters/cassandra` 0.1.0), the
  thirteenth engine — the biggest name left in the catalog's
  fits-the-current-model group, and the engine whose restore tooling
  most needed distrust. It restores collected `nodetool snapshot`
  backups in three forms: one tar archive (`cassandra_snapshot_tar`,
  plain or gzip, keyspaces at the root or under one wrapping directory),
  one collected tree (`cassandra_snapshot`, `<keyspace>/<table>/`
  holding each table's `snapshots/<tag>/` contents — the README shows
  the exact collection loop, and the integration suite runs that very
  loop), or the newest of a directory of trees
  (`cassandra_snapshot_dir`), ranked by the instant each snapshot's own
  manifests claim — `manifest.json` states it in UTC (measured on 4.1
  and 5.0), which is also `created_at`, exact. The adapter prepares a
  single node for the zero-ingress sandbox itself (hostname-to-loopback
  and address pinning, both measured as required under `--network
  none`; the official images idle under `command: sleep infinity` with
  no wrapper), recreates each table from the backup's own `schema.cql`,
  streams the sstables in, and reads one row of every restored table
  before reporting. The cqlsh dialect — decorated output and all — is
  absorbed declaratively in the runner template (an awk filter turns
  the measured table shapes into the protocol's undecorated
  tab-separated rows, pipefail carrying cqlsh's own exit code), so the
  generating built-in checks apply unchanged. Honesty stated where it
  belongs: a per-node snapshot is not cluster-consistent, the drill
  proves exactly what was restored, and the keyspace is created
  drill-locally at replication factor 1 because `schema.cql` carries
  table DDL only (measured). Version pairing measured in both
  directions: 4.1 sstables stream into a 5.0 node cleanly, while a 5.0
  snapshot's own schema fails on 4.1 ("Unknown property
  'allow_auto_snapshot'") and is mapped to a refusal naming both
  sides. Zero core changes; conformance 15/15; verified against
  Cassandra 4.1 (the baseline) and 5.0. Deliberately absent, with
  reasons in the README: Medusa, incremental `backups/`, commitlog
  PITR, and multi-node topology restores.
- **The census and the digest, fences against a loader that never says
  no.** Measured twice, refused twice — host-side, from the artifact's
  own claims, before a byte is transferred: `sstableloader` finding no
  complete sstable streams zero bytes and **exits 0**, so every
  component a sstable's own `TOC.txt` and the snapshot's `manifest.json`
  list must exist; and the loader streams a **corrupted Data file
  without a word** — the damage surfacing only when the restored table
  is read — so every Data file is verified against the CRC-32 its own
  `Digest.crc32` sidecar claims. For the archive kind both are judged
  from the tar stream in one pass, without unpacking. The raw-copy
  fence refuses table directories carrying `snapshots/` or `backups/`
  (a copy taken from under a running node, never a snapshot's shape),
  system keyspaces are refused as never being what a backup drill
  means, and directory names must be unquoted CQL identifiers before
  they may reach composed CQL. A read probe after the restore closes
  whatever none of the claims predicted, carrying the engine's own
  refusal.

## [0.12.0] - 2026-08-16

The standing cadence holds: exactly one new engine in this cycle —
Prometheus, the twelfth — with the census and probe fences its
forgiveness demanded, on measured facts.

### Added

- **A Prometheus adapter** (`adapters/prometheus` 0.1.0), the twelfth
  engine — monitoring history is backup-worthy data with a compliance
  clock of its own, and this is the engine whose forgiveness demanded
  the most fences. It restores API snapshots in three forms: one tar
  archive (`prometheus_snapshot_tar`, plain or gzip, blocks at the root
  or under one wrapping directory — both measured), one snapshot
  directory (`prometheus_snapshot`), or the newest from a directory of
  them (`prometheus_snapshot_dir`) — ranked by the instant each
  snapshot's own blocks claim to cover, never by file times a copy
  would reset. `created_at` is that same claim, epoch milliseconds,
  exact. Checks are PromQL through `promtool`, evaluated at the
  backup's own newest instant: the protocol's `{{database}}`
  placeholder delivers it into `--time`, so a drill reads the restored
  data deterministically instead of an empty now. Zero core changes;
  conformance 15/15; verified against Prometheus 3.5 (the LTS line,
  baseline) and 3.13, with cross-version restores measured in both
  directions. The official images pin the server binary as their
  entrypoint and cannot idle as a drill sandbox (measured), so drills
  run a two-line wrapper (`ENTRYPOINT []`), recipe in the adapter
  README — which also names what is deliberately absent: object-store
  blocks (Thanos/Mimir/Cortex), raw data-directory copies, and a
  full-chunk read at provision time, because PromQL has no
  collision-free read-everything query (measured) and the README says
  exactly what is verified instead.
- **The census and the probe, fences against a server too forgiving to
  be trusted alone.** Measured: a block with a corrupted index makes
  the server refuse to start — surfaced within seconds as
  `source_corrupt` carrying the server's own log line (both lines'
  wordings measured), not after the readiness budget — but a block
  whose meta.json is unreadable is *silently skipped*, the server
  reports ready, and generic queries answer; and corrupted chunk data
  is caught only when actually read ("cannot populate chunk …:
  checksum mismatch", measured). So after readiness the drill compares
  `prometheus_tsdb_blocks_loaded` from the restored server's own
  /metrics against the block count the artifact itself states —
  refusing a partial restore by name — and counts every series at the
  newest instant the backup claims, refusing a well-formed zero: a
  server that is up but serves none of the promised data is exactly
  the false green a monitoring backup invites. The raw-copy fence
  completes the set: a data directory copied (or tarred) from under a
  running server carries `wal`, `chunks_head` and `lock` — entries an
  API snapshot never contains (measured) — and is refused with the
  snapshot API in the message.

## [0.11.0] - 2026-08-16

The standing cadence holds: exactly one new engine in this cycle —
DuckDB, the eleventh, the second embedded one — carrying the version
fence its format makes real, on measured facts.

### Added

- **A DuckDB adapter** (`adapters/duckdb` 0.1.0), the eleventh engine and
  the second embedded one, riding the pattern the sqlite adapter proved:
  no server, no shell in any step — direct argv throughout — and the
  restored file's path reaches the declared runner through
  `{{database}}`. Zero core changes. It restores copies of cleanly
  closed database files (`duckdb_db`, newest-in-directory via
  `duckdb_db_dir`) and `EXPORT DATABASE` directories (`duckdb_export`),
  with CSV and Parquet exports both restoring offline (measured — the
  extensions are bundled) and `IMPORT DATABASE` resolving the paths
  `load.sql` baked in against wherever the export now sits (measured
  against a moved export). Conformance 15/15; verified against DuckDB
  1.4 — the designated LTS, the baseline — and 1.5. The official
  `duckdb/duckdb` images carry only the engine binary: no shell, not
  even a way to idle (measured), and the binary does not start on musl
  (measured), so drills run a two-line wrapper on a glibc base, recipe
  in the adapter README, and the integration suite builds exactly that
  wrapper from the manifest's listed image. Deliberately absent, with
  reasons in the README: encrypted databases (1.4's `ENCRYPTION_KEY`
  needs a key-handling design, not an assumption), compressed
  artifacts, and crash-image `db`+`.wal` pair restores.
- **The storage-format fence, this engine's version pre-check** — the
  first embedded engine where the impossible pairing is real: a DuckDB
  header names its storage format version and the library that wrote it
  (offsets 12 and 52, measured), DuckDB writes the oldest compatible
  format by default so files travel both ways between the verified
  lines (measured), but a file written with a newer `STORAGE_VERSION`
  is refused by an older engine at open (measured: 1.4.5 answers "we
  can only read versions between 64 and 67" to a v1.5.0-format file).
  The adapter maps that engine refusal to `invalid_request` naming both
  sides — the format and writer from the file's own header, the engine
  from its version probe — because it is a drill config pairing a
  backup with a sandbox image that cannot read it, the
  `docs/engine-versions.md` §5 shape. The live-copy fence carries over
  from the sqlite cycle on this engine's own measurements: a non-empty
  `.wal` sibling means the database file alone opens cleanly and
  silently misses every committed transaction still in the write-ahead
  log (505 rows live, 500 in the copy — measured), so the copy is
  refused by name with the fix in the message. No zero-byte or
  corruption gates duplicate the engine here: DuckDB checksums its
  blocks and refuses invalid files at open (measured), which is exactly
  the honesty the sqlite adapter had to build host-side.

## [0.10.0] - 2026-08-16

The standing cadence holds: exactly one new engine in this cycle —
SQLite, the tenth, and the first embedded one — together with the
live-copy fence its ROADMAP line demanded, built on measured facts.

### Added

- **An SQLite adapter** (`adapters/sqlite` 0.1.0), the tenth engine and
  the first embedded one: there is no server to start, so provision
  places the artifact — or replays the dump — under the sandbox's
  scratch directory, and every check opens the restored file through the
  probe-declared runner, whose `{{database}}` placeholder delivers a
  path the probe could not know. Zero core changes: the protocol's
  connection shape expresses "nothing listens here" as written. It
  restores self-contained database files from `sqlite3 .backup` or
  `VACUUM INTO` (`sqlite_db`, newest-in-directory via `sqlite_db_dir`)
  and `.dump` SQL text (`sqlite_dump`, `sqlite_dump_dir`), vetted
  in-sandbox by `PRAGMA integrity_check` — whose contract of printing
  problems while exiting 0 (measured) a sandbox-side shell folds into an
  exit code, the same declarative absorption the runner template
  performs for dialects. Conformance 15/15; verified against SQLite
  3.46, 3.49, 3.50, 3.51 and 3.53 — there is no official SQLite image,
  so the community image `keinos/sqlite3` is the named verification
  target and any image carrying a POSIX shell and the sqlite3 CLI works.
  Deliberately absent, with reasons in the adapter README: Litestream
  PITR, compressed artifacts, crash-image `db`+`-wal` pair restores, and
  any version pre-check — the file format is compatible in both
  directions since 3.0.0, so unlike SQL Server and the RDB engines there
  is no impossible pairing to refuse up front.
- **The live-copy fence, this engine's own false green** — the ROADMAP
  line ordered the adapter "must not pretend a copy of a live database
  is safe", and the measured facts made it three fences, each firing on
  positive evidence only. A database copied beside a non-empty `-wal` or
  `-journal` sibling is refused by name: the main file alone passes
  `integrity_check` with `ok` while silently missing every transaction
  still in the write-ahead log (measured), which is precisely the green
  drill an auditor must never see. A zero-byte artifact is refused
  host-side because sqlite3 accepts it as a valid empty database —
  `integrity_check` says `ok` and queries answer (measured) — while even
  a schema-less database backs up as a full header page. And a `.dump`
  that opens with its exact signature but lost its `COMMIT;` trailer is
  refused before transfer, because replaying such a file exits 0 and
  leaves an empty database — the wrapping transaction never commits and
  the rollback erases every row without a word (measured — the
  truncation no exit code will ever report). The healthcheck counts
  `sqlite_schema` instead of `SELECT 1` for the same family of reasons:
  a bare constant query answers even against a file that is not a
  database on older CLIs (measured on 3.46).

## [0.9.0] - 2026-08-15

The standing cadence again: exactly one new engine in this cycle —
Valkey — together with the cross-dialect fence its ROADMAP line
demanded, enforced on both sides of the fork.

### Added

- **A Valkey adapter** (`adapters/valkey` 0.1.0), the ninth engine — a
  distinct engine with its own version matrix, exactly as ROADMAP.md
  demanded, because since the fork the two RDB dialects are not
  interchangeable above format version 11 and restoring one in the
  other's sandbox would be a false green. It restores RDB snapshots
  (`valkey_rdb`, newest-in-directory via `valkey_rdb_dir`) the same
  measured way the redis adapter does — placed in the adapter's own data
  directory, vetted by `valkey-check-rdb`, loaded by a daemonized
  `valkey-server` with persistence pinned off — and reads both header
  layouts Valkey has shipped: the pre-fork `REDIS0011` magic its 7.2/8.x
  lines write, and the `VALKEY`-magic numbering 9.0 switched to. The
  `valkey-ver` aux field (written by every Valkey since the fork, never
  by Redis — measured) feeds the asymmetric version pre-check, and the
  dialect is fenced on positive evidence before a byte is transferred: a
  `redis-ver` aux or a `REDIS`-magic format version ≥ 12 refuses the
  artifact as `unsupported_source`, pointing at the redis adapter —
  necessary because `valkey-check-rdb` passes a post-fork Redis file
  that the server then refuses to load ("Can't handle RDB format
  version 12", measured). A sandbox whose `valkey-server --version`
  reports Redis is refused the same way. Zero core changes,
  conformance 15/15, verified against Valkey 7.2, 8.0, 8.1, 9.0, 9.1.

### Changed

- **The redis adapter fences the Valkey dialect by name** (redis 0.2.0),
  the mirror image of the new adapter's fence: an RDB carrying a
  `valkey-ver` aux field or the `VALKEY` magic is refused as
  `unsupported_source` pointing at the valkey adapter — previously a
  9.x-magic file failed opaquely as `source_corrupt`, and a pre-fork
  Valkey file restored silently into an engine the backup does not
  belong to. A sandbox whose `redis-server --version` reports Valkey
  (the Valkey images ship `redis-*` compatibility symlinks, so presence
  alone cannot tell) is refused as `invalid_request`. Refusals fire on
  positive evidence only; artifacts and sandboxes that state nothing
  keep restoring exactly as before.

## [0.8.0] - 2026-08-15

Back to the roadmap's standing cadence after the recorded 0.7.0
exception: exactly one new engine in this cycle.

### Added

- **Physical restores refuse the wrong engine version before they start**
  (postgres 0.10.0, mysql 0.10.0, mariadb 0.2.0, mssql 0.8.0). A physical
  backup restores only into its own major (PostgreSQL) or release series
  (MySQL, MariaDB) — `docs/engine-versions.md` §5 recorded the
  requirement when the version matrix shipped — and every physical format
  here names its origin server: pgBackRest's `backup.info`,
  `xtrabackup_info` / `mariadb_backup_info`, and the `.bak` header row
  the mssql adapter already reads. Each adapter now compares that against
  the engine in the sandbox and refuses an impossible pairing as
  `invalid_request`, with a message naming both sides and what to change
  — where the backup is read host-side, before a byte is transferred —
  instead of letting the engine fail minutes later in its own words.
  SQL Server's rule is asymmetric and encoded as such: only the downgrade
  is refused, because restoring an older backup onto a newer engine is
  the supported upgrade path. The check refuses only on positive
  evidence: an encrypted manifest, a missing `server_version`, a header
  that stops short, or an unanswerable engine skips it, and the restore
  speaks for itself.

- **A Redis adapter** (`adapters/redis` 0.1.0), the eighth engine. It
  restores RDB snapshots — one named artifact (`redis_rdb`) or the newest
  in a directory (`redis_rdb_dir`) — by placing the file in its own data
  directory, having `redis-check-rdb` vet it, and starting a daemonized
  `redis-server` on it with persistence pinned off, so the artifact is
  never rewritten under the drill. Zero core changes, conformance 15/15,
  verified against Redis 7.2, 7.4, 8.2, and 8.10.

  The RDB header pays for itself twice. `ctime` records the save instant
  in epoch seconds, so `backup.created_at` is exact with no
  `backup_timezone` declaration — the second format after pgBackRest with
  that property — and the directory kind ranks candidates by what each
  artifact records about itself, never by file times alone. And
  `redis-ver` names the server that saved the backup, which feeds the
  version pre-check above: Redis's rule is asymmetric like SQL Server's,
  so only a newer server's RDB handed to an older engine is refused.

  Checks follow the MongoDB/etcd precedent for engines without SQL: a
  check is a line of redis-cli arguments run through the declared
  word-splitting runner, with `-e` turning command errors into failing
  exits. The restored data carries no credentials to reset — requirepass
  and ACLs live in server config, not in the RDB — and the engine flow
  needs no shell at all. Deliberately not shipped, with reasons in the
  adapter README: AOF restores (Redis's own docs recommend RDB snapshots
  for backups; the 7.x append-only directory is a separate, measured
  piece of work), compressed artifacts (refused by name), and any Valkey
  claim — a distinct engine with its own matrix.

## [0.7.1] - 2026-08-15

This release corrects the record of v0.7.0, whose git tag was placed one
merge too early: on the roadmap update that preceded the release
preparation, not on the preparation itself. Everything v0.7.0 *shipped*
is correct — the binaries take their version from the tag name at build
time, nothing but documentation and version strings differs between the
two commits, and the release notes describe what the binaries do. What
is wrong is the tagged tree's account of itself: its README says
"Released as v0.6.0" and names four engines instead of seven, its
changelog holds the release's content under Unreleased with no [0.7.0]
section — the very section the release notes link to — and its install
examples point at 0.6.0 artifacts.

The tag stays where it is. The Go module proxy records a version
permanently on first fetch, so moving a published tag can leave anyone
who already resolved it with an unrepairable checksum mismatch — the
same immutability that froze v0.1.0 under its old module path. A project
whose product is an append-only record corrects its record the same way
it expects its users to: not by rewriting the entry, but by appending
the correction. This entry is that correction, and v0.7.1 is cut on a
tree that describes itself truthfully. `spec/evidence/v0.4.0` needs no
successor: the verifier code at that tag is exactly what [0.7.0]
announced, and the only stale line in it — the module README's own
install pin — is documentation, not code.

### Fixed

- Nothing in the software. The only changes since v0.7.0 are the version
  references this repository's documentation gates hold to the current
  release: the README status line and install examples, the Docker and
  packaging documentation, the packaging scripts' usage comments, and
  the binary's dev-version stamp. The v0.7.0 and v0.7.1 binaries behave
  identically; upgrading matters only if you build from the tagged
  source or cite the tagged tree.

## [0.7.0] - 2026-08-15

This release deviates, once and on record, from the roadmap's standing rule
of at most one new engine per release cycle: ClickHouse, MariaDB, and etcd
all ship in it. The rule stays. What it protects — that no adapter ships
which nobody keeps green — is protected here by machinery rather than pace:
each of the three landed as its own reviewed pull request with conformance
15/15, and the engine-version matrix below re-proves every claimed engine
version weekly, on every manifest change, and again before this tag was
allowed to build.

### Added

- **The postgres adapter restores plain-SQL dumps, and gzip-compressed
  dumps of either format** (postgres 0.9.0). `pg_dump`'s *default* output
  is plain SQL, and `pg_dump … | gzip > db.sql.gz` is what a great many
  backup jobs write, yet every logical kind accepted only an uncompressed
  custom-format archive. A gzipped archive was worse than unsupported: it
  reached `pg_restore`, which reported "input file does not appear to be a
  valid archive", and the drill recorded `source_corrupt` — telling an
  auditor the backup was damaged when it was merely compressed.

  Format and compression are both recognised from the artifact's bytes,
  never from its name, and the artifact is restored **as stored**: the
  decompression happens inside the sandbox, streamed into the client, so
  `backup.checksum` and `size_bytes` cover the bytes the backup archive
  actually retains. A plain-SQL dump is replayed by `psql -v
  ON_ERROR_STOP=1`, an archive by `pg_restore`, and either may be fed by
  `gzip -dc`. The `pgdump_with_globals` members are sniffed independently,
  so a job may compress one and not the other. The `-Ft` tar format stays
  unsupported and is now refused by name instead of being handed to a
  client that would misreport it.

  Directory ranking is unaffected by either dimension: both formats record
  when the dump began in their *head* — the archive header, or the
  `-- Started on` line `pg_dump` writes under `--verbose` — so a candidate
  stored compressed is inflated a few kilobytes rather than whole, and the
  ordering still comes only from what each artifact records about itself.
  A plain dump taken without `--verbose` carries no date at all and ranks
  below every dump that does, as an undatable artifact always has.

- **A ClickHouse adapter** (`adapters/clickhouse` 0.1.0), the fifth engine
  and the first one added since the engine catalog went into `ROADMAP.md`.
  It restores native backup archives — `BACKUP … TO File('name.zip')` —
  either one named artifact (`clickhouse_backup`) or the newest in a
  directory (`clickhouse_backup_dir`). Zero core changes, conformance
  15/15, verified against ClickHouse 26.3 and 26.7.

  Three things are worth knowing before you point a drill at it, and all
  three are measured rather than assumed:

  - **The built-in checks work unchanged.** ClickHouse speaks SQL, so
    `row_count`, `table_exists` and `freshness` reach it exactly as the
    core composes them — the first engine since MongoDB where that is
    true, and the reason this one was picked first. The end-to-end test
    validates the restore with the core's own generated statements rather
    than a hand-written query, so the claim cannot quietly stop being
    true.
  - **`backup.created_at` is real.** A ClickHouse archive carries a
    `.backup` manifest whose header records when the `BACKUP` ran. What it
    does not carry is an offset, so `source.params.backup_timezone` says
    where that server stood; without it the record's `created_at` stays
    null rather than claiming a wrong instant. The same timestamp is what
    ranks a directory — never the file's modification time, which dates a
    copy.
  - **A half-written archive stops the drill instead of being skipped.**
    A backup job still writing its zip leaves an unreadable archive newer
    than everything else; quietly restoring last night's instead would
    leave a record the operator reads as covering tonight's. An unreadable
    archive *older* than the chosen one is ignored, so one broken artifact
    does not block every future drill.

  `RESTORE ALL` covers every artifact shape, so the adapter never has to
  know what you backed up. Unpacked directory backups, `clickhouse-backup`
  layouts, and PITR are not supported; the README says why for each.

- **A MariaDB adapter** (`adapters/mariadb` 0.1.0), the sixth engine.
  Logical restores of `mariadb-dump`/`mysqldump` SQL files
  (`mariadb_dump`), plain or gzip-compressed, single file or
  newest-in-directory (`mariadb_dump_dir`), and **physical restores of
  unprepared `mariadb-backup` full backups** (`mariadb_backup`) — for
  which, unlike the sibling adapter's XtraBackup flow, no separate tool
  image is needed: the official `mariadb` images carry everything. Zero
  core changes, conformance 15/15, verified against MariaDB 10.11, 11.4,
  11.8 and 12.3.

  A separate adapter rather than a second engine under `adapters/mysql`,
  and the deciding fact is measured: **the official `mariadb:12` image no
  longer ships `mysql`-named binaries at all**, so the sibling adapter —
  which drives the `mysql` client — cannot even start against the newest
  MariaDB line. Every drill here runs the `mariadb`-named tools, and every
  evidence record names `engine: mariadb`, which is what an auditor should
  read for a MariaDB restore.

  Two lessons from the sibling's open defects are built in rather than
  inherited: dumps are fed to the client on **stdin**, never through the
  client-side `source` command whose handling shifted under the MySQL 9
  client; and `mariadbd` having no `--daemonize` (measured) means the
  physical flow backgrounds the server and, when readiness times out,
  reads the server's own error log so a start failure names the engine's
  reason instead of "never became ready". The dump-completeness gate
  carries over: a dump that announces itself must end with its
  `-- Dump completed` sign-off, and both banner lineages are recognised.
  Both metadata generations of the physical format are read too — running
  every claimed version before claiming it caught that MariaDB 11.0
  renamed `xtrabackup_checkpoints`/`xtrabackup_info` to
  `mariadb_backup_*`, which a 10.11-only test would never have shown.

  Not yet ported: the `*_with_users` accounts kind — MariaDB's account and
  role machinery differs enough from MySQL 8's that the principal-chain
  verification will be ported measured, not assumed.

- **An etcd adapter** (`adapters/etcd` 0.1.0), the seventh engine — the
  smallest adapter in the repository and arguably the highest stakes per
  byte, because an etcd snapshot that does not restore is a Kubernetes
  cluster that does not come back. It restores `etcdctl snapshot save`
  artifacts (`etcd_snapshot`, or newest-in-directory via
  `etcd_snapshot_dir`), starts the server on the restored data, and
  serves checks written as etcdctl argument lines. Zero core changes,
  conformance 15/15, verified against etcd 3.5 and 3.6.

  The engine forced two design points worth knowing. **The official etcd
  images are distroless** — measured, they contain `etcd`, `etcdctl` and
  `etcdutl` and nothing else, no shell — while a snapshot restore
  *requires* starting the server after `etcdutl` writes the data
  directory, which needs a shell to detach the process. The drill sandbox
  therefore runs a two-line wrapper image (alpine plus the three binaries
  copied from the official image; the recipe is in the adapter README),
  and a drill pointed at the raw official image fails up front with a
  message that says so. **A snapshot cannot date itself**: it records
  revisions and raft terms, not wall clocks, so `backup.created_at` is
  always null, `backup_timezone` is refused rather than ignored, and the
  directory kind ranks by file time with the shared in-flight guard.

  Snapshots lacking the integrity hash `etcdctl snapshot save` appends —
  `db` files copied out of a live data directory — are refused with a
  message that says how to take the backup instead, because the hash is
  the only self-verification this format has.

- **Adapters are now verified against several engine versions, and the
  claim has to earn itself.** `docs/capabilities.json` named one version
  per adapter — PostgreSQL 16, MySQL 8.4, MongoDB 7, SQL Server 2022 —
  because the accessor the integration suites called returned the *first*
  entry of a list that could already hold many. Listing more would have
  published claims nothing exercised, which is the failure that file exists
  to prevent.

  Exactly one entry per adapter is now the `baseline` every push restores
  from; the rest run in a matrix that fires weekly, on any pull request
  that edits a manifest, and again before every release tag. The jobs are
  generated from the manifests rather than written into a workflow, a test
  fails when the jobs and the published claims disagree in either
  direction, and the suites refuse an image the manifest does not list — so
  no workflow can report a green run for a version this project never
  claimed.

  Now verified: **PostgreSQL 14, 15, 16, 17**, **MySQL 8.4**, **MongoDB
  7.0**, **SQL Server 2019, 2022 and 2025**.

  Policy in `docs/engine-versions.md`: what qualifies for the list, when
  each version runs, and the two things `verified` never means — that an
  unlisted version fails, or that a listed one says anything about your
  data. Physical restores get a paragraph of their own, because for
  pgBackRest and XtraBackup sources the matrix is correctness rather than
  test hygiene: those formats restore into their own major version and no
  other.

- **Three engine versions do not work, and the matrix found all three on
  its first run.** They are named here rather than left as gaps, because a
  drill failing for the adapter's reasons is worse than one that never ran:

  - **MySQL 9.x** — the adapter loads a dump with `mysql -e "source …"`.
    The 8.4 client still interprets that client-side command; the 9.7
    client hands it to the server, which rejects it. Every logical restore
    fails, and the verdict is `source_corrupt` — the drill blames a
    perfectly good backup for an adapter defect.
  - **PostgreSQL 18** — the official image moved `PGDATA` from
    `/var/lib/postgresql/data` to `/var/lib/postgresql/18/docker`, and the
    adapter holds the old path as a constant. Logical dumps restore fine;
    both pgBackRest paths, plain and PITR, fail before they start.
  - **SQL Server 2017** — the adapter runs
    `/opt/mssql-tools18/bin/sqlcmd`, which that image does not ship; its
    client is at `/opt/mssql-tools/bin/sqlcmd`. The engine starts and
    reports itself ready, then every command fails and the drill times out
    blaming the engine.

  All three are tracked and none is listed as verified until it is fixed.
  A fourth version, **MongoDB 8.0**, restores correctly but is not listed
  either: one test builds its oplog scenario with a server failpoint 8.0
  no longer has, and a version stays off the list while anything about it
  is red — the rule is what makes the rest of the list worth reading.

- **`evidence verify` now says when an intact log proves nothing.** An empty
  evidence log verifies: no lines, no damage, no failed assertion, so the
  schema's algorithm returns VALID (§9) and the command exits `0` — exactly
  as a log full of verified drills does. That is the right answer to the
  question a verifier asks, which is whether the file was tampered with
  rather than whether any drill was ever run, but it means a monitoring
  check that branches on the exit status cannot tell *"every drill
  verified"* from *"nothing has ever run"*.

  Both verifiers — `probavi evidence verify` and the independent
  `probavi-evidence-verify` — now write one line to **stderr** in that case.
  Nothing else moves: the exit code is normative and stays `0`, and the
  machine-readable result on stdout is untouched (it already carries the
  record count, which is what a script should branch on). The message is
  translated into all 23 shipped locales.

  Surfaced by the new fuzz targets, which initially asserted that VALID
  implies something was verified. The specification disagreed, and it was
  right; the assertion was wrong. What survived was the observation that the
  two cases look identical from the outside.

  Because the independent verifier changed, its module moves for the first
  time since `spec/evidence/v0.3.0`: this release cuts
  **`spec/evidence/v0.4.0`** (the warning line plus the fuzz targets;
  format and exit codes untouched), and the documented install pin moves
  with it. The evidence schema itself is unchanged — a v0.3.0 verifier
  still accepts every log a v0.4.0 one does.

- **Community documents**: [CONTRIBUTING.md](CONTRIBUTING.md),
  [GOVERNANCE.md](GOVERNANCE.md) and
  [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md). The rules themselves are not
  new — AGENTS.md has carried the engineering gates and the DCO decision
  from the start — but a contributor had to assemble them from a document
  written for coding agents. Now one file says how to contribute, one how
  decisions are made, one what conduct is expected; and GOVERNANCE.md
  writes the standing commitments down in one place — verification never
  paywalled, the open-core list closed, evidence append-only, no
  telemetry — so a future maintainer inherits them explicitly instead of
  by folklore.

- **Code scanning, a published supply-chain score, and a security policy.**
  CodeQL reads the Go of both modules — the core and `spec/evidence`, the
  independent verifier — and the workflow files themselves; findings land in
  the Security tab and gate nothing, so a query added upstream can never
  wedge a release. OpenSSF Scorecard grades this repository from the outside
  and publishes the result: how a tool that asks auditors to trust its
  output is itself built is fair game for scrutiny. Three things the grader
  was right about are fixed rather than argued with — [SECURITY.md](SECURITY.md)
  now names what counts as a vulnerability in a product whose output is
  evidence, Dependabot moves the pins that nothing was moving (Go modules,
  actions, base-image digests), and no workflow checkout leaves the job's
  token behind in `.git/config`, since nothing here pushes.

- **The README says where to go and check.** A badge row, identical in all
  five READMEs, links the CI run list, CodeQL, the published Scorecard, the
  coverage report, the newest release, the license, the Go version the
  module builds against, the platforms released binaries exist for, and how
  often they have been downloaded. A gate holds the row to this repository:
  a badge naming another project's slug, or reporting on a workflow file
  that no longer exists, fails the docs tests rather than quietly rendering
  somebody else's green — neither failure shows up as a broken image.
  Coverage is now also reported to Codecov, and gates nothing there: the
  gate remains the ratchet against the committed `.coverage-floor`.

### Changed

- **A plain-SQL restore now has to prove the dump was whole** (postgres
  0.9.0). `psql` reports that no statement failed; it does not report that
  it reached the end of a complete dump. Measured: fed a dump cut on a line
  boundary it restores 477 of 1000 rows, treats the stream's end as the end
  of the data, and exits 0 — a silent partial restore, which the adapter
  protocol (§5) forbids reporting as success. The file that produces one is
  ordinary: a backup job running `pg_dump | gzip` whose `pg_dump` dies of a
  full disk leaves a *perfectly valid* gzip member holding an unfinished
  dump, and every byte in it restores.

  A plain-SQL member is now a pass only when the dump's own closing line
  arrives with it. For a compressed dump the stream is tapped while `psql`
  consumes it and only its tail kept, rather than inflating the artifact
  twice: measured on a 218 MiB dump, the tap costs 2% of the restore where
  a second inflate pass would cost 70%, and the restore duration is an RTO
  figure somebody reads. A dump without that line fails as `source_corrupt`
  saying the backup stops early, which is a claim about the job that wrote
  it rather than about the restore.

  This applies to the `pgdump_with_globals` globals script too, where the
  hole was wider: that load runs with `ON_ERROR_STOP` off by design, so a
  truncated globals script created the roles it got to, said nothing, and
  passed. A globals script that is not a complete `pg_dumpall` output now
  fails the drill. Compressed plain-SQL restores need `mkfifo` and `tee` in
  the engine image alongside `gzip`; the official `postgres` images have
  all three, and an image without them fails naming the image.

- **A plain-SQL dump the server cannot parse is `source_corrupt`, not
  `restore_failed`** (postgres 0.9.0). `pg_restore` says as much about an
  archive it does not recognise; for a script, `psql`'s own syntax error is
  the same verdict, and it belongs to the artifact rather than to the
  restore. Other server errors — a missing role, out of memory — remain
  `restore_failed`, and a restore that dies on ownership now names the
  `pgdump_with_globals` kind, since a plain dump carries its `OWNER TO`
  statements inline where `pg_restore --no-owner` could have dropped them.

- **A mysql restore now has to prove the dump was whole** (mysql adapter
  0.9.0). The postgres work above turned up a defect the same survey found
  in exactly one other adapter. The mysql client reports that no statement
  it ran failed; it does not report that it reached the end of a complete
  dump, and a dump that stops on a statement boundary is valid SQL as far
  as it goes. Measured against a real server: a three-table dump cut where
  mysqldump would have died after the first restores that one table, the
  client exits 0, the decompressor exits 0, and the drill passed — having
  proved a third of the backup. For the `mysqldump_with_users` accounts
  script the hole was wider, because that replay runs with `--force` and so
  cannot abort at all.

  A member is now a pass only when mysqldump's `-- Dump completed` sign-off
  arrives with it; for a compressed member the stream is tapped while the
  client consumes it, rather than inflating the artifact twice. A member
  without that line fails as `source_corrupt` saying the backup stops
  early, which is a claim about the job that wrote it rather than about the
  restore.

  **Comment-free dumps stay exempt.** Measured across the flags a backup
  job plausibly uses, the mysqldump banner and the sign-off travel
  together: the default and `--skip-dump-date` write both, `--compact` and
  `--skip-comments` write neither. So only a dump that announces itself is
  held to its ending, and the residual is documented rather than hidden — a
  truncated `--compact` dump cannot be detected, because nothing in that
  format says where it should have stopped. Restoring a compressed member
  now also needs `mkfifo` and `tee` in the engine image alongside `gzip`;
  the official `mysql:8.x` images have all three.

  The other two adapters were measured and need nothing: `mongorestore`
  exits non-zero on a truncated archive, and SQL Server refuses a truncated
  `.bak` outright (`Msg 3287`), because both formats describe their own
  extent where a SQL script does not.

## [0.6.0] - 2026-08-10

### Added

- **`bak_chain`, a SQL Server source kind that restores the whole backup
  set rather than just its newest full** (mssql adapter 0.6.0; closes
  #98). A backup set is a chain — full, then differentials, then
  transaction log backups — and `bak_dir` restores the full and stops.
  Measured on a directory holding one full, two differentials and four
  logs: the full alone recovers 1 row, the chain recovers all 7.

  The chain is built from the log sequence numbers in each backup header,
  not from file names: every differential and log carries the checkpoint
  of the full it builds on, which separates two fulls' chains inside one
  directory, and the logs cover contiguous ranges the restore follows by
  carrying a redo point forward. Members restore `WITH NORECOVERY` and
  the last one `WITH RECOVERY`, so the database becomes usable exactly
  once. `backup.checksum` covers every member in restore order and
  `created_at` is the last member's completion time.

  A gap in the log sequence fails the drill, naming the point reached and
  the log that starts too late; a directory holding several databases
  needs `source.params.database_name`. Point-in-time recovery stays out
  and the probe still declares `pitr: false` — measured, `RESTORE LOG …
  WITH STOPAT` beyond the available logs exits successfully while leaving
  the database in the restoring state, which would look like a passing
  drill on a database nobody can open.

- **The mysql adapter restores gzip-compressed dumps** (mysql 0.8.0;
  closes #106). `mysqldump … | gzip -c > db.sql.gz` is what dump
  pipelines produce once dumps get large, and the adapter had no notion
  of compression: the client read the gzip header as SQL and the drill
  died as `source_corrupt`, pointing an operator at a backup that was
  perfectly intact.

  The compression is recognised from the artifact's magic bytes, never
  from its name, and the artifact is restored **as stored** — the
  decompression happens inside the sandbox, streamed into the client,
  so `backup.checksum` and `size_bytes` cover the bytes the backup
  archive actually retains. Decompressing outside Probavi instead would
  have left the record identifying a temporary file nobody keeps. The
  sandbox needs `gzip`, which every official `mysql:8.x` image has; an
  image without it fails the drill with a message naming the image
  rather than the backup.

  Both ends of that pipeline are judged. A pipeline reports its last
  command's status, so a decompressor that dies partway is invisible to
  a client that accepted the truncated prefix — the exact shape of the
  partial restore the protocol forbids (§5). The decompressor's status
  is captured separately and a truncated archive fails as
  `source_corrupt`.

  Directory sources rank compressed candidates the same way as plain
  ones, by the dump's own `-- Dump completed on` trailer, which for a
  gzip member means decompressing it: a gzip header records no usable
  date (measured — `gzip` zeroes that field when it compresses a pipe,
  which is the `mysqldump | gzip -c` shape), and there is no index to
  seek by. That costs about a second per 60 MiB of compressed data per
  candidate. Ranking those backups by file modification time instead was
  the alternative, and it is the claim the ranking change below removes.

- **The two physical backup kinds now date themselves** (postgres 0.7.0,
  mysql 0.6.0; closes #99). `pgbackrest` and `xtrabackup` were the only
  kinds left reporting no `backup.created_at` after the timestamp work in
  0.5.0, and both formats keep metadata that answers the question.

  **pgBackRest is the exception in this project, and a welcome one:**
  `backup.info` records `backup-timestamp-start`/`-stop` as **epoch
  seconds** — measured, a repository written on a host in Asia/Tokyo
  stores `1786289869`, which is 15:37:49 UTC, and pgbackrest's own info
  output renders the same instant as 00:37:49+09. An epoch value carries
  no zone question, so that kind reports an exact creation time **without
  any `source.params.backup_timezone` declaration**. The newest backup in
  the repository dates it, because that is the one a restore without a
  target uses; an encrypted manifest cannot be read and leaves the field
  null rather than guessed.

  XtraBackup writes a bare wall clock (`end_time = 2026-08-10 00:50:25`
  for a backup taken at 15:50:25 UTC — measured), so that kind joins the
  existing mechanism: with a declared zone it reports the completion
  instant, without one it reports nothing.

### Changed

- **A directory source now restores the newest backup, not the newest
  file** (postgres 0.8.0, mysql 0.7.0, mssql 0.7.0; closes #100).
  Candidates were ranked by modification time, so a backup copied into
  the directory afterwards — `cp` without `-p`, an object-store
  download, an `rsync` without `-t` — looked like the newest thing there
  and was the one the drill proved. Measured end to end on real engines:
  with a stale dump carrying the newest file time, the drill restored 3
  rows where the actual newest backup holds 11.

  Ranking now uses the time each backup records about itself: the
  pg_dump archive header, mysqldump's `-- Dump completed on` trailer,
  and `RESTORE HEADERONLY`'s `BackupFinishDate`. That value does not
  move when a file is copied. It needs no declared zone — two backups
  being compared came off the same host, so its offset cancels out;
  `source.params.backup_timezone` is still what turns one into the
  instant `backup.created_at` reports. A backup the adapter cannot date
  ranks below every backup it can, and between two undatable files the
  previous rule still decides: newest file, ties broken by name.

  For SQL Server this means every candidate is probed before one is
  chosen, where the scan could previously stop at the first full backup
  it found; only the transfer that feeds the restore is still counted as
  recovery time. `mongodump_dir` keeps ranking by file time and says so
  in its README and in `docs/capabilities.json`: a mongodump archive
  records no timestamp of its own, so there is nothing else to rank by.

## [0.5.0] - 2026-08-09

### Changed

- **`backup.created_at` now comes from the backup, not from the file's
  modification time** (postgres 0.6.0, mysql 0.5.0, mongodb 0.4.0, mssql
  0.5.0; tracked in #91). An mtime dates a copy: `cp` without `-p` resets
  it (measured), and a month-old artifact then looks like last night's
  while restoring perfectly — a signed record would carry a fresh-looking
  timestamp for a stale backup. No adapter reports an mtime as a creation
  time any more.

  Each format is read where it has something to say: a `pg_dump`
  custom-format archive stores its creation time in the header (archive
  1.14 and 1.15/1.16 place it at different offsets — measured across
  servers 13, 14, 16 and 17, and a header this parser does not recognise
  yields no timestamp rather than a wrong one), `mysqldump` signs off with
  `-- Dump completed on ...`, and SQL Server's `BackupFinishDate` comes
  free with the header probe added in #88. A mongodump archive carries no
  timestamp at all (measured), so that adapter reports none.

  **What no format records is a UTC offset.** All three store the backup
  host's wall clock: a backup taken at 12:08 UTC on a host in Asia/Tokyo
  is written as 21:08, and reading it as UTC would put an instant in the
  record that is wrong by nine hours. The offset is a fact only the
  operator has, so a drill declares it with the new
  `source.params.backup_timezone` — an **IANA zone name**, because the
  offset depends on the date of the backup: a January backup in
  Europe/Budapest is +01:00 and a July one +02:00, and a fixed number in a
  config file would be wrong for half of every year. Zone data is compiled
  into the adapters, so no `/usr/share/zoneinfo` is needed on the host; an
  unknown name fails the drill instead of quietly dropping the timestamp;
  and the mongodb adapter refuses the key outright rather than accept a
  declaration it cannot honour.

  **Without the declaration `backup.created_at` is null**, which the
  evidence schema provides for ("the backup's own creation time if
  derivable"). Two-member sources are dated by the member that carries a
  timestamp — the companion script never does — and the pgbackrest and
  xtrabackup kinds report none for now; their own metadata files record
  real timestamps, which is separate work.

### Fixed

- **A drill no longer races the backup job that is writing its source**
  (postgres 0.5.0, mysql 0.4.0, mongodb 0.3.0, mssql 0.4.0; tracked in
  #91). When a drill names a directory, the adapter picks the artifact
  itself — and the newest file there is quite often the one a backup job
  is writing right now. Measured on all four engines: the partial
  artifact is picked, and restoring it fails in a different way per
  engine (postgres "end of file"; mysql loads 24 036 rows then reports
  `ERROR 1064`, which its classifier calls *corrupt*; mongodb "0
  document(s) restored"; mssql fails at `RESTORE` — while
  `RESTORE HEADERONLY` accepts the truncated backup without complaint,
  so the #88 header probe cannot stand in for this).

  The chosen artifact is now observed twice, a moment apart, and one that
  changed in between fails the drill as `source_unreadable` with a
  message naming the fix. It is deliberately **not** skipped in favour of
  the previous backup: that would prove an older backup while the record
  implied the newest, and the evidence could not say which one it was. An
  artifact untouched for longer than the window is taken as finished
  without any wait, so ordinary drills pay nothing. Artifacts the config
  names outright are never second-guessed — the operator chose them.

  All four adapter READMEs now also state what `created_at` means for a
  directory source (the file's modification time, which `cp` without `-p`
  resets — measured) and recommend the arrangement that removes the race
  outright: write to a temporary name, rename on completion, so the
  directory only ever shows finished files.

### Fixed

- **SQL Server drills no longer fail on a healthy backup set** (mssql
  adapter 0.3.0; tracked in #88). A real backup directory holds full,
  differential, and transaction log backups side by side, and the newest
  file is typically a log backup — which cannot create a database. The
  old "newest file wins" rule therefore reported `restore_failed` on a
  perfectly restorable set: a false alarm, the direction that costs an
  operator's trust rather than merely withholding it.

  Nothing outside the engine can tell the types apart — measured: the
  `.bak`/`.trn` extensions are convention SQL Server ignores, and all
  three types share one media format, so `RESTORE FILELISTONLY` (which
  the adapter already ran) returns the same answer for each. Candidates
  are now transferred newest-first and identified with
  `RESTORE HEADERONLY`; the first holding a full backup is restored.
  Files that are not backup media (checksum sidecars, log files) are
  skipped before transfer and named in the failure message; a backup file
  the engine cannot read fails the drill rather than falling back to an
  older one. A directory with no full backup now says exactly that,
  instead of quoting Msg 3118 at the operator.

  Two related fixes came with it: backup media holding several appended
  sets is restored from its **newest full set** (`WITH FILE = n`) instead
  of the engine's default first set — the oldest backup on the file — and
  the same type-aware choice covers `bak_with_logins` when its
  `params.bak` is omitted. Selection is not counted in the measured
  recovery time: `transfer_seconds` covers the chosen artifact only.

### Added

- **`mongodump_with_users` and `mongodump_with_oplog`, two MongoDB source
  kinds that close the account-layer and consistency gaps** (mongodb
  adapter 0.2.0; tracked in #90). Users and roles live in the `admin`
  database, so a per-database archive carries them only with
  `--dumpDbUsersAndRoles` — and `mongorestore` puts them back only when
  asked. Measured: an archive that *did* carry the account layer restored
  without it silently, exit 0, zero users. Separately, an archive taken
  with `--oplog` restored with its captured window ignored, so a write
  issued during the dump into an already-copied collection was absent from
  the restored data and nothing said so.

  `mongodump_with_users` restores the accounts (`options.database` is
  required — `mongorestore` refuses the flag without a database, and
  defaulting it would restore them into `admin`) and then gates on two
  facts: the account layer arrived, and every role a restored user holds
  or a restored role inherits still resolves via `rolesInfo` — which is
  how a user pointing at a role in another database, one a single-database
  archive cannot carry, is caught. `mongodump_with_oplog` replays the
  captured window and gates on the replay having happened, so its record
  means *restored to a consistent point* rather than merely *restored*.

  Unlike the sibling adapters' two-member kinds, both are single-artifact
  sources — mongodump keeps users, roles, and the oplog inside the same
  archive — so the backup identity is unchanged. Engine diagnostics bound
  for protocol messages are scrubbed of SCRAM material (`salt`,
  `storedKey`, `serverKey`), which `admin.system.users` documents embed.

- **`mysqldump_with_users`, a MySQL source kind that replays the account
  layer before the dump and gates on the restored principal chain** (mysql
  adapter 0.3.0; tracked in #89). MySQL accounts and grants live in the
  `mysql` system schema, never in a single-database dump, so a plain
  `mysqldump` drill passes while the application account cannot log in and
  every `SQL SECURITY DEFINER` object fails at invocation (`ERROR 1449`).
  The source is one directory with both members named in `source.params`
  (`users`, and optionally `dump`); identity is the size-framed two-member
  composite with the *older* member's mtime, as in the sibling kinds.

  Decisions measured against a real MySQL 8.4 instance: the script is fed
  through stdin with `--force` (without it the client aborts mid-script,
  and the `source` command aborts even with it); exactly `ERROR 1396` for
  `root` and the reserved `mysql.*` accounts is tolerated. Three gates run
  after the load — orphaned definers, database reachability, and view
  resolution via `EXPLAIN`. The reachability gate exists because grants
  are database-scoped: restored under a name the script does not grant on,
  the account layer silently covers nothing (measured), so the drill must
  restore under the source database name and the gate's message says so.
  Diagnostics bound for protocol messages are scrubbed of `IDENTIFIED`
  literals, `$A$...` hash literals, and long hex literals.

- **`charset` and `collation` drill options for MySQL logical restores**
  (part of #89). The restore target used to be created with the sandbox
  server's defaults, silently discarding the source database's collation —
  which governs comparisons, ordering, and uniqueness. The options pin the
  source values when the adapter creates the target; the README documents
  the default's limits.

- **`bak_with_logins`, a SQL Server source kind that replays server
  logins before the restore and refuses to pass while any restored user
  is orphaned** (mssql adapter 0.2.0; tracked in #87). SQL Server splits
  principals across two scopes — logins in `master`, database users
  inside the `.bak`, linked by SID — so a plain `bak` drill restores the
  users orphaned: `RESTORE` succeeds, checks pass, the record says
  `pass`, and the application still cannot log in. This is the quiet
  sibling of the PostgreSQL globals gap fixed in 0.4.0, without the loud
  failure that made that one visible.

  The source is one directory with both members named in `source.params`
  (`logins`, and optionally `bak`; plain filenames, never paths). The
  backup identity covers both members — a composite, size-framed SHA-256
  in load order — and `created_at` is the *older* member's mtime: the set
  is only as current as its stalest member. The logins script is replayed
  with `sqlcmd -i` deliberately without `-b` (batch-abort would silently
  skip every login after a mid-script collision); exactly one failure
  class is tolerated, `Msg 15025` for principals the sandbox engine
  itself created (`sa` and the `##...##` internal principals). After the
  restore an orphan gate queries the restored database and fails the
  provision if any SQL user is left without a matching server login — an
  incomplete logins script cannot pass. Engine diagnostics bound for
  protocol messages are scrubbed of `PASSWORD` literals and long hex
  literals: a measured syntax error echoed a full password hash back, and
  such text must never reach a signed evidence record.

## [0.4.0] - 2026-08-07

### Added

- **`pgdump_with_globals`, a PostgreSQL source kind that restores the
  cluster globals before the dump** (postgres adapter 0.4.0; reported in
  #84). A logical recovery has two steps — `pg_dumpall --globals-only`,
  then the database dumps — and no `pg_dump` carries the first. A drill
  restoring only the dump proved the second half of a two-step path, and
  its `backup.checksum` covered only the dump, so the record claimed less
  than the recovery it stood for. `pg_restore --no-owner` drops `OWNER TO`
  but never `GRANT`, so such a restore dies on the first grant naming a
  role nothing created — the drill was right, and the gap was what came
  after it.

  The source is one directory with both members named in `source.params`
  (`globals`, and optionally `dump`; plain filenames, never paths).
  Explicit names rather than a filename pattern: renaming a backup file
  must not silently change what a drill proves. One directory rather than
  two paths because the core only hands an adapter files belonging to the
  drill's configured backup source (protocol §4.2), a guard that exists so
  a third-party adapter binary cannot pull arbitrary host files into a
  sandbox it controls. Leaving `dump` out restores the newest file that is
  not the globals, so a rotating backup directory keeps working
  unattended; naming it lets one directory serve several databases, each
  drilled separately with its own checks and its own record.

  `backup.checksum` covers **both** members — a checksum blind to the
  globals would let the roles a restore depends on change without the
  evidence noticing — using the tree hash's framing over exactly the two
  chosen members, so a sibling database's backup never moves this drill's
  identity. `backup.created_at` is the **older** member's mtime: a set is
  only as current as its stalest part, and stale globals are the gap being
  closed. The globals load counts into the measured restore duration,
  because the recovery it stands for includes it.

  **No evidence schema change** (v2 stays frozen; `backup.kind` carries
  the new value) and **no core change** — the second extension axis proven
  again.

  Two behaviours were measured against a real cluster rather than assumed,
  and both shaped the implementation: `pg_dumpall` emits `CREATE ROLE` for
  the bootstrap superuser as well, so **every** globals script collides
  with the role `initdb` already created. That one error — and only that
  one, for the connected superuser — is tolerated; `ON_ERROR_STOP` stays
  off, because the collision sits mid-script and stopping there would
  silently skip every role sorting after it, making a drill's completeness
  depend on role naming. And a globals script carries role password
  verifiers, which PostgreSQL quotes back in syntax errors: `--echo-errors`
  is refused, and SQL password literals are scrubbed from every engine
  diagnostic before it can reach a protocol message and, through it, a
  signed record (evidence schema §8).

## [0.3.1] - 2026-08-05

### Fixed

- **The container image stamped its binary with the git tag**, so
  `probavi version` reported `probavi v0.3.0` inside the image while the
  archives and packages of the same release reported `probavi 0.3.0`.
  That stamp is what a drill signs into every record as
  `env.probavi_version`, so one release produced two spellings of itself
  in an audit trail — and `docs/docker.md` §3 documented the output
  without the `v`, which made the document wrong rather than the image.

  The same mistake as the image *tag* fixed a moment earlier, in the
  second place it appears: the tag was corrected, the build argument next
  to it was not. The gate now covers both.

  **v0.3.0 was not re-cut**, deliberately. The Go module proxy had
  already recorded `github.com/probavi/probavi@v0.3.0` and
  `…/spec/evidence@v0.3.0` against the tagged commit, and the checksum
  database is immutable by design: re-pointing either tag would make
  `go install …@v0.3.0` fail permanently for everyone, exactly the way
  `v0.1.0` fails under the new module path today. A published image tag
  and a digest already printed in published release notes carry the same
  rule. The stamp is inconsistent, not invalid — the schema asks only for
  a non-empty string — so 0.3.1 supersedes it rather than rewriting it.

  The version gate learned something from this too: it required the
  documented `probavi-evidence-verify@vX.Y.Z` to equal the release, but
  `spec/evidence` is a separate module tagged independently, and this
  release does not touch it. Its pin is now held to the newest
  `spec/evidence` tag the changelog names, which is what is actually
  true, and a release no longer drags a meaningless module tag along.

## [0.3.0] - 2026-08-05

### Added

- **Ready-made Homebrew formulae attached to every release**, one per
  binary, with both architectures selected automatically. **There is no
  hosted Probavi tap** — decided 2026-08-05, for the same reason there is
  no apt repository: one more thing to host and keep in step, for little
  gain over a checksummed download. The formulae name no tap, so
  `brew tap-new` plus a `curl` per formula gives a working `brew install`
  in a tap of your own (`docs/packaging.md` §5.2).

  **No signed `.pkg`, and none is needed.** Homebrew downloads without
  setting the quarantine attribute, so Gatekeeper does not block the
  binaries — while a `.pkg` distributed any other way would need a
  Developer ID certificate, notarisation on every release, and Apple
  credentials in CI: a paid account and a new long-lived secret, for a
  CLI tool whose users already have `brew`. `docs/packaging.md` §5 states
  the other side of that trade too — downloading a release tarball
  directly *does* get quarantined, and how to clear it.

  Note the split is the opposite of the container image's, deliberately:
  installing a second formula is one command, while composing a derived
  Docker image is a Dockerfile plus a build plus a registry. Adapter
  formulae depend on the core, unversioned, and on nothing else; the core
  formula depends on nothing at all, so verifying an evidence log stays a
  one-formula install.

  Formulae are rendered from the release's own `SHA256SUMS`, never from
  recomputed checksums, so one can only pin what the release actually
  published — a missing entry stops the render rather than yielding a
  formula that fails on a user's Mac. CI renders them on every pull
  request, syntax-checks the Ruby, and proves the missing-checksum guard
  fires. It earned that on the first run: the initial templates produced
  Ruby that did not parse.

  `docs/packaging.md` §5.1 states the cost of that decision rather than
  hiding it: a release tarball downloaded **directly** is quarantined by
  macOS, and Gatekeeper refuses it until `xattr -d com.apple.quarantine`
  clears the flag. Homebrew does not set the attribute, so §5.2 has no
  such step. A signed, notarised `.pkg` would remove it everywhere, in
  exchange for a paid Apple account and a signing certificate to guard —
  a second long-lived secret, which is what the whole packaging set
  avoids.

  A gate holds this honest: nothing in the README, the packaging document
  or the formulae may name `probavi/tap/…` outside a comment. It is a
  plausible line to write and an install command nobody can run, which is
  the worst kind of documentation error — it looks tested.

- **Distribution packages for every release**: `.deb`, `.rpm` and `.apk`
  for amd64 and arm64, plus a `PKGBUILD` and a Gentoo ebuild that build
  from source. `docs/packaging.md` is normative for what they contain.

  One package per binary, matching the release archives: `probavi` plus
  `probavi-adapter-<engine>`. **`probavi` declares no hard dependency at
  all** — `probavi evidence verify` reads a log and a public key and needs
  no runtime, so an auditor who installs it to check a log must not have a
  container engine pulled onto their machine. A sandbox runtime belongs to
  whichever *provider* the drill config names; `apt` installs `Recommends`
  by default, so a container engine sits in `Suggests` or it is a hard
  dependency wearing a different hat.

  Adapter packages depend on `probavi`, unversioned, and on nothing else —
  in particular **no engine client**, because the engine's own tools run
  inside the sandbox image, not on the drill host.

  **No Probavi apt or yum repository, and no packaging GPG key.** Hosting
  one means a second long-lived signing key to guard, in a project whose
  trust proposition is how it handles the first — the key that signs
  evidence. Instead every artifact carries a **sigstore build-provenance
  attestation**, which proves the file came from this repository's release
  workflow and needs no key from anyone (`gh attestation verify`). Signing
  the `.deb` files would be close to theatre anyway: `dpkg` does not check
  package signatures by default.

  **A new CI job builds the packages and installs them** on Debian,
  Fedora and Alpine, then asks each install to resolve an adapter for
  real. It exists because building a package proves nothing about whether
  it works — and it caught precisely that: `nfpm` expands environment
  variables in scalar fields but **not** in a content path, so the first
  version produced packages that installed cleanly with the adapter at a
  literal `/usr/bin/probavi-adapter-${ADAPTER}`, where the core’s `PATH`
  lookup would never find it. The recipes are now rendered with
  `envsubst` before nfpm sees them, which removes the distinction.

  Four gates in `internal/docs` hold the recipes to the decisions behind
  them: binaries on `PATH` and never in `/usr/libexec` (the FHS instinct
  that would break every drill), no engine client and no version pin in
  the adapter dependency, no hard dependency on the core package, and the
  hand-written Arch and Gentoo recipes covering every adapter the
  generated manifest declares. All were checked to fail when violated.

- **A container image**, `ghcr.io/probavi/probavi`, built for
  `linux/amd64` and `linux/arm64` on every release, plus
  `docs/docker.md` — normative for what the image is and what running it
  costs.

  One image carrying the core and every in-repo adapter, deliberately not
  the per-binary split the archives and packages use: adapters run as
  child processes of the core and must share its filesystem, so separate
  images would only compose through a `COPY --from` Dockerfile the user
  writes.

  **The document leads with the consequence rather than burying it.** The
  docker sandbox provider creates *sibling* containers, so a containerised
  Probavi needs a daemon it can reach — and bind-mounting the host socket
  to give it one grants root-equivalent access to that host. The
  alternative, `DOCKER_HOST=ssh://…`, is stated beside it, and the
  container is explicitly **not** presented as the recommended
  deployment: the plain binary needs neither a socket nor a credential.

  `kubectl` is absent on purpose. The Kubernetes provider needs a
  kubeconfig and RBAC to create Jobs — an in-cluster deployment with a
  service account, not a container holding a socket. Bundling it would
  suggest the two are one shape.

  Verified by running a real drill from inside the image against the host
  daemon: sandbox created, `pg_dump` backup restored, both checks passed,
  a `probavi-evidence/2` record appended with both build digests, sandbox
  destroyed, zero orphans — and the log then verified both by the image
  and by the independent verifier. That run is also what confirmed the
  file-visibility rule now in §4.1: the backup must be readable by the
  *Probavi container*, not by the daemon's host, because `put_file` is a
  `docker cp` from the client's own filesystem.

  Three gates in `internal/docs` keep the image honest: the runtime
  packages each shipped feature needs, the unprivileged user, and both
  base images pinned by digest. All three were checked to fail when
  violated.

  One claim was corrected before it shipped. The first draft said HTTPS
  notifications fail without the `ca-certificates` package; measuring it
  showed the Alpine base already carries `ca-certificates-bundle`, so
  public HTTPS works without it. The package stays for the two reasons
  that survive measurement — the dependency is stated rather than
  inherited from a base image that may change, and `update-ca-certificates`
  is how an operator trusts a private CA (§9) — and the Dockerfile, the
  document and the gate all say that instead.

- **The core writes evidence schema v2**: every record now carries
  `adapter.digest` — the adapter executable that performed the restore —
  and `env.probavi_digest` — the `probavi` binary that signed the result.
  Schema v2 is frozen (`docs/evidence-schema.md` §11.2).

  A record already named the adapter and its version; it could not say
  which *build*. Two materially different builds could produce records
  claiming the same provenance, which is exactly the question an auditor
  asks when a restore is disputed. `adapter.version` cannot answer it:
  it is a number the adapter reports about itself.

  **An unreadable executable records null and never fails the drill.** A
  record with a null digest still proves the restore; a drill that died
  because a hash could not be taken proves nothing. Both paths are tested.

  The hashing lives on the core side of the adapter boundary. The protocol
  client exposes the executable it resolved and knows nothing about the
  record format — `sha256:` is an evidence-schema convention, and
  `internal/adapter` deliberately does not import `internal/evidence`.

  `log_v2.jsonl` joins the published conformance vectors, carrying both
  forms deliberately: a record with the digests populated, and an
  infrastructure failure whose `adapter.digest` is null because the
  adapter never resolved. It verifies offline with only the committed
  public key — by this repository's writer *and* by the independent
  verifier that shares no code with it. `log_v1.jsonl` is byte-frozen
  alongside `log_v0.jsonl`: a record written under a published version is
  never regenerated (§10), and a test now holds both.

- **The independent verifier accepts `probavi-evidence/2`**, and a new
  test pins its supported set to the versions the published JSON Schema
  declares — in both directions.

  §10 has always obliged a verifier to support every published version,
  for the lifetime of the format. Nothing enforced it. The specification
  could publish a version `spec/evidence` refuses, which is how an auditor
  ends up holding a log the independent verifier calls INVALID for no
  reason but a stale allow-list; the reverse — a version silently dropped
  — would be worse, because records already written would stop verifying.
  Both are now build failures.

  Covered by construction rather than by assertion about a map: a v2
  record signed the way §6 prescribes verifies against the committed
  public key, with the digests populated *and* null, since §3 makes them
  nullable so an unreadable executable never costs a drill its record. A
  log whose writer moved from v1 to v2 mid-file chains straight through,
  which is what a real upgrade produces. `probavi-evidence/3` is still
  refused, so the allow-list grew by one entry rather than into a
  wildcard. `spec/evidence` holds its 100% statement coverage.

- **Evidence schema v2 (`probavi-evidence/2`): `adapter.digest` and
  `env.probavi_digest`** — spec and JSON Schema; no writer emits v2 yet,
  and `docs/evidence-schema.md` §11.1 lists what still has to land before
  one may.

  A record named the adapter and its semantic version but carried no
  **build identity**, so two materially different builds could produce
  records claiming the same provenance — indistinguishable to the auditor
  those records exist for. `adapter.version` cannot close this: it is a
  number the adapter reports about itself, and the CI gate below reduces
  the drift without removing it, and says nothing at all about a
  third-party adapter.

  Both fields were taken in one version rather than the adapter alone. The
  same argument applies verbatim to the orchestrator — the core chooses
  the sandbox, runs the checks and signs the record — and §10 makes every
  field addition a major bump, so deferring the symmetric half would have
  cost a second migration for every verifier. Both are nullable: an
  unreadable executable must never cost a drill its signed record.

  The attestation limit is written into §3 rather than implied. The digest
  covers the bytes of the file the core selected, hashed before launch. It
  does not prove those bytes are the instructions that ran — a file
  swapped between hashing and `exec` would go unnoticed, and closing that
  window means reading `/proc/<pid>/exe`, which does not exist on every
  platform Probavi supports.

  **A pre-existing defect surfaced and is fixed here:** the §3 worked
  example declared `probavi-evidence/0` while carrying
  `drill.pitr_target`, a combination the published JSON Schema rejects —
  the example was never moved to v1 when that field was added, so a reader
  copying it as a starting point would have produced records their own
  verifier refuses. The example is now a v2 record, and a new gate in
  `internal/spec` validates it against the schema on every run, so the
  normative document and the schema derived from it cannot drift again.
  That gate caught a malformed digest in this very change before it
  reached review.

- **A CI gate that will not let an adapter's source change without its
  `adapterVersion` moving** (`internal/tools/adapterversion`, wired into
  `ci.yml` for pull requests).

  The constant is not bookkeeping: each adapter reports it through the
  protocol and the core signs it into every evidence record as
  `adapter.version`. Nothing forced it up, so two materially different
  adapter builds could publish records claiming the same provenance —
  indistinguishable to the auditor those records exist for.

  What counts as a change is a **deny-list, not an allow-list**, so a file
  type nobody has thought of yet fails closed. Only four things under an
  adapter directory are known not to reach its binary and are excluded:
  `*_test.go`, anything under `testdata/`, `README.md`, and `adapter.json`
  (read from disk by the capabilities generator, never compiled in). An
  adapter that grows a `//go:embed` is already covered.

  Two limits are stated in the tool rather than implied. It cannot see a
  Go toolchain change, which is pinned by `go.mod` and would alter every
  binary at once — a repository-wide event that should *not* push every
  adapter's semantic version up, or the number stops meaning anything. And
  it says nothing about which bytes produced a given record: that is build
  identity, and the evidence schema carries no digest today.

  The escape hatch is a pull-request label, `adapter-version-exempt`, not
  a commit marker — a change that genuinely cannot alter behaviour should
  be waved through where a reviewer can see the waiver. The failure
  message names the label, so nobody has to go looking for it.

- Translated README introductions in Hungarian, German, French, and
  Spanish (`README.hu.md`, `README.de.md`, `README.fr.md`,
  `README.es.md`), matching four of the shipped CLI locales — an operator
  who reads Probavi's diagnostics in their language can now read what
  Probavi is in the same language. Deliberately narrow (`docs/i18n.md`
  §7): only the stable spans of `README.md` are translated — what Probavi
  is, why it exists, the non-goals. Status, install, examples, and every
  capability inventory stay English-only, because a translated copy of
  them is a claim nobody can keep in sync; `docs/capabilities.json`
  remains the single machine-readable statement of what ships. The
  specs in `docs/` are normative and stay English-only.

  Translations are pinned to the English bytes they were made from: each
  file records the SHA-256 of every span it covers, and the new
  test-only `internal/docs` package fails the build when an English edit
  leaves a translation behind, when a pin outlives its span, when a
  translation smuggles in a version claim, or when the language row and
  the committed files disagree. Same principle as the catalog gates of
  `docs/i18n.md` §4: a translation may exist here only while a machine
  can prove it is current. Terminology follows each language's shipped
  CLI catalog, so the README and the terminal agree. All four texts have
  since been through the linguistic review recorded under *Changed*
  below; native-speaker feedback remains welcome and is folded in as it
  arrives (docs/i18n.md §5).

- The independent evidence verifier has a tagged, pinnable release:
  `spec/evidence/v0.2.0`. It lives in its own Go module, so it carries its
  own `spec/evidence/vX.Y.Z` tags and versions independently of the
  `probavi` binary — until now it had no tags at all, and
  `@latest` resolved to a pseudo-version of `main`, which meant the one
  artifact whose whole purpose is independent verification could not be
  named in an audit. Pin it when the verification itself has to be
  reproducible:

  ```sh
  go install github.com/probavi/probavi/spec/evidence/cmd/probavi-evidence-verify@v0.2.0
  ```

  `@latest` keeps working and stays the recommended default for casual use.

- **`spec/evidence/v0.3.0`** — the independent verifier is retagged with
  this release because it changed materially: it accepts
  `probavi-evidence/2`, which the core now writes. Pinning
  `spec/evidence/v0.2.0` would pin a verifier that rejects every record
  produced from this release onward. The two tags move together from now
  on whenever the verifier changes; the schema version, not either tag,
  remains the compatibility contract (evidence-schema.md §10).

### Changed

- **A full linguistic review of every translated surface** — all 23 locale
  catalogs and all four README translations — landing 170 catalog
  corrections and the terminology and typography rules behind them
  (`docs/i18n.md` §8, new and normative).

  The headline finding is a product-level one, not a wording one:
  **nineteen of the twenty-three catalogs used the same word for a *drill*
  and for a *game-day*.** Both render as "exercise" in most European
  languages, so a localized operator could not tell one restore proof from
  an exercise made of many. Where the collision exists the game-day is now
  named `game-day` — a term already untranslated in every catalog — while
  the drill keeps the language's own word. Two further distinctions the
  product depends on are now stated and applied: *restore* against
  *recovery/recoverability*, and the frozen protocol *conformance checks*
  against a drill's *validation checks*.

  The rest are ordinary translation defects, each verified against the
  English source: `hard wall-clock limit` had been flattened to "time
  limit" in twenty catalogs, dropping the fact that the limit is on real
  elapsed time; Swedish said "dependencies to a failed member" where the
  English says *dependents of*; five catalogs left a bare adjective where
  the noun it modified had been dropped; Danish had a wrong-gender pronoun
  and a wrong-gender article; Greek left an English word (`mode`) inside a
  Greek sentence, and Greek and Irish both described the frozen check list
  with the word for *frozen solid*. In the READMEs: Hungarian rendered
  "row counts" as *ordinal numbers*, Spanish rendered "data freshness"
  with the word used for food and inverted the range it appears in,
  German used *Korruption* — bribery, not data corruption — and both
  German and Hungarian closed their opening typographic quote with an
  ASCII `"`.

  Three of the four open questions from the translations' own review notes
  are answered in `docs/i18n.md` §8 rather than left to the next
  translator: the drill/game-day and restore/recovery splits above, and
  French spacing — the README takes the non-breaking space French
  typography requires, the catalogs keep a plain space, because terminal
  output is grepped and copied.

- **Specs:** `docs/adapter-protocol.md` §6.2 and `docs/evidence-schema.md`
  §3 now state the `created_at` contract that neither of them carried: the
  adapter may report any RFC 3339 instant, and the core converts it to the
  evidence record's UTC millisecond form by truncation — never rounding, so
  a backup is never recorded as newer than it is. An unparseable value is
  an `adapter_crash` verdict, never a lost record.

  The gap was real and reachable: the evidence schema requires exactly
  millisecond precision, the protocol required nothing, the protocol's own
  example showed a second-precision instant, and `probavi adapter
  conformance` accepts any RFC 3339 — so a third-party adapter could pass
  "15/15 conformant" and then end every drill with "evidence record could
  not be written" after a successful restore. The four in-repo adapters
  already emit the millisecond form, which is why CI never saw it.

  No wire change and no version bump for either contract: nothing required
  of adapters is tightened, and no adapter that conforms today stops
  conforming. The core-side normalization that makes this true is a
  separate change.

### Fixed

- **The documented checksum command verified nothing, and said it was
  fine.** `nfpm` spells a pre-release `0.3.0~rc.1` — correct version
  ordering, since `~` sorts before the final release — but GitHub will
  not keep a `~` in a release asset's filename. The file uploaded as
  `probavi_0.3.0.rc.1_amd64.deb` was therefore checksummed under a name
  nobody could download, so `sha256sum -c SHA256SUMS --ignore-missing`,
  the command the release notes print, skipped **every package** and
  exited 0. A green tick for something it never looked at, in a product
  whose whole proposition is verifiable artifacts. Package filenames are
  now normalised where they are produced, and any name a release asset
  could not keep is a hard error. The version inside the package is
  untouched, so the ordering still holds.

- **The container image was published under a tag no document names.**
  `github.ref_name` is the git tag, so the workflow pushed
  `probavi:v0.3.0` while `docs/docker.md` told readers to
  `docker pull ghcr.io/probavi/probavi:0.3.0` — a 404 for every one of
  them, and invisible to CI, because the push succeeds and the
  documentation is prose. The image now carries the version without the
  leading `v`, matching the archives and the documentation.

  Both were found by cutting `v0.3.0-rc.1` and inspecting what it
  produced, which is what a release candidate is for.

- **The rendered `PKGBUILD` and ebuild were unusable**, and would have
  shipped attached to the first release that produced them. `envsubst`
  with no argument substitutes *every* `${...}` it finds and replaces the
  unset ones with nothing, so a PKGBUILD came out with `${pkgdir}`,
  `${srcdir}` and `${pkgbase}` erased — `cd "/probavi-"`, a download URL
  with no version in it, `-X main.version=`. It built cleanly into a
  release asset; the first person to notice would have been an Arch user
  running `makepkg`. Every render now names the variables it fills.

- **A pre-release tag produced invalid recipes.** `makepkg` rejects a
  hyphen in `pkgver` and portage's grammar wants `_rc1`, so `0.3.0-rc.1`
  is renamed to `0.3.0rc1` and `0.3.0_rc1` for those two — while the
  download URL keeps the tag that was actually pushed, which the naive
  rename would have broken. `nfpm` needed nothing: it already emits
  `~rc.1`, the form that sorts *before* the final release. Found by
  rendering the recipes for a release-candidate tag before cutting one.

  Three gates: a recipe must survive rendering with its own shell
  variables intact, every `envsubst` call must carry a SHELL-FORMAT
  argument, and a source recipe must build its download URL from the tag
  rather than from the version.

- **A downloaded release could not run a single drill.** The release
  workflow built `./cmd/probavi` and nothing else, but the core resolves
  `probavi-adapter-<name>` on `PATH` (AGENTS.md §2.1) — no config
  override, no bundled fallback, no search directory. So every published
  archive contained an orchestrator with nothing to orchestrate, and the
  only working install path was the Quickstart's `git clone` + `go build`.
  README had no install section at all.

  A release now publishes **one archive per binary**: `probavi` plus a
  separate `probavi-adapter-<engine>` for each adapter, on the same four
  platforms, through the same reproducible chain (`CGO_ENABLED=0`,
  `-trimpath`, empty build id, deterministic tar/gzip), all covered by one
  `SHA256SUMS`. Twenty archives per release instead of four, deliberately:
  an adapter is a separately installable thing, distro packaging splits
  the same way, and if adapters ever move to their own repositories
  (AGENTS.md §6) these artifact names do not change, so no install breaks.

  The adapters deliberately get no `-X main.version`. Each already carries
  its own version — the `adapterVersion` const it reports through the
  protocol, which lands in every signed evidence record as
  `adapter.version` and moves independently of the release tag. A second,
  disagreeing number on the same binary would leave an auditor deciding
  which one is authoritative. The generated release notes instead list
  each adapter's version, read straight from `docs/capabilities.json`, and
  state that the compatibility contract is neither number but the adapter
  protocol version negotiated at handshake.

  `README.md` gains an **Install** section: verify against `SHA256SUMS`,
  take the core plus an adapter per engine, put both on the same `PATH`.
  It also records what an auditor needs, which is less — `probavi evidence
  verify` reads a log and a public key, so the core alone suffices.

  The workflow enumerates adapters with a glob, so a new adapter ships
  without anyone editing CI. Two new gates in `internal/docs` keep that
  honest: the set of `adapters/*` directories must equal the set of
  adapters `docs/capabilities.json` declares — a directory the manifest
  does not know about would otherwise be built and published as a Probavi
  adapter — and the workflow must still derive its list from that glob, so
  the first gate keeps proving something about the release. Both were
  verified to fail when violated, not merely to pass today.

- The German usage block had one line running past the width the rest of
  the block wraps at, which shows in a terminal as a ragged paragraph. It
  is rewrapped; the block now measures exactly what the English does.

  Found by a systematic review pass over the translated surfaces —
  terminology against each catalog's own vocabulary, register, line widths,
  format verbs. It is not the native-speaker review `docs/i18n.md` §5 asks
  for, and that one is still owed; what it found is recorded as follow-up
  work rather than acted on where the call belongs to a native speaker.
- A `target.pitr.target_time` in the future is refused at config load. A
  drill can only prove recovery to an instant that has happened; an engine
  handed a future target simply recovers as far as it can, so the drill
  quietly proved something other than what the config asked for. The usual
  cause is a typed year or month, and catching it before a sandbox exists
  costs nothing.

  Targets within a minute of now are accepted, so ordinary clock skew
  between the host that wrote the config and the one running the drill
  cannot fail a drill.

  The diagnostic is translated into all 23 locale catalogs, as the gates of
  `docs/i18n.md` §4 require. **The 22 non-Hungarian translations ship
  without a native-speaker review pass** (§5); that review is owed, and
  corrections will follow.

- A recycled pid no longer makes a dead sandbox owner look alive. The
  orphan sweep decided ownership from the pid alone, so when the process
  that created a sandbox died abnormally and an unrelated process later
  inherited its pid, the sweep read "alive" and left the sandbox — holding
  restored production data — until that pid happened to be free during some
  later sweep.

  The pid label and the remotehost marker now carry an owner id: the pid,
  plus a token that a process inheriting the pid cannot match. The token is
  the process start time, which two processes sharing a pid cannot share,
  because the second started after the first exited.

  Linux only, and safe elsewhere by construction: where the operating
  system does not offer a start time cheaply, the id is the bare pid and
  the sweep falls back to the previous rule — the same answer as before,
  never the destructive one. An id written before this change is a bare pid
  too, so existing sandboxes keep being judged exactly as they were.

  The separator is a dash, not a colon: these ids become Kubernetes label
  values, where a colon is invalid — a test pins the id against that shape
  so the constraint cannot be broken from a unit test's blind side.
- The evidence log's directory entry is now flushed when the store opens.
  Every append fsyncs the file, which promises its bytes reached the disk —
  but the name pointing at those bytes lives in the parent directory, and
  for a newly created log that entry could still be in cache. A crash there
  lost the whole file, fsynced record and all: for an append-only log, the
  proof that a drill ran at all.

  One directory sync per drill, not per record. A filesystem that does not
  support syncing a directory (EINVAL) is not a reason to refuse to run a
  drill, so that one error is passed over; any other is reported rather
  than a durability guarantee being claimed that the store cannot make.

- Four small correctness items found during the audit:

  - `Timings.validate` ranged over a map, so a record with several negative
    phases named a different field on each run. Diagnostics a trust product
    prints have to be reproducible for whoever is comparing two logs.
  - The adapter environment could carry a variable twice when
    `source.credential_env` named a baseline one (`PATH`, `HOME`, `LANG`,
    `TZ`), leaving which value the adapter saw to exec's last-wins rule
    rather than to the §2.5 allow-list.
  - `checks.Result` carried a `Duration` nothing ever read, measured with a
    clock that ignored the injected one. The evidence schema records
    per-phase timings, not per-check ones, so the field is gone rather than
    published.
  - `evidence keygen` did not fsync the key files it wrote. A signing key
    that never reached a platter leaves a log nobody can verify and a
    signer nobody can rotate away from, because the records referencing it
    already exist.
- Three README claims had gone stale, all in the understating direction:
  the sandbox list omitted the `remotehost` provider that shipped
  2026-08-01, the design principles still called bare hosts future work,
  and the localization paragraph described Hungarian as "the first
  supported national language (further EU languages arrive per the
  ROADMAP)" while all 24 official EU languages were already shipping.

  `docs/capabilities.json` is generated from the code and CI-checked for
  drift, and AGENTS.md §5.8 makes it the only permitted source of
  capability claims for downstream surfaces — but nothing tied the
  README itself to it. `internal/docs` now does: every shipped adapter and
  sandbox provider must appear in the README, and a line that both names
  one and describes it as future work ("later", "planned", "arrives", …)
  fails the build. The rule reads only lines naming a shipped capability,
  so ordinary roadmap prose is untouched.

- A cancelled drill is now recorded as `cancelled`. `classify` mapped only
  `context.DeadlineExceeded` to a verdict, so Ctrl-C or SIGTERM produced
  whatever the dying adapter last managed to say — usually
  `adapter_crash`. The signed record therefore blamed a third party's
  adapter for the operator's own interrupt, in a document written to be
  read by an auditor, and `ROADMAP.md`'s "SIGTERM → cancelled record" was
  not true of any adapter that did not catch the signal in time.

  The drill's context now outranks the adapter's parting words in both
  directions: a deadline is a `timeout`, a cancellation is `cancelled`, and
  the adapter's message is kept inside the record either way. Teardown is
  told the matching reason, as the protocol §6.4 vocabulary expects.
- Both evidence verifiers read a log line into memory before applying the
  §4 size ceiling, so a file containing no newline at all was bounded only
  by the machine's memory. That is a poor property for the one part of
  Probavi designed to be pointed at a file someone else produced: `probavi
  evidence verify` and the standalone `probavi-evidence-verify` exist so an
  auditor can check a log they were handed.

  The size rule now bounds the read itself, in both implementations,
  written separately as the two-implementation rule requires: a line past
  the ceiling is an INVALID verdict at that line number and its remaining
  bytes are never gathered. Verdicts and line numbering are unchanged for
  every log that was valid before.

  The record-level size checks that used to sit after parsing are gone with
  it — the boundary that enforces the rule is now the read, and keeping a
  second, unreachable copy of it would be a branch no test could enter.

- `probavi adapter conformance` could abort with a harness error instead of
  reporting verdicts. The driver treated **any** stdin write failure as a
  suite-side failure, so an adapter that exited before the request landed —
  a cancelled run, an operator's Ctrl-C, or an adapter that answers and
  exits quickly — produced `write request: broken pipe` and exit 2 ("the
  suite could not be run to completion"). An adapter author saw the tool
  break for behaviour their adapter got right.

  A closed stdin is now no verdict by itself, which is what the core's own
  protocol client has always done: §2.1 lets an adapter stop the moment it
  sees EOF, and §2.3 makes "exited without a final response" a crash, so
  the read loop and the exit status decide what happened. `internal/conformance`
  is deliberately an independent implementation of the protocol, so it gets
  its own rule rather than a shared helper — the divergence CI surfaced is
  exactly what that independence is for.
- **Security:** the k8s and remotehost providers no longer put per-command
  environment values on the command line. Both passed `env NAME=value` to
  the command they ran, so a database password a check needs was readable
  from the process list — on the drill host and inside the pod for k8s, on
  the drill host and on the target for remotehost. The docker provider's
  half of this was fixed in the previous release entry; this completes it.

  Neither provider has an out-of-band environment channel (`kubectl exec`
  has no environment flag, ssh's `SendEnv` depends on the target's
  `AcceptEnv`), so the values now travel through stdin: the command runs
  under a shell prelude that reads exactly N `NAME=value` lines, exports
  each, and execs the command, whose own stdin continues untouched after
  those lines. Both providers already require `sh`, as `put_file` does.

  A value containing a newline cannot be expressed in a line protocol and
  is rejected rather than silently truncated — exporting the tail of a
  credential as a second variable would be the worse failure. The rejection
  never echoes the value.

  The `Descriptor.Constraints` of both providers — and therefore
  `docs/capabilities.json` — now describe the stdin channel instead of the
  exposure.

- **Security:** resolved database passwords no longer reach the docker
  provider's command line. `internal/checks` refuses `{{password}}` in an
  `sql_runner` argv template because "a password in argv would leak into
  process listings" — and the provider then passed the value as
  `docker exec -e NAME=value`, putting it in the drill host's process list
  for every local user to read. The value now travels in the docker CLI's
  own environment and only the variable's name appears in argv.

  The k8s and remotehost providers still have this exposure: `kubectl exec`
  has no environment flag and ssh's `SendEnv` depends on the server's
  `AcceptEnv`. It is now declared in both providers' `Descriptor.Constraints`
  and therefore in `docs/capabilities.json`, so the difference between the
  providers is published rather than discovered. A fix is designed and
  tracked separately.

- **Security:** an adapter could name any environment variable of the core
  process in `connection.password_env` and have its value handed to a
  process it controls inside the sandbox — exfiltration through a field
  meant for a database password. The name is now resolved against the same
  allow-list the adapter's own environment is built from (protocol §2.5):
  the core-generated ephemeral secret, or a variable the drill declared in
  `source.credential_env`. Anything else resolves to empty and is logged.
- Orphan detection was Linux-only, and releases ship macOS binaries. All
  three sandbox providers decided whether a sandbox's creating process was
  still running by stat-ing `/proc/<pid>`; on macOS that path does not
  exist, so the check failed for every pid and **every labeled sandbox
  looked orphaned**. Since the sweep runs at the start of every drill, a
  starting drill destroyed the running sandbox of any concurrent one on the
  same host — including parallel game-day members — mid-restore. The
  docker provider's own comment promised the opposite.

  Liveness is now decided by signalling the process with signal 0, which
  delivers nothing and only asks the kernel whether the pid exists and
  whether we may signal it. `EPERM` counts as alive: a process owned by
  another user is running, and treating "may not signal" as "gone" is the
  destructive answer. The check lives in `internal/sandbox` behind an
  injectable seam, so each provider's sweep decision is now unit-tested for
  both answers instead of depending on the host's filesystem layout.

  Unchanged: a recycled pid still looks alive, so an orphan can survive
  until its pid is free. That errs toward leaving a sandbox behind rather
  than destroying a live one.

- A drill whose composed record the store refused now leaves a **degraded
  record** instead of nothing (`docs/evidence-schema.md` §7.1, new). §7 has
  always required that every started drill end in exactly one appended,
  signed record; until now an unrepresentable value anywhere in the record
  broke that rule outright, and the drill vanished from the log — which
  reads exactly like a drill that was never scheduled.

  The replacement carries only what the core itself produced — drill
  identity, environment, total duration, `outcome: error` with
  `error.code: internal` and a message naming both the rejection and the
  verdict that was reached — and drops everything an adapter or the
  configuration supplied, since one of those values is why the record was
  refused. It uses no new fields, so no verifier needs to learn about it.

  Deliberately narrow: only shape rejections are retried. A store that
  cannot write is not a record the core can fix by rewriting it, and a
  second attempt would bury the real error. If even the degraded record
  fails, the original "left no evidence" error surfaces as before.

  A degraded record is a bug report, not a verdict — it is logged at error
  level and never claims `pass`.
- A drill that restored a backup successfully could end with **no evidence
  record at all** — exit 5, the failure mode `internal/core`'s package
  comment calls the highest-severity bug — because values an adapter
  reports were copied into the record without being checked against what
  the record accepts. `evidence.Record.Validate` rejects; it does not
  repair. Three reachable inputs did it:

  - `created_at` at second precision (valid RFC 3339, and the form the
    protocol's own example showed) — rejected as "not RFC 3339 UTC with
    millisecond precision",
  - a NaN phase timing — the `< 0` guard is false for NaN, and
    `int64(math.Round(NaN*1000))` is the most negative int64 there is, so
    the record was rejected for a negative duration,
  - a negative `size_bytes`.

  `validateProvisionResult` now holds the provision response to everything
  the record will demand of it: `created_at` is parsed and normalized to
  the schema's UTC millisecond form (truncated, never rounded), timings
  must be finite, non-negative and representable, `size_bytes`
  non-negative. A violation is an `adapter_crash` verdict **with** a
  signed record, which is what the boundary is for.

  Also accepted, here and in `probavi adapter conformance`: RFC 3339's
  lowercase `t`/`z` designators, which
  `docs/schemas/adapter/provision-response.json` has always declared valid
  while Go's `time.RFC3339` layout rejects them — an adapter whose output
  validates against the published schema must not fail certification.

- Probavi could sign records that fail Probavi's own published schema.
  `docs/schemas/evidence/record.json` constrains `error.code` to fourteen
  values; the core copied whatever code the adapter returned, and
  `Record.Validate` only checked that it was non-empty. An adapter
  answering `{"code":"banana_peel"}` produced a chain-valid, signed record
  that `probavi evidence verify` reports VALID while a schema check reports
  INVALID — the one contradiction a trust product cannot ship.

  The vocabulary now has a single home in `internal/evidence` (thirteen
  codes from the adapter protocol's §5 registry plus schema-defined
  `check_failed`), the core normalizes an unregistered code to `internal`
  and keeps the original in the message, and a schema test pins the Go list
  to the published enum in both directions so they cannot drift.

  It is normalization rather than rejection on purpose: refusing the record
  would trade a wrong code for no evidence at all, which is the worse
  failure.
- Non-ASCII failure text could make a completed drill leave **no evidence
  record**. Two producers of record fields measured in characters what the
  record layer measures in bytes, or cut a string without regard for
  encoding:

  - `core.sanitizeMessage` capped `error.message` at 500 *runes* against a
    512-*byte* limit, so an adapter reporting an engine error in an
    accented language — 400 characters, 800 bytes — was rejected;
  - `checks.truncateDetail` sliced `checks[].detail` at a byte offset,
    splitting a rune whenever engine stderr crossed the cap with non-ASCII
    text, and the invalid UTF-8 was rejected.

  Either one meant exit 5 after a successful restore. Both now use
  `evidence.TruncateLine`, which truncates on byte length at a rune
  boundary, alongside the exported `MaxDetailBytes` / `MaxErrorMessageBytes`
  caps — the mismatch between a producer's private constant and the
  schema's real limit was the bug, so the limits now have one home. The
  helper is swept across every budget and every UTF-8 stride, and a
  regression test drives a full drill with non-ASCII text through the real
  store.

- The open-core boundary in `ROADMAP.md` said "proving a **single drill**
  stays free forever". It was written on 2026-07-31, before game-days
  existed, and read as if `probavi gameday` — multi-database,
  dependency-ordered orchestration — were part of the commercial
  organisational layer. It never was: game-days shipped on 2026-08-02 as
  Apache-2.0 core and are a full free feature with no member limit. The
  boundary is now stated by what stays free rather than by scale, the
  README's license enumeration names game-days (plus notifications and
  metrics) explicitly, `docs/gameday.md` says it where a game-day user
  reads it, and `AGENTS.md` §6 declares the commercial list exhaustive so
  the ambiguity cannot come back. No licensing change — a wording
  correction to match what has always shipped.
- The README's status paragraph said "Released as **v0.1.0**" after
  `0.2.0` had shipped, while the install note two sections below already
  explained why `v0.2.0` is the version to use. The landing page of a
  trust product understating its own released version is exactly the
  drift the capabilities manifest exists to prevent, one surface up.

## [0.2.0] - 2026-08-03

### Changed

- **Breaking — the module path is now `github.com/probavi/probavi`.** The
  repository moved from `aafeher/probavi` to the `probavi` organisation on
  2026-08-03. GitHub redirects the old path, so clones and links keep
  working, but a Go module is identified by what its `go.mod` declares, not
  by where it is served from: without this change the canonical URL would
  have been the one address the project could not be installed from. Both
  modules moved — the core and `spec/evidence`, the independent verifier
  that lives in its own module so that the toolchain, not discipline,
  forbids it importing `internal/`. Update imports and install commands:

  ```sh
  go install github.com/probavi/probavi/spec/evidence/cmd/probavi-evidence-verify@latest
  ```

  **`v0.1.0` is not installable under the new path and never will be.** Its
  `go.mod` declares the old module path, and Go checks that a module says
  what it was asked for, so building `github.com/probavi/probavi@v0.1.0`
  fails with a path mismatch. Retagging cannot fix it: `proxy.golang.org`
  and `sum.golang.org` have already recorded that version, and both are
  immutable by design — re-pointing the tag would replace a clear error
  with a checksum-mismatch security error. Use
  `github.com/aafeher/probavi@v0.1.0`, which still resolves and builds, or
  move to `v0.2.0` under the new path. The `v0.1.0` GitHub release and its
  binaries are unaffected; only module resolution is.

### Fixed

- The README's status paragraph said "Released as **v0.1.0**" after
  `0.2.0` had shipped, while the install note two sections below already
  explained why `v0.2.0` is the version to use. The landing page of a
  trust product understating its own released version is exactly the
  drift the capabilities manifest exists to prevent, one surface up.

- `probavi adapter conformance` usage text now documents exit code `2`.
  The command has always returned it when the suite cannot be driven to
  completion — an adapter that fails to exec, a stdout that cannot be
  written — but the help text listed only `0`, `1`, and `3`, so a CI
  pipeline branching on the documented set would have treated a suite
  that never ran as an unrecognized status. Surfaced while building the
  CLI contract table for `docs/capabilities.json`, which reads the exit
  codes from the same table the binary dispatches from. All 23 locale
  catalogs carry the new clause. **It shipped without a native-speaker
  review pass** (docs/i18n.md §5); that review is still owed, and a
  correction will follow in a later release if one is needed.

### Added

- Generated capabilities manifest: `docs/capabilities.json`
  (`probavi-capabilities/1`), the machine-readable statement of what
  Probavi can do in this repository — adapters with the engine versions
  CI actually restores from, sandbox providers with their parameters and
  isolation properties, built-in checks, the CLI commands with their
  exit-code contract, notification transports, available locales, the
  three contract versions, and the non-goals a consumer must never
  contradict. Its consumer contract is `docs/capabilities.md`
  (normative), its schema `docs/schemas/capabilities/capabilities.json`,
  and it is versioned independently of the binary like the adapter
  protocol and the evidence schema.

  It exists because downstream surfaces — the website reads this
  repository as a submodule — had no machine-readable source for
  capability claims and were writing them from README prose, which is
  exactly how a trust product ends up overstating what it does. Every
  fact is read from the code that implements it: the adapters' own probe
  goldens, the sandbox provider descriptors, the check registry, the CLI
  command table, the notification constants, the embedded locale
  catalogs, and the frozen contract version constants. The generator
  refuses to publish a claim the repository does not back — an adapter
  whose probe declares a source kind its manifest does not name, an
  engine version that does not appear in the image the integration suite
  pulls, a document path that no longer exists, an unknown maturity
  value — and a fifth CI gate ("Capabilities manifest") regenerates the
  file and fails on any diff. Output is deterministic and carries no
  timestamp or build metadata, so a diff always means a capability
  changed. `probavi` gains no new subcommand: the manifest describes the
  repository, not the binary.

- Independent evidence verifier (`spec/evidence`, evidence schema §12).
  Verifying a Probavi evidence log no longer depends on Probavi: a
  second implementation of the format, written from
  `docs/evidence-schema.md` alone, ships as the dependency-free
  `probavi-evidence-verify` tool, installable on its own with
  `go install github.com/probavi/probavi/spec/evidence/cmd/probavi-evidence-verify@latest`.
  It lives in a separate Go module, so the toolchain — not convention —
  forbids it importing Probavi's own evidence code. Until now the only
  thing checking the hash chain and the signatures was the code that
  wrote them; both implementations now agree on every published schema
  version and on tampered input, down to the failing line number. The
  worked example moved from `internal/evidence/testdata/` to
  `docs/schemas/evidence/examples/` and is published as a conformance
  vector anyone can verify against. **No evidence-format change:** no
  field, serialization rule, or record byte is affected, and the frozen
  example logs are byte-identical.

- Internationalized CLI output (spec docs/i18n.md): the usage text and
  CLI diagnostics are now localizable, with Hungarian (`hu`) as the
  first national language. The locale comes from
  `PROBAVI_LANG → LC_ALL → LC_MESSAGES → LANG` (POSIX order, no new
  flags or config keys); English remains the default and the fallback
  for anything unknown. Catalogs are zero-dependency embedded JSON
  keyed by the English text itself, and CI gates enforce completeness,
  staleness, and format-verb parity per language — a partially
  translated language cannot ship. Machine contracts are never
  translated: evidence records, JSON summaries, the adapter protocol,
  notification payloads, and structured logs stay English.
  Configuration-validation diagnostics (drill and game-day files) are
  part of the translated surface: `probavi run --config broken.yaml`
  explains the problem in the operator's language, with config keys and
  locators kept verbatim.
- DR game-day orchestration (`probavi gameday`, spec docs/gameday.md):
  multi-database restore exercises in dependency order. A game-day
  config references normal drill files as members with `depends_on`
  edges; each member runs the full drill pipeline — sandbox, restore,
  checks, its own signed evidence record, metrics, notifications — so
  the evidence schema is untouched and members stay independently
  runnable. Dependents of a failed member are skipped with a recorded
  reason (cascading), independent branches always run to completion,
  and cancellation leaves signed `cancelled` records for running
  members. Execution is sequential by default; `max_parallel` opts in
  to bounded concurrency, with a load-time guard rejecting members
  that share an evidence log while allowed to overlap. The one-line
  JSON summary lists every member with its record location
  (evidence path + seq) and reports the end-to-end wall clock — the
  service-level recovery time. Exit codes: 0 all passed, 1 a member
  drill failed, 2 errors/cancellation left members unproven, 5 a
  member's record could not be written.
- Webhook notifications (`notify` config section, docs/notifications.md):
  one JSON POST per configured webhook after the evidence record is
  signed, carrying the `probavi-notification/1` payload — a signpost to
  the record (outcome, check counts, restore timing, sequence number),
  never a substitute for it. URLs come from config or, for token-bearing
  endpoints, from the environment (`url_env`) and are redacted from all
  logs and errors; optional HMAC signing (`secret_env`,
  `X-Probavi-Signature-256`) lets receivers authenticate pushes. An `on`
  filter narrows delivery per outcome; the default — every outcome —
  keeps dead-man's-switch receivers working. Delivery is bounded (60 s
  budget, 3 attempts, no redirects), runs outside the drill timeout so
  cancelled drills still notify, and never changes the drill's verdict
  or exit code. The payload has a machine-readable schema
  (`docs/schemas/notification/payload.json`) validated in CI.
- SQL Server adapter (`adapters/mssql`, `probavi-adapter-mssql`):
  restores native `BACKUP DATABASE` artifacts (`bak`, `bak_dir` kinds)
  under the drill's target name, with the file list read from the backup
  and every logical file `MOVE`d to sandbox paths. The sandbox starts
  idle and the adapter owns the engine: SQL Server cannot run without a
  superuser password, and a password in sandbox params would enter the
  signed evidence record — so the drill engine uses a documented public
  constant confined to the zero-ingress sandbox, the mssql analog of the
  postgres trust overwrite and the mysql empty root password. sqlcmd's
  dialect quirks are absorbed declaratively (`-I` for double-quoted
  identifiers, a `SQLCMDINI` startup script for undecorated rows), so
  builtin checks work unchanged. Conformance 15/15.
- MongoDB adapter (`adapters/mongodb`, `probavi-adapter-mongodb`):
  restores `mongodump --archive` backups — plain or `--gzip`, the
  compression sniffed from the artifact bytes — with
  `mongorestore --stopOnError`, so partial restores fail loudly. Source
  kinds: `mongodump` (one archive file) and `mongodump_dir` (newest file
  in a directory). Checks are mongosh `--eval` expressions carried by the
  declared sql_runner template; the core stays engine-free, and the
  adapter passes all 15 conformance checks. Third engine, zero core
  changes.
- `remotehost` sandbox provider: restore drills on dedicated hosts that
  cannot run any container runtime, over plain SSH + systemd
  (`docs/sandbox-bare-host.md`). One sandbox is one transient systemd
  slice plus one per-drill workspace; every command — including the
  engine the adapter starts — runs as a transient unit inside the slice,
  so resource caps bound the whole sandbox and stopping the slice kills
  the entire process tree. Cleanup is three-layered (destroy on every
  outcome, host-scoped orphan sweep, target-side deadline timer that
  survives a vanished drill host). The target is selected with
  `PROBAVI_SSH_TARGET` in the environment only; connection details never
  enter drill config or evidence records.
- Remote Docker over SSH: the docker sandbox provider is documented and
  CI-proven against remote daemons selected with `DOCKER_HOST=ssh://…` —
  drills run on the remote machine while backups stream through the SSH
  connection, never a published port. The endpoint lives in the
  environment only; connection details never enter evidence records.

### Fixed

- The docker provider's `put_file` lands files owned by the identity
  exec commands run as (root-run chown after the copy), matching the k8s
  and remotehost providers, where the exec user creates the file by
  construction. Previously `docker cp` preserved the host file's numeric
  uid, so on images with a non-root default user (SQL Server runs as
  `mssql`) the copied backup was unreadable by the engine and the mode
  step failed outright. `put_file` on the docker provider now requires
  `sh` in the image, like the other providers always did.
- The docker orphan sweep is host-scoped now (matching the k8s provider):
  sandboxes carry a `com.probavi.host` label, and when several drill
  hosts share one daemon, a host can no longer mistake another host's
  live drill for a dead orphan and sweep it mid-run.

## [0.1.0] - 2026-08-01

First tagged release. Everything below is new.

### Added

- `probavi run`: config-driven restore drills — disposable sandbox up,
  backup restored by an engine adapter, validation checks, guaranteed
  teardown, and exactly one signed evidence record per started drill, on
  every path including crashes and cancellation. Cron/CI-friendly exit
  codes; no built-in scheduler by design.
- **Adapter protocol v0** (`docs/adapter-protocol.md`, frozen): engine
  adapters are external processes speaking line-delimited JSON on
  stdin/stdout, acting on the sandbox only through core-mediated verbs
  (`exec`, `put_file`). Machine-readable JSON Schemas for every message
  shape in `docs/schemas/adapter/`.
- **PostgreSQL adapter**: `pgdump`, `pgdump_dir` (logical), `pgbackrest`
  (physical) sources; point-in-time recovery on pgBackRest sources.
- **MySQL/MariaDB adapter**: `mysqldump`, `mysqldump_dir` (logical),
  `xtrabackup` (Percona XtraBackup, physical) sources.
- Point-in-time recovery drills: `target.pitr` drill config with exactly
  one of `target_time` (absolute) or `target_age` (relative, resolved at
  drill start); the resolved instant is recorded in evidence as
  `drill.pitr_target`.
- Sandbox providers: **Docker** (zero-ingress defaults: no published
  ports, `--network none`) and **Kubernetes Job** (no service-account
  token, cluster-side cleanup backstop); both drive the respective CLI,
  label every resource, and sweep orphans on startup.
- **Evidence store** (`docs/evidence-schema.md` v1, frozen): append-only
  JSONL, RFC 8785 canonical bytes, SHA-256 hash chain, ed25519 signatures.
  `probavi evidence verify` proves a log offline with only the public key;
  `probavi evidence keygen` generates key pairs. Machine-readable schema
  covering all published record versions in `docs/schemas/evidence/`.
- Validation checks: `service_healthy`, `table_exists`, `row_count`,
  `freshness`, and user-defined SQL assertions — engine-agnostic via the
  adapter-declared `sql_runner` template, redaction-safe by construction.
- `probavi adapter conformance`: the frozen 15-check protocol conformance
  suite against a simulated sandbox — no container runtime needed; the
  mechanical definition of done for third-party adapters, with the
  developer guide in `docs/adapter-development.md`.
- `probavi adapter probe`: resolve an adapter and print its capabilities.
- Prometheus textfile metrics per drill, including rolling restore-duration
  quantiles (p50/p95/max over the last 100 restores) for RTO trend
  alerting.
- `probavi version`: prints the binary version and the contract versions
  the build speaks.

[Unreleased]: https://github.com/probavi/probavi/compare/v0.37.1...HEAD
[0.37.1]: https://github.com/probavi/probavi/compare/v0.37.0...v0.37.1
[0.37.0]: https://github.com/probavi/probavi/compare/v0.36.4...v0.37.0
[0.36.4]: https://github.com/probavi/probavi/compare/v0.36.3...v0.36.4
[0.36.3]: https://github.com/probavi/probavi/compare/v0.36.2...v0.36.3
[0.36.2]: https://github.com/probavi/probavi/compare/v0.36.1...v0.36.2
[0.36.1]: https://github.com/probavi/probavi/compare/v0.36.0...v0.36.1
[0.36.0]: https://github.com/probavi/probavi/compare/v0.35.0...v0.36.0
[0.35.0]: https://github.com/probavi/probavi/compare/v0.34.0...v0.35.0
[0.34.0]: https://github.com/probavi/probavi/compare/v0.33.0...v0.34.0
[0.33.0]: https://github.com/probavi/probavi/compare/v0.32.0...v0.33.0
[0.32.0]: https://github.com/probavi/probavi/compare/v0.31.0...v0.32.0
[0.31.0]: https://github.com/probavi/probavi/compare/v0.30.0...v0.31.0
[0.30.0]: https://github.com/probavi/probavi/compare/v0.29.0...v0.30.0
[0.29.0]: https://github.com/probavi/probavi/compare/v0.28.0...v0.29.0
[0.28.0]: https://github.com/probavi/probavi/compare/v0.27.0...v0.28.0
[0.27.0]: https://github.com/probavi/probavi/compare/v0.26.0...v0.27.0
[0.26.0]: https://github.com/probavi/probavi/compare/v0.25.0...v0.26.0
[0.25.0]: https://github.com/probavi/probavi/compare/v0.24.0...v0.25.0
[0.24.0]: https://github.com/probavi/probavi/compare/v0.23.0...v0.24.0
[0.23.0]: https://github.com/probavi/probavi/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/probavi/probavi/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/probavi/probavi/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/probavi/probavi/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/probavi/probavi/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/probavi/probavi/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/probavi/probavi/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/probavi/probavi/compare/v0.15.0...v0.16.0
[0.15.0]: https://github.com/probavi/probavi/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/probavi/probavi/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/probavi/probavi/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/probavi/probavi/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/probavi/probavi/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/probavi/probavi/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/probavi/probavi/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/probavi/probavi/compare/v0.7.1...v0.8.0
[0.7.1]: https://github.com/probavi/probavi/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/probavi/probavi/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/probavi/probavi/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/probavi/probavi/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/probavi/probavi/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/probavi/probavi/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/probavi/probavi/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/probavi/probavi/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/probavi/probavi/releases/tag/v0.1.0
