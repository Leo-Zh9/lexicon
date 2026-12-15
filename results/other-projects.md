# Validator on other Qt projects

The validator run as-is (`lexicon validate -json`) over the shipped translation files of two more Qt applications, to see whether KeePassXC's defects are typical. These findings are not labelled by hand; on KeePassXC 97% of error findings were real when read (see `validation.md`). Not part of the frozen evaluation.

| project | release (commit) | TS files | error findings | distinct strings | files with errors | lookalike placeholders (`% 1`, `1%`, `٪1`, `$1`) |
|---|---|---|---|---|---|---|
| qBittorrent | release-5.3.1 (`f3cfbcc`) | 61 | 114 | 98 | 31 | 87 |
| Flameshot | v15.0.0 (`f4f2e4e`) | 49 | 34 | 25 | 6 | 34 |

qBittorrent: 102 missing placeholders, 9 unbalanced rich-text tags (e.g. Catalan `<b>1x25;<b>` where the source closes the tag), 3 extra placeholders. Flameshot: all 34 are placeholders written as `% 1` or `1%`.

Running it first on qBittorrent showed 562 findings for the locale `uz@Latn`, a valid Qt locale name the validator's pattern rejected; the pattern now accepts script modifiers, and the counts above are after that fix.
