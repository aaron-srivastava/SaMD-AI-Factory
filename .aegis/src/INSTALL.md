# Installing Aegis (Homebrew)

## Local formula (development)
From the repo root:

```bash
brew install --formula ./homebrew/Formula/aegis.rb
```

If you update the formula or binary and want to reinstall:

```bash
brew uninstall aegis
brew install --formula ./homebrew/Formula/aegis.rb
```

## Tap install (published)
Once the tap is published, install with:

```bash
brew install SaMD-AI-Factory/SaMD-AI-Factory/aegis
```

## Branch pre-release (published)
If a branch formula is published, install with:

```bash
brew install SaMD-AI-Factory/SaMD-AI-Factory/aegis@<branch>
```
