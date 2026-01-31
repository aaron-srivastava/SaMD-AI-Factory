# Releasing Aegis

## Main Release
1. Tag main: `git tag vX.Y.Z`
2. Push tag: `git push origin vX.Y.Z`
3. Run GoReleaser from `.aegis/src/`:
   - `goreleaser release --clean`

## Branch Pre-Release
1. Create a pre-release tag: `v0.0.0-<branch>+<shortsha>`
2. Update `homebrew/Formula/aegis@<branch>.rb` if needed
3. Run GoReleaser snapshot or release with tag
