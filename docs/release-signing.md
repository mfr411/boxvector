# Release signing

Every package an agent installs must carry an Ed25519 signature. A compromised fleet server, GitHub account or mirror
therefore cannot push code to your routers: the agent checks the signature against keys it already trusts and
refuses anything else. The signature covers the file name (version and arch) and the SHA-256 of the package.

## Keys

| Key | Where the private half lives | Used for |
| --- | --- | --- |
| Maintainer | Offline, on the maintainer's machine, mode 600 | Signing by hand, emergency releases, rotation |
| CI | GitHub Actions secret `RELEASE_SIGNING_KEY` | The `Release` workflow signs each tag automatically |

Both public keys are compiled into the agent (`pkg/fleet/sign.go`). More keys can be added on a device in
`/etc/boxvector/release.pub` (one hex public key per line).

## Normal release

1. Push a tag `vX.Y.Z`. The workflow builds amd64 and arm64, signs both `.deb` files with the CI key, verifies the
   signatures and publishes the `.deb`, `.deb.sig` and `SHA256SUMS`.
2. Upload both files of an arch to the fleet server (Releases page). The server stores the signature, the agent verifies it.
3. If the secret is missing the workflow still publishes, with a warning and **no** `.sig`. Agents refuse such a
   package until you sign it by hand (below).

## Sign by hand (maintainer key)

```sh
boxvector release sign --key /path/to/maintainer.key boxvector_X.Y.Z_amd64.deb   # writes <deb>.sig
boxvector release verify boxvector_X.Y.Z_amd64.deb
```

## Set up the CI secret (once)

```sh
boxvector release keygen --key ci.key        # prints the public key; add it to releaseKeys in pkg/fleet/sign.go
gh secret set RELEASE_SIGNING_KEY < ci.key   # or: repo Settings > Secrets and variables > Actions
shred -u ci.key                              # keep an encrypted copy only if you need one
```

## Revoke the CI key (suspected leak)

Revocation works on a running device and needs no new build. On every device, add the CI public key to
`/etc/boxvector/release.revoked` (one hex key per line, `#` for comments):

```sh
echo 56645b4efb4baf5a8ef1484903940f5d3c2bf0e79aed0ad22c68a2bd3ceba011 | sudo tee -a /etc/boxvector/release.revoked
```

A revoked key is refused even though it is compiled in. Then delete the GitHub secret, create a new CI key,
add its public key to `releaseKeys`, and publish a release signed with the **maintainer** key. Devices still on
the old build keep trusting the revoked CI key until you add it to `release.revoked`, so push that file first.

## Rotate or lose the maintainer key

Create a new key, add its public key to `releaseKeys` and to `/etc/boxvector/release.pub` on existing devices,
ship a release signed with the old key, then revoke the old one in `release.revoked`. If the old key is lost,
devices cannot be updated through the fleet server: add the new key to `/etc/boxvector/release.pub` by hand
(SSH) first.

## Back up the maintainer key

- Keep at least two copies on separate media, encrypted (`age`, `gpg -c`), never in the repository or a chat.
- Store the public key next to each copy so you can tell which key a backup belongs to.
- Test a restore: sign a throw-away file and run `boxvector release verify`.
- Treat the file like a root password for every device you manage: whoever holds it can install code as root.
