# Proposal

Implements **M1.22 — The release check rejects `./` checksum links, so v0.5.0 wasn't published** (milestone.md, M1).

## Why

The v0.5.0 release run ([52301113979](https://github.com/boyadzhievb/vmherd/actions/runs/52301113979)) failed in its `image-urls` job. Both Fedora rows reported "the directory listing links no checksum file in that directory", so no binaries were built or published. `download.fedoraproject.org` redirects each request to a nearby mirror. Most US mirrors link the checksum file as `./Fedora-Cloud-44-1.7-x86_64-CHECKSUM`. vmherd joins the directory URL and that href as strings, and the release checker refuses the resulting `…/images/./…` path as "not directly in the directory". The release can't be cut until links are resolved properly.

## What Changes

- Checksum links in a directory listing are resolved the way a browser resolves them: `X`, `./X` and an absolute path to the same directory all give `<directory>/X`. `..` segments are resolved too, instead of being left in the URL.
- An image's own checksum file (Arch's `<image>.SHA256`) is still tried first when the listing links it as `./<image>.SHA256`.
- The release check accepts a `./` link to a checksum file in the image's directory, so the Fedora rows pass on mirrors that use them.
- Unchanged: links to another host are dropped, the release check still refuses checksum files outside the image's directory (including percent-encoded `../`), and links are resolved against the image URL the Herdfile or the guide names, not the mirror's URL.

Out of scope:
- Applying the release checker's directory filter to `vmherd pull` (noted on M3.1).
- Verifying Fedora's signed CHECKSUM (M3.3).
- Mirrors that link checksum files by full URL on their own host. They stay dropped as another host, as today, and no mirror sampled does this.

**How Vagrant does it:** Vagrant never reads a directory listing. A box's checksum comes from its catalog metadata, or from `box_download_checksum` set by the user. vmherd has no registry by design, so it finds the checksum in the vendor's listing, and has to read links the way the listing's author meant them.

## Capabilities

### New Capabilities
None.

### Modified Capabilities
- `images`: a new requirement, "Checksum links resolve as in a browser".

## Impact

- `internal/image/download.go`: `extractChecksumLinksFromHTML` resolves each href with `net/url` and matches the own file by the resolved file name. `vmherd pull` and the release checker both use it.
- `internal/image/checksum_discovery_test.go`: new link-resolution tests.
- `internal/imageurls/`: a new recorded vendor listing with `./` links and a checker test. The existing outside-directory tests are kept as guards.
- `milestone.md`: M1.22 links this change. The M3.1 note about absolute-path hrefs gets a pointer to M1.22.
- The fix ships as v0.5.1. The v0.5.0 tag stays unreleased, as `release.yml` says: "never retag".
