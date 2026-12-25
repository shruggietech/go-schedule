# Verify S146

Use Go 1.27, Node 26, Bash, the locked desktop and site dependencies, and the native build prerequisites. Run `sh scripts/verify.sh all`, `go run ./scripts/release-source-check -root . -repository shruggietech/go-schedule -tag v2.1.0` and `go run ./scripts/comparison-check -tag v2.1.0 -commit "$(git rev-parse HEAD)"`. Expect a coherent release identity and ten reviewed rows. After publication, compare the eight public artifact digests with SHA256SUMS.txt and visit the installation, comparison and first-task pages.
