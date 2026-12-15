Small localization files for tests and the demo. All of them are written for
this repository and are not taken from any project.

- `ts/demo_en.ts`, `ts/demo_de.ts`: Qt TS source template and German
  translation for a made-up vehicle UI. Covers locations, translator and
  disambiguation comments, explicit ids, plurals, rich text, an unfinished
  and a vanished message. Synthetic demo content; not part of any evaluation.
- `ts/demo_en_v2.ts`, `ts/demo_de_v2.ts`: the next "release": one string edited,
  one with an id edited, one added, one removed, one moved.
- `xliff/demo_de.xliff`: XLIFF 1.2 with positional printf placeholders,
  inline `<g>`/`<x>`, target states and a header.
- `invalid/`: files the parsers must reject (DTD with an external entity,
  XLIFF 2.0, length variants, groups, duplicate messages).
