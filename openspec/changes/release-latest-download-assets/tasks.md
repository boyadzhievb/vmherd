# Tasks

## 1. Failing tests first

- [ ] 1.1 Add `test/tooling/TestReleaseWorkflowPublishesVersionFreeAssets` (design decision 4): parse `.github/workflows/release.yml` with `gopkg.in/yaml.v3`, read the build matrix and the Package step's `run` script, and require for each goos/goarch that the script writes `vmherd-<goos>-<goarch>.tar.gz` and runs `sha256sum` on that name. Record how it fails today (expected: no version-free name in the Package step).
- [ ] 1.2 Add `test/tooling/TestReadmeDownloadURLsMatchReleaseAssets`: every `releases/latest/download/<file>` in `README.md` is one of the version-free archive or `.sha256` names the matrix produces, and there is at least one such link. Record how it fails today (expected: nothing is produced, so every README link is reported).
- [ ] 1.3 Add `test/tooling/TestReadmeInstallVerifiesChecksum`: the README's install code block downloads a `.sha256`, runs `sha256sum -c`, and unpacks with `tar` only after that line. Record how it fails today (expected: no `.sha256` download and no `sha256sum -c`).
- [ ] 1.4 Add `test/tooling/TestReadmeExplainsSudoUse`: the README's `### Prerequisites` section has a sudo part that names `virsh`, says "passwordless", and mentions running without a terminal. Record how it fails today (expected: Prerequisites never mention sudo).

## 2. Release workflow and README

- [ ] 2.1 `release.yml` Package step: after the versioned archive and `.sha256`, copy the archive to `vmherd-${{ matrix.goos }}-${{ matrix.goarch }}.tar.gz` and write its own `.sha256` with `sha256sum` over the version-free name (decisions 1 and 2). Leave the upload and release steps as they are, since their globs already match. Verify: 1.1 passes, and a local run of the step's commands in a scratch directory (with a dummy `vmherd` file and `GITHUB_REF_NAME=v0.0.0`) gives four files whose two `.sha256` files both pass `sha256sum -c`.
- [ ] 2.2 README Install section (decision 3): the table links the version-free names; the example is `curl -fsSLO` of the archive and its `.sha256`, `sha256sum -c`, `tar xzf`, `sudo install -m 0755 vmherd /usr/local/bin/vmherd`, chained with `&&`; one line says the versioned files on the Releases page are for pinning a version. Verify: 1.2 and 1.3 pass.
- [ ] 2.3 README Prerequisites: a short "sudo" part after the `libvirt` group step. It names what vmherd runs through sudo today (`virsh`, `qemu-img`, disk and seed files under `/var/lib/libvirt/images`, `console-log`, tunnels for ports below 1024), says a terminal session asks for the password, that scripts, CI and `ssh host vmherd …` need passwordless sudo for those commands, and that dropping sudo for libvirt calls is planned (M2.8). No sudoers snippet (design Non-Goals). Verify: 1.4 passes.

## 3. Checks and review

- [ ] 3.1 `gofmt -l .` empty; `go vet ./...` and `go vet -tags integration ./...` clean; `golangci-lint run` 0 issues (with a build made with Go 1.27.4 if the installed one can't load the module); `go test -count=1 ./...` passes; `openspec validate release-latest-download-assets --strict` passes.
- [ ] 3.2 Independent review with `code-reviewer`, plus `security-audit` (this changes how users download and verify the binary). Record each finding as fixed or rejected with the reason.

## 4. Release and result

- [ ] 4.1 Release v0.5.2 with this change (CHANGELOG entry, annotated tag; the user pushes). Record the release run's link and that the release lists the four version-free files next to the versioned ones.
- [ ] 4.2 From the Mac: `curl -sSIL` on `releases/latest/download/vmherd-linux-amd64.tar.gz` and `…-arm64.tar.gz` (and their `.sha256`) answers 200. Record the output.
- [ ] 4.3 Testbed: on m4800 (.71), in a new empty directory, run the README's install example exactly as written, except installing into a scratch directory instead of `/usr/local/bin` (the `sudo install` line needs a password there), and run `./vmherd version`. Expect `sha256sum -c` `OK` and `vmherd 0.5.2`. Record the output.
- [ ] 4.4 Tick M3.12 in milestone.md with its Result note and update the M3 done count in the Progress table, in the same commit.

## Workflow follow-up

- Archive this change (new spec `installation`), pointing M3.12's link at `openspec/changes/archive/<date>-release-latest-download-assets/`.
