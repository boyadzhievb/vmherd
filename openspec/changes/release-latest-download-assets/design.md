# Design

## Context

`release.yml`'s Package step names the archive `vmherd-${GITHUB_REF_NAME}-<goos>-<goarch>.tar.gz` and writes `sha256sum "$ARCHIVE" > "$ARCHIVE.sha256"`, so the `.sha256` line names the versioned file. The upload step takes `vmherd-*.tar.gz` and `vmherd-*.tar.gz.sha256`, and the release step publishes `dist/vmherd-*.tar.gz` and `dist/vmherd-*.tar.gz.sha256`. Both globs already match a version-free name too. GitHub's `releases/latest/download/<file>` redirects to `<file>` in the latest non-draft, non-prerelease release, so it only works if every release publishes the same file name.

The README's sudo silence: vmherd shells out with `sudo` for `virsh` (all libvirt calls, `internal/libvirt/virsh.go`, `internal/vm/`, `internal/network/`), `qemu-img create`, `test -e` and `unlink` on disks, `install` and `rm -f` for the cloud-init seed under `/var/lib/libvirt/images`, `cat` of libvirt's root-only console log, `kill` of root-owned SSH tunnels (ports below 1024, which use `sudo -n`), and `iptables` for the cleanup of legacy port-forward rules. None of the `virsh` calls use `sudo -n`.

## Goals / Non-Goals

**Goals:**
- The README's one-line-style install works against every release from now on, and checks the download.
- A test catches the README and `release.yml` drifting apart again.

**Non-Goals:**
- Changing vmherd's sudo use (M2.8), or adding a sudoers snippet to the README: a `NOPASSWD` rule wide enough for every command above is close to full root, so the README only states the need.

## Decisions

1. **Copy, don't rename, in the Package step.** After the versioned archive and `.sha256` are written, `cp "$ARCHIVE" "vmherd-<goos>-<goarch>.tar.gz"` and `sha256sum "vmherd-<goos>-<goarch>.tar.gz" > "vmherd-<goos>-<goarch>.tar.gz.sha256"`. The versioned files stay unchanged for anyone who pins a version or already scripts against them.
   - *Alternative:* publish only version-free names. It breaks existing versioned links and makes it impossible to download a specific version by name.
   - *Alternative:* fix only the README with a `VERSION=` line. Rejected by the user (2026-12-28): no stable "latest" link.
2. **One `sha256sum` per name.** The version-free `.sha256` is computed over the version-free file, not copied from the versioned one, so its line names the file the user downloaded and `sha256sum -c` finds it.
3. **README install example.** Download the archive and its `.sha256` with `curl -fsSLO`, run `sha256sum -c vmherd-linux-amd64.tar.gz.sha256`, then `tar xzf` and `sudo install -m 0755 vmherd /usr/local/bin/vmherd`. It uses `&&` so a failed check stops it. `-O` keeps the file names `sha256sum -c` needs. The table keeps linking the version-free names, and one line says the versioned files on the Releases page are for pinning a version.
4. **Tests read the files, not the network.** In `test/tooling`, as the image guide tests do:
   - `TestReleaseWorkflowPublishesVersionFreeAssets` parses `release.yml` with `gopkg.in/yaml.v3` (already a dependency), takes the build matrix's goos/goarch pairs and the Package step's `run` script, and requires that the script writes `vmherd-<goos>-<goarch>.tar.gz` (as a literal, or as the `${{ matrix.goos }}-${{ matrix.goarch }}` template) and runs `sha256sum` on that name.
   - `TestReadmeDownloadURLsMatchReleaseAssets` collects every `releases/latest/download/<file>` in `README.md` and requires each file to be in the set of version-free names the matrix produces (archive and `.sha256`). It requires at least one link, so deleting the links doesn't pass silently.
   - `TestReadmeInstallVerifiesChecksum` reads the README's install code block and requires a `.sha256` download, a `sha256sum -c` line, and that the `tar` unpack comes after it.
   - `TestReadmeExplainsSudoUse` reads the Prerequisites section and requires a sudo part that names `virsh`, says "passwordless", and refers to M2.8 or to running without a terminal.

### Failure cases

| Case | What happens |
|---|---|
| Package step fails on the copy or the second `sha256sum` | `bash -e` fails the build job, so nothing is released (as for any build failure) |
| Release upload of one of the four new files fails | `action-gh-release` fails the release job; the release may be partial, as today for the versioned files. Re-run the job; it updates the same release |
| A user downloads with `latest/download` before the first release with this change | still 404, until v0.5.2 is published |
| `.sha256` doesn't match (corrupt or swapped download) | `sha256sum -c` prints `FAILED` and exits 1, and `&&` stops before unpacking |
| README edited to a name `release.yml` doesn't produce, or `release.yml` renamed | `go test ./...` fails, naming the link and the produced names |

Nothing is removed: versioned files stay, and no past release is changed.

## Risks / Trade-offs

- [Twice as many release assets] → Four small extra files per release. The release page lists both; the README explains which to use.
- [`latest/download` follows whatever release is newest] → That's the point of the link; users who need a fixed version use the versioned files, which the README mentions.
- [Text tests on the README are brittle] → They check only the facts the spec names (file names, the `sha256sum -c` step, the words sudo/virsh/passwordless), as the existing image guide tests do.
