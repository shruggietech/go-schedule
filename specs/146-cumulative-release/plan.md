# S146 implementation plan

Branch codex/146-cumulative-release. [Specification](spec.md) for [#508](https://github.com/shruggietech/go-schedule/issues/508).

## Decision and context

Use Go 1.27, Node 26 and the existing release and trusted-main promotion workflows. The added features preserve the v2 module and existing capability negotiation. A patch understates the feature set. The current-only prelaunch policy excludes historical store migration from the compatibility contract. Make the schema 26 boundary prominent. Leave S127 unchanged.

## Sequence

1. Prepare the tag-specific notes, health example, comparison, changelog and version-specific operator guidance in one reviewed PR. Keep discovery on the last public tag.
2. Bind the reviewed tree to the accepted main commit. Stage that exact annotated tag once. Inspect the actual packages and manifest, then promote using the standing native-testing waiver.
3. Verify latest anonymously and reconcile current discovery through a second PR. Preserve the frozen release records.

## Constitution check

I and II require unchanged automation, foreground verification and native CI. III requires accurate package, CLI, API and desktop guidance. IV has no changed scheduling path. V requires separate review branches, analysis, and explicit publication authority. The owner has authorized the full sequence. No new runtime code, dependencies, release-control changes, network listeners or interactive workstation actions.
