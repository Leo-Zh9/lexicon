# Checking translations in your CI

lexicon's validator runs as a GitHub Action. It reads your Qt `.ts` or XLIFF 1.2 files and annotates every translation that would show users a raw placeholder (`% 1`, `1%`, `٪1`, `$1`), lose a value, or miss a plural form Qt needs, on the exact line.

```yaml
# .github/workflows/translations.yml
name: translations
on: [push, pull_request]
jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: Leo-Zh9/lexicon@main
        with:
          paths: translations          # files or directories
          fail-on: none                # report only; use "error" once the backlog is fixed
```

Locally, with Go 1.27:

```bash
go run github.com/Leo-Zh9/lexicon/cmd/lexicon@main validate -fail-on none translations/
```

What counts as an error, what needs review and what is only a warning: [architecture.md](architecture.md#validation). It checks finished translations only, and only structure: placeholders, plural forms, markup. Reordered positional placeholders are fine.

If translations come from Transifex, Weblate or Crowdin, fix them there; the check is there so the next sync doesn't ship new ones.
