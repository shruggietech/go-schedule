# S146 verification

## Analysis, 2026-12-25

FR-001 maps to T001/T003, FR-002 to T002/T003, FR-003 to T004/T005 and FR-004 to T006/T007. SC-001 covers US2, SC-002 covers US1/US3 and SC-003 applies throughout. The lifecycle inventory treats publication actions as workflow evidence. Tasks describe the source and evidence they produce. No missing requirement, duplicate outcome, unresolved ambiguity or constitution conflict remains.

## Preparation checkpoint, 2026-12-25

The initial automation gate rejected an extra release-note heading. The storage warning and native testing disclosure now appear in the required Highlights list. The updated notes digest and comparison check passed.

The full foreground `sh scripts/verify.sh all` passed all eight gates in 751.410 seconds on Windows. This includes race tests, the desktop build, 193 frontend tests, coverage, 25 exported documentation pages, 97 automation cases and 30 public adapter cases. Additional headless Playwright runs passed 12 website and 39 desktop cases. No installed desktop, service or keyring was exercised. The release source, GitHub formatting and lifecycle checks passed. Only the completion record follows these local tests.

## Package and publication inspection, 2026-12-25

Read-only inspection checked all six archives, 19 Go binary build identities across all seven packages and 21 packaged README, license and changelog files against the tag. All binaries carry the selected build version and expected OS and architecture. Sixteen embed the matching Git revision, some with a modified workspace flag during staging. Three Wails executables omit the revision. Source attribution also relies on the tagged workflow and the verified asset inventory. The macOS bundle identifier and short version match. Windows candidate provenance, MSI product code, size and digest agree. The repository version verifier confirmed desktop fixed fields 2.1.0.0, string fields 2.1.0 and matching MSI ProductVersion and File.Version.

The anonymous latest endpoint selected release 497842101. All nine unauthenticated downloads matched the recorded sizes and digests. The eight package and manifest hashes matched SHA256SUMS.txt. The previous v2.0.3 release retained its original notes and nine asset identities. Attended native GUI, keyring and full workstation interoperability remain untested under the standing waiver. See [delivery](delivery.md) for exact identities.

## Discovery checkpoint, 2026-12-25

The full foreground `sh scripts/verify.sh all` passed all eight gates in 744.420 seconds on Windows. This includes race tests, the desktop build, 193 frontend tests, coverage, 25 exported documentation pages, 97 automation cases and 30 public adapter cases. Additional headless Playwright runs passed 12 website and 39 desktop cases. The local site build selected v2.1.0. Release notes, changelog, comparisons and review digests are byte-identical to the tag. The post-promotion website build selected the new comparison while the guides still named the previous release. The reconciliation updates those guide references. Final integration and public deployment are tracked in [#508](https://github.com/shruggietech/go-schedule/issues/508).
