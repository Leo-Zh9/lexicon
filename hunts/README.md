# Bug hunt: shipped Qt translations

The validator run over the translation files that open-source Qt applications ship in a tagged release, then every finding checked with Qt itself.

1. `fetch.py` downloads each target's `.ts` files at the release tag (pinned to its commit, sha256 in `manifests/`). The files stay in `cache/`, not in this repository.
2. `lexicon hunt` validates every finished translation and writes each error with a permalink to its line (`findings/`).
3. `confirm/confirm.py` compiles each file with Qt's `lrelease` (PySide6 6.12.1), looks every finding up through `QTranslator` the way `tr()` does, fills `arg()` values and records what a user would see (`confirmed/`). `arg()` only fills `%` followed by an optional `L` and a number, so `% 1`, `1%`, `٪1` and `$1` stay on screen as typed. A plural message whose single form is an untranslated copy of the English is not counted: falling back to English changes nothing a user sees.
4. `recheck.py` looks the same messages up on the default branch today (`recheck.json`).
5. `live.py` downloads the source at the tag and runs Qt's `lupdate` over it to check that the code still uses each message (`live.json`). A message lupdate does not find counts as live if its text is in the code (lupdate misses `qApp->translate` and some namespaced classes); only messages found nowhere are dead.
6. `drafts.py` writes one draft report per project (`reports/`), with only findings that Qt shows as visible, that the code still uses, that are still on the default branch, and whose English source is not empty. `issue_*.py` turn a draft into the project's issue form.

Before a report is filed, its examples are also checked by hand against the code at the tag: the string is reachable in normal use (including which branch of the code runs, such as singular versus plural prompts or a Qt version check), the language is shipped and selectable (in the app or through the OS language), and, where a project commits compiled `.qm` files, the shipped `.qm` says the same. Findings ruled out this way are listed with the reason in `excluded.json`. The project's AI policy is read before anything is drafted: `policy.py` collects every AI-related line from the repository's and its organisation's AI_POLICY, AGENTS, CONTRIBUTING, issue forms and pull request templates into `policies.json`, where each project gets a verdict by hand (none, disclosure required, human must submit, forbidden). Nothing is drafted for a project that forbids AI-written reports.

Filed reports and their status: `../README.md#bugs-found`. Results: `../results/hunt.md`.

The findings quote short strings from each project's translations, under the projects' own licences.
