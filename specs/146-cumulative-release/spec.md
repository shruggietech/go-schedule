# S146 Cumulative release of cancellation and parallel workflows

**Feature Branch**: codex/146-cumulative-release

**Created**: 2026-12-25

**Status**: Implemented

**Delivery**: PR #509, commit 65216e9, [public v2.1.0 and discovery source](delivery.md) and [verification](verification.md) for #508.

**Issue**: [#508](https://github.com/shruggietech/go-schedule/issues/508)

## User Scenarios & Testing

### User Story 1 - Understand the release (Priority: P1)

An operator can decide whether to install v2.1.0 using accurate release notes, an explicit current-store warning and a comparison of supported capabilities. An operator with a schema 24 or 25 store must know it will be refused without automatic conversion or deletion.

### User Story 2 - Obtain the packages (Priority: P1)

An operator can download the matching Windows, Linux or macOS package and its checksum from the latest release. Staging failure leaves the release private. A changed candidate invalidates previous inspection.

### User Story 3 - Find current guidance (Priority: P2)

A visitor can follow current release links to instructions for exact cancellation, success joins and optional recovery and cleanup. Earlier releases retain their own immutable evidence.

## Requirements

- FR-001. Explain active run ownership, independent branch settlement, recovery and cleanup, portable versions and current-only state. Keep shared execution deferred under S127.
- FR-002. Bind the comparison, notes and changelog to one tag. Preserve prior public discovery until promotion.
- FR-003. Deliver seven platform packages, Windows manifest and checksums through the existing staging and promotion workflows from the accepted source. Preserve existing untested native disclosures.
- FR-004. Align latest release, repository and website discovery after publication. Never rewrite an existing tag or asset.

## Success Criteria

- SC-001. Each available platform package has one public checksum and an unambiguous release identity.
- SC-002. All current discovery surfaces select the published release with its capability and compatibility limits.
- SC-003. Historical evidence remains unchanged and no clustered execution is introduced.

## Clarifications

### Session 2026-12-25

- The owner authorized the full S146 release, including both source merges, tagging, draft staging and public promotion without additional input. Existing package integrity and automation checks remain in force.
- Use v2.1.0 for additive capabilities under the current-only prelaunch policy. No upgrade migration, operator desktop access or change to the S127 disposition is included.
