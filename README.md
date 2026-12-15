# lexicon

Localization registry for software that ships translated UI across releases. Imports Qt Linguist TS and XLIFF 1.2 files, versions source strings per release, schedules translation only for strings whose source changed, and blocks exports that would ship missing, stale or structurally broken translations.

Work in progress. See `docs/EVIDENCE.md` for what is measured so far.
