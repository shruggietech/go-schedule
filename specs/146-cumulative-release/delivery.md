# S146 delivery

## Scope and preparation

[Issue #508](https://github.com/shruggietech/go-schedule/issues/508) covers cancellation, parallel joins, recovery, cleanup, the dependency refresh and package discovery. The owner authorized both PRs, merging, tagging and public promotion. Clustered scheduling remains deferred under S127. The release requires schema 26 and refuses earlier stores without migration or automatic deletion.

[PR #509](https://github.com/shruggietech/go-schedule/pull/509) passed 22 checks and received a clean [automatic review](https://github.com/shruggietech/go-schedule/pull/509#issuecomment-8079077162). The reviewed head 489d3a1c7978529e53d94c2a5d3c86055dfe6bb9 and squash commit 65216e9efc3892109a0adf674c7ef33084ff18d2 share tree 318edb84e27a084e3ba4c22480a93bc7b4ac7d4f. [CI](https://github.com/shruggietech/go-schedule/actions/runs/51865383129), [CodeQL](https://github.com/shruggietech/go-schedule/actions/runs/51865383097) and [Pages](https://github.com/shruggietech/go-schedule/actions/runs/51865383073) passed on that main commit before the annotated v2.1.0 tag (object f97e44b1c1d7cd83a542b854bf64cd70f9edf404) was pushed.

## Staging and publication

[Release staging](https://github.com/shruggietech/go-schedule/actions/runs/51866314863) attempt 1 passed all seven jobs. Eight draft assets were inspected before [promotion](https://github.com/shruggietech/go-schedule/actions/runs/51867005295). [v2.1.0](https://github.com/shruggietech/go-schedule/releases/tag/v2.1.0), release 497842101, became public/latest at 2026-12-25T23:53:44Z. All eight retained their original IDs and digests. Promotion added SHA256SUMS.txt. Anonymous downloads matched the following inventory.

| Asset | ID | Bytes | SHA-256 |
| --- | ---: | ---: | --- |
| go-schedule_v2.1.0_darwin_amd64.tar.gz | 943396011 | 13054579 | a9dd5e90922a745ac4dd6f0847698afbd1e9a1bc7607477a4520364a529ea9b4 |
| go-schedule_v2.1.0_darwin_arm64.tar.gz | 943396014 | 12104036 | 29e533dc70389e648b29d51cc7f8219556f0000f2ce3f27fdccb46526c8b82d4 |
| go-schedule_v2.1.0_linux_amd64.tar.gz | 943396016 | 13239761 | d2f8764731e59fb3d057182aee7844a436169d4f70cae56b1d3fb6eba8c1c58c |
| go-schedule_v2.1.0_linux_arm64.tar.gz | 943396013 | 12021226 | 8acb530284adc5b16192aac4a22b3b424f7a54c58114b857d8111e6159137aef |
| go-schedule_v2.1.0_windows_amd64.msi | 943403964 | 25886720 | 6c9c4a7a2fdae0a7f318426ac42be5068a46315ac5ca25c7345c216e71131047 |
| go-schedule-desktop_v2.1.0_darwin_arm64.tar.gz | 943404641 | 18609949 | 6e2e071db187fee7c7b47ea8df7ab2d221eb63b17d47ca5e4bddcd570fb95332 |
| go-schedule-desktop_v2.1.0_linux_amd64.tar.gz | 943401776 | 26137815 | 8fcb1b3a9c8a51f43557d3a7d449060ab0513f90f20268dc237db1921d6bf4f5 |
| SHA256SUMS.txt | 943411054 | 844 | b3748b8e243d104d1ed3ac489e0743b4a2d651fee1115ecd5140a6fca6f40adb |
| windows-candidate-manifest.json | 943403963 | 449 | 0784b483805e4233d8f20972852b4c56806ff067861d7990217711dffd05b870 |

## Discovery

The preparation source kept public discovery on v2.0.3. The reconciliation source selects the published v2.1.0 comparison and updates the README, Windows and general installation guides, first-task walkthrough, desktop reference, website guidance and browser expectation together. The release records stay bound to the original tag. See [verification](verification.md).
