# Bug hunt: shipped Qt translations

The validator run over the translation files that open-source Qt applications ship in a tagged release, then every finding checked with Qt itself.

1. `fetch.py` downloads each target's `.ts` files at the release tag (pinned to its commit, sha256 in `manifests/`). The files stay in `cache/`, not in this repository.
2. `lexicon hunt` validates every finished translation and writes each error with a permalink to its line (`findings/`).
3. `confirm/confirm.py` compiles each file with Qt's `lrelease` (PySide6 6.12.1), looks every finding up through `QTranslator` the way `tr()` does, fills `arg()` values and records what a user would see (`confirmed/`).
4. `recheck.py` looks the same messages up on the default branch today (`recheck.json`).
5. `drafts.py` writes one draft report per project (`reports/`), with only findings that Qt shows as visible, that are still on the default branch, and whose English source is not empty.

Nothing here has been filed. Results: `../results/hunt.md`.

The findings quote short strings from each project's translations, under the projects' own licences.
