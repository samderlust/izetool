# Releasing

Pushing a `v*` tag runs GoReleaser (`.github/workflows/release.yml`), which
builds Linux, macOS and Windows binaries and attaches them to a GitHub
release.

```bash
git tag v0.3.0
git push origin v0.3.0
```

Check the configuration locally with `goreleaser check`, or build
everything without publishing with
`goreleaser release --snapshot --clean --skip=publish`.

## Homebrew and Scoop

The release can also publish a Homebrew cask and a Scoop manifest. Both are
skipped until their tokens are set, so releases work without them. To turn
them on:

1. Create two public repositories: `samderlust/homebrew-tap` and
   `samderlust/scoop-bucket` (each needs at least one commit, such as a
   README).
2. Create a fine-grained personal access token with **Contents: read and
   write** on those two repositories only.
3. Add it to this repository's Actions secrets as
   `HOMEBREW_TAP_GITHUB_TOKEN` and `SCOOP_BUCKET_GITHUB_TOKEN` (the same
   token can be used for both).
4. Tag a release. Then users can install with:

   ```bash
   brew install samderlust/tap/ize
   scoop bucket add samderlust https://github.com/samderlust/scoop-bucket
   scoop install ize
   ```

   Add these lines to the README's Install section once the first release
   has published them.

The macOS binary is not notarized, so the cask removes the quarantine
attribute after installing; without that, macOS refuses to run it.
