# Releasing dotspec

The release configuration builds standalone Go executables for Linux, macOS, and
Windows on amd64 and arm64 with CGO disabled. The binary embeds the handbook and examples. Each platform archive also
includes the Markdown guides for browsing and the manual page `man/man1/dotspec.1`, which a GoReleaser hook writes with [the manual generator](../../scripts/generate-man/main.go). Releases attach a separate optional
`dotspec-knowledge.zip` for AXM users. GoReleaser generates `checksums.txt` and stamps the version and commit
reported by `dotspec --version`.

Work from the root of a clone with Git history and mise installed. Use a local snapshot to check what someone will download. The snapshot task refreshes `dist/`, so keep any earlier artifacts you need elsewhere. In a fresh checkout:

```sh
mise trust
mise install
mise run model-setup
mise run check
mise run fuzz
mise run snapshot
```

If a fuzz test fails, keep its reported input and resolve the failing assertion before tagging the revision.

The snapshot task checks each archive for the public handbook, worked specifications and manual page, and rejects repository-only documentation. From `dist/`, choose the archive matching the host OS and architecture. Compare its SHA-256 digest with the entry for that filename in `checksums.txt` (use `shasum -a 256 FILE` on macOS, `sha256sum FILE` on Linux, or `Get-FileHash FILE -Algorithm SHA256` in PowerShell). A mismatch warrants a fresh build before distribution. Extract the archive into an empty directory and run its executable with `--version` and `docs job`. Check that the build identifies the intended revision and the installed handbook opens. [GoReleaser checksums](https://goreleaser.com/customization/package/checksum/) · [Snapshot builds](https://goreleaser.com/customization/publish/snapshots/). Snapshot builds never publish and may be run from an uncommitted worktree.

From the extracted directory, run `./dotspec -C examples check --all` (`.\dotspec.exe -C examples check --all` in PowerShell). Both Booking desk and To-do should pass using the reports, governing sources and verification procedures in the archive.

## Release a tested main commit

1. Set the same new version in `install/install.sh` and `install/install.ps1`, including the leading `v`. Use a version such as `v1.2.0` or `v1.2.0-alpha.1`. Commit and push to main, then wait for that push’s Ubuntu CI run to succeed.
2. Start the Release workflow manually from main. Substitute the version from the installers.

   ```sh
   gh workflow run release.yml --ref main -f version=v1.2.0-alpha.1
   ```

   To rehearse, append `-f verify_only=true`. A rehearsal runs the same package build, fuzzing, native tests, and installation checks. Its version tag exists only in the runner’s checkout. You can use the version already pinned in both installers.
3. Open the source job summary. It shows the selected SHA, the successful main push run that tested it, and whether main has since advanced. The workflow downloads that exact run’s manifest and preserves it for this dispatch. If you need a newer commit, wait for its CI result and start a new dispatch.
4. Follow the release gates. GoReleaser builds six versioned archives from the selected SHA after checking both installer pins. The npm packer uses those same executables. The workflow fuzzes on Ubuntu and runs the native Go tests on macOS and Windows. All three platforms then install a checksummed archive and the npm tarball and exercise the CLI.
5. On a publishing run, passing smoke tests allow the workflow to tag the pinned SHA, upload the verified assets to a GitHub draft, then publish it. Prereleases carry the GitHub prerelease flag. Verify the archives, checksums, installers, knowledge ZIP, and npm tarball on the release. With trusted publishing enabled, check the npm package too.

   ```sh
   gh release view v1.2.0-alpha.1
   npm view dotspec@1.2.0-alpha.1 dist.integrity
   npx --yes dotspec@1.2.0-alpha.1 --version
   ```

Use **Re-run failed jobs** on the original release run to retry a failed runner, upload, or npm publication. The run retains the selected main CI manifest and completed package artifact across attempts. A full rerun also restores these artifacts. If the source selection never completed or its artifact expired, start a fresh dispatch and check its selection. Use a new version for changes to published assets. [Release workflow](../../.github/workflows/release.yml)

## Standalone upgrades

The publish job checks that the Ed25519 signing key in the GitHub Actions secret
`DOTSPEC_RELEASE_SIGNING_KEY` matches the base64 public key in
`internal/upgrade/signing-key.txt`. It signs the exact bytes of `checksums.txt`
and uploads the detached `checksums.txt.sig` and the selected tag in `version.txt`
before publishing the immutable release. Keep the key available for every
upgrade from a previously published CLI. Before rotating keys, ship support
for the next verification key while the current signer is still available.

The [upgrade command](../../internal/cli/upgrade.go) follows the public installer
promotion. To exercise it, install the preceding standalone release in a separate
user environment. Run `dotspec upgrade --dry-run --json`, then `dotspec upgrade`
and `dotspec --version`. Check the executable path and the promoted version.
Repeat the upgrade to confirm the installation is current.

## Distribution channels

The Homebrew tap polls published releases every six hours. Run
`gh workflow run update.yml -R dotspec-md/homebrew-tap` to refresh immediately.
The tap installs and tests the formula before committing its new tag and revision.
[TAP workflow](https://github.com/dotspec-md/homebrew-tap/blob/main/.github/workflows/update.yml)

For the first npm release, download the verified `dotspec-<version>.tgz` from
the GitHub release. With the owning npm account signed in, run
`npm publish ./dotspec-<version>.tgz --access public --tag alpha` and complete
npm's authentication prompt. Configure npm trusted publishing for the
`dotspec` package, GitHub repository `dotspec-md/dotspec`, and workflow
`release.yml` with publish permission. Set the repository Actions variable
`NPM_TRUSTED_PUBLISHING=true` to enable npm publication after release verification. The workflow
uses GitHub OIDC and maps alpha versions to the npm `alpha` dist-tag.
[Trusted publishing](https://docs.npmjs.com/trusted-publishers/)

## Promote the public installers

After publication, update the temporary redirects for `/install.sh` and
`/install.ps1` in `mintlify/docs.json` to the raw scripts at that tag. Update the
tagged links and commands in `mintlify/get-started/install.mdx`. Run
`mise run generate` to refresh the quickstart and the `/cli-version` redirect, then run `mise run release-check`
to exercise the published steps with the local CLI.

The web docs workflow installs the tagged release and exercises the quickstart
before the redirects go live. The [agent setup guide](../../mintlify/setup.mdx)
includes the same [installer commands](../../mintlify/snippets/install-alpha.mdx)
as the manual options. After deployment, check that both installer URLs return
the tagged contents and `curl -fsSL https://dotspec.md/cli-version` prints the tag, then run `gh workflow run install-smoke.yml -f tag=vX.Y.Z`.
Each runner uses the public installer and checks that
`https://dotspec.md/setup.md` includes both installer commands, the version
check and the commands for upgrade and project initialization.
It runs the quickstart in an empty directory, builds and checks the two drafts,
follows the system report link from `AGENTS.md`, then edits the statement
and criterion. It checks for stale output, rebuilds
and verifies both changes in the report.
