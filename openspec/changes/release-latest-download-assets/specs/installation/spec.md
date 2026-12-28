## Purpose

How a user gets vmherd onto a Linux host: the release files a download can rely on, the install commands the README documents, and the host access vmherd needs once installed.

## ADDED Requirements

### Requirement: Releases publish version-free download names
Every release SHALL publish, for each built architecture, `vmherd-linux-<arch>.tar.gz` and `vmherd-linux-<arch>.tar.gz.sha256` next to the versioned `vmherd-<tag>-linux-<arch>.tar.gz` files. The version-free archive SHALL hold the same bytes as the versioned one, and its `.sha256` SHALL name the version-free file, so `sha256sum -c` passes on it as downloaded.

#### Scenario: Workflow produces both names
- **WHEN** `release.yml` packages a build for linux/amd64 or linux/arm64
- **THEN** it writes the versioned archive and its `.sha256`, plus the version-free archive and a `.sha256` computed over the version-free file name
- **Test:** test/tooling/TestReleaseWorkflowPublishesVersionFreeAssets

#### Scenario: Latest release download
- **WHEN** a user downloads `https://github.com/boyadzhievb/vmherd/releases/latest/download/vmherd-linux-amd64.tar.gz` and its `.sha256` from a release made after this change
- **THEN** both answer, and `sha256sum -c vmherd-linux-amd64.tar.gz.sha256` reports `OK`
- **Test:** none yet — GitHub release assets; shown by the v0.5.2 release and the install run on m4800 (task 4.3)

### Requirement: README install commands use published files
Every `releases/latest/download/` file the README links or downloads SHALL be a name the release workflow publishes. The README's install example SHALL verify the archive with its `.sha256` before unpacking it.

#### Scenario: README names match release assets
- **WHEN** `go test ./...` runs
- **THEN** it fails if a `latest/download` file name in `README.md` is not one `release.yml` produces for its build matrix, naming the README link and the names that are produced
- **Test:** test/tooling/TestReadmeDownloadURLsMatchReleaseAssets

#### Scenario: Install example checks the checksum first
- **WHEN** a user follows the README's install example
- **THEN** it downloads the archive and its `.sha256`, runs `sha256sum -c`, and only unpacks and installs after it passes
- **Test:** test/tooling/TestReadmeInstallVerifiesChecksum

### Requirement: README states when vmherd uses sudo
The README's prerequisites SHALL say that vmherd runs some commands through `sudo`, which ones, that a terminal session asks for the password, and that scripts, CI or commands run over `ssh` without a terminal need passwordless sudo for them.

#### Scenario: Running without a terminal
- **WHEN** a user reads the README before running vmherd from a script, CI or `ssh host vmherd …`
- **THEN** the prerequisites say that sudo can't ask for a password there, so those commands need passwordless sudo, and that dropping sudo for libvirt calls is planned
- **Test:** test/tooling/TestReadmeExplainsSudoUse
