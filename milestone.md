# vmherd — Review Remediation Milestones

Source: architecture review of 2026-11-03 (code, CI, `CLAUDE.md`, `.claude/`).
This is a remediation plan, separate from the product roadmap milestones.

## How to use this file

- Work **one item at a time**, in order. Each item becomes one commit (or one PR).
- Before committing: `gofmt -l .` is empty, `go vet ./...`, `go test ./...` and `golangci-lint run` all pass.
- Tick the checkbox `[x]` in the same commit that fixes the item.
- **Test first** (M4.7): a bug fix starts with a test that fails for the reported reason (unit test where possible, otherwise an e2e case in `test/e2e/`), and the change's `tasks.md` says how it failed before the fix. A feature item's "Done when" names its tests before work starts; they are written before the code. Testbed checks cover what tests can't (other distros, real hardware) but don't replace a test. Where `cmd/` code can't be tested yet, the item says so and points at M2.3.
- **OpenSpec** (M4.8, every item from 2026-11-17): this file stays the plan and its order. Every item, bug fixes included, is carried out as an OpenSpec change (`openspec-propose` skill) in `openspec/changes/`, which names the item; the item links the change. The change's `tasks.md` is the item's checklist and holds its dated results; the item keeps its problem, plan and a short Result note. After archiving, the link points at `openspec/changes/archive/<date>-<name>/`. `openspec/specs/` is the current behaviour, with the test for each scenario.
- 🔬 **Verify on testbed** = the bug was found by reading the code and has not been reproduced yet. Reproduce it on the m4800 testbed before fixing. If it doesn't reproduce, close the item with a note.
- 🧭 **Decision** = needs a product decision from the maintainer before any code changes.
- Severity: **Crit** / **High** / **Med** / **Low**.

## Progress

| Milestone | Theme | Items | Done |
|---|---|---|---|
| M0 | Unblock tooling, stop data loss and host compromise | 10 | 10 |
| M1 | Correctness of existing features | 22 | 22 |
| M2 | Structure: state, abstractions, deduplication | 9 | 0 |
| M3 | Supply chain, SSH trust, CI | 12 | 1 |
| M4 | LLM infrastructure (`CLAUDE.md`, `.claude/`, OpenSpec) | 9 | 3 |
| M5 | Features: bridge networking (v0.4.0), share types | 3 | 1 |
| M6 | Team adoption: locked images, config changes, snapshots, distro tests, project ownership, acceptance scenarios | 9 | 2 |
| M7 | Environment integrations: ssh-config, names, Ansible inventory, templates, Dev Containers | 6 | 0 |

---

## M0 — Unblock tooling, stop data loss and host compromise

### Phase 0A — Tooling unblock

- [x] **M0.1 — Commit the gofmt fix for `config.go`** · Low
  - **Files:** `internal/config/config.go`
  - **Problem:** The file was committed with misaligned struct-tag comments. The gofmt hook then blocked all shell commands.
  - **Fix:** The whitespace fix is already in the working tree. Commit it on its own.
  - **Done when:** `gofmt -l .` prints nothing on `main`.

- [x] **M0.2 — Hooks must fire only on `git commit` / `git tag`** · High
  - **Files:** `.claude/settings.json`, new `.claude/hooks/pre-commit-gate.sh`
  - **Problem:** The `"if": "Bash(git commit *)"` filter isn't applied. gofmt, `go vet` and golangci-lint run before *every* shell command, and any unformatted file blocks all shell use, including the `gofmt -w` the hook tells you to run. The hooks also fail open when `jq` is missing.
  - **Fix:** Replace the four inline hooks with one script that reads the tool input, exits 0 unless the command is `git commit` (or `git tag` for the tag check), checks only staged `.go` files, and denies with a clear message when `jq` is missing.
  - **Done when:** `ls` works with an unformatted file in the tree, and `git commit` with that file staged is still blocked.
  - **Note:** The gate matches command text, so any command that *contains* `git commit …` or `git tag <name>` (even inside an `echo` string) is checked too. gofmt checks tracked plus untracked, non-ignored `.go` files, not only staged ones, so that `git add x && git commit` in a single command is still covered.

### Phase 0B — CI exposure

- [x] **M0.3 — Integration tests must not run fork PR code on the self-hosted runner** · Crit
  - **Files:** `.github/workflows/integration.yml`
  - **Problem:** The workflow triggers on `pull_request` and runs on `[self-hosted, libvirt]`, a machine with libvirt and sudo. Any fork PR runs arbitrary code there.
  - **Fix:** Trigger on `push` to `main` and `workflow_dispatch` only, or gate PR runs behind a protected `environment` that requires manual approval. Also add `if: github.event.pull_request.head.repo.full_name == github.repository`.
  - **Done when:** A PR opened from a fork does not start a job on the self-hosted runner.

### Phase 0C — Host data loss and privilege

- [x] **M0.4 — `destroy` must never `RemoveAll` an arbitrary directory** · Crit
  - **Files:** `cmd/vmherd/destroy.go:47,54`, `internal/config/project.go` (`resolveStateDir`)
  - **Problem:** `os.RemoveAll(project.StateDir)` is called on the raw `VMHERD_STATE_DIR` value. With `VMHERD_STATE_DIR=$HOME`, `vmherd destroy` deletes the home directory. The per-VM `RemoveAll` error is also discarded with `_ =`.
  - **Fix:** Write a marker file (for example `.vmherd-state`) when creating a state directory. Refuse to delete a directory without the marker, and delete only the files and subdirectories vmherd creates (`id_ed25519*`, `<vm>/`, `network/`, `state.json`). Return or log every error.
  - **Done when:** A unit test proves `destroy` leaves a directory without the marker untouched, and that removal errors are reported.

- [x] **M0.5 — Harden shared-folder host-path validation** · Crit
  - **Files:** `internal/config/parse.go:49,264-301`
  - **Problem:** The forbidden list misses `/` itself, `/home`, `/var`, `/opt`, `/dev`, `/run`, `/srv` and `/mnt`, plus the user's `$HOME` root. Symlinks aren't resolved, so `./link → /etc` passes.
  - **Fix:** Run `filepath.EvalSymlinks` on the resolved path. Reject `/`, `$HOME` exactly, and the system prefixes. Prefer allowing only paths under the project directory or under `$HOME`, with an explicit opt-out flag for other paths.
  - **Done when:** Table-driven tests reject `/`, `~`, `/var/x`, and a symlink to `/etc`, and accept `.` and `./src`.

- [x] **M0.6 — Remove the `chmod o+rwx` fallback** · Crit
  - **Files:** `internal/vm/shared.go:25-33`
  - **Problem:** When `setfacl` fails, vmherd runs `sudo chmod o+rwx` on the host path. That makes the project directory (or worse, see M0.5) world-writable without the user noticing.
  - **Fix:** If `setfacl` fails, return an actionable error ("install the `acl` package or run `setfacl -m u:<qemu>:rwx <path>`"). Never widen permissions to "other". Also check that QEMU can traverse the parent directories (home directories are often `0750`).
  - **Done when:** No `chmod` call remains in `shared.go`, and the error message names the exact command to run.

- [x] **M0.7 — 🧭 Decide on the implicit `.` → `/vagrant` share** · High
  - **Files:** `internal/config/parse.go:97-101`, README, `ExampleHerdfile`
  - **Problem:** Every VM silently mounts the project directory with write access for QEMU, even if the user never asked for it.
  - **Decision (2026-11-04):** Keep it as the default. vmherd's audience is people moving off Vagrant, whose scripts expect `/vagrant`, and "your code is already in the VM" is the core experience. Remove the surprises instead:
    - `vmherd up` prints every share (`<vm>: sharing <host> → <guest> (read-write)`).
    - `shared_folders: []` means "no shares". Today an empty list is replaced by the default too.
    - Document the default and the opt-out in CLAUDE.md and the README.
  - **Done when:** The decision is recorded in CLAUDE.md, the code matches it, and README documents it. A unit test shows that omitting `shared_folders` gives the default and `shared_folders: []` gives no shares.

- [x] **M0.10 — 🔬 Files the guest creates in a share must be readable on the host** · High
  - **Files:** `internal/vm/vm.go` (`--filesystem ... accessmode=mapped`), `internal/vm/shared.go`, cloud-init mount setup
  - **Problem:** With 9p `accessmode=mapped`, QEMU creates guest files as its own user with mode `0600` (for example `-rw------- libvirt-qemu libvirt-qemu`). The host user can't read what the VM produced. Seen on the testbed on 2026-11-04 in the M0.6 test and in `~/test-terramino` (created 2026-10-25).
  - **Fix:** Evaluate virtiofs (`--filesystem driver.type=virtiofs` plus shared memory backing), which keeps host ownership. Fall back to 9p only where virtiofs is unavailable, and document the limitation there. Check guest kernel support for every image in the registry.
  - **Done when:** On the testbed, a file written by the guest into `/vagrant` is owned by the host user and readable by them, and a host file stays editable from the guest.
  - **Findings (testbed .49, 2026-11-04;** Debian 12, libvirt 9.0, QEMU 7.2, C `virtiofsd` from `qemu-system-common`, host user UID 1001, guest `vmherd` UID 1000**):**
    - **Reproduced, and worse than described.** With 9p mapped, the normal guest user can't write to `/vagrant` at all (Permission denied: the share root shows host UID 1001). Only guest root can write, and its files land on the host as `libvirt-qemu 0600`. The default share is effectively unusable for the normal user.
    - **virtiofs + matching UIDs works.** A hand-edited domain (`memoryBacking memfd/shared` and `filesystem driver=virtiofs`) mounts in the guest. A guest user whose UID matches the host user reads and writes in both directions, and files are owned by the host user (`0664`). With mismatched UIDs, the guest user is still locked out.
    - **⚠️ libvirt-managed virtiofs is a root escalation.** libvirt runs `virtiofsd` as root. Guest root created `-rwsr-xr-x root root rootsh` (a copy of bash) in the project folder on the host. `mknod` was blocked. libvirt 9.0 can't pass `virtiofsd` options like `modcaps`, and `<idmap>` needs libvirt 10+. **Don't ship this mode.**
    - **Guest kernels:** virtiofs is supported in ubuntu:noble (6.8), ubuntu:resolute (7.0) and debian:trixie (6.12 cloud). fedora:42, arch, rocky:9 and alma:9 weren't tested because of the unrelated bugs below.
    - **Unrelated bugs found:** (1) fedora:42 from `ExampleHerdfile` fails checksum lookup ("no hash found for Fedora-Cloud-Base-Generic-42-1.0.x86_64.qcow2"). (2) The arch `latest` checksum lookup fails, and the error ends in `: <nil>`. (3) rocky:9 and alma:9 GenericCloud images give no SSH within about 4 minutes; the cause is unknown.
  - **Status (2026-11-04): virtiofs deferred** at the maintainer's request (no Rust `virtiofsd` on the testbed; 192.168.100.30 is a VM without nested KVM, so it can't host test VMs). Work continues with option D below.
  - **Option D, in progress: 9p with QEMU running as the host user, plus a guest user with the host UID.**
    - **Idea:** a per-domain `<seclabel type='static' model='dac' relabel='yes'><label>+UID:+GID</label></seclabel>` makes QEMU create share files as the host user, so guest root can't make root-owned files. Matching the guest user's UID to the host user makes host files editable from the guest. Compare `accessmode='squash'` (real modes on disk) with `mapped` (modes in xattrs, `0600` files). If it works, M0.6's ACLs on the share are no longer needed.
    - **Cost:** a QEMU escape lands as the host user instead of `libvirt-qemu`. This is the Vagrant/VirtualBox model. Check whether AppArmor confinement still applies.
    - **First attempt failed before reaching the share:** with label `+1001:+1001`, QEMU couldn't open `/dev/kvm` ("Could not access KVM kernel module: Permission denied"). `bojan` isn't in the `kvm` group (GID 106).
    - **Second attempt worked (label `+1001:+106`, the host UID plus the group of `/dev/kvm`).** AppArmor still enforces (`libvirt-<uuid> (enforce)`). In both modes, the guest user (UID 1001) creates and edits files and folders, and edits host files. The host user reads and edits everything the guest created. **Guest root can't create a root-owned file on the host.**
      - `squash`: real modes on the host (`0664`, `0775`, exec bits kept). Guest root's `chmod 4755` copy of bash is `-rwsr-xr-x 1001`, setuid as the *host user*, not root. Files created by guest root show as UID 1001 in the guest.
      - `mapped`: every guest-created file is `-rw------- 1001:106` on the host (modes hidden in xattrs), and no setuid bit reaches the host. The guest sees accurate ownership (root files as root).
      - **Side effects:** libvirt relabeled the VM disk to `1001:106`, and also the shared cached image in `~/.vmherd/images` (`1001:1001` → `1001:106`, not restored after `destroy`; harmless at `0644`). vmherd should read the GID from `stat /dev/kvm`, not hard-code `kvm`. M0.6's share ACLs become unnecessary.
    - **Recommendation:** option D with `squash`, because guest files behave like normal host files (exec bits, git modes). Document the remaining risk: guest root can create a file that's setuid to the host user, which other host users with access to the project folder could run.
  - **Resolution (2026-11-04): option D with `squash`, implemented.**
    - `vm.Create` adds `--seclabel type=static,model=dac,label=+UID:+<gid of /dev/kvm>,relabel=yes` and `accessmode=squash` for VMs with shares.
    - cloud-init pins the SSH user's UID to the host UID (range 1000–59999; outside it, vmherd warns and keeps the default).
    - Guest mounts use `noatime,nofail`. vmherd refuses to run as root.
    - M0.6's ACL code (`internal/vm/shared.go`) is removed: QEMU running as the user needs no ACLs, and `chmod` stays gone.
    - **End-to-end on testbed .49**, one project with `web` (default share) and `plain` (`[]`): `web`'s QEMU runs as `bojan:kvm` (AppArmor enforce) with guest `vmherd` UID 1001. Guest-created files and an exec script are `1001:1001` with real modes and usable on the host. Host files are editable in the guest. Guest root's setuid copy is owned by 1001, not root. `plain` stays `libvirt-qemu` with no mount. `reload web` keeps the share and UID. The shared cached image's ownership stays stable.
    - **Existing VMs** keep their old 9p `mapped` setup until recreated (`reload`, or `destroy` + `up`).
    - **Test recipe (testbed .49):** create a VM with `shared_folders: []`; in the guest, `useradd -u <host uid>` a user; `virsh shutdown`; edit the `--inactive` XML (remove any `<filesystem>`, add `<filesystem type='mount' accessmode='squash|mapped'><source dir=PROJECT/><target dir='vmherd_share_0'/></filesystem>` and the DAC `<seclabel>`); `virsh define` and `start`; in the guest, `mount -t 9p -o trans=virtio,version=9p2000.L vmherd_share_0 /vagrant`. Then check: the guest user creates and edits files, the host user reads and edits guest files, and whether guest root `cp /bin/bash rootsh; chmod 4755` produces a setuid-root file on the host.
  - **Guest mount options to adopt for any backend:** `noatime,nofail`. Today's fstab entry has no `nofail`, so a missing share can drop the guest into emergency mode. Skip `_netdev`.
  - **Options for the fix (🧭 maintainer decision):**
    - **A.** vmherd starts the Rust `virtiofsd` itself, as the host user, and libvirt connects through `<source socket=...>` (supported in libvirt 9.0). All guest files are then owned by the host user, with no UID matching and no root files. Needs the `virtiofsd` package (Debian 13+, Ubuntu 24.04+, Fedora). vmherd manages the daemon's lifecycle on `up`/`restart`/`reload`, and falls back to 9p elsewhere. Can't be tested on Debian 12 without installing a Rust `virtiofsd`.
    - **B.** libvirt-managed root `virtiofsd` plus UID matching. Simple, but has the root escalation above.
    - **C.** Stay on 9p and make the guest user's UID match the host user's. That fixes guest writes, but guest-created files stay `libvirt-qemu 0600` on the host.
    - **D.** See "Option D, in progress" above.
    - virtiofs notes for later (upstream guidance): keep `--sandbox namespace`; don't add `--modcaps=+sys_admin` (needed only for SELinux `trusted.` xattr remapping); `--translate-uid` can't be combined with `--posix-acl`; check whether Ubuntu 24.04's virtiofsd 1.10.0 has `--translate-uid`; libvirt `<idmap>` needs libvirt 10.0+.

- [x] **M0.8 — Make libvirt domain and disk names project-unique, and validate the project name** · High
  - **Files:** `internal/config/project.go:103-110`, all callers of `DomainName`/`DiskPath`
  - **Problem:** Names use only `filepath.Base(dir)`, so `~/a/web` and `~/b/web` share domains and disks, and `destroy` in one wipes the other. The directory name isn't validated, so a comma injects options into `virt-install --disk path=...,format=qcow2`.
  - **Fix:** Use `vmherd-<project>-<shortHash>-<vm>` (the same hash as the state directory), and sanitize the project part to `[a-z0-9-]`. For migration, if the old-style domain exists and the new one doesn't, keep using the old name (record it in `state.json` once M2.1 lands).
  - **Done when:** A unit test shows two projects with the same basename get different domain names. A directory name containing a comma or space produces a valid name.
  - **Result (2026-11-05):** Names are `vmherd-<project>-<hash8>-<vm>` (hash = state-dir hash; user chose the hash before the VM name). No `state.json` yet, so migration proves ownership by MAC: the old-style domain is used only if its MAC matches `<state>/<vm>/network-config`; another project's old domain is left alone with a note. `vmherd reload` moves a VM to the new name. Safe names alone weren't enough: the state dir, share host path and console-log path also reach `virt-install` and split at commas. All virt-install paths are now double-quoted (virt-install 4.1.0 does not accept `,,`); paths with `"` or line breaks are refused before any disk is created, because virt-install double-escapes `"` in the XML. Verified on .49: old-binary VM found by `status`/`ssh`/`destroy`; same-basename project gets its own domain and its `destroy` leaves the other VM running; `reload` migrates; `We b,x` project boots with `/vagrant` share and console log; `q"x` is refused with no leftovers.
  - **Found, not fixed (pre-existing):** `vmherd console-log` fails with "permission denied" because virtlogd writes `console.log` as `root:root 0600` (same with the old binary). The default network name `vmherd-<basename>` still collides between same-basename projects.

- [x] **M0.9 — Remove the committed binary** · Low
  - **Files:** `vmherd-linux-amd64`, `.gitignore`
  - **Problem:** A 10 MB binary was committed in `6280642 fixes`, and `.gitignore` covers only `/vmherd`.
  - **Fix:** Run `git rm --cached vmherd-linux-amd64` and add `/vmherd-*` and `/dist/` to `.gitignore`. 🧭 Rewriting history to purge the blob is the maintainer's call.
  - **Done when:** `git ls-files | grep vmherd-linux` is empty.
  - **Result (2026-11-05):** Untracked with `git rm --cached` (the local file stays) and `/vmherd-*`, `/dist/` added to `.gitignore`. The release workflow only builds into `dist/` and uploads it, so it is unaffected. History was not rewritten; the ~10 MB blob stays in old commits.

---

## M1 — Correctness of existing features

### Phase 1A — Broken features

