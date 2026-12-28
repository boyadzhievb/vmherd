# Proposal

Implements **M3.12 — The README's install command downloads a file no release has; the README doesn't say vmherd uses sudo** (milestone.md, M3).

## Why

The README's install links and its `curl … | tar xz` example use `releases/latest/download/vmherd-linux-amd64.tar.gz`, which answers HTTP 404. Releases have only ever published versioned names (`vmherd-<tag>-linux-<arch>.tar.gz`), so the documented install has never worked. Found while installing v0.5.1 on m4800 (2026-12-28).

The README also says nothing about `sudo`. vmherd runs every `virsh` call and several file commands through `sudo`. Without a terminal, sudo can't ask for a password and those commands fail with only "exit status 1", as `vmherd init` did over SSH on m4800.

## What Changes

- Every release also publishes `vmherd-linux-amd64.tar.gz` and `vmherd-linux-arm64.tar.gz`, each with a `.sha256` that names that version-free file. They have the same bytes as the versioned archives, which stay as they are.
- The README's install example downloads the tarball and its `.sha256`, runs `sha256sum -c`, and only then unpacks and installs. Its table links the same version-free names, and it says where the versioned files are for pinning a version.
- The README's Prerequisites gain a short sudo section: what vmherd runs through sudo today, that a terminal session gets a password prompt, that scripts, CI and `ssh host vmherd …` need passwordless sudo for those commands, and that M2.8 plans to remove sudo from libvirt calls.

Out of scope:
- Changing how vmherd uses sudo (M2.8).
- Signed checksums, provenance or an SBOM for releases (M3.9).
- Adding version-free files to past releases. `latest/download` only ever looks at the latest release, so the next release fixes the link.

**How Vagrant does it:** HashiCorp publishes versioned files on releases.hashicorp.com with a GPG-signed `SHA256SUMS`, and its install docs point to package repositories (apt, dnf, brew) instead of a "latest" link. vmherd has no package repository, so a stable GitHub `latest/download` link plus a checksum check is its one-line install. Vagrant itself needs no sudo for VirtualBox; vagrant-libvirt uses `qemu:///system` through libvirt group membership, which is where M2.8 takes vmherd.

## Capabilities

### New Capabilities
- `installation`: how a user gets vmherd onto a host: the release files a download can rely on, the documented install commands, and the host access vmherd needs.

### Modified Capabilities
None.

## Impact

- `.github/workflows/release.yml`: the Package step also writes the version-free archive and its `.sha256`. The upload and release steps already match `vmherd-*.tar.gz` and `vmherd-*.tar.gz.sha256`.
- `README.md`: the Install section and a new sudo part of Prerequisites.
- `test/tooling/`: new tests that read `release.yml` and `README.md`.
- `milestone.md`: M3.12 links this change.
- Needs a release (v0.5.2) before the README link works; the item's "Done when" is checked on that release.
