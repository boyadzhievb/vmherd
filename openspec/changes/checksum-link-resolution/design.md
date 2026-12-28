# Design

## Context

`extractChecksumLinksFromHTML` (`internal/image/download.go`) turns every checksum href in a listing into a URL with `baseURL + href`, unless the href starts with `http`. `baseURL` is the image's directory, taken from the Herdfile or guide URL (`https://download.fedoraproject.org/…/images/`), not the mirror the listing came from. Two callers use the result:

- `vmherd pull` fetches the links in order and takes the first that lists the image. It applies no directory filter. Mirrors answer `…/images/./X` with 200, so pull works today.
- The release checker (`internal/imageurls/directory.go`) keeps only links that `isDirectlyInDirectory` accepts: same HTTPS host, no query or fragment, and a percent-decoded path that `path.Clean` leaves unchanged and whose parent is the directory. A `./` segment fails the `path.Clean` test, so on most US Fedora mirrors no link is left.

The own-file match (Arch's `<image>.SHA256` goes first) compares `strings.ToUpper(href)` with the image name as a prefix, so `./<image>.SHA256` falls into the generic SHA256 group.

## Goals / Non-Goals

**Goals:**
- Plain, `./` and absolute-path hrefs to the image's directory give the same clean URL in both callers.
- The checker's directory filter and the host check keep their current behaviour for every link that resolves outside the directory.

**Non-Goals:**
- A directory filter for `vmherd pull` (M3.1), and signature checks (M3.3).
- An HTML parser. `extractHrefTargets` stays as is: every listing sampled uses double-quoted hrefs.

## Decisions

1. **Resolve with `net/url` `ResolveReference` against the directory URL.** Parse `baseURL` once and resolve each href with `baseURL.ResolveReference(parsedHref)`. This handles `./`, `../`, absolute paths and full URLs per RFC 3986, so no case needs its own code. An href that `url.Parse` rejects is skipped, as a link to another host is today.
   - *Alternative:* strip a leading `./`. It fixes the mirrors seen today, but leaves `dir//pub/…` for absolute paths (the M3.1 note) and other relative forms, and adds a special case next to the general one.
   - *Alternative:* resolve against the listing's final URL (the mirror). That would make the mirror's host the one links are checked against. Today vmherd checks links against the host the user named, and the checksum fetch follows the vendor's redirect on its own. Keeping the user's URL as the base means the trust anchor doesn't change.
2. **Match the own file by the resolved file name.** Take `path.Base` of the resolved URL's path, upper-case it, and compare it with `<IMAGE>.`. Signature and unsupported-algorithm filters (`isChecksumFileName`) already look only at the last path segment, so they don't change.
3. **The host check uses the parsed URL.** `resolvedURL.Scheme == "https"` and `resolvedURL.Host == parsedBase.Host` replace the string prefix tests and `extractHostFromURL`. If nothing else calls `extractHostFromURL`, it is removed (no dead code).
4. **Percent-encoded segments stay encoded.** `ResolveReference` works on the escaped path, so `%2e%2e%2f` is not turned into `../` and resolved. The checker's `isDirectlyInDirectory` then decodes the path and refuses it, as it does today. `TestChecksumLinksOutsideDirectoryIgnored` guards this. It gains one row: an absolute-path href to another directory on the same host.

### Failure cases

| Case | Before | After |
|---|---|---|
| `./X` checksum link, `pull` | fetched as `dir/./X`, works on mirrors that normalise | fetched as `dir/X` |
| `./X` checksum link, release check | FAILED: "links no checksum file" | OK when X lists the image |
| `/same/dir/X` | `dir//same/dir/X`, refused by the checker | `dir/X`, accepted |
| `/other/X`, `../other/X`, `%2e%2e%2fother%2fX` | refused by the checker; `pull` fetches the odd URL | refused by the checker; `pull` fetches the clean resolved URL (same file the server served before) |
| `https://other-host/X` | dropped | dropped |
| href `url.Parse` rejects | joined as a string | skipped |
| No usable link left | existing "can't be verified" / "links no checksum file" errors | unchanged |

Nothing is removed or replaced: `pull` still writes to the cache only after the hash matches (M1.19 rule), and the checker writes files only for a verified replacement. Each image is handled on its own, so one image's listing can't affect another's.

## Risks / Trade-offs

- [`pull` now fetches a clean `../` target where it used to send the `..` to the server] → It's the same file a normalising server already served, still on the user's host, and the hash must still match. A directory filter for `pull` stays with M3.1.
- [A listing that relies on a `<base href>` tag] → Not handled today either. No vendor listing sampled has one.
- [Only one CI run shows the mirror behaviour] → The recorded listing in testdata copies the fcix mirror's `./` form. v0.5.1's `image-urls` job is the end-to-end check.