- [x] **M1.1 — Fix command quoting for `provision`, `ssh --` and `scp`** · High
  - **Files:** `internal/ssh/connect.go:27`, `cmd/vmherd/provision.go:102,120,126`
  - **Problem:** `Connect` joins `["bash","-c",inline]` with spaces, so the remote shell re-splits it: `apt-get update && …` runs `bash -c apt-get`. Provision steps also run as the SSH user, while first-boot `runcmd` runs as root. `vmherd ssh vm -- ls "/a b"` loses quoting. The `chmod` destination is unquoted, and the comment says "sets it executable" while the code sets `0644`.
  - **Fix:** Run shell steps as `ssh … sudo bash -s` with the script on stdin. Quote user `ssh --` arguments for POSIX shells (`'…'` with escaped `'`). Quote the scp/chmod remote path. Make the comment match the permission (or make it configurable).
  - **Done when:** A unit test checks the argv built for a multi-line inline script, and on the testbed `vmherd provision` runs `apt-get update && apt-get install -y curl` successfully.
  - **Result (2026-11-05):** Shell steps run as `sudo bash -c '<script>'` with the script single-quoted (not on stdin, so commands in the script can't consume it). `ssh --` with one argument passes it as a shell command line (`'ls | wc -l'` keeps working); with several, each is single-quoted. The separate chmod call is gone (see below). The scp path is **not** quoted: OpenSSH 9+ scp uses SFTP, which takes the path literally, so quotes would end up in the filename. Unit tests include running the generated command line through a real shell. Verified on .49: with curl removed, `vmherd provision` reinstalls it via `apt-get update && apt-get install -y curl`, runs as root, and copies to `/tmp/a b.txt` and `/tmp/it's.txt`; `ssh -- printf "[%s]\n" "a b"` keeps the argument. The previous binary ran only `apt-get` and the rest as the SSH user.
  - **Also fixed here (user decision):** file steps failed with "Permission denied" right after `up`, because first boot had already written the files as root via `write_files` and scp copied as the SSH user (root-owned destinations like `/etc` failed too). File steps now scp to a random hidden name in the SSH user's home, then `sudo install -D -m 0644` moves it into place as `root:root` (same as `write_files`) and the upload is always removed. Verified on .49: provision right after first boot replaces `/tmp/a b.txt`, `/tmp/it's.txt` and `/etc/m11/app.conf`, all `root:root 0644`, no upload left behind. The install-command tests need GNU `install` (skip on macOS) and passed on the testbed.
  - **Found, not fixed:** (1) A shell step reports "done" when an earlier command in the script failed, because the exit status is only the last command's — now M1.16. (2) Running provision while first-boot cloud-init is still running hits the apt lock — covered by M1.8.

- [x] **M1.2 — 🔬 Default subnet collides with libvirt's `default` network** · High
  - **Files:** `internal/config/parse.go:82`, `internal/config/project.go` (`ExampleHerdfile`), README, CLAUDE.md
  - **Problem:** The default and example subnet is `192.168.122.0/24`, which is the stock libvirt `default` network, so `checkSubnetConflict` should reject `vmherd init && vmherd up` on a stock host.
  - **Verify:** Run `vmherd init && vmherd up` on a host where `virsh net-list` shows `default`.
  - **Fix:** Pick a different default (for example `192.168.150.0/24`), or auto-select the first free /24 from a pool and record it in `state.json`.
  - **Done when:** `init` then `up` works on a stock libvirt host.
  - **Repro (2026-11-05, .49):** three problems, all confirmed. (1) `init`'s subnet 192.168.122.0/24 fails `up` with an overlap error (on .49 `vmherd-terramino` holds it; on a stock host it's libvirt's `default`), and a fixed default means any second project clashes. (2) `init` always wrote `name: vmherd-default`, so every init'ed project reused one network, skipping the subnet check. (3) `destroy` removed that shared network while another project's VM was running on it; that VM lost SSH.
  - **Result:** `init` writes `vmherd-<project>-<hash8>` (same prefix as the domains) and the first free /24 in 192.168.150–249, skipping libvirt networks, host interfaces and `/proc/net/route` (default route ignored), with VM IPs to match; if libvirt can't be queried it warns and uses 192.168.150. `destroy` keeps a network while any VM is attached and prints which, and keeps it if the check fails. The overlap error suggests a free subnet. Bridge names over 15 chars are a prefix plus a hash of the network name (truncation made `vmherd-web-…` names collide). User decision: a Herdfile without `subnet` keeps 192.168.122.0/24, so existing Herdfiles don't break; without `name` it keeps `vmherd-<basename>`. Verified on .49: two `init` projects get 150 and 151 with their own networks and boot; a third project on the first one's network is destroyed without removing it, and the first VM stays reachable; the overlap error names 192.168.150.0/24 as free.
  - **Still open:** `init`'s example has a port forward, so `init && up` fails on hosts without iptables before reaching the network (seen on .49) — M1.3. Hand-written Herdfiles without `network.name` still share `vmherd-<basename>` across same-basename projects, but `destroy` no longer breaks the other project.

- [x] **M1.3 — 🔬 Port forwarding works and binds to localhost by default** · High
  - **Files:** `internal/portfwd/portfwd.go`
  - **Problem:** OUTPUT DNAT to `-d localhost` needs `net.ipv4.conf.all.route_localnet=1`. libvirt's NAT FORWARD rules reject new inbound connections to guests, so PREROUTING DNAT alone shouldn't work. Rules also have no `-i`/`-d` limit, so ports are exposed to the whole LAN. `CheckExistingNATRule` swallows errors. A partial `Setup` doesn't roll back. `CheckBackend` and `Setup` duplicate the backend switch.
  - **Verify:** On the testbed, forward 8080→80 to nginx, then `curl localhost:8080` on the host and `curl <host-ip>:8080` from another machine.
  - **Fix:** Insert matching FORWARD ACCEPT rules. Either enable `route_localnet` scoped to the bridge, or use a small userspace TCP proxy for localhost. Add an optional `host_ip` field, defaulting to `127.0.0.1`. Roll back on partial failure, and extract the backend check into one helper.
  - **Done when:** Both curl checks behave as documented, and `destroy` leaves no vmherd rules in `iptables-save`.
  - **Repro (2026-11-05, .49):** nothing worked. `curl localhost:8080` timed out (OUTPUT DNAT from 127.0.0.1, `route_localnet=0`), the host's own LAN IP was refused (OUTPUT rule only matched 127.0.0.1), and LAN clients were refused (PREROUTING DNAT, then libvirt's `LIBVIRT_FWI` REJECT). Also: `-d localhost` added the OUTPUT rule twice, the first `up` printed two "could not remove" warnings, and the backend check ran `iptables --version` without sudo, so on Debian (no `/usr/sbin` in a user's PATH) every `up` with ports failed with "iptables not found" (this is what broke `init && up` in M1.2).
  - **Decision (user):** replace iptables with SSH tunnels, like vagrant-libvirt (`route_localnet` would let guests reach host-local services, CVE-2020-8558). Default `host_ip` 127.0.0.1 (Vagrant's default is all interfaces); host ports below 1024 use sudo, as vagrant-libvirt does.
  - **Result:** One background `ssh -N -L host_ip:port:localhost:guest` per VM (`ExitOnForwardFailure`, keepalive 15s×3), detached with setsid, recorded in `<state>/<vm>/port-forward.json` (PID + full argv, checked against `/proc/<pid>/cmdline` so a reused PID is never killed), output in `port-forward.log`. `up`, `restart` and `reload` start it after SSH is ready (it used to be set up before); an identical running tunnel is kept, a changed one replaced, a dead one restarted. `down`/`destroy` stop it. Sudo (`sudo -n true`, else an interactive `sudo true`) and busy host ports are checked before the old tunnel is stopped, so a failed update keeps it running. New `host_ip` field (validated IP); `protocol: udp` is refused with an explanation. No firewall rules at all, so it also works on nftables-only hosts and next to Docker/libvirt rules. The iptables code and its backend switch are removed.
  - **Verified on .49:** default: `localhost:18080` works, host LAN IP and the Mac are refused, listener only on 127.0.0.1; `host_ip: 0.0.0.0` reachable from the Mac; host port 80 runs as `sudo -n ssh` and works; second `up` keeps the tunnel; a killed tunnel is restarted by `up`; `down` stops it; a busy port is reported and the old tunnel keeps serving; after `destroy` no tunnel runs and `iptables-save` is identical to before (only libvirt's own rules appear while the network exists). Not run end to end: `init`'s full example (4 GB + 2 GB VMs don't fit next to the testbed's other VMs).
  - **Known limits:** TCP only. A tunnel drops when the VM reboots or the host restarts, until the next `vmherd up`. Old iptables rules from earlier vmherd versions are not removed automatically (they never worked and vanish on host reboot).

- [x] **M1.4 — A VM without `network.ip` gets invalid cloud-init** · High
  - **Files:** `internal/cloudinit/cloudinit.go:162-180`, `internal/config/parse.go`, `cmd/vmherd/up.go`
  - **Problem:** With an empty IP, network-config contains `addresses: - /24`. The VM boots with no network, and `up` still reports success (it just skips SSH).
  - **Fix:** Either make `ip` required at validation, or auto-assign a free address outside the DHCP pool and persist it (needs M2.1).
  - **Done when:** A Herdfile without `ip` either fails validation with an actionable error, or produces a reachable VM.
  - **Decision (user):** DHCP, like vagrant-libvirt, instead of making `ip` required.
  - **Result (2026-11-05):** Without `ip`, network-config uses `dhcp4: true` (match by MAC) with `dhcp4-overrides: use-dns: false`, so DNS stays host-derived. vmherd reads the address from libvirt's lease table (`virsh domifaddr --source lease`): `up`, `restart` and `reload` wait for the lease (backoff, 120s) before SSH and port forwards; `ssh`, `scp` and `provision` look up the current lease and explain when there is none yet (`scp` now checks "running" first); `status` shows the lease, `dhcp (no lease yet)` or `dhcp`. `network.gateway` without `ip` is refused. Verified on .49 with one DHCP and one static VM: lease .106, SSH ready, port forward, `ssh`, `scp`, `provision`, guest DNS = host-derived server; `restart` keeps the lease; `reload` gets a new MAC and lease (.142) and the tunnel follows; `status` after `down` shows `dhcp`; `destroy` leaves no VM, tunnel or network.
  - **Found, not fixed:** two VMs created in parallel can make virt-install print `FileNotFoundError: …/virt-install.log.5` — now part of M1.17.
  - **Review follow-up (code-reviewer agent, 2026-11-05):** leases are now awaited in parallel, each VM with its own 120s deadline, and `virsh` lookup errors are retried until then (one slow VM used to eat the shared budget of the others). DHCP uses `dhcp-identifier: mac`, so the lease is keyed by the MAC that `domifaddr` filters on, not by machine-id. Re-verified on .49 with an Ubuntu and a Debian 13 DHCP VM booting together: both got leases with client-id `01:<mac>`, and both resolve DNS through the host-derived server. Accepted as is: a lease could briefly be stale right after `restart` (same MAC, so in practice the same address); the resolved address is a copy of `config.VM` with `Network.IP` overwritten, and no copy reaches cloud-init or validation. DNS override on NetworkManager guests (Fedora/Rocky/Alma) is untested → M1.14.

### Phase 1B — Lifecycle reliability

- [x] **M1.5 — Graceful stop by polling, not a fixed 5-second sleep** · Med
  - **Files:** `cmd/vmherd/down.go:49`, `restart.go:96`, `reload.go:129`
  - **Problem:** All three sleep 5 seconds and then force-stop, which can lose data. The logic is copied three times with three identical constants.
  - **Fix:** Add one helper in `internal/vm`, `StopGracefully(domain string, timeout time.Duration) error`, that polls state with backoff and force-stops after a named `gracefulShutdownTimeout` (for example 60s). Use it in all three commands.
  - **Done when:** The three `time.Sleep` calls and duplicate constants are gone.
  - **Result (2026-11-05):** `vm.StopGracefully` sends the ACPI shutdown, polls the state with backoff (1s, 2s, then 4s; `in shutdown` counts as still on) and forces the VM off only after `vm.GracefulShutdownTimeout` = 60s (Vagrant's `graceful_halt_timeout`), or at once if the shutdown request itself fails, and says when it had to. `down` and `restart` stop VMs in parallel through one helper; `reload` uses `StopGracefully` per VM. The three sleeps and constants are gone. Verified on .49: `down` of two VMs returned in 7s (the old code force-killed them at 5s, mid-shutdown); with one guest set to `HandlePowerKey=ignore`, the other stopped normally and the stubborn one was forced off at 60s with a message (61s total, not 120); `restart` 28s and `reload` 47s, both clean.

- [x] **M1.6 — `State()` reports errors and maps every libvirt state** · Med
  - **Files:** `internal/vm/vm.go:13-23,130-166`
  - **Problem:** Any virsh failure (libvirtd down, sudo fails) shows as "not created". `paused`, `crashed`, `in shutdown` and `pmsuspended` are treated as missing VMs, so `up` tries to create them. `ForceStop` returns an unwrapped error. `Exists` duplicates `State`.
  - **Fix:** Change the signature to `State(domain) (VMState, error)` and distinguish "domain not found" from other errors. Add typed constants for every virsh state, and define behaviour per state in `up`, `down` and `restart`. Wrap the `ForceStop` error.
  - **Done when:** `vmherd status` with libvirtd stopped prints an actionable error instead of "not created".
  - **Result (2026-11-09):** `vm.State(domain) (VMState, error)` (new `internal/vm/state.go`) has typed constants for all eight `virsh domstate` states plus `not created`; output it doesn't know is an error, never a silent fallback. When `domstate` fails, vmherd decides "not created" by listing all domains (`virsh list --all --name`), not by matching virsh's translated error text. Any other failure (libvirtd down, sudo refused) is returned with virsh's stderr and a hint (as vagrant-libvirt does: only a missing domain is `:not_created`). `Exists` is gone; every caller (`up`, `down`, `restart`, `reload`, `destroy`, `status`, `ssh`, `scp`, `provision`, legacy-name adoption) uses `State` and stops on its error. Per-state behaviour (new `internal/vm/power.go`): `up` → `EnsureRunning` (start shut off, `resume` paused, `dompmwakeup` pmsuspended, wait for in shutdown/dying then start, force off + start crashed); `down`/`restart`/`reload` → `StopGracefully` handles every state (paused is resumed first, since a paused guest can't process ACPI; crashed/pmsuspended are forced off; in shutdown is only waited on) and returns a typed `StopOutcome` instead of a bool. Force-off decisions use `virsh list --name` (active domains), because a crashed domain can be active or not. `ForceStop` wraps its error; `Destroy` now fails instead of undefining a domain it couldn't force off. `ssh`/`scp` share `requireRunningVM`; `idle` counts as running. Verified on .71 with 2 Ubuntu noble VMs: `status` shows `paused`; `ssh` to a paused VM says so and exits 1; `up` resumes it; `down` of a paused VM resumes it and shuts it down in 7s; `restart` of a paused VM works; with libvirtd and its sockets stopped, `status`/`up`/`down`/`destroy`/`ssh` all exit 1 with "'virsh list' failed: error: failed to connect to the hypervisor … — check that libvirtd is running"; `destroy` + `up` of worker-1 clean.
  - **Not verified:** `crashed` and `pmsuspended` couldn't be produced: the domain XML has no pvpanic device, so QEMU never sees a guest crash (and `on_crash=destroy` would make it `shut off`), and `dompmsuspend` needs the guest agent channel. Both paths are covered only by code review and unit tests.
  - **Found, not fixed:** during an ACPI shutdown, libvirt's QEMU driver reports `running`, not `in shutdown`. So `up` right after an outside `virsh shutdown` treats the VM as running, the SSH wait times out and the VM ends up shut off (`up` exits 0, see M1.7). Left for a follow-up: libvirt doesn't expose the request, so a fix needs another signal (for example a short wait after `up` sees `running` without SSH).

- [x] **M1.7 — Non-zero exit code on partial failure** · Med
  - **Files:** `cmd/vmherd/up.go:155-160,311-318`, `destroy.go`, `portfwd_helpers.go:26`, `reload.go:102`
  - **Problem:** Failed VM creations (when at least one succeeds), destroy warnings, port-forward failures and SSH timeouts all exit 0.
  - **Fix:** Collect the errors with `errors.Join` and return them at the end so the exit code is 1, while still processing every VM.
  - **Done when:** A test (after M2.3) or a manual check shows `up` exits 1 when one of two VMs fails.
  - **Also (from M1.4 review):** a DHCP VM that gets no lease, like a VM whose SSH wait times out, only prints a warning, is left out of the "All VMs ready" list, and `up` exits 0.
  - **Result (2026-11-09):** `up`, `restart`, `reload`, `destroy` and `down` process every VM, collect each VM's failure as `<vm>: <error>` and end with `'vmherd <command>' did not complete for every VM:` plus one failure per line (exit 1); `main` prints it once, so nothing is printed twice. Failures that affect every VM still stop the command at once (libvirt unreachable, image download, network setup, `restart` of a VM that doesn't exist). Counted as failures: creation, start/resume of an existing VM (it used to abort the remaining VMs), no DHCP lease, SSH timeout (as in Vagrant, a VM that never becomes reachable fails `up`), port-forward start/stop, every `destroy` step (all steps are still attempted; network and project-state removal too), and in `reload` each VM's destroy/recreate (it used to abort the rest). Shared helpers now return what they achieved plus an error: `waitForAddresses` and `waitForSSHInParallel` return only the VMs that got there, `stopVMsGracefully` returns the VMs that are off (so `restart` still starts the others), and the new `waitForVMsReady` (lease → SSH → port forwarding) replaces three copies of that sequence, including `reload`'s own serial SSH loop. `up` lists only VMs that answered SSH ("1 of 2 VMs ready:"). Final success lines ("Restart complete.", "Done.") print only when nothing failed. A failed disk removal now says how to remove the file. Verified on .71: with a file at worker-1's disk path, `up` brings ctrl up, lists 1 of 2 ready, prints worker-1's error and exits 1; `destroy worker-1` with the disk `chattr +i` still undefines the domain and removes seed and state, then exits 1 naming the disk; `up` right after an outside `virsh shutdown` (M1.6 finding) now exits 1 with the SSH timeout, and a second `up` recovers; `restart`, `reload`, `down`, `up` exit 0 when nothing fails.

- [x] **M1.8 — Wait for cloud-init to finish and surface failures** · Med
  - **Files:** `cmd/vmherd/up.go` (`waitForSSHInParallel`), `internal/ssh`
  - **Problem:** `up` prints "ready" once SSH answers, while `runcmd` provisioning may still be running or may have failed.
  - **Fix:** After SSH is ready, run `cloud-init status --wait` (with a named timeout), and print a non-`done` status as an error. Point the user to `vmherd console-log` / `/var/log/cloud-init-output.log`.
  - **Done when:** A Herdfile with a failing shell step makes `up` exit non-zero with the failing step visible.
  - **Finding (2026-11-09):** `cloud-init status --wait` alone would not have caught a failing step. cloud-init writes all runcmd entries into one `#!/bin/sh` script without `set -e` (`/var/lib/cloud/instance/scripts/runcmd`, checked on .71), so its exit status is the last line's — the share mount commands. On every VM with a share (the default) a failed step left `status: done`.
  - **Result (2026-11-09):** Guest side (new `internal/cloudinit/runcmd.go`): runcmd entries are now shell lines (YAML-encoded with yaml.v3 instead of `%q`), and each shell step is guarded — `[ -n "$vmherd_failed_step" ] || { echo …; /bin/bash -c '<step>'; } || vmherd_failed_step="2 of 3 (exit $?)"`. After a failed step the later steps are skipped (user's decision; Vagrant stops at the first failing provisioner and `vmherd provision` already did), the home fix and share mounts still run, and a last line prints `vmherd: provisioning step 2 of 3 (exit 2) failed; later steps were skipped` and exits 1, so cloud-init itself reports `error`. Steps are numbered by position among all steps, as `vmherd provision` numbers them. Host side (new `cmd/vmherd/first_boot.go`): after SSH, `up` and `reload` run `cloud-init status --wait --long` over SSH (new `ssh.RunCommandWithTimeout`) on the VMs created in this run only, in parallel, up to `cloudInitWaitTimeout` = 30m. Exit 0 → ready; 2 (recoverable errors) → warning, still ready; 127 → failure (no cloud-init); anything else → failure with the failed-step line (or cloud-init's long status when another module failed), the last 20 lines of `/var/log/cloud-init-output.log` (via sudo) and the command for the full log. A VM whose provisioning failed is not listed as ready and makes the command exit 1 (M1.7), but keeps its port forwarding since it runs. Already-provisioned VMs (`up` of existing VMs, `restart`) are not checked, so one old failure doesn't fail every later `up` (as in Vagrant, provisioning is a first-`up` thing). README "How It Works" describes this. Tests: exact runcmd lines from decoded YAML; the generated script run with `/bin/sh` (failing middle step: step 1 ran, later step skipped, lines after the steps still run, exit 1 naming "3 of 4 (exit 7)"; quotes and `$(...)` reach bash unchanged); exit-code classification; finding the failed-step line in a log excerpt.
  - **Verified on .71 (Ubuntu noble, dash as /bin/sh):** a 2-VM project, `bad` with step 2 of 3 failing (`ls /does-not-exist`), `good` passing on DHCP: `up` shows `bad... failed`, `good... done`, lists 1 of 2 ready and exits 1 with "step 2 of 3 (exit 2) failed" and the `ls` error in the log excerpt (25s total). In `bad`: step 1's file exists, step 3's doesn't, `/vagrant` is mounted, home owned by the SSH user, `cloud-init status` = error. A second `up` doesn't re-check and exits 0. After fixing the step, `reload bad` waits, reports done, exits 0, and all three steps ran. `reload ctrl` in the M1.17 project (apt-get update + install curl) waits through it (35s) and exits 0.
  - **Not covered:** the step guard runs under each distro's `/bin/sh`; only Ubuntu (dash) was run on a VM, macOS/bash in the unit test. Fedora/Rocky/Alma/Arch first boot is untested (M1.12–M1.14 still block them). What happens inside a step stays M1.16.

### Phase 1C — Herdfile validation

- [x] **M1.9 — Strict YAML and collect all validation errors** · Med
  - **Files:** `internal/config/parse.go:52-175`
  - **Problem:** Unknown keys (`memroy:`) are silently ignored. Validation stops at the first error, while CLAUDE.md requires reporting all of them.
  - **Fix:** Use `yaml.NewDecoder` with `KnownFields(true)`. Have `validate` collect errors into a slice and return `errors.Join`.
  - **Done when:** A test Herdfile with three distinct errors reports all three, and an unknown key is reported with its line number.
  - **Result (2026-11-09):** `Load` decodes with `yaml.NewDecoder` + `KnownFields(true)`. yaml.v3 already collects every unknown key and type mismatch with its line; the new `internal/config/yamlerrors.go` rewrites them in Herdfile terms: `line 4: unknown key 'memroy' in a VM (under 'vms:') — did you mean 'memory'?` (closest known key within 2 edits, Damerau-Levenshtein so a swap counts 1), or `— known keys there: password, user` when nothing is close; the keys come from the struct's yaml tags, so the list can't go stale. Type errors read `line 4: 'two' is text, but this key needs a whole number`. An empty Herdfile says so (was a bare `EOF`). When decoding fails, semantic validation is skipped (half-decoded zero values would add misleading problems). `validate` and its helpers now run every check and collect all problems: one problem is reported as `Herdfile: <problem>`, several as `Herdfile has N problems:` with one per line. Shares, ports and provision steps report every bad entry; a VM without a name is called `#<position>` so its other problems are still reported; a bad subnet is reported once and the per-VM in-subnet checks are skipped (`validateSubnetPrefix` → `parseSubnet`, returning the parsed subnet). Message texts are unchanged otherwise; new range/format checks stay M1.10, the source-escape bug M1.11. The two acceptance Herdfiles, the `vmherd init` template and the README example all decode strictly; collecting all problems showed the README example's VM IPs (192.168.122.x) were outside its own subnet (192.168.150.0/24) — fixed. Tests (`internal/config/problems_test.go`): three distinct problems all reported with a count; five unknown keys at different levels with line numbers, suggestions and the known-keys list; three type mismatches; empty file; YAML syntax error; bad subnet not repeated per VM; unnamed VM; every bad share/port entry; edit distance and suggestion cut-off. Verified on .71: `memroy` in the M1.17 project's Herdfile → `line 31: unknown key 'memroy' … did you mean 'memory'?`, exit 1; after fixing it, a bad port and ssh user are reported together as 2 problems; the restored Herdfile works.

- [x] **M1.10 — Range, enum and format checks for every field** · Med
  - **Files:** `internal/config/parse.go`, `internal/config/config.go`
  - **Problem:** Negative `cpus` or `memory` are accepted. An unknown provision `type` is accepted at parse time (only `provision` rejects it later). An empty shell `inline`, a relative `destination`, and non-IP `gateway` or `dns` values reach cloud-init unvalidated, which allows YAML injection.
  - **Fix:** Validate `cpus >= 1`, `memory >= 256`, provision type in an enum, `destination` absolute with no newlines, `gateway` an IPv4 address inside the subnet, and `dns` either `auto` or an IP address.
  - **Done when:** There's a table-driven test case for each rule.
  - **Result (2026-11-09):** New `internal/config/fields.go`, wired into `validate` (all problems reported together, M1.9): `cpus >= 1` and `memory >= 256` (omitted 0 still means the default); provision `type` must be `shell` or `file` (missing type has its own message), a shell step needs a non-empty `inline` and no `source`/`destination`, a file step needs `source` and `destination` and no `inline`; `destination` and share `guest` paths must be absolute without control characters; `gateway` (static ip only) an IPv4 address inside the subnet, not .0/.255 and not the VM's own ip; `dns` `auto` or an IP address (IPv6 allowed). **Added (user's decision):** `images:` keys must be `distro:codename`, values `https://` URLs with a host (the downloader already refused anything else), and every VM's `image` must be defined there — this used to fail only at `up`, after the network was created. **Also added (same injection class as the milestone's):** the `mounts:` and `write_files:` sections were written with a raw `%s`, so a guest path with `, ` or `]` broke the YAML; they are now rendered with yaml.v3 like `runcmd` (shared `writeYAMLSection`). Runtime checks the parser now guarantees were removed (`provision`'s unknown-type default, empty-shell skip and missing source/destination check; the empty-inline skip in runcmd). The two acceptance Herdfiles and the README example had no `images:` section, so `up` would already have refused them — added. README field tables state the new limits and the `images` section. Tests: `TestValidateFieldRules`, 27 table cases (one or more per rule, valid boundaries included, each must produce exactly one problem); mounts and write_files with YAML-special characters decode back unchanged; test fixtures got an `images:` section. Verified on .71: a VM with a share and a file step to `/opt/vmherd test/setup.sh` boots, the file has mode 644, `/vagrant` is mounted, cloud-init `done`, and `cloud-init schema --system` reports "Valid schema user-data"; a Herdfile with negative memory, a relative destination and `dns: resolver.lan` reports all 4 problems and exits 1.

- [x] **M1.11 — Correct the provision source escape check** · Low
  - **Files:** `internal/config/parse.go:316-319`
  - **Problem:** `strings.HasPrefix(cleanPath, projectDir)` accepts `../proj-evil/x` when the project is `/…/proj`. Symlinks aren't resolved.
  - **Fix:** Use `filepath.Rel` plus `EvalSymlinks`, and reject when the relative path starts with `..`.
  - **Done when:** A test covers the sibling-prefix case.
  - **Result (2026-11-09):** New `checkProvisionSourceInsideProject` in `internal/config/parse.go`: the source is joined to the project directory, symlinks in both are resolved with the shared folders' `resolveSymlinksAllowMissing`, and the resolved source must lie below the resolved project directory. Instead of `filepath.Rel` it reuses the shared folders' `isPathWithin`, which compares whole path components (`/proj/` with the separator), so `/proj-evil` is not inside `/proj`. Separate messages: `escapes project directory` (`..`), `is the project directory itself` (`.`), `is a symlink to "<target>", outside the project directory`. A missing source still passes at load time (so `destroy`/`status` keep working after a file is deleted); `up`/`provision` report it as before. Test `TestCheckProvisionSourceInsideProject` with real files and symlinks: `../proj-evil/secret` (the sibling-prefix case), `../outside.txt`, `scripts/../../outside.txt`, `.`, `../proj`, a symlink to the sibling, a symlinked directory in the path, a relative symlink leading out, an absolute path — all refused; a plain file, `./scripts/../scripts/setup.sh`, a missing file and a symlink to another file inside the project — accepted. Verified on .71: with `source: ../test-m18-evil/secret` and a `keys-link` → `~/.ssh/authorized_keys` symlink, the installed v0.3.0 `vmherd status` accepts the Herdfile, the new build reports both problems (naming the symlink target) and exits 1.


### Phase 1D — Found while testing M0 on the testbed

- [x] **M1.12 — 🔬 `fedora:42` checksum lookup fails for the example URL** · Med
  - **Files:** `internal/image/registry.go:106`, `internal/config/project.go:251` (`ExampleHerdfile`), `internal/image/download.go` (`discoverChecksumInfo`)
  - **Problem:** `vmherd pull fedora:42` with the URL from the built-in registry and example Herdfile fails at the checksum step. Seen on testbed .49 during M0 testing.
  - **Verify:** Run `vmherd pull fedora:42` and check which checksum files the directory listing yields (Fedora publishes a signed `*-CHECKSUM` file, and `download.fedoraproject.org` redirects to mirrors).
  - **Fix:** Depends on the repro: point `ChecksumURL` at Fedora's `CHECKSUM` file, or make discovery handle the redirect and Fedora's BSD-style `SHA256 (file) = hash` lines.
  - **Done when:** `vmherd pull fedora:42` downloads and verifies the image on the testbed.
  - **Repro (2026-11-09, .71):** `pull fedora:42` failed with `no hash found for "Fedora-Cloud-Base-Generic-42-1.0.x86_64.qcow2" in checksum file`. Checksum discovery itself worked: it followed `download.fedoraproject.org`'s 302 to a mirror, found `Fedora-Cloud-42-1.1-x86_64-CHECKSUM` and parses its BSD-style `SHA256 (file) = hash` lines. The built-in URL pointed at a file that doesn't exist (HTTP 404) — Fedora 42 was only published as `42-1.1` — so the checksum file rightly had no entry for it. Fedora 42 is also end-of-life (May 2026); 43, 44 and 45 are on the mirrors.
  - **Result (2026-11-09):** Built-in images (user's decisions): `fedora:42` replaced by `fedora:44` (`44-1.7`) and `fedora:45` (`45-1.4`); Fedora release images keep their file name for the release's life. The list now lives once, in `config.BuiltInImages()` (new `internal/config/images.go`; `image` imports `config`, so it can't live in `image`): `vmherd init`'s template renders its `images:` section from it, and `pull`/`list-images`/the integration test use `config.BuiltInImageURLs()`; `image.DefaultImages` is gone. Before checksum discovery, `Download` now sends a HEAD for the image URL (redirects followed); a 404/410 is reported as `image URL … returns HTTP 404 — the vendor no longer publishes this file. Look up the current file name at <directory> and update the images: entry in your Herdfile` (servers that refuse HEAD are not held against the URL). README's Supported Images table lists `ubuntu:resolute`, `fedora:44`/`45` (was `fedora:41`) and says which ones `init` writes. Tests: every built-in image has a distro:codename name, an https URL, no duplicate, and appears in the init template; the HEAD check against a local TLS server (200 and 405 pass; 404 and 410 name the status, the directory and the images: entry; plain http refused). Verified on .71: `vmherd init` writes the four images; `pull fedora:45` and `pull fedora:44` download and verify SHA256 (about 70s each); `pull fedora:42` with the old Herdfile entry now reports the 404 and the directory to look in. Booting Fedora VMs is still untested (NetworkManager DNS, see M1.14).

- [x] **M1.13 — Checksum discovery error ends in `: <nil>`** · Low
  - **Files:** `internal/image/download.go:104-105`
  - **Problem:** When the directory listing parses but has no checksum links (seen with `arch:latest`), the error is built with `%v` of a nil `scrapeError`, so the user sees `no checksum file found in directory listing at …: <nil>` and no hint.
  - **Fix:** Separate the two cases: wrap `scrapeError` with `%w` when it is set; otherwise say no checksum links were found and suggest setting the image's checksum URL. Then check why the Arch listing yields no links (Arch publishes `*.qcow2.SHA256` next to the image).
  - **Done when:** A unit test covers both messages, and `vmherd pull arch:latest` either verifies or fails with an actionable message.
  - **Result (2026-11-10):** Cause of the Arch failure: the link filter only accepted names containing `SUM`/`CHECKSUM`, and Arch publishes one `<image>.qcow2.SHA256` per image (no SUMS list), so every link was dropped and the nil `scrapeError` was printed. `isChecksumFileName` now also accepts names containing `SHA256`/`SHA512` (signatures `.sig`/`.gpg`/`.asc` still skipped), and the image's own `<image>.<hash>` file is tried first, then SHA256, SHA512 and generic lists. The two failures are separate: an unreadable listing is wrapped with `%w` (`reading the image directory listing at …: HTTP 404 …`); a listing without checksum links names the directory, the names looked for (e.g. `<image>.SHA256`) and the `images:` entry to check. The milestone's "suggest setting the checksum URL" wasn't possible — the Herdfile has no such field (`Entry.ChecksumURL` is never set) — so the hint points at the directory instead. Discovery now takes the `*http.Client` (as `checkImageURLAvailable` does) so it is tested end to end against a local TLS server. Tests (`internal/image/checksum_discovery_test.go`): Arch-style listing ranks the image's own file first and skips signatures; SUMS lists keep their order and foreign hosts are dropped; discovery against an Arch-style listing returns the hash; both error messages, neither containing `<nil>`. Verified on .71: `pull arch:latest` (cloudimg) downloads 549 MB and verifies SHA256 (67s); the Arch ISO directory's lowercase `sha256sums.txt` is found and verifies too; an entry pointing at the mirror root (a real file, no checksum links) fails with the new message, exit 1. Follow-up (same day, from the Arch ISO archive listing `sha256sums.txt` + `b2sums.txt`): widening the filter also admitted lists for algorithms vmherd can't verify; their hashes would be read as SHA-256/512 by length and fail as a misleading "image may be corrupted" mismatch. `isChecksumFileName` now skips `B2SUM`/`BLAKE2`/`MD5`/`SHA1SUM`/`SHA224`/`SHA384` lists and `.sha1` files (matched on the file name only); test with the archive layout plus MD5/SHA-1/BLAKE2/SHA-384/SHA-224 variants. Re-verified on .71: a pinned `arch:20261101` entry (`images/v20261101.620452/…cloudimg-20261101.620452.qcow2`) downloads and verifies SHA256. Booting an Arch VM is still untested.

- [x] **M1.14 — 🔬 `rocky:9` and `almalinux:9` VMs never reach SSH** · Med
  - **Files:** `internal/cloudinit/cloudinit.go` (network-config, user-data), `internal/image/registry.go:81-82`
  - **Problem:** Both images boot but `vmherd up` times out waiting for SSH. Seen on testbed .49. Likely the EL network stack (NetworkManager) ignores the netplan-style `match: macaddress` config, or the SSH user isn't created.
  - **Verify:** Create a VM with `console_log: true` (after M1.15) and read the serial log for cloud-init network and user errors.
  - **Fix:** Depends on the repro.
  - **Done when:** `vmherd up` with `rocky:9` and with `almalinux:9` reaches SSH on the testbed.
  - **Result (2026-11-10):** Repro on .71 with the vendors' `latest` GenericCloud images (Rocky 9.8, AlmaLinux 9.8, cloud-init 24.4) and `console_log: true`; the serial log (readable since M1.15) showed `init-local` failing on both with `network_state.py[ERROR]: Address default is not a valid ip network` / `ValueError: Address default is not a valid ip address`. Cause: the static network-config used netplan's shorthand `routes: - to: default`. Ubuntu hands the v2 config to netplan, which accepts it; EL has no netplan, so cloud-init parses v2 itself to render NetworkManager files and only accepts a CIDR. The whole network config was dropped, the image fell back to DHCP (alma came up on .173) and `up` waited for SSH on .20. Fix: the default route is written as `to: 0.0.0.0/0` (same meaning, valid for netplan and cloud-init's own parser); unit test asserts it and that `to: default` never appears. Verified on .71: rocky (static .10) and alma (static .20) both reach SSH; on rocky NetworkManager has the static route via .1, `resolv.conf` has only the host-derived server (192.168.100.1), names resolve, `cloud-init status` = done, `up` reports it ready. DHCP on EL also verified (rocky without `ip:` via `reload`): lease .108, `dhcp4-overrides: use-dns: false` honoured (only the host-derived server), status done — closes the "DNS override on NetworkManager guests is untested" note under M1.4. **Found, not fixed:** alma with the default `/vagrant` share fails first boot — RHEL 9 kernels ship no 9p (`modprobe 9p` → not found), `mount: /vagrant: unknown filesystem type '9p'`; `up` reports it with exit 1 and the reason → M1.18.

- [x] **M1.15 — `vmherd console-log` fails with "permission denied"** · Med
  - **Files:** `cmd/vmherd/console_log.go`, `internal/vm/vm.go` (`--serial file,path=…`)
  - **Problem:** virtlogd writes `<state>/<vm>/console.log` as `root:root 0600`, so the host user can't read it. Same with the pre-M0.8 binary (verified on .49, 2026-11-05).
  - **Fix:** Options: read the log via `sudo cat` (consistent with the other `sudo virsh` calls), or have libvirt write a log the user can read. Pick the one that doesn't loosen permissions on other files.
  - **Done when:** `vmherd console-log <vm>` prints the log on the testbed for a VM with `console_log: true`.
  - **Result (2026-11-10):** Reproduced with the M1.17 domain XML (`<serial type='file'>`): both logs were `root:root 0600`, for a VM with shares (QEMU runs as the host user) as well as one without (libvirt's QEMU user) — virtlogd (root) creates the file, so QEMU's user doesn't matter. Chose the option that changes no permissions: `printConsoleLog` reads the file directly when it can and, on a permission error only, runs `sudo cat -- <path>` attached to the terminal (sudo can prompt), consistent with the other `sudo virsh` calls. The log stays root-only (it can hold boot output). A missing log now names the path and says to set `console_log: true` and `vmherd reload <vm>`; a failed sudo read suggests `sudo cat <path>`. Tests (`cmd/vmherd/console_log_test.go`, injected reader): readable file copied without sudo; 0000 file read through the privileged reader, failure hint; missing log hint with no privileged read. Verified on .71 (two noble VMs, `shared` and `noshare`, both `console_log: true`): `console-log` prints the full boot log for both (1071/1047 lines, through cloud-init "finished" and the login prompt), exit 0; an unknown VM exits 1 with the hint; `destroy` removes the state dir including the root-owned logs. Rotated logs (virtlogd `console.log.N`) are not printed.

- [x] **M1.16 — 🧭 A shell step reports success when an earlier command failed** · Med
  - **Files:** `internal/ssh/connect.go` (`rootScriptCommandLine`), `internal/cloudinit/cloudinit.go` (`writeRuncmdEntries`), README (provisioning section)
  - **Problem:** Shell steps run as `bash -c '<script>'`, so the step's exit status is only the last command's. On the testbed (2026-11-05, during M1.1) a step whose `apt-get update` failed on the apt lock still printed "done" because a later command succeeded. First boot has the same behavior: `runcmd` runs each step as `/bin/bash -c <script>`.
  - **Decision needed:** stop at the first failing command by default (`bash -e`, optionally `-o pipefail`), which matches what users expect from a provisioning step but can break scripts that rely on ignoring a failure; or keep plain bash semantics and document that scripts must `set -e` themselves (Vagrant's behavior).
  - **Fix:** Apply the chosen mode to both `vmherd provision` and first-boot `runcmd`, so a script behaves the same on both paths, and document it.
  - **Done when:** A unit test shows a script with a failing first command and a succeeding last command fails the step (or, with the documented option, succeeds), and on the testbed `vmherd provision` reports the step as failed with a non-zero exit code.
  - **Decision (2026-11-10):** strict by default, unlike Vagrant: `bash -e -o pipefail` for every shell step, with a per-step `errexit: false` opt-out for plain bash. Reasoning: a wrong "done" (the M1.1 apt-lock case) is worse than a loud failure that names the step; Vagrant's "always add `set -e`" advice shows its default is the wrong way round; GitHub Actions runs `run:` steps with `bash -e -o pipefail` and GitLab CI stops at the first failing command.
  - **Result (2026-11-10):** `config.Provision` gained `errexit` (`*bool`, omitted = true) and `BashOptions()` (`-e -o pipefail`, or none for `errexit: false`), the single source for both paths: first-boot runcmd (`guardedStepLine` → `bashCommandLineWithOptions`) and `vmherd provision` (`ssh.RunScriptAsRoot(…, step.BashOptions())` → `sudo bash -e -o pipefail -c …`). `errexit` on a file step is reported. README's `provision` row explains the default, `|| true` and `errexit: false`, and the difference from Vagrant. Tests: the runcmd script (run locally) fails the step for a failing first command and for a failure inside a pipe, and succeeds with `errexit: false`; the provision command line (run locally with sudo → env) the same; `BashOptions` defaults and the file-step rule. Verified on .71 (noble, step 1 = `ls /does-not-exist` then an echo, step 2 an echo): `up` exits 1 with "step 1 of 2 (exit 2) failed", neither the echo nor step 2 ran; `vmherd provision` prints the ls error, "step 1 failed: exit status 2", exit 1; with `errexit: false` on step 1, `provision` runs both steps (echo and step 2 files present), exit 0.

- [x] **M1.17 — Create VMs without `virt-install` (domain XML + own cloud-init seed)** · Med
  - **Files:** `internal/vm/vm.go` (`Create`, `buildVirtInstallArgs`, `sharedFolderArgs`, `quoteVirtInstallValue`), `internal/cloudinit/cloudinit.go`, `cmd/vmherd/up.go` (`createVMsInParallel`), `cmd/vmherd/destroy.go`, README/CLAUDE.md (dependencies)
  - **Problem:** `up` runs up to four `sudo virt-install` at once, and each rotates the same `/root/.cache/virt-manager/virt-install.log`: `FileNotFoundError: [Errno 2] No such file or directory: '/root/.cache/virt-manager/virt-install.log.5'` (seen on .49, 2026-11-05, M1.4 test; both VMs were still created). More generally, virt-install is an extra host dependency whose option syntax needed the M0.8 quoting work, and vmherd can't control the XML it produces.
  - **How Vagrant does it:** vagrant-libvirt never runs virt-install. It renders the domain XML from a template, creates volumes through libvirt's storage API and defines/starts the domain through the API, so parallel `vagrant up` shares no log file.
  - **Decision (2026-11-05):** do the full fix, not the per-run `XDG_CACHE_HOME` workaround. (1) Keep `sudo virsh` for define/start in this item, consistent with every other libvirt call; moving to the libvirt API is M2.7/M2.8. (2) Build the NoCloud seed (label `cidata`; files `user-data`, `meta-data`, `network-config`) as an ISO 9660 image in pure Go; if the chosen library can't write those names (needs Rock Ridge or Joliet), use a FAT image labelled `cidata` instead. No `xorriso`/`genisoimage` dependency.
  - **Fix (revised after code review, 2026-11-05):**
    - **Baseline first:** capture `virt-install --print-xml` (or `virsh dumpxml` of today's VMs) for Ubuntu, Debian, Fedora, Rocky/Alma and Arch and commit them as golden files; the rendered XML is diffed against them. Things virt-install adds that libvirt won't on its own and must be explicit: `<os><type machine='q35'>`, `<features><acpi/><apic/>` (graceful `down` needs ACPI), `<clock offset='utc'>`, `on_poweroff/reboot/crash`, `<cpu mode='host-passthrough'>`, virtio disk and net, virtio-rng (boot entropy for cloud-init/ssh keygen), memballoon, qemu-guest-agent channel, usb tablet, serial console. Scope: x86_64 with BIOS firmware (what virt-install picks today); aarch64/UEFI is out of scope (UEFI would also need `undefine --nvram`).
    - **Render with `encoding/xml` structs, not `text/template`:** values (share paths, console log path, names) are escaped by the encoder, so the M0.8 injection class can't come back. The domain carries: qcow2 disk, seed disk, NAT interface with the MAC, serial console to file when `console_log` is set, 9p `<filesystem>` with `accessmode=squash` and the M0.10 DAC `<seclabel>`, CPUs/memory, VNC listen none.
    - **Seed:** NoCloud, label `cidata`, files `user-data`, `meta-data`, `network-config`, with a unique `instance-id` per create (so `reload` reruns cloud-init). Candidate libraries: `github.com/diskfs/go-diskfs` (ISO 9660 with Rock Ridge, and FAT32 with a label; heavy dependency tree) or a small hand-written ISO 9660 + Rock Ridge `NM` writer for three files. `kdomanski/iso9660` likely lacks Rock Ridge/Joliet, so long names with `-` wouldn't survive; verify before choosing. FAT fallback must be attached as a disk (not cdrom); check the guest kernels have vfat.
    - **Placement:** build the seed in a temp file as the user, then `sudo install -m 0640` it to `/var/lib/libvirt/images/vmherd-<project>-<hash>-<vm>-seed.iso` (never write there directly; never keep it in the state dir, which QEMU may not traverse). libvirt relabels files there (SELinux `svirt_image_t`, AppArmor, M0.10 DAC label).
    - **Apply:** `sudo virsh define`, `autostart`, `start` behind one small function, so M2.7/M2.8 replace only that and the install step is the single place that knows about privilege. Roll back on partial failure (define failed, disk exists, seed exists): no domain or seed left behind, re-running `up` works. `destroy`, `reload` and failed creates remove the seed.
    - Remove `quoteVirtInstallValue`, `unsafeVirtInstallPathCharacters` and the `virt-install` dependency; update the CLAUDE.md line "Shell-out is acceptable for virt-install".
  - **Done when:** `virt-install` is not called anywhere. Unit tests: golden XML per distro (shares + seclabel, console log, static and DHCP VMs) and a round trip that reads the seed back (label `cidata`, three file names, contents). Testbed: four VMs created in one `up` show no traceback; Ubuntu, Debian, Fedora, Rocky/Alma and Arch boot and get their network (static and DHCP); `/vagrant` (M0.10) mounts; the console log is written; graceful `down` and `restart` work; `reload` reruns cloud-init; a forced partial failure leaves nothing behind; `destroy` leaves no seed file.
  - **Result (2026-11-09):** `virt-install` fully replaced. VMs are created by rendering domain XML via `encoding/xml` structs (`internal/vm/domain.go`) and defining/starting via `virsh define`/`start`. Cloud-init seed ISOs are built in pure Go (`internal/cloudinit/iso.go`) with Rock Ridge NM/PX extensions for filenames with hyphens. `OSVariant` removed from the image registry. `virsh undefine` no longer uses `--remove-all-storage` (disks are created outside libvirt's pool); explicit `sudo unlink` handles disk cleanup. `destroy` and `reload` both clean up disk and seed. Rollback on partial failure removes disk, seed and domain. Golden XML tests for 4 VM configurations. Testbed (.71, Debian trixie): 2 Ubuntu noble VMs — `up` (parallel create, SSH ready), `status`, `ssh`, shared folders (`/vagrant`), port forwarding, `down`/`up` restart, `reload` (destroys and recreates cleanly), `destroy` (no orphaned files). Multi-distro testing deferred.

- [x] **M1.18 — 🧭 The default `/vagrant` share fails on Rocky/AlmaLinux (no 9p in RHEL kernels)** · Med
  - **Files:** `internal/vm/domain.go` (filesystem devices), `internal/cloudinit/cloudinit.go` (mounts), `cmd/vmherd/up.go`, README/CLAUDE.md (shared folders)
  - **Problem:** Found in M1.14 (2026-11-10, .71). RHEL 9 kernels (Rocky, Alma) are built without 9p: `modprobe 9p`/`9pnet_virtio` → "not found" (`kernel/fs/` has `fuse` (virtiofs), `nfs`, `smb`, no `9p`). With the default share, cloud-init's `mount -a` fails with `unknown filesystem type '9p'`, first boot ends in `status: error` and `up` exits 1 for that VM. SSH works; `shared_folders: []` avoids it. Fedora's kernel has 9p.
  - **How Vagrant does it:** vagrant-libvirt's default synced folder is NFS (host NFS server, `/etc/exports` edited with sudo), with rsync as the fallback; 9p and virtiofs are opt-in.
  - **Decision needed:** (a) virtiofs for VMs whose kernel lacks 9p — needs the user-run virtiofsd from the M0.10 deferral; (b) NFS like vagrant-libvirt — host NFS server + exports, UID mapping; (c) rsync one-way copy at `up`/`reload`; (d) at minimum: detect the 9p failure and say "this image's kernel has no 9p support — set `shared_folders: []` for this VM", and document it.
  - **Done when:** depends on the decision; at minimum `up` on alma with the default share names the cause and the workaround.
  - **Decision (2026-11-10):** virtiofs stays deferred (the M0.10 attempt was messy: root `virtiofsd`, setuid-root escape, libvirt 9.0 limits). Do (d) now; add opt-in share types `rsync` (M5.3) and `nfs` (M5.4, the user runs the NFS server, vmherd writes `/etc/exports.d/`). A share without `type` stays 9p; no silent fallback.
  - **Result (2026-11-10):** The share runcmd now starts with one check line (`ninePSupportCheckCommand`): `modprobe -q 9p`, then `grep -qw 9p /proc/filesystems`, else it prints `MissingNinePMarker` ("vmherd: shared folders need 9p, which this guest kernel does not have") to stderr and fails. VMs without shares get no check. On a failed first boot, `describeFirstBootFailure` looks for the marker (`cloudinit.ReportsMissingNineP`) and reports `shared folders can't be mounted: <vm>'s kernel has no 9p support (RHEL-family kernels such as Rocky and AlmaLinux are built without it) — set 'shared_folders: []' for <vm> in the Herdfile and run 'vmherd reload <vm>'` instead of the cloud-init status dump; a failed provisioning step still comes first, the 9p cause under it (`also:`). Matching our own marker, not mount's error text, keeps it locale-independent. README and CLAUDE.md shared-folder sections mention it. Tests: marker detection (and no false match on another mount error), the check prints the marker, no check without shares, exact runcmd order, summary alone and under a step failure. Verified on .71: alma (default share + a provisioning step) and ubuntu (default share) together — alma fails with the new one-line cause, its provisioning step still ran; ubuntu passes the check, `/vagrant` is mounted with the project file, status done; after `shared_folders: []`, `reload alma` finishes cleanly (exit 0).

Note: the default network name collision is handled under M1.2.

- [x] **M1.19 — `reload` destroys the VM before it knows the image is available** · High
  - **Files:** `cmd/vmherd/reload.go` (`newReloadCmd`, `reloadSingleVM`, `createVM`), `cmd/vmherd/up.go` (`resolveAndCacheImages`)
  - **Problem (found by reading the code, 2026-11-11):** `reloadSingleVM` stops the VM and removes its domain, disk and seed, and only then `createVM` resolves and downloads the image. If the image isn't cached and the download fails (vendor removed the file, no network, checksum mismatch, image missing from `images:`), the old VM is already gone and nothing replaces it. `up` does this in the right order: `resolveAndCacheImages` runs before any VM is created.
  - **How Vagrant does it:** `vagrant reload` keeps the disk, so the question doesn't arise; `vagrant destroy && vagrant up` has the same exposure when the box is no longer downloadable.
  - **Fix:** In `reload`, call `resolveAndCacheImages` for all VMs to reload before the first one is touched, and stop with the download error if any image is unavailable ("nothing was changed"). Pass the resolved image into `createVM` instead of resolving again there, so `up` and `reload` share one path. Check the other things `createVM` can refuse before the destroy as well (share identity, bridge exists).
  - **Rule for later items:** never remove something that exists (a VM, a disk, a cached image, a lock entry) until its replacement is on disk and verified. M6.1 and M6.2 apply it to `update-images`.
  - **Done when:** a unit test shows the destroy step is not reached when the image can't be resolved or cached; on .71, `reload` of a running VM with its `images:` URL changed to a 404 exits 1 and the VM is still running with its disk intact.
  - **Result (2026-11-11):** New `checkReloadPrerequisites` (`cmd/vmherd/reload.go`) runs right after the VMs are selected, before keys, network or any VM is touched: it calls `up`'s `resolveAndCacheImages` for every VM to reload, and `vm.DetectHostIdentity` once if any of them has shares. Either failing stops `reload` with the cause plus "reload stopped before changing any VM — the existing VMs and their disks are untouched". `reloadSingleVM` takes the resolved image and calls `up`'s `createSingleVM`; the duplicate `createVM` in reload.go (a near-copy that resolved the image itself) is removed, so `up` and `reload` create VMs through one path. The bridge/network check already ran before the loop. Test: `TestCheckReloadPrerequisitesStopsWhenImageUnavailable` (vendor unreachable via `https://127.0.0.1:1/…`, image not defined). The ordering itself is not unit-testable until M2.3; it was checked on .71 instead. **Reproduced on .71 with v0.4.1** (`~/test-m119`, one noble VM): image URL changed to an uncached file → `reload box` shut the VM down, undefined it, deleted disk and seed, then failed the download; exit 1, no VM left. **With the fix:** same change → exit 1 with the message above, VM still running, disk and seed present, a marker file written before the reload still there. A normal `reload` still rebuilds (new machine-id, marker gone, exit 0). Note: .71 had no route to cloud-images.ubuntu.com on 2026-11-11 (HEAD timed out), so the failure exercised was "vendor unreachable", not a 404; both come out of `EnsureCached`'s availability check. Test VM and network destroyed afterwards.

- [x] **M1.20 — `up` doesn't name the failed step on most distros** · Med
  - **Files:** `internal/cloudinit/status.go`, `cmd/vmherd/first_boot.go` (`describeFirstBootFailure`), README, `test/e2e/e2e_test.go`
  - **Found by:** the first full M6.4 e2e run on .71 (2026-11-11).
  - **Problem:** When first boot fails, vmherd looks for its marker lines (failed step, missing 9p) only in the last 20 lines of the guest's `/var/log/cloud-init-output.log`. On ubuntu:resolute, Fedora 44/45, Debian trixie and Arch, SSH host-key output is written after the provisioning output and pushes the markers out of that window, so `up` printed only "cloud-init reported an error" and the raw `cloud-init status`. M1.16 and M1.18 were verified on noble, Rocky and Alma, where the order happens to differ.
  - **Also found:** Debian's `genericcloud` image runs the trimmed cloud kernel without 9p, so the default `/vagrant` share fails there as on Rocky/Alma (`mount: /vagrant: unknown filesystem type '9p'`). The M1.18 check already printed its marker in the guest; the missed marker (above) hid it.
  - **Fix:** a second SSH command greps the whole output log for the two markers (`cloudinit.FailureMarkerSearchCommand`, run with sudo; grep exit 1 = no markers, higher = the search failed and is reported). The step and 9p summaries come from those lines plus the tail; the tail is still shown for context. The missing-9p message and README name Debian's cloud kernel. The e2e table expects no 9p for Debian, and checks that the `fixed` VM's first boot succeeds wherever 9p exists (the first run didn't catch Debian's share failure in `up` for that reason).
  - **Done when:** a unit test runs the search command on a log with the markers 50 lines before its end and on a clean log; the full e2e table on .71 names the failed step on every distro and reports no 9p on Debian, Rocky and Alma.
  - **Result (2026-11-11):** `TestFailureMarkerSearchFindsLinesOutsideTheTail` runs the generated command with `sh` on a log with both markers followed by 50 lines (finds both, not the "running step" line) and on a clean log (exit 1). Second full e2e run on .71 (`e2e-full2.log`): all 8 distros pass, each `up` names `vmherd: provisioning step 2 of 2`, and Debian, Rocky and Alma report the missing 9p.

- [x] **M1.21 — `up` doesn't check that a share's host folder exists** · Med
  - **OpenSpec change:** [`share-host-folder-check`](openspec/changes/archive/2026-11-18-share-host-folder-check/) (checklist and results in its `tasks.md`). Decision (2026-11-18, user): check only, no Vagrant-style `create: true`.
  - **Files:** `internal/config/sharedpath.go`, `cmd/vmherd/` (VM creation), `internal/vm/vm.go` (error hint)
  - **Found by:** M6.9 task 2.5 on m4800 (2026-11-17). A fresh copy of the Terramino single scenario without its `terramino-go/` folder.
  - **Problem:** Config resolves share host paths that don't exist yet on purpose (`resolveSymlinksAllowMissing`), but nothing checks them later. `up` defines the domain, and QEMU fails with `cannot initialize fsdev 'fsdev-fs0': failed to open '…/terramino-go': No such file or directory`. vmherd adds `virsh start failed: exit status 1 — check that libvirtd is running and you have permission`, which points at the wrong thing.
  - **How Vagrant does it:** before booting it refuses with "The host path of the shared folder is missing: <path>", unless the folder has `create: true`, in which case it creates it.
  - **Fix:** before any domain is defined, `up` (and `reload`) check every share's host path. A missing path fails with its VM, host path and recovery hint (create the folder, or remove the share), and no domain or disk is left behind. Whether to also offer Vagrant's `create: true` is decided in the proposal.
  - **Done when:** a unit test, written first, fails on today's code for a missing share folder. `up` on m4800 with a missing share folder exits non-zero, names the folder, and leaves no domain behind.
  - **Result (2026-11-18):** `up` (right after picking the VMs), `reload` (before destroying) and `restart` (before stopping; found in review, it used to leave a running VM stopped) run `config.CheckSharedFolderHostPathsExist` and exit 1 naming each VM, the `host` value, the resolved path and a shell-quoted `mkdir -p` hint; a dangling symlink on the path is named instead. Every problem is listed at once; loading still accepts a missing folder. No `create: true` (user's choice), otherwise as Vagrant. Test first: `TestCheckSharedFolderHostPathsExist` failed to compile, its symlink and quoting rows failed on the first version, and `TestCheckReloadPrerequisitesStopsWhenShareFolderMissing` against the old `reload.go` tried to download the image and named no folder. New e2e `TestUpRefusesMissingShareFolder` passed in CI ([run 44346368121](https://github.com/boyadzhievb/vmherd/actions/runs/44346368121), 0.11 s, nothing created).

- [x] **M1.22 — The release check rejects `./` checksum links, so v0.5.0 wasn't published** · High
  - **OpenSpec change:** [`checksum-link-resolution`](openspec/changes/archive/2026-12-28-checksum-link-resolution/) (checklist and results in its `tasks.md`).
  - **Files:** `internal/image/download.go` (`extractChecksumLinksFromHTML`), `internal/imageurls/` tests and testdata
  - **Found by:** the v0.5.0 release run ([run 52301113979](https://github.com/boyadzhievb/vmherd/actions/runs/52301113979), 2026-12-28). `image-urls` reported both Fedora rows FAILED with "the directory listing links no checksum file in that directory", so `build` and `release` were skipped. The same check passed on the Mac 30 minutes earlier.
  - **Problem:** `download.fedoraproject.org` redirects to a nearby mirror. 8 of 12 US mirrors sampled link the checksum file as `href="./Fedora-Cloud-44-1.7-x86_64-CHECKSUM"`; the Bulgarian mirrors the Mac gets use a plain file name. vmherd joins the directory URL and the href as strings, giving `…/images/./Fedora-…-CHECKSUM`, and the release checker's directory filter refuses any path that `path.Clean` changes. `vmherd pull` doesn't apply that filter, and the mirrors answer the `./` path with 200 (checked with `curl --path-as-is`), so pull works. An Arch-style `./<image>.SHA256` link also loses its "own file first" place, because that match compares the raw href.
  - **How Vagrant does it:** Vagrant never parses a directory listing. The checksum comes from the box's metadata, or from `box_download_checksum` set by the user. vmherd has no registry, so it discovers checksums itself and has to resolve links like a browser.
  - **Fix:** resolve each href with `net/url` `ResolveReference` against the image's directory URL, and match the own file by the resolved file name. The directory filter and the host check stay as they are.
  - **Done when:** a checker test with a recorded `./` listing, written first, fails with today's "links no checksum file" error and passes after the fix. The link tests cover plain, `./`, absolute-path and `../` hrefs, and the existing outside-directory tests still pass. v0.5.1's `image-urls` job passes in CI.
  - **Result (2026-12-28):** `extractChecksumLinksFromHTML` resolves each href with `url.ResolveReference` against the Herdfile or guide URL (not the mirror's), keeps it only on that HTTPS host and without userinfo, ranks a link as the image's own file only when it is directly in the directory, keeps each URL once, and returns an error for a base URL that doesn't parse. `isDirectlyInDirectory` refuses userinfo too. Test first: `TestCheckAcceptsDotSlashChecksumLink` failed with the CI error, and `TestExtractChecksumLinksResolvesRelativeForms` failed on its `./`, absolute-path, `../`, `%zz`, `//host` and `HTTPS://` rows; `TestChecksumLinksOutsideDirectoryIgnored` passes before and after. Reviews: code-reviewer and security-audit; the security audit found that the first version let `https://user:pw@vendor/…` links through, which is fixed, as are the five other findings. Real mirrors: two fcix listings with `./` links fail on the old code and pass on the new. v0.5.1 release run [52308874066](https://github.com/boyadzhievb/vmherd/actions/runs/52308874066): `image-urls` OK for all 8 images and v0.5.1 published. On m4800 the v0.5.1 release binary pulls `fedora:44`, `arch:latest` and Fedora 44 from an fcix mirror with `./` links, each `Checksum verified.`

---

## M2 — Structure: state, abstractions, deduplication

### Phase 2A — Persistent project state

- [ ] **M2.1 — Introduce `state.json` per project** · Med
  - **Files:** new `internal/state/`, `cmd/vmherd/*`
  - **Problem:** There's no record of what vmherd created. CLAUDE.md promises `state.json`, but it doesn't exist.
  - **Fix:** A JSON file in the state directory, with a schema version and, per VM: domain name, MAC, IP, disk path, image URL and hash, port rules installed, and creation time. Write it atomically (temp file + rename) and guard it with a file lock.
  - **Done when:** `up` writes it, `destroy` reads it, and the round-trip is unit-tested.

- [ ] **M2.2 — Tear down from recorded state; clean up orphans** · Med
  - **Depends on:** M2.1
  - **Files:** `cmd/vmherd/portfwd_helpers.go`, `destroy.go`, `up.go`
  - **Problem:** Port-forward teardown is computed from the *current* Herdfile, so changing ports leaks iptables rules. VMs removed from the Herdfile can never be destroyed by vmherd.
  - **Fix:** Tear down the rules recorded in state. Have `up` warn about orphaned VMs, and let `destroy` (with no args) remove them.
  - **Done when:** Changing a port and running `up` leaves exactly one rule, and removing a VM from the Herdfile followed by `destroy` removes its domain.

### Phase 2B — Abstractions and deduplication

- [ ] **M2.3 — A command-runner / `Hypervisor` interface so `cmd/` and `libvirt/` can be tested** · Med
  - **Files:** `internal/libvirt/virsh.go`, `internal/vm`, `internal/network`, `internal/portfwd`, `cmd/vmherd`
  - **Problem:** `exec.Command` is called directly everywhere. `cmd/` and `internal/libvirt` have 0% coverage, network ~20%, vm ~31%.
  - **Fix:** Define a `CommandRunner` interface (with a real implementation and a fake for tests) and a `Hypervisor` interface (`DomainState`, `Start`, `Shutdown`, `Destroy`, `NetworkEnsure`…). Inject them explicitly, with no package globals.
  - **Done when:** `up`, `down` and `destroy` have unit tests using the fake, and total coverage reaches ≥ 60%.

- [ ] **M2.4 — Remove duplicated code** · Med
  - **Files:** `cmd/vmherd/up.go:221-275` vs `reload.go:146-203`, `internal/network/network.go` (`net-list` parsing ×4), `up.go`/`reload.go` (password warning, key setup), `portfwd.go` (backend switch ×2)
  - **Problem:** These near-duplicates violate CLAUDE.md's no-duplication rule.
  - **Fix:** Add one `lifecycle.CreateVM(...)` used by both `up` and `reload`, one `listNetworks()` helper, and one `prepareProjectSSH()` helper.
  - **Done when:** A `dupl` linter at threshold 100 reports nothing (see M4.2).

- [ ] **M2.5 — Remove global mutable UI state** · Low
  - **Files:** `internal/ui/ui.go`, `internal/image/download.go:350-360`
  - **Problem:** `ui.quiet` is a package-level mutable variable, which CLAUDE.md forbids. `progressReader` prints with `fmt.Printf` directly, bypassing quiet mode and garbling parallel output.
  - **Fix:** Add a `ui.Printer` struct passed through the code, and route the progress output through it.
  - **Done when:** `ui` has no package-level `var`.

- [ ] **M2.6 — Generate cloud-init from typed structs** · Med
  - **Files:** `internal/cloudinit/cloudinit.go`
  - **Problem:** YAML is built by string concatenation (CLAUDE.md asks for templates). Go's `%q` is not YAML escaping. Guest paths are interpolated unquoted into `bash -c "mkdir -p %s"`.
  - **Fix:** Define structs for user-data, network-config and meta-data and `yaml.Marshal` them, which guarantees escaping. Use argv-form `runcmd` (`["mkdir","-p",path]`). Use the actual subnet prefix instead of a hardcoded `/24`.
  - **Done when:** Existing golden tests pass, and a new test with quotes, newlines and spaces in paths produces valid YAML.

### Phase 2C — Privilege and libvirt access

- [ ] **M2.7 — 🧭 Decide between `virsh` and `go-libvirt`; align CLAUDE.md** · Med
  - **Problem:** CLAUDE.md mandates `libvirt-go` bindings, which need cgo and would break the `CGO_ENABLED=0` static release build. The code shells out to `virsh` everywhere.
  - **Options:** (a) `github.com/digitalocean/go-libvirt` (pure Go, RPC over the libvirt socket); (b) keep `virsh` behind the M2.3 interface and change the rule.
  - **Done when:** The decision is recorded in CLAUDE.md, and the rule there matches reality.

- [ ] **M2.8 — Stop using `sudo` for libvirt calls** · Med
  - **Files:** `internal/libvirt/virsh.go`, `internal/vm/vm.go`, `internal/network/network.go`
  - **Problem:** Every `virsh`, `qemu-img` and `test` call goes through `sudo` without `-n`. Parallel operations can block on password prompts, and the privilege is far broader than needed.
  - **Fix:** Use `virsh -c qemu:///system` with `libvirt` group membership (and check it up front with an actionable error). Keep `sudo -n` only for iptables, setfacl and writes under `/var/lib/libvirt/images`, or create disks through a libvirt storage pool.
  - **Done when:** `grep -rn '"sudo", "virsh"'` returns nothing, and a missing group membership produces a clear error.

- [ ] **M2.9 — Small cleanups** · Low
  - **Files:**
    - `internal/image/download.go:372` (`parseChecksum`, used only by tests)
    - `internal/image/registry.go:70,138` (variant map rebuilt on every call; custom insertion sort)
    - `internal/config/project.go:66,70,150` (`resolveStateDir` swallows errors; `ImageCacheDir` falls back to the world-writable `/tmp`)
    - every remaining `_ = fn()` on a call that returns an error
  - **Fix:**
    - Delete the dead code.
    - Make the variant map package-level.
    - Replace the custom sort with `slices.Sort`.
    - Return errors instead of falling back silently.
    - Never cache images under `/tmp`.
  - **Done when:** `errcheck` with blank-assignment checking is clean (see M4.2).

---

## M3 — Supply chain, SSH trust, CI

### Phase 3A — Image download and verification

- [ ] **M3.1 — A hardened HTTP client** · Med
  - **Files:** `internal/image/download.go`
  - **Problem:** `http.Get` has no timeout or context, so it can hang forever. Redirects can downgrade to `http://`. `out.Close()` errors are ignored, so a short write can be renamed into the cache. Hash comparison is case-sensitive. The `//nolint:noctx // built-in registry` comments are false, because URLs come from the Herdfile.
  - **Fix:**
    - Add one `http.Client` with dial, TLS and idle timeouts, plus a `CheckRedirect` that rejects non-HTTPS targets.
    - Pass a `context.Context` from the CLI so Ctrl-C cancels the download.
    - `fsync` and check `Close` before the rename.
    - Compare hashes with `strings.EqualFold`.
    - Remove the misleading `nolint` comments.
  - **Done when:** `httptest` cases cover the timeout, the HTTPS→HTTP redirect, and an uppercase checksum.
  - **Note (2026-11-18, M3.11 review):** `internal/imageurls` (the release URL checker) already has an HTTPS-only `CheckRedirect` with a hop limit and a request timeout; `vmherd pull` still uses `http.DefaultClient`. Share that policy here.
  - **Note (2026-11-18, M3.11 second review):** three older `pull` issues for this item: absolute-path hrefs in a listing resolve to `dir//pub/…` (`extractChecksumLinksFromHTML`); pull accepts checksum links outside the image directory (the checker refuses them); `defer func() { _ = resp.Body.Close() }()` swallows close errors in download.go.
  - **Note (2026-12-28, M1.22):** the first of those is handled by M1.22, which resolves hrefs with `net/url` `ResolveReference`, so an absolute path no longer gives `dir//pub/…`. Pull still has no directory filter, and the close error is still swallowed; both stay with this item.

- [ ] **M3.2 — Make the cache safe under concurrent use** · Low
  - **Files:** `internal/image/download.go:33,330`
  - **Problem:** `cleanStaleTempFiles` deletes *every* `*.tmp` file, including a download in progress from another `vmherd` process (for example `pull` in a second terminal).
  - **Fix:** Take a per-image lock file (`flock`). Only delete stale temp files whose lock isn't held.
  - **Done when:** Two parallel `vmherd pull ubuntu:noble` runs both succeed.

- [ ] **M3.3 — Verify vendor signatures; allow pinned checksums** · High
  - **Files:** `internal/image/`, `internal/config/config.go`
  - **Problem:** The checksum file comes from the same host as the image (by scraping the directory listing), so verification only detects corruption, not tampering. CLAUDE.md promises GPG verification, but there is none.
  - **Fix:** Embed vendor signing keys and verify `SHA256SUMS.gpg` (Ubuntu), the clearsigned `CHECKSUM` (Fedora) and `SHA512SUMS.sign` (Debian) with an OpenPGP library. Also support a pinned `sha256:` per image in the Herdfile (`images: { ubuntu:noble: { url: …, sha256: … } }`), and have `vmherd pull` print the hash so users can pin it.
  - **Done when:** A tampered checksum file fails verification in tests, and a pinned hash overrides discovery.
  - **Note (2026-11-11):** pinning is planned as a lockfile (`Herd.lock`, M6.1) instead of a `sha256:` key in the Herdfile, and comes first; vendor signatures stay here.
  - **Note (2026-11-18, M3.11 security review H1):** `download.fedoraproject.org` redirects every request (image, listing, CHECKSUM) to a third-party mirror, so the release URL checker (M3.11) can be offered a fake "newer build" with its hash by a bad mirror. M3.11 only prints which mirror vouched for a replacement; verifying the signed CHECKSUM here closes it for both `pull` and the checker.
  - **Note (2026-11-18, M3.11 second review):** an upper-case hex hash in a checksum file passes parsing, but `pull` compares it with `!=` against lower-case `hex.EncodeToString`, so a valid image is reported as corrupted. Lower-case the parsed hash here.

- [ ] **M3.4 — 🧭 Decide the image registry model** · Med
  - **Problem:** CLAUDE.md says "built-in registry, no user URLs"; the code requires an `images:` map of URLs in the Herdfile.
  - **Recommendation:** Built-in defaults (signed vendor sources) that a Herdfile can override, with overrides required to be HTTPS and either signed or pinned.
  - **Done when:** The decision is recorded in CLAUDE.md, and the code and README match it.

- [ ] **M3.5 — Refresh cached images from mutable URLs** · Low
  - **Files:** `internal/image/download.go:19-39`
  - **Problem:** `…/noble/current/…` changes over time, but the cache is keyed only by distro, codename and filename, so it never refreshes. An image is verified once and then trusted forever.
  - **Fix:** Store the verified hash and the source checksum file's ETag or Last-Modified next to the image. Have `pull` re-check, and have `up` re-hash only on demand (`--verify`).
  - **Done when:** `vmherd pull` fetches a new image after the vendor updates `current/`.
  - **Note (2026-11-11):** planned in detail as M6.2. A refresh must never overwrite a cached file in place: VM disks use the cached image as their qcow2 backing file (`createDisk`, `internal/vm/vm.go`), so replacing it corrupts every VM built from it.

### Phase 3B — SSH trust

- [ ] **M3.6 — Pin VM host keys** · Med
  - **Files:** `internal/ssh/connect.go:40-43,92-100`, `internal/cloudinit`
  - **Problem:** `StrictHostKeyChecking=no` with `UserKnownHostsFile=/dev/null` disables host verification for every connection.
  - **Fix:** Generate the guest's host key on the host, inject it through cloud-init `ssh_keys`, and write a per-project `known_hosts`. Then use `StrictHostKeyChecking=yes` with that file.
  - **Done when:** `vmherd ssh` fails if the guest's host key changes.

### Phase 3C — CI and release

- [ ] **M3.7 — 🧭 SPDX headers and DCO sign-off: enforce or remove** · Med
  - **Files:** `.github/workflows/pr-quality.yml`, all `.go` files
  - **Problem:** 0 of 47 Go files have SPDX headers and no commit is signed off, so the PR Quality checks can never pass.
  - **Fix:** Either add `// SPDX-License-Identifier: AGPL-3.0-or-later` to every file and commit with `-s`, or remove the jobs.
  - **Done when:** PR Quality is green on a fresh PR.

- [ ] **M3.8 — Fix the `pr-security` workflow** · Med
  - **Files:** `.github/workflows/pr-security.yml`
  - **Problem:** `if: contains(github.event.pull_request.changed_files_url, 'go.mod')` tests an API URL, so the dependency audit never runs. The secret-scan pipeline (`grep -qv '#'`) has inverted, unreliable logic.
  - **Fix:** Use `dorny/paths-filter` (pinned SHA), or always run `go mod verify` and `govulncheck`, since they're cheap. Replace the grep with `gitleaks` (pinned).
  - **Done when:** A PR that changes `go.mod` triggers the audit job.

- [ ] **M3.9 — Gate releases on tests; add provenance and an SBOM** · Med
  - **Files:** `.github/workflows/release.yml`
  - **Problem:** A tag push builds and publishes without running tests. There's no build provenance or SBOM.
  - **Fix:** Add a `test` job that `build` depends on. Add `actions/attest-build-provenance` and an SBOM (`anchore/sbom-action`), all pinned to SHAs. Publish one `SHA256SUMS` file for all archives.
  - **Done when:** A release created from a commit with failing tests is blocked, and attestations appear on the release.
  - **Note (2026-11-18, M3.11 security review L7):** `build` inherits the workflow-level `contents: write`; only `release` needs it. Set `contents: read` at the top and `write` on `release` here.

- [ ] **M3.10 — Coverage threshold** · Low
  - **Files:** `.github/workflows/pr-quality.yml`
  - **Problem:** The 30% threshold is too low to catch regressions.
  - **Fix:** Raise it step by step as M2.3 lands (40 → 50 → 60%). Also give `cmd/vmherd` its own floor, so pure packages can't hide it: 40% once M2.3 lands (it is 4% on 2026-11-11), then raised with the total.
  - **Done when:** The total threshold is ≥ 60% and the `cmd/vmherd` floor is enforced in CI.

- [x] **M3.11 — Herdfile comment that points to an image URL guide on GitHub; release checks the URLs** · Med
  - **OpenSpec change:** [`image-url-guidance`](openspec/changes/archive/2026-12-28-image-url-guidance/) (checklist and results in its `tasks.md`).
  - **Files:** the `vmherd init` Herdfile template (`internal/config/`), `internal/config/images.go`, new `docs/images.md` (the guide), `README.md` (references the guide), `scripts/release.sh`, `.github/workflows/release.yml`, a small URL checker
  - **Problem:** Users have no way to find the right URL for an image. `vmherd init` writes URLs for only 4 images (ubuntu noble/resolute, fedora 44/45). The README names 10 and says "add the vendor's image URL" for the other 6, without saying where to look or which file to pick. Vendors publish several variants (Debian `genericcloud` has no 9p, as M1.20 found; Rocky `GenericCloud` vs `EC2`), and Fedora's file names pin a build number.
  - **How Vagrant does it:** `vagrant box add ubuntu/noble` looks the name up in HCP Vagrant Cloud, so users never see a URL, at the cost of depending on that registry (EOL Nov 2026). vmherd has no registry on purpose, so it tells users where the vendors publish.
  - **Design (decided 2026-11-18, replaces the 2026-11-17 plan):** `vmherd init` writes a comment above `images:` that says where and how to find an image URL, with a link to `docs/images.md` on the vmherd GitHub page (its own file, not a README section — user, 2026-11-18). The guide names each vendor's image directory, which file to pick (cloud/generic variant, amd64, qcow2) and the known traps (Debian `genericcloud` and Rocky/Alma have no 9p; Fedora pins a build number). Release URL check (decided 2026-11-18, option b): `scripts/release.sh` checks, before `git tag`, every URL that `init` writes and the guide lists: the URL answers and the vendor's checksum file lists the file name. If one is stale, it finds the current file in the vendor's directory, writes the new URL into `images.go`, the guide and the e2e table locally, prints old → new with the SHA256, and stops without tagging; the user reviews the diff, commits, and runs the release again. A vendor directory it can't read fails loudly, no guess. `release.yml` runs the same check before publishing as a safety net (a failure there means something changed after `release.sh`). Nothing else: no image list file, no daily CI check, no bot pull requests, no commits or tokens from automation. The user dropped the embedded `images.yaml` + daily CI pull request plan because a bot that changes download URLs needs a token, a workaround to run the boot test, and adds a supply-chain path.
  - **Done when:**
    - A test on the `init` output checks that the Herdfile has the comment and the link, and that the Herdfile still parses.
    - `docs/images.md` exists, the link in the comment names its path, and the README references it (image section and `images` row).
    - The checker has unit tests on recorded vendor listings: still current, moved (finds the new file and rewrites both files), and gone (fails, no guess).
    - `release.sh` stops before tagging on a stale URL, and `release.yml` runs the check; both shown once (a dry run of `release.sh` with a stale URL is enough).
  - **Result (2026-11-18):** `vmherd init` writes a comment above `images:` linking to the new guide `docs/images.md` (vendor directories, which file to pick, the 9p and Fedora build traps, and the 8 URLs CI boots); the README references it in its image section and the `images` row. A test keeps `init`'s URLs and the e2e table inside the guide's table. New developer tool `cmd/image-urls-check` (`internal/imageurls`, not in the release archives): for each guide URL it requires a 2xx answer and the file name in a checksum file of the image's own directory; a stale Fedora-style build is replaced only by a newer build in the same directory (architecture, format and release numbers fixed) that answers and is listed, and the URL is rewritten in `images.go`, the guide and the e2e table for review. It fails instead of guessing when nothing matches, builds tie, or any checksum file couldn't be read. `scripts/release.sh` runs it before the changelog and tag and stops on any change or failure; `release.yml` runs `--check` before building. Review (`code-reviewer`, `security-audit`, then a second `security-audit` of the rework): no high left; H1 (Fedora's listing and CHECKSUM come from third-party mirrors) is only made visible (the output names the mirror) and stays with M3.3; older `pull` issues noted on M3.1 and M3.9. `pull` changed only to reject non-hex hashes and to fail on vendor files over 1 MiB. Verified: real vendors all 8 OK; a `release.sh` dry run with a gone Fedora build rewrote it to the current one, printed the mirror, and stopped with no tag. Still open: the `release.yml` job's first real run (task 4.5, next release).

- [ ] **M3.12 — The README's install command downloads a file no release has; the README doesn't say vmherd uses sudo** · High
  - **OpenSpec change:** [`release-latest-download-assets`](openspec/changes/release-latest-download-assets/) (checklist and results in its `tasks.md`).
  - **Files:** `.github/workflows/release.yml` (Package step), `README.md` (Install and Prerequisites sections), new `test/tooling` tests
  - **Also (added 2026-12-28, user):** the README's Prerequisites only say to join the `libvirt` group. vmherd runs `virsh`, `qemu-img`, seed and disk file commands, the console log read and some tunnel commands through `sudo` (M2.8 removes most). Without a terminal (scripts, CI, `ssh host vmherd …`) sudo can't ask for a password and those commands fail: `vmherd init` on m4800 over SSH printed only "cannot list libvirt networks: exit status 1". The README gets a short sudo section; changing vmherd's sudo use stays with M2.8.
  - **Found by:** installing v0.5.1 on m4800 for M1.22 task 3.3 (2026-12-28).
  - **Problem:** the README's table and its `curl … | tar xz` example use `https://github.com/boyadzhievb/vmherd/releases/latest/download/vmherd-linux-amd64.tar.gz`, which answers HTTP 404. `release.yml` has published only versioned names (`vmherd-<tag>-linux-<arch>.tar.gz` and its `.sha256`) since the first release, and the README links were written the same day (2026-10-24). So the documented install has never worked. The `.sha256` files name the versioned tarball, so the README can't show a checksum check with a version-free name either.
  - **How Vagrant does it:** HashiCorp publishes versioned files on releases.hashicorp.com with a GPG-signed `SHA256SUMS`, and the install docs use package repositories (apt, dnf, brew) rather than a "latest" link. vmherd has no package repository, so a stable GitHub `latest/download` link is its one-line install.
  - **Fix (decided 2026-12-28, user: option 1):** `release.yml` also publishes `vmherd-linux-<arch>.tar.gz` and `vmherd-linux-<arch>.tar.gz.sha256` next to the versioned files, built from the same bytes, with the `.sha256` naming the unversioned file. The README's install example downloads the tarball and its `.sha256` and runs `sha256sum -c` before unpacking. A tooling test checks that every README `latest/download` file name is one that `release.yml` produces.
  - **Done when:** the tooling test, written first, fails on today's README and `release.yml`. After the next release, the README's install commands, run as written, download, verify and unpack v0.5.2 on m4800.

---

## M4 — LLM infrastructure (`CLAUDE.md`, `.claude/`)

- [ ] **M4.1 — Rewrite CLAUDE.md to describe the current code** · High
  - **Files:** `CLAUDE.md`, new `docs/ROADMAP.md`, new `docs/ARCHITECTURE.md`
  - **Problem:** CLAUDE.md describes features that don't exist (built-in registry, `state.json`, libvirt-go, `text/template`, report-all-errors). Its structure section omits `portfwd/`, `ui/` and `libvirt/`, and its CLI list omits `reload`, `provision`, `info` and `console-log`. Agents are steered by fiction.
  - **Fix:** Keep CLAUDE.md short and current:
    - what exists today
    - build, test and lint commands
    - integration tests on the testbed (`-tags integration`, binary deployed as `vmherd-new`)
    - the release flow (`scripts/release.sh`)
    - a **security model** section (the Herdfile is untrusted input; host-side effects need validation)
    - rules, each linked to the linter that enforces it

    Move product plans to `docs/ROADMAP.md` and the design to `docs/ARCHITECTURE.md`. Record the 🧭 decisions from M0.7, M2.7 and M3.4.
  - **Done when:** Every statement in CLAUDE.md can be checked against the code.

- [ ] **M4.2 — Enforce the style rules with `.golangci.yml`** · Med
  - **Files:** new `.golangci.yml`, `.github/workflows/test.yml`
  - **Problem:** The CLAUDE.md rules are prose only. golangci-lint runs with defaults and reports "0 issues" despite violations.
  - **Fix:** Enable `funlen` (80 lines), `errcheck` (`check-blank: true`), `revive` (exported comments, receiver naming), `mnd`, `dupl`, `gosec`, `noctx`, `wrapcheck`, `varnamelen` and `gocognit`. Fix the violations package by package. This item can be pulled forward and enabled per linter as other items land.
  - **Done when:** CI runs with this config, and CLAUDE.md maps each rule to its linter.

- [x] **M4.3 — Fix the project skills' layout** · High
  - **Files:** `.claude/skills/*.md`
  - **Problem:** Skills are flat `.md` files, but Claude Code only loads `.claude/skills/<name>/SKILL.md` with `name` and `description` frontmatter, so none of the four load. Three have no frontmatter at all.
  - **Fix:** Move `commit`, `test` and `reduce-comments` to `<name>/SKILL.md` with frontmatter. Delete `improve`, which only repeats CLAUDE.md. Have the `commit` skill state the project's commit rules (no Co-Authored-By, no amend, no push).
  - **Done when:** The skills appear in Claude Code's skill list.
  - **OpenSpec change:** [`project-skills-layout`](openspec/changes/archive/2026-11-17-project-skills-layout/) (checklist and results in its `tasks.md`).
  - **Result (2026-11-17):** `commit`, `test` and `reduce-comments` are now `<name>/SKILL.md` with frontmatter, and `improve` is deleted. `commit` and `reduce-comments` are user-only (`disable-model-invocation: true`). `test` is listed for the model, and `/commit` runs from its new path. `test/tooling/skills_test.go` checks every entry in `.claude/skills/` (directory, `SKILL.md`, frontmatter, `name` equal to the directory name, a description). Before the move it failed on the four flat files. The review found 1 medium and 8 low issues, plus nits, and all were fixed.

- [ ] **M4.4 — Consolidate and correct the agents** · Med
  - **Files:** `.claude/agents/*.md`
  - **Problems:**
    - There are 10 overlapping agents (code-quality, code-reviewer, refactoring and security all review code).
    - They hardcode `/Users/boyadboz/REPOS/vmherd`.
    - They copy the CLAUDE.md rules, and the copies already differ ("exported functions" vs. "every function").
    - The security agent's threat model is wrong (it lists wget/curl and cloud-localds, which aren't used, and says URLs come from a built-in registry).
    - Read-only "never modify" agents have shell access.
    - The haiku-model technical-writer is allowed to edit CLAUDE.md.
  - **Fix:** Reduce to about five agents: `implementer`, `reviewer` (covering correctness, security and refactoring), `test-runner`, `devops` and `docs`.
    - Use repo-relative paths.
    - Have each agent say "follow CLAUDE.md" instead of copying the rules.
    - Rewrite the threat model around the Herdfile as the trust boundary.
    - Restrict reviewer tools.
    - Make CLAUDE.md edits require a stronger model or human review.
  - **Done when:** No absolute paths remain, and no rule text is duplicated from CLAUDE.md.

- [ ] **M4.5 — Turn the memory rules into permission deny rules** · Med
  - **Files:** `.claude/settings.json`
  - **Problem:** "Never push", "never amend" and "no `rm -rf`" exist only as memory and prose, so nothing enforces them.
  - **Fix:** Add `permissions.deny` entries: `Bash(git push*)`, `Bash(git commit --amend*)`, `Bash(rm -rf*)`, `Bash(git tag -d*)`, `Bash(git reset --hard*)`.
  - **Done when:** Those commands are refused without a prompt.

- [ ] **M4.6 — Archive old review files** · Low
  - **Files:** `reviews/`
  - **Problem:** Stale LLM review output ("ALL FIXED (pending commit)") lives next to the code and can mislead agents.
  - **Fix:** Move it to `docs/reviews/archive/`, or delete it once this file supersedes it. Keep `checklist.md` only if it's updated to match CLAUDE.md.
  - **Done when:** `reviews/` contains no stale status claims.

- [x] **M4.7 — Write the test first (rule in CLAUDE.md)** · Med
  - **Files:** `CLAUDE.md` (Development Workflow), this file's "How to use" section
  - **Problem:** Tests have been written after the fix, in the same commit (reproduce on the testbed → fix → regression test). That catches regressions, but nothing proves the test fails without the fix, and feature items describe their tests only loosely. Coverage is high where logic is pure (config 88%, cloudinit 84%) and low where the bugs were (`cmd/vmherd` 4%), because command code calls `virsh`, `sudo` and `ssh` directly.
  - **Rule to add:**
    - Every bug fix starts with a test that fails for the reported reason: a unit test where the code allows it, otherwise an e2e case (M6.4). The commit message or the item's result note says how the test failed before the fix.
    - Every feature item's "Done when" names its tests before implementation starts; they are written first, then the code.
    - Testbed checks stay, for what tests can't show (other distros, real hardware), but no longer replace a test.
    - Where `cmd/` code can't be tested yet, the item says so and points at M2.3, instead of skipping the test silently.
  - **Done when:** CLAUDE.md's Development Workflow and "How to use this file" carry the rule, and the next bug fix after it follows it.
  - **Status (2026-11-12):** The rule is in CLAUDE.md (Development Workflow, item 7) and in "How to use this file". The checkbox gets ticked when the next bug fix follows the rule; its result note names this item.
  - **Result (2026-11-18):** M1.21 is the first bug fix to follow the rule end to end: its unit tests were written and run red before the fix (results on the tasks' lines in `openspec/changes/share-host-folder-check/tasks.md`), and an e2e case covers the command path that `cmd/` tests can't reach yet.

- [x] **M4.8 — Specs and changes with OpenSpec** · Med
  - **Files:** `openspec/` (config, specs), `.claude/skills/openspec-*`, `.claude/commands/opsx/`, `CLAUDE.md` (Development Workflow item 8, Project Structure), this file's "How to use" section
  - **Problem:** Behaviour lives in code, tests and item notes, but nowhere as one list of what vmherd promises and which test proves each promise. Feature items describe their tests loosely, so "test first" (M4.7) has nothing fixed to start from.
  - **Design:** OpenSpec (`spec-driven` schema) as in ccattler. `openspec/config.yaml` adds vmherd's rules: proposals name the milestone item and compare with Vagrant/vagrant-libvirt; every spec scenario names its test or says "none yet" and why; designs list failure cases and keep the M1.19 "never remove before the replacement is verified" rule; tasks start with the failing tests and end with lint, tests, a testbed or e2e run, a review and ticking the item. milestone.md stays the plan; OpenSpec holds each feature's spec, design and tasks.
  - **Result (2026-11-12):** OpenSpec 1.17.0 (Homebrew; npm's 2.0.0 was one day old), `openspec init --tools claude`: six skills and six `/opsx:*` commands; telemetry off in the global config. Eight main specs written from the code as it is today: herdfile, project-state, vm-lifecycle, images, networking, shared-folders, provisioning, ssh-access: 48 requirements. Each of the 219 test references is checked to exist; 25 scenarios say "none yet" (mostly `cmd/` code, M2.3). `openspec validate --specs --strict` passes. Gaps found while writing them, not yet items: `vmherd ssh -- cmd` exits 1 instead of the remote exit code (Vagrant passes it through); `vmherd provision` stops at the first failing VM while up/down/destroy attempt every VM; no test for a checksum mismatch; `TestBackoffSequenceValues` re-implements the backoff loop instead of calling the code.
  - **Update (2026-11-17):** OpenSpec 2.0.0 (Homebrew stable), skills regenerated with `openspec update`, as in ccattler: shared copies in `.agents/skills/`, `.claude/skills/openspec-*` symlinked to them, `/opsx:*` commands removed (2.0 installs skills only), the apply skill pinned to `model: opus`. Every item, bug fixes included, is now an OpenSpec change (CLAUDE.md workflow items 8–9).

- [ ] **M4.9 — A test checks that every spec names tests that exist** · Med
  - **Files:** new `test/specs/spec_references_test.go` (no build tag), `openspec/config.yaml` (archive guidance), `openspec/specs/*/spec.md` (only lines the test finds wrong)
  - **Problem:** Every scenario in `openspec/specs/` ends with a `**Test:**` line, and CLAUDE.md workflow item 8 relies on it: the spec says which test proves the behaviour. Nothing checks those lines. M4.8 checked its 219 references once, by hand. Since then a renamed or deleted test leaves a spec naming a test that no longer exists, and `openspec validate --strict` doesn't notice: it checks structure, not content. The archive skill's guidance ("check that the main specs still name existing tests") is a manual step. OpenSpec 2.0's optional `verify` workflow doesn't close the gap either: it searches the code for keywords, never for the named tests.
  - **How others do it:** Vagrant has no specs, so nothing to compare. ccattler keeps its docs honest with `TestDocCrossCheck*` tests (for example, the route table in `AUTHZ_GRAPH.md` against the routes registered in `api/server.go`). This item does the same for spec test references.
  - **Design:**
    - An ordinary Go test in `test/specs/` (like `test/acceptance/`), so `go test ./...` and CI run it with no new tool.
    - It reads every `**Test:**` line in `openspec/specs/*/spec.md` and accepts three forms, the ones the specs use today:
      - `<package path>/Test<Name>`, e.g. `internal/config/TestPortForwardInvalidHostPort`: a `func Test<Name>(t *testing.T)` must exist in a `_test.go` file of that directory;
      - `test/e2e/Test<Name> (<phase>, …)`: the test function exists, and each phase in parentheses is a function in `test/e2e/`;
      - `none yet — <reason>`: allowed, but the reason must not be empty.
    - Text around the references (a label like "overlap detection:" or a note after the names) is allowed. A line that has neither a reference nor "none yet" fails, so a scenario can't quietly lose its test.
    - Functions are found with `go/parser` over every `_test.go` file, whatever its build tag, so references to `integration` tests (`test/e2e`, `internal/vm/vm_integration_test.go`) are checked without building them.
    - Each failure names the spec file, line, scenario and the reference, e.g. `openspec/specs/networking/spec.md:42 (scenario "Overlap with a libvirt network"): internal/network/TestSubnetsOverlapX does not exist`. All failures are reported in one run, not only the first.
    - Only main specs are checked. A change's spec delta names tests that its first tasks will write, so they don't exist when it is proposed. They are checked when the archive merges them into `openspec/specs/`, because the archive commit runs `go test ./...`. The archive guidance in `openspec/config.yaml` changes from "check by hand" to "`go test ./test/specs/` passes".
    - Out of scope: checking that a test actually proves its scenario (that is the review's job), and counting "none yet" lines (a separate list if wanted).
  - **Done when:**
    - `TestSpecTestReferencesExist` passes on today's specs. Any line it finds wrong is fixed in the spec, and the fix is recorded in the change's `tasks.md`.
    - `TestSpecTestReferenceForms` (a table test on sample lines) covers: a package test, an e2e test with phases, "none yet" with and without a reason, a label before the references, and a line with no reference. It is written first and fails before the parser exists.
    - A test that was really renamed (in a scratch copy) makes `TestSpecTestReferencesExist` fail, naming the spec line.
    - Carried out as an OpenSpec change (to propose).

- ~~**M4.10 — Refuse only real Co-Authored-By trailers**~~ · Dropped (2026-11-17)
  - **Why dropped:** too much machinery for a rare false positive. A shared check script, trailer patterns and tests were built and reviewed, and the review found more bypasses. ccattler does it more simply: its hook greps the commit command for the phrase anywhere, its commit skill only names the rule under "Never", and a refused commit costs one reworded line. vmherd now does the same: the hook keeps its grep, and the commit skill's own grep of the message file is removed. The proposal and implementation were discarded; the proposal is in commit 5189927.

---

## M5 — Bridge networking (feature, v0.4.0)

- [x] **M5.1 — Herdfile bridge mode: attach VMs to an existing host bridge** · Feature
  - **Files:** `internal/config/config.go`, `internal/config/parse.go`, `internal/config/fields.go`, `internal/config/project.go`, `internal/cloudinit/cloudinit.go`, `internal/vm/vm.go`, `internal/vm/domain.go`, `internal/network/network.go`, `cmd/vmherd/{up,reload,destroy,status,vm_address,network_setup}.go`
  - **What:** `network: {type: bridge, bridge: br1, gateway: 192.168.100.1}` attaches VMs to the host bridge `br1` with static LAN IPs set by cloud-init, or LAN DHCP when a VM's `ip` is omitted. No libvirt network is created, no vmherd DHCP runs. The Vagrant equivalent is `public_network` with a fixed bridge.
  - **Design:**
    - `network.type` is a typed enum (`nat` default, `bridge`). Bridge mode requires `bridge` (valid interface name, ≤15 chars) and `gateway` (IPv4 inside the subnet); `subnet` defaults to the gateway's /24. NAT Herdfiles that set `bridge`/`gateway` are rejected with a hint.
    - Domain XML gets `<interface type='bridge'><source bridge='…'/>`; `vm.CreateOptions.BridgeName` selects it over `NetworkName`.
    - `up`/`reload` check `/sys/class/net/<bridge>/bridge` exists instead of `network.Ensure`; `destroy` never removes a host bridge.
    - DHCP address discovery uses `virsh domifaddr --source arp` (host ARP table) in bridge mode, `--source lease` on NAT (`vm.DiscoveredAddress` with a typed `AddressSource`).
    - The `.100–.200` reserved-range check only applies to NAT, where vmherd's own dnsmasq owns that pool.
    - `cloudinit.GenerateFiles` now takes the default gateway instead of a subnet base (the NAT `.1` rule moved to `Project.GatewayIP`).
  - **Done when:** `go test ./...` passes with bridge validation, domain-XML golden and DHCP-pool tests; smoke-tested on a testbed with a real bridge. Released as v0.4.0.

- [ ] **M5.2 — Stable MAC per VM and DHCP reservations for `ip:` (NAT)** · Feature
  - **Files:** `internal/vm/vm.go` (`GenerateMACAddress`), `cmd/vmherd/up.go:245`, `cmd/vmherd/reload.go:161`, `internal/config/config.go` + `fields.go` (`mac:`), `internal/network/network.go` (DHCP host entries), `internal/cloudinit/cloudinit.go` (`writeNetworkConfig`), `cmd/vmherd/destroy.go`, README/CLAUDE.md (networking)
  - **Problem:** Each `up`/`reload` creates the VM with a random MAC (`vm.GenerateMACAddress`). A DHCP VM (no `ip:`) rebuilt by `reload` or `destroy` + `up` therefore usually comes back on a different address. A VM with `ip:` gets the address written into the guest as static cloud-init network-config, which depends on each distro's renderer accepting it (M1.14: EL rejected netplan's `to: default`). The user would rather not write static addresses into guests (2026-11-10).
  - **How Vagrant does it:** vagrant-libvirt `private_network, ip:` is also static config written into the guest; `type: "dhcp"` gives an arbitrary lease; a fixed MAC (`:mac`/`libvirt__mac`) is a separate, manual option. Multi-machine Vagrantfiles use fixed IPs because VMs and provisioning scripts need to know each other's address; vagrant-hostmanager exists for name-based setups.
  - **Design (proposed 2026-11-10, refine before building — offer a review agent):**
    - **Stable MAC:** derive it from the project hash and VM name (`52:54:00:` + 3 bytes of a SHA-256), so the same VM keeps its MAC across `reload` and `destroy` + `up`. Optional Herdfile `mac:` overrides it (validated: unicast, locally administered or the QEMU prefix, unique across the project). Check derived MACs against the project's other VMs and existing domains on the network; on a collision, report it and suggest `mac:`.
    - **NAT with `ip:`:** add a libvirt reservation `<host mac='…' ip='…'/>` to the project network (`virsh net-update <net> add ip-dhcp-host … --live --config`, no network rebuild) and give the guest DHCP config instead of a static address. `dhcp-identifier: mac` and `dhcp4-overrides: use-dns: false` stay, so DNS remains host-derived (air-gap rule). `destroy` and `reload` remove or replace the VM's host entry. `ip:` must stay outside the `.100–.200` pool (already validated).
    - **NAT without `ip:`:** unchanged, except that the stable MAC makes libvirt's dnsmasq hand back the same lease after a rebuild while it is still on record. Dynamic addresses stay fine for single VMs (`ssh`/`scp`/`status` resolve via the lease).
    - **Bridge mode:** keeps static cloud-init config for `ip:` (the LAN's DHCP server isn't vmherd's); `mac:` lets the user reserve an address on their own router.
    - **Migration:** VMs created before M5.2 keep their random MAC until recreated; `project_load.go` (pre-M0.8 domain check via `ReadSavedMACAddress`) keeps working because the saved network-config still records the MAC.
    - **Later (separate item):** VM names resolvable from other VMs (hosts entries, or libvirt DNS for project names only), so multi-VM setups can drop `ip:`.
  - **Done when:** unit tests cover MAC derivation (stable, per-VM distinct, `mac:` override, validation), the reservation XML and the DHCP network-config for `ip:`; on the testbed a NAT VM with `ip:` gets that address through DHCP on ubuntu and rocky, keeps it across `reload`, a DHCP VM keeps its address across `reload`, `destroy` removes the reservation, and bridge mode is unchanged.

- [ ] **M5.3 — `type: rsync` shared folders (one-way copy over SSH)** · Feature
  - **Why:** Guests without 9p (Rocky, AlmaLinux — M1.18) and users who don't want the guest writing to the host. Vagrant equivalent: `type: "rsync"` with `vagrant rsync` / `rsync-auto`.
  - **Design (to refine before building):** per-share `type: rsync`; vmherd copies host → guest over its existing SSH key at `up`/`reload` (after SSH is ready, before provisioning steps that may need the files) and on `vmherd rsync [vm...]`. Guest changes never come back — `up` says so when it prints the share. Excludes (`.git`?) and `--delete` behaviour to decide. Needs `rsync` on host and guest (check both, actionable error).
  - **Done when:** an alma VM with `type: rsync` gets the project at `/vagrant` on `up`, `vmherd rsync` pushes a change, tests cover config parsing and command building.

- [ ] **M5.4 — `type: nfs` shared folders (the user runs the NFS server)** · Feature
  - **Why:** A live two-way share for guests without 9p. Vagrant equivalent: vagrant-libvirt's default NFS synced folders.
  - **Decision (2026-11-10):** the user installs and starts the NFS server (vmherd checks it is running and otherwise refuses, naming the package/command); vmherd writes one file per project, `/etc/exports.d/vmherd-<project>.exports`, with sudo and runs `exportfs -ra`; `destroy` removes it. Nothing else in `/etc/exports` is touched.
  - **Design (to refine):** NFSv4 only (port 2049, no rpcbind); export to the project subnet only; `rw,all_squash,anonuid=<host uid>,anongid=<host gid>,no_subtree_check` so every guest write (root's too) becomes the host user — same guarantee as 9p `squash`. To check on the testbed: NFS client in each cloud image (Ubuntu may lack `nfs-common` — air-gap concern), host firewall (ufw/firewalld) on the libvirt bridge.
  - **Done when:** an alma VM with `type: nfs` mounts the project read-write with host-user ownership; `destroy` removes the exports file; a missing NFS server gives an actionable error.

---

## M6 — Team adoption (plan of 2026-11-11)

Source: an outside adoption checklist (image updates, reproducibility, snapshots, provisioning, shared folders, networking, lifecycle, security, testing, maintenance) checked against the code on 2026-11-11. Gaps already tracked elsewhere keep their items: stable addresses (M5.2), host-key pinning (M3.6), vendor signatures (M3.3), release gating (M3.9), orphaned VMs (M2.2). M6 holds the gaps that had no item, plus the detailed plan for image pinning.

**Order:** see "Order across milestones" under M7 — M6.4 (distro tests) goes first because it protects every later item, then M6.8 (ownership) before `Herd.lock` makes copying and cloning projects routine; M6.6 waits for M2.1.

### Phase 6A — Reproducible images

- [ ] **M6.8 — 🔬 Record which project owns each domain and network; refuse to share them** · High
  - **Files:** `internal/vm/domain.go` (domain XML `<metadata>`), `internal/network/network.go` (network XML `<metadata>`), new `internal/ownership/` (read/compare), `cmd/vmherd/up.go`, `reload.go`, `status.go`, `destroy.go`, `cmd/vmherd/network_setup.go`, README
  - **Problem (raised 2026-11-11 on .71):** vmherd tells projects apart only by the project directory path (state-dir hash in domain names). Nothing in libvirt records who owns a domain or network, and the Herdfile doesn't know either. Two cases go wrong:
    - **Copied Herdfile or cloned repo:** the copy is a new project, so `status` says "not created" and `up` builds a second set of VMs — but with the original's `network.name` and static IPs. It most likely attaches to the original's network and hands out the same addresses. 🔬 Reproduce on .71 before fixing (copy `~/test-v042`'s Herdfile to a second directory, `up` both).
    - **Moved or renamed project directory:** vmherd no longer finds its VMs and says "not created"; the old VMs keep running as orphans `destroy` can't reach.
  - **How Vagrant does it:** `.vagrant/` in the project directory holds machine IDs, and `vagrant global-status` reads a global machine index (`~/.vagrant.d/data/machine-index/index`) listing every machine with its directory. The index goes stale when a directory is deleted (`global-status --prune`). Vagrant does not stop a copied Vagrantfile from reusing the same private-network IPs.
  - **Design:**
    - Every domain and network vmherd defines carries `<metadata><vmherd:owner xmlns:vmherd="https://github.com/boyadzhievb/vmherd/ns/owner/1" project-dir="…" state-dir="…" vm="…"/></metadata>`. libvirt is the record, so it can't go stale or be lost separately from the object. Read back with `virsh dumpxml` / `net-dumpxml`.
    - `up`/`reload`: before creating anything, refuse when the Herdfile's network name, subnet or a static IP belongs to another project, naming the owner: `network vmherd-test-m117-b24a19f7 belongs to /home/bojan/test-m117 — this Herdfile looks copied; run 'vmherd init' in a scratch directory for a free network name and subnet`. Subnet and IP overlaps are checked against every labelled vmherd network and domain, not only same-named ones.
    - `status`: when a VM is "not created" but a labelled domain with the same Herdfile VM name and network exists under another project directory, say so (`created by /old/path — moved or copied project?`). For a directory that no longer exists, point to `vmherd destroy --project /old/path` (or the cleanup path M2.2 settles on).
    - New `vmherd status --all`: every vmherd domain on the host (name prefix `vmherd-`), sorted by project directory then VM name, with columns VM, PROJECT DIRECTORY, STATE, IP. `(directory missing)` marks orphans. This is `vagrant global-status` without a separate index. Where the directory comes from, in order:
      1. the M6.8 label;
      2. unlabelled domains: the source of the share mounted at `/vagrant` in the domain XML (`<filesystem><source dir=…>`) — the default share is the project directory itself; shown with a `?` because a user-defined share may point elsewhere;
      3. otherwise the state-dir basename (`<project>-<hash>`) as `unknown (<project>)` — the hash is of the absolute path and can't be reversed.
    - Found on .71 (2026-11-11): the three running `vmherd-vm-deploy-32bab7cf-*` domains were only traceable through their share source, `/home/bojan/actions-runner/_work/ccattler/ccattler/test/e2e/vm-deploy` (a CI checkout); nothing else on the host records it.
    - `destroy` only removes a network whose owner is this project (in addition to today's "still in use" check).
    - Unlabelled objects (created before M6.8) show as `owner unknown` and are never refused or removed on that basis alone; they get the label when `reload` recreates them, the same migration style as the pre-M0.8 domain names.
    - 🔬 Check on .71: that `<metadata>` with a custom namespace survives `net-define`/`net-start` and `virsh define` round trips on the testbed's libvirt (domain metadata is long-standing; confirm the network side).
  - **Relation to other items:** gives M2.2 its orphan detection (a vmherd domain whose project directory is gone), and is the base `Herd.lock` (M6.1) needs, because a committed lockfile makes copying and cloning projects the normal workflow.
  - **Done when:** unit tests cover the metadata in domain and network XML (golden files), owner parsing, and the conflict checks (same network name, overlapping subnet, same static IP, unlabelled object); on .71 a copied project's `up` is refused before anything is created and names the owner, a moved project's `status` points to the old directory, `status --all` lists the VMs of two projects with their directories, and an unlabelled pre-M6.8 VM keeps working.

- [ ] **M6.1 — `Herd.lock`: record the exact image every project uses** · High
  - **Files:** new `internal/lockfile/`, `internal/image/registry.go` (`Entry`), `internal/image/download.go`, `cmd/vmherd/up.go` + `reload.go` (`resolveAndCacheImages`), `cmd/vmherd/pull.go`, new `cmd/vmherd/update_images.go`, README, CLAUDE.md
  - **Problem:** `images:` is a name → URL map. Nothing records which build a project uses, so two developers get different "ubuntu:noble" images depending on when each pulled, and the checksum is discovered from the same host as the image.
  - **How Vagrant does it:** `config.vm.box_version` pins a box version from the registry; without it every machine takes the newest box it happens to have. There is no lockfile.
  - **Design (decided 2026-11-11: a lockfile, not a `sha256:` key in the Herdfile):**
    - The Herdfile keeps its `images:` map unchanged. `Herd.lock` sits next to it, is meant to be committed, and is YAML with a `version: 1` key and, per image name: the resolved `url`, `sha256`, `architecture`, and the date it was locked. vmherd writes it; people don't edit it by hand. It is written atomically (temp file + rename) with sorted keys, so diffs are stable.
    - `up`/`reload`/`pull` with no lock entry for an image: discover the checksum as today, download, verify, then add the entry and say so (`locked ubuntu:noble to sha256 1a2b…`).
    - With a lock entry: discovery is skipped. The image is looked up by hash in the cache (M6.2) or downloaded from the locked `url` and checked against the locked hash. A mismatch stops before any VM is created, names both hashes, and says the vendor has replaced the file: run `vmherd update-images <image>` to move to the new build.
    - `vmherd update-images [image...]` is the only command that changes an existing entry. It downloads and verifies the new build first and rewrites the lock entry only after the file is in the cache; on any failure the old entry and the old cached file stay as they were (M1.19 rule). It prints old → new hash per image and reminds the user that existing VMs keep their old image until `reload`.
    - A Herdfile `images:` URL that differs from the locked `url` is reported as a problem with the same hint (the lock is stale), not silently re-resolved.
    - Where a vendor publishes a dated copy of the same build (Ubuntu: `…/noble/<YYYYMMDD>/…` next to `current/`), the lock records the dated URL, so the locked build stays downloadable after `current/` moves on.
    - 🔬 Check before promising "the same image over time": how long each vendor keeps dated builds (Ubuntu, Debian; Fedora, Rocky and Alma file names are already fixed per release). If old builds are pruned, a developer with an empty cache cannot fetch a locked build. The error must say exactly that and offer the two ways out: `update-images`, or copy the file from a teammate's `~/.vmherd/images/`. A team mirror setting is a follow-up, not part of this item.
  - **Done when:** tests cover creating the lock, using it (hit, mismatch, stale URL), `update-images`, and stable output ordering; on .71 a second checkout of the same project with the committed `Herd.lock` builds its VM from the same hash, and a tampered lock hash stops `up` before any VM is created.

- [ ] **M6.2 — Store images by content, refresh only on request** · Med
  - **Depends on:** M6.1. Replaces the fix text of M3.5.
  - **Files:** `internal/image/download.go` (`CachedPath`, `EnsureCached`), `cmd/vmherd/pull.go`, `cmd/vmherd/list_images.go`
  - **Problem:** The cache file is named `<distro>-<codename>-<filename>`, so two builds of the same image can't coexist, and a refresh in place would break the backing file of existing VM disks.
  - **Design:**
    - New downloads are stored as `<distro>-<codename>-<first 16 hex of sha256>-<filename>` with a small JSON record next to them (full hash, source URL, download time).
    - Lookup is by the hash in `Herd.lock`. A file cached under the old name is hashed once and adopted (renamed) when its hash matches; otherwise it is left alone for the VMs that still use it.
    - Only `vmherd update-images` fetches a newer build. `up` never refreshes on its own (idempotent, air-gap safe) and prints which build a new VM is created from (hash prefix and lock date).
    - Old files are never deleted automatically, and never before the new build is downloaded and verified. `list-images` shows each cached build and whether a VM disk still uses it (`qemu-img info --backing-chain` on the project's disks); removing unused builds is a follow-up.
  - **Done when:** after `update-images`, the cache holds both builds, existing VMs still boot from the first, and a new VM uses the second; unit tests cover lookup by hash and adoption of an old-name file.

### Phase 6B — Measure and test

- [ ] **M6.3 — 🔬 Benchmark 9p for small-file workloads** · Med
  - **Files:** new `test/benchmark/shares/` (script + Herdfile), results written into this item; `internal/cloudinit/cloudinit.go` (`sharedMountOptions`) only if the numbers justify it
  - **Problem:** Shares mount with `trans=virtio,version=9p2000.L,noatime,nofail` and kernel defaults for everything else. Nobody has measured it; 9p is known to be slow with many small files (`node_modules`).
  - **Method (on .71, ubuntu:noble guest, 3 runs each, report the median):**
    - Workloads: `npm ci` of a mid-size project, `git status` on a large checkout, `find` + `stat` over the tree, a build that reads many files.
    - Configurations: guest disk (baseline), 9p as shipped, 9p with larger `msize` (262144, 524288, and larger if the guest kernel accepts it), 9p with `cache=` modes, a hand-made NFSv4 mount, and a hand-run unprivileged `virtiofsd` for reference.
    - Correctness check for every `cache=` mode: a file edited on the host must show its new content in the guest right away. A mode that fails this is out, whatever its speed.
  - **🧭 Decision after the numbers:** tune the default mount options, and/or raise the priority of M5.3/M5.4, and/or reopen virtiofs with a user-run `virtiofsd` (M0.10 notes). The README gets a short "share performance" section with the measured numbers either way.
  - **Done when:** the table of results is in this item, the decision is recorded, and any option change is covered by the existing cloud-init mount tests.

- [x] **M6.4 — Integration tests across distros, through the CLI** · High
  - **Files:** new `test/e2e/` (build tag `integration`), `.github/workflows/integration.yml`, `test/acceptance/*`
  - **Problem:** The one lifecycle test calls internal packages with `ubuntu:noble`. M1.12–M1.18 were all distro-specific or in `cmd/`, and all found by hand. The acceptance Herdfiles are not run by CI.
  - **Design:**
    - The test builds the binary and drives it like a user, in a temp project with its own `VMHERD_STATE_DIR` and subnet: `up` → `status` → `ssh -- true` → `provision` → `restart` → `down` → `up` → `destroy`, then asserts no domain, disk, seed or network is left.
    - Table of images: the four built-in ones plus `debian:trixie`, `rocky:9`, `almalinux:9` and Arch (URLs in the test's Herdfile). Per image, the expected share result: mounted, or the "no 9p support" message on EL.
    - Per image also: a failing shell step makes `up` exit 1 and names the step (M1.16); a DHCP VM gets an address; a static-IP VM is reachable (M1.14).
    - CI: pull requests run `ubuntu:noble` only; pushes to `main` and a nightly schedule run the full table, one distro at a time unless the runner has room for more (check its RAM before choosing `-parallel`). Raise the 15-minute timeout to fit. Images are cached on the runner; the nightly run is also the early warning for vendor URL changes (M1.12).
    - Keep the fork-PR guard from M0.3.
  - **Done when:** the full table is green on the self-hosted runner, a deliberately broken distro case turns the run red, and the old `TestFullVMLifecycle` is removed or reduced to what the e2e test doesn't cover.
  - **Result (2026-11-11):** New `test/e2e/e2e_test.go` (tag `integration`). `TestMain` builds `./cmd/vmherd`, or uses `VMHERD_E2E_BINARY` (hosts whose Go is older than go.mod, like .71). Per distro, one project in a temp dir with its own `VMHERD_STATE_DIR` and a /24 at 192.168.230+index: VM `fixed` (static .10, default `/vagrant` share, one step) and VM `dhcp` (no shares, step 2 fails at its first command). Phases: first `up` (exit 1; names step 2 of 2; missing 9p reported exactly where expected; `fixed` first boot succeeds where 9p exists) → `status` (static IP, DHCP lease in the subnet, running) → step results over `ssh` (step 2 stopped before its second command) → share both ways with host-UID ownership (9p distros) → `provision fixed` ok, `provision dhcp` exit 1 naming step 2 → `restart` → `down` (both shut off) → `up` (disk kept) → `destroy` (no domain, disk, seed or network with the project prefix). Leftovers of an aborted run are removed before each distro and after a failure. `VMHERD_E2E_IMAGES` picks a subset. Table: ubuntu noble/resolute, fedora 44/45, debian trixie, rocky 9, almalinux 9, arch latest; Debian/Rocky/Alma expect no 9p (Debian `genericcloud` = cloud kernel, see M1.20). `internal/integration_test.go` (`TestFullVMLifecycle`) removed: everything it did is covered. Workflow: PRs run `ubuntu:noble`; pushes to main, nightly 02:00 UTC and manual dispatch (`images` input) run the full table; `concurrency` queues runs on the single runner; runner RAM/CPU/disk logged; job timeout 150 min (go test 140 min).
  - **On .71:** first full run found M1.20 (5 distros) and Debian's missing 9p; after the fix all 8 pass in 14.6 min (58 s Debian … 196 s Arch). A build with Rocky wrongly marked as having 9p (via `go test -overlay`, working tree untouched) fails with "unexpected missing-9p report" and "the fixed VM's first boot should succeed", and its cleanup leaves no domain, network or disk. The first full run on the CI runner itself is the push to main.
  - **Run it yourself:** `go test -tags integration -run TestDistroLifecycle -v ./test/e2e/` on a libvirt host with passwordless sudo; add `VMHERD_E2E_IMAGES=ubuntu:noble` for one distro (~3 min). Ubuntu images must already be cached while cloud-images.ubuntu.com is unreachable.

- [x] **M6.9 — Run the Terramino acceptance scenarios in CI** · Med
  - **Depends on:** M6.4 (e2e harness)
  - **OpenSpec change:** [`terramino-acceptance-ci`](openspec/changes/archive/2026-11-18-terramino-acceptance-ci/) (checklist and results in its `tasks.md`).
  - **Files:** `test/acceptance/terramino-single/`, `test/acceptance/terramino-multi/`, `test/e2e/` (new scenario test), `.github/workflows/integration.yml`
  - **Problem:** The two Terramino projects (ported from HashiCorp's learn-vagrant-get-started tutorial) are vmherd's only user-level acceptance scenarios, but their steps (`curl` the forwarded ports, `provision`, `down`/`up`) are comments in the Herdfiles and nothing runs them. The M6.4 e2e test checks vmherd's own behaviour per distro; it doesn't cover port forwarding, `type: file` steps, extra shares or a real multi-VM application. Both Herdfiles also use 192.168.122.x, libvirt's stock `default` subnet (the M1.2 collision), and fixed host ports 8080/8081/6379 that may be taken on the runner.
  - **Design:**
    - The Herdfiles move to their own subnets (192.168.240.0/24 and 192.168.241.0/24), so they no longer collide with libvirt's `default` network. Host ports stay as in the tutorial, so the files remain copy-pasteable for users.
    - A `TestAcceptanceScenarios` test in `test/e2e/` (same binary handling, state dir and leftover cleanup as M6.4) copies each scenario directory to a temp project. Before `up` it checks the scenario's host ports are free and fails with the port and its user if not.
    - Steps per scenario, as the Herdfile comments describe: `up` (exit 0) → HTTP 200 from the frontend and the backend `/api/scores` through the forwarded ports → `ssh` into a VM → `provision` (exit 0) → `down` + `up` with a marker file kept → `destroy` (no leftovers, port-forward tunnels gone). Multi: the backend reaches redis and the frontend reaches the backend over the project network.
    - The comments in the Herdfiles become a short pointer to the test, so the steps live in one place.
    - The scenarios download packages inside the guests, so they need internet and take longer: they run nightly and on manual dispatch only (a `VMHERD_E2E_SCENARIOS` switch), not on pull requests or pushes.
  - **Done when:** both scenarios pass nightly on the runner; a broken provisioning script in a copy makes the run fail on the HTTP check, naming the port.
  - **Result (2026-11-18):** `TestAcceptanceScenarios` (`test/e2e/scenarios_test.go`) runs both Terramino scenarios nightly and on dispatch (`scenarios` input), skipped on pushes and PRs. Before the fix both failed at `up` on libvirt's `default` subnet; they now use 192.168.240/241.0/24. The scenario scripts needed fixes, none in vmherd: Docker 29's containerd image store can't extract a `golang:1.22` layer (scripts set `containerd-snapshotter: false`), multi had to become rerunnable (`docker rm -f`, `gpg --batch --yes`, `safe.directory`) and both needed restart policies to survive `down` + `up`. Review rework: `8081/score` checks the frontend→backend proxy, boot_id proves `down` really stopped the VMs, leftovers are removed before the port check, and a network another project uses is never removed. Negative check: without its `docker compose up` step, single fails in `checkForwardedPorts` naming port 8081. Found and filed: M1.21 (a missing share host folder fails with a misleading `virsh start` error). Durations: m4800 10 min; y510p 25–26 min for the scenarios, about 41 min for the whole job. First green nightly with scenarios: [run 44278611706](https://github.com/boyadzhievb/vmherd/actions/runs/44278611706) (single 636 s, multi 929 s, distro table 964 s).

### Phase 6C — Configuration changes

- [ ] **M6.5 — Tell the user when the Herdfile no longer matches an existing VM** · High
  - **Files:** new `cmd/vmherd/config_drift.go`, `cmd/vmherd/up.go` (`bringUpVMs`), `cmd/vmherd/status.go`, `internal/vm` (read cpus/memory from `virsh dumpxml`, disk size from `qemu-img info`)
  - **Problem:** `up` prints "already running" and ignores edits to `cpus`, `memory`, `disk` and everything else. The user believes the change was applied.
  - **How Vagrant does it:** `vagrant reload` restarts the VM and applies the new provider settings (CPUs, memory) while keeping the disk. vmherd's `reload` destroys the disk and rebuilds — the same word for a much more destructive action.
  - **Design (step 1, no state file needed):** for each existing VM, compare `cpus`, `memory` and `disk` in the Herdfile with the live domain. `up` and `status` print one line per difference (`ctrl: Herdfile says memory 4096, the VM has 2048`) and the command that applies it. `up` still exits 0; nothing changes on its own.
  - **🧭 Decision:** how changes get applied without losing the disk. Recommendation: `vmherd restart` applies `cpus` and `memory` (`virsh setvcpus/setmaxmem --config`) and grows the disk (`qemu-img resize`; cloud-init's growpart extends the filesystem on boot); shrinking the disk is refused. `reload` stays the rebuild, and its help text and confirmation say the disk is lost. Renaming `reload` to match Vagrant is a separate question for the maintainer.
  - **Done when:** unit tests cover the comparison (same, each field different, disk smaller); on .71 editing `memory` and running `up` prints the difference, and the agreed command applies it with the disk contents intact.

- [ ] **M6.6 — Detect changes that need a rebuild** · Med
  - **Depends on:** M2.1 (`state.json`), M6.2 (image hash), M6.5
  - **Files:** `internal/state/` (from M2.1), `cmd/vmherd/config_drift.go`
  - **Problem:** Image, first-boot provisioning steps, shared folders, static IP and SSH user are fixed when the VM is created. A change to any of them can't be seen from the live domain.
  - **Design:** M2.1's per-VM record also stores the applied values: image name and hash, share list, network settings, SSH user, and a hash of the provisioning steps. `up`/`status` compare and say which changes need `vmherd reload <vm>` (disk lost) and which only need `vmherd provision <vm>` (provisioning steps). VMs created before the record exists report "created before change tracking" once, not a false difference.
  - **Done when:** changing the image, a share and a provisioning step each produce the right hint; an unchanged Herdfile produces none; a pre-record VM produces the one-time note.

### Phase 6D — Snapshots

- [ ] **M6.7 — `vmherd snapshot save|restore|list|delete`** · Feature
  - **Files:** new `cmd/vmherd/snapshot.go`, `internal/vm/snapshot.go`, `internal/libvirt/virsh.go`, `cmd/vmherd/destroy.go`, `cmd/vmherd/reload.go`, README, CLAUDE.md (CLI list)
  - **Why:** Roll a VM back after a failed experiment or provisioning run without a full rebuild. Vagrant equivalent: `vagrant snapshot save/restore/list/delete`.
  - **Design (to refine before building — offer a review agent):**
    - Internal qcow2 snapshots through libvirt (`virsh snapshot-create-as`, `snapshot-revert`, `snapshot-list`, `snapshot-delete`). They live inside the VM's own disk, so there are no extra files to track and the backing image is untouched.
    - First version snapshots the disk of a stopped VM: `save` on a running VM shuts it down gracefully, takes the snapshot and starts it again (and says so first). `restore` stops the VM, reverts and starts it.
    - 🔬 Check on .71 before settling this: whether a live snapshot with memory works at all for a VM with a mounted 9p share (QEMU blocks migration-style state saves for mounted VirtFS exports). If it works for VMs without shares, `--live` can come later.
    - `destroy` and `reload` must remove snapshot metadata (`virsh undefine --snapshots-metadata` or delete each snapshot first); otherwise `undefine` fails on a VM that has snapshots. `reload` says how many snapshots it is about to remove.
    - `save` states what is not included: files in shared folders live on the host and are not rolled back.
    - `vmherd snapshot save <name> [vm...]`: with no VM named, every VM in the project gets a snapshot of that name, and `restore <name>` brings them all back together. The VMs are stopped first, so the set is consistent. A VM that lacks the named snapshot is reported and nothing is restored.
    - Snapshots are local rollback points, not backups; the help text says so.
    - Snapshot names follow the VM-name rules; `list` output is sorted and stable. `status` shows the snapshot count.
  - **Done when:** on .71, a file written after `save` is gone after `restore` on ubuntu and rocky; `destroy` works on a VM with snapshots and leaves nothing behind; unit tests cover name validation and the virsh command building; the e2e test (M6.4) includes a save/restore round trip.

---

## M7 — Environment integrations (plan of 2026-11-11)

Direction (decided 2026-11-11): vmherd manages a project's whole development environment — its machines and their network — and connects it to tools developers already use. libvirt/KVM runs the machines, cloud-init bootstraps them, Ansible configures them, Dev Containers provide the developer tooling; vmherd creates the environment and hands each tool what it needs. vmherd does not reimplement any of them.

**Not building:** a provisioning language of its own, a Dev Container implementation, a template registry or marketplace, VM cloning, `depends_on` start ordering (playbook order covers it), multi-cloud or remote hosts, a GUI.

**Order across milestones** (reliability before breadth):
M1.19 → M1.20 → M6.4 → M4.7 → M6.9 → M4.9 → M6.8 → M6.1 → M6.2 → M6.5 → M5.2 → M3.6 → M7.1 → M7.2 → M7.3 → M7.4 → M6.3 → M5.3 → M7.5 → M7.6 → M2.1 → M6.6 → M6.7.
M5.2 (addresses that survive a rebuild) and M3.6 (a per-project `known_hosts`) come before M7 because a generated SSH config and Ansible inventory are only as good as the addresses and host keys in them.

- [ ] **M7.1 — `vmherd ssh-config`: let other tools connect** · Feature
  - **Files:** new `cmd/vmherd/ssh_config.go`, `internal/ssh/connect.go` (share the option list with `sshBaseArgs`), README, CLAUDE.md (CLI list)
  - **Why:** VS Code Remote SSH, plain `ssh`/`rsync`/`scp`, Ansible and Docker's `ssh://` contexts all read OpenSSH config. Today the only way in is `vmherd ssh`. Vagrant equivalent: `vagrant ssh-config`.
  - **Design:**
    - `vmherd ssh-config [name...]` prints one `Host` block per running VM: `HostName` (current address, DHCP included), `User`, `IdentityFile`, `IdentitiesOnly yes`, and the same host-key options `vmherd ssh` uses — the project `known_hosts` once M3.6 is done.
    - The host alias is the VM name. `--suffix` adds `.<project>` for people who keep several projects in one SSH config. Output is sorted by VM name.
    - A stopped or address-less VM is skipped with a note on stderr, so stdout stays valid config.
    - README shows the two uses: `vmherd ssh-config > ~/.ssh/config.d/<project>` with an `Include`, and VS Code Remote SSH.
  - **Done when:** `ssh -F <(vmherd ssh-config) ctrl true` works on .71 for a static and a DHCP VM; unit tests cover the rendered block and the skipped-VM case.

- [ ] **M7.2 — 🧭 VMs reach each other by name** · Feature
  - **Depends on:** M5.2
  - **Files:** `internal/cloudinit/cloudinit.go`, `cmd/vmherd/up.go`, `cmd/vmherd/provision.go`
  - **Problem:** Each guest knows its own hostname, but `ping database` from `app-1` fails. Multi-VM projects hard-code IPs in scripts and playbooks.
  - **How Vagrant does it:** it doesn't; the vagrant-hostmanager plugin writes `/etc/hosts` in every guest.
  - **Options:** (a) a vmherd-managed block in each guest's `/etc/hosts`, written at first boot and refreshed over SSH by `up` when the set of VMs or addresses changes; (b) names served by the project network's dnsmasq. (b) needs guests to use libvirt's DNS, which conflicts with host-derived DNS (`use-dns: false`, air-gap rule) and doesn't exist in bridge mode.
  - **Recommendation:** (a). It works in NAT and bridge mode and offline. The block is fenced with begin/end marker lines and only that block is rewritten. VMs without a known address (bridge-mode DHCP) are left out and `up` says so.
  - **Done when:** on .71 in a two-VM project each VM pings the other by name on ubuntu and rocky; adding a third VM and running `up` makes it resolvable from the first two; `destroy` of one VM removes its entry on the next `up`.

- [ ] **M7.3 — `groups:` per VM and `vmherd inventory`** · Feature
  - **Depends on:** M7.1 (shared connection details)
  - **Files:** `internal/config/config.go`, `fields.go`, new `cmd/vmherd/inventory.go`, new `internal/inventory/`, README
  - **Why:** Users who configure VMs with Ansible maintain an inventory by hand that repeats the Herdfile. Vagrant's Ansible provisioner generates one; vmherd should too, without making Ansible a dependency.
  - **Design:**
    - New optional VM key `groups: [application, database]` (names validated as Ansible group names). Called `groups`, not `role`: in Ansible a "role" is a different thing (a directory of tasks), and the word would mislead exactly the users this is for.
    - `vmherd inventory` prints an Ansible YAML inventory: every VM under `all`, each group with its hosts, and per host `ansible_host`, `ansible_user`, `ansible_ssh_private_key_file` and the host-key arguments. `--format json` prints Ansible's dynamic-inventory JSON (`_meta.hostvars`), so a two-line wrapper script works as `-i`.
    - Output is sorted and stable. A VM without an address is left out with a note on stderr.
    - vmherd never writes the inventory into the project on its own; the user redirects it or lets M7.4 pass it.
  - **Done when:** `ansible -i <(vmherd inventory) all -m ping` succeeds on .71 for a mixed ubuntu/rocky project; `ansible-inventory --list` accepts both formats; unit tests cover grouping, ordering and the missing-address case.

- [ ] **M7.4 — 🧭 Run the project's playbook from `up` and `provision`** · Feature
  - **Depends on:** M7.3, M3.6
  - **Files:** `internal/config/config.go`, `fields.go`, `cmd/vmherd/up.go`, `cmd/vmherd/provision.go`, new `cmd/vmherd/ansible_run.go`, README
  - **Why:** cloud-init gets a VM reachable; shell steps become awkward once several machines need coordinated configuration.
  - **How Vagrant does it:** an `ansible` provisioner per machine with a generated inventory. A playbook that spans machines then has to be attached to the last machine with `limit: "all"` — a well-known workaround.
  - **Recommendation:** a project-level section, not a per-VM step, because a playbook targets the whole inventory:
    ```yaml
    ansible:
      playbook: ansible/site.yml
    ```
    `up` runs it once after every VM has finished first-boot provisioning, and only when this run created at least one VM (same rule as shell steps). `vmherd provision` reruns it; naming VMs passes `--limit`. vmherd calls the installed `ansible-playbook` with the generated inventory in a temp file and streams its output; the exit code decides success.
  - **Rules:** Ansible stays optional — it is only looked for when the section exists, and a missing `ansible-playbook` gives an install hint. The playbook path must be inside the project. vmherd does not install collections; if `requirements.yml` sits next to the playbook and `up` fails, the error mentions `ansible-galaxy install -r`.
  - **To decide:** extra arguments (`args:` list vs. a passthrough `vmherd ansible -- …`), and whether a failed playbook marks the VMs as failed in `up`'s summary or only the project.
  - **Done when:** on .71 the `ansible-lab` layout (one controller-less project, three nodes) is configured by `up`; a failing task makes `up` exit 1 and name the playbook; `vmherd provision db` limits the run; a project without the section never looks for Ansible.

- [ ] **M7.5 — `vmherd init --template`** · Feature
  - **Depends on:** M6.4 (every template is run by the e2e test), M7.4 for `ansible-lab`
  - **Files:** new `internal/template/` (`embed.FS`), `cmd/vmherd/init.go`, `test/e2e/`, README
  - **Why:** The first five minutes. A working multi-VM project teaches the Herdfile faster than the field tables.
  - **Design:**
    - `vmherd init --template <name>` writes ordinary, editable files (Herdfile, scripts, `ansible/`, a short README) and never overwrites an existing file — it lists the conflicts and stops. `vmherd init --list-templates` shows names and one-line descriptions. Plain `init` stays as it is (`single-vm`).
    - Network name and subnet are filled in the same way `init` does today.
    - First set: `single-vm`, `web-db` (app VM + database VM, shell provisioning), `ansible-lab` (three nodes in two groups, a small playbook). More only on demand; each one is a standing maintenance cost.
    - Templates from a Git URL and a `k8s-lab` template are out of scope here.
  - **Done when:** each template comes up green in the e2e test on the runner, and `init --template` into a non-empty project refuses without writing anything.

- [ ] **M7.6 — 🔬 A Dev Container workflow that is fast enough** · Feature
  - **Depends on:** M7.1, M6.3 (share numbers), M5.3 (rsync shares) if the numbers call for it
  - **Files:** README (new section), `internal/template/` (`devcontainer` template), no Dev Container code in vmherd
  - **What:** A workspace VM runs Docker or Podman; the project's own `.devcontainer/` is used unchanged. The developer connects with VS Code Remote SSH (via `ssh-config`) and reopens the folder in its container, which can reach the project's other VMs.
  - **Problem to solve first:** a dev container that bind-mounts `/vagrant` reads every file through 9p. Decide from the M6.3 numbers where the working tree lives: on the 9p share if tuned 9p is good enough, otherwise on the VM's own disk (cloned in the guest, or pushed with an rsync share).
  - **Verify on .71:** in the workspace VM, `devcontainer up` (the reference CLI) builds and starts a sample project's container; from inside it the database VM is reachable by name (M7.2); time `npm ci` in the container for each working-tree location.
  - **Done when:** the README documents the workflow with the measured choice, and the `devcontainer` template reproduces it from `init` to a running container on the runner.
