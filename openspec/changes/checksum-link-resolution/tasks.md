# Tasks

## 1. Failing tests first

- [ ] 1.1 Add `internal/imageurls/TestCheckAcceptsDotSlashChecksumLink`. Use a new recorded directory `testdata/vendor/fedora-dotslash/45/` with `Fedora-Cloud-Base-Generic-45-1.5.x86_64.qcow2`, `Fedora-Cloud-45-1.5-x86_64-CHECKSUM` and an `index.html` that links both as `href="./…"`, copied from the fcix mirror's listing form. `CheckImage` must report current with the CHECKSUM file's hash. Record how it fails today (expected: FAILED, "the directory listing links no checksum file in that directory").
- [ ] 1.2 Add `internal/image/TestExtractChecksumLinksResolvesRelativeForms`, a table over a base `https://mirror.example/pub/fedora/45/images/`. `SHA256SUMS`, `./SHA256SUMS` and `/pub/fedora/45/images/SHA256SUMS` each give `<base>SHA256SUMS`. `../SHA256SUMS` gives `https://mirror.example/pub/fedora/45/SHA256SUMS`. `https://other.example/SHA256SUMS` is dropped. An href `url.Parse` rejects (e.g. `%zzSHA256SUMS`) is skipped. Record which rows fail today.
- [ ] 1.3 Add `internal/image/TestExtractChecksumLinksOwnFileWithDotSlash`: the Arch-style listing with `./` hrefs, where the image's own `.SHA256` file comes after another one, returns the own file first. Record how it fails today.
- [ ] 1.4 Add one row to `internal/imageurls/TestChecksumLinksOutsideDirectoryIgnored`: an absolute-path href `/other/SHA256SUMS` on the test host. Run the whole test before the fix and record that it passes (guard).

## 2. Resolve links

- [ ] 2.1 In `extractChecksumLinksFromHTML`, parse `baseURL` once and resolve each href with `ResolveReference` (design decision 1). Keep a link only when its scheme is `https` and its host equals the base host (decision 3), and skip an href that doesn't parse. Match the own file by the upper-cased `path.Base` of the resolved path (decision 2). If `extractHostFromURL` has no caller left, remove it. Verify: 1.1, 1.2 and 1.3 pass; 1.4 and every existing test in `internal/image` and `internal/imageurls` still pass.
- [ ] 2.2 milestone.md: on M3.1's "absolute-path hrefs resolve to `dir//pub/…`" note, add that M1.22 resolves hrefs with `ResolveReference`, and that pull's directory filter is still open. Verify: the note names M1.22.

## 3. Checks, review, result

- [ ] 3.1 `gofmt -l .` empty; `go vet ./...` and `go vet -tags integration ./...` clean; `golangci-lint run` 0 issues (with a build made with Go 1.27.4 if the installed one can't load the module); `go test -count=1 ./...` passes; `openspec validate checksum-link-resolution --strict` passes.
- [ ] 3.2 Real vendors: `go run ./cmd/image-urls-check --check` reports all 8 OK from the Mac, and a small Go program run against two fcix mirror URLs (e.g. `forksystems.mm.fcix.net`) used as the directory finds their `./` CHECKSUM link. Record the output.
- [ ] 3.3 Testbed: on m4800 (.71), `vmherd pull fedora:44` and `vmherd pull arch:latest` with a fresh cache verify their checksums. Record the output.
- [ ] 3.4 Independent review with `code-reviewer` and `security-audit` (this changes which checksum URLs downloads trust). Record each finding as fixed or rejected with the reason.
- [ ] 3.5 Tick M1.22 in milestone.md with its Result note and update the M1 done count in the Progress table, in the same commit.

## Workflow follow-up

- Release v0.5.1 with `scripts/release.sh`. v0.5.0 stays an unreleased tag ("never retag", `release.yml`). The `image-urls` job of v0.5.1's release run is M1.22's "Done when" check: record its link on task 3.5's line.
- Record run 52301113979 (failed, found M1.22) and the v0.5.1 run on `image-url-guidance` task 4.5, then archive `image-url-guidance` before this change, so that its `release-image-urls` spec is in place first.
- Archive this change (spec `images`), pointing M1.22's link at `openspec/changes/archive/<date>-checksum-link-resolution/`.
