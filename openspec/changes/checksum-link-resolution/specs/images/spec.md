## ADDED Requirements

### Requirement: Checksum links resolve as in a browser
vmherd SHALL resolve each link in an image's directory listing against the directory of the image URL named in the Herdfile or the image guide, as a browser does, so that `X`, `./X` and an absolute path to that directory name the same checksum file. An image's own `<image>.SHA256` file SHALL be tried first however its link is written. Links to another host SHALL still be dropped.

#### Scenario: Mirror links the checksum file as `./`
- **WHEN** `vmherd pull` reads a listing that links `./SHA256SUMS`, `SHA256SUMS` or `/<directory path>/SHA256SUMS`
- **THEN** each one names `<directory URL>SHA256SUMS`, with no `./` or `..` left in the URL, and the image is verified against it
- **Test:** internal/image/TestExtractChecksumLinksResolvesRelativeForms

#### Scenario: Own checksum file linked as `./`
- **WHEN** an Arch-style listing links `./<image>.SHA256` after other `.SHA256` files
- **THEN** the image's own file is tried first
- **Test:** internal/image/TestExtractChecksumLinksOwnFileWithDotSlash

#### Scenario: Release check on a mirror with `./` links
- **WHEN** the release check reads a Fedora directory whose listing links its CHECKSUM file as `./Fedora-Cloud-45-1.5-x86_64-CHECKSUM`, and that file lists the image
- **THEN** the image is reported OK, not FAILED with "the directory listing links no checksum file in that directory"
- **Test:** internal/imageurls/TestCheckAcceptsDotSlashChecksumLink

#### Scenario: Links outside the directory stay refused
- **WHEN** the release check reads a listing whose checksum links resolve outside the image's directory (`../44/SHA256SUMS`, percent-encoded `%2e%2e%2f44%2fSHA256SUMS`, or an absolute path to another directory)
- **THEN** none of them is fetched, and the image fails as before when no link is left
- **Test:** internal/imageurls/TestChecksumLinksOutsideDirectoryIgnored
