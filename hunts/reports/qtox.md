<!-- draft for qTox/qTox, template: (none); fix path: Weblate -->
<!-- AI policy: none -->
**Title:** 7 translations in v1.17.6 show placeholders Qt can't fill (4 languages)

### Describe the bug

In the translation files shipped with v1.17.6, 7 translated strings in 4 languages don't show what the English shows: 5 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 1 have a placeholder the code never fills, so users see `%1` or `%n` as text; 1 have an empty form.

### What users see

| language | English | translation as shown |
|---|---|---|
| pt_BR | A list of all known issues may be found at our «A» at Github. If you discover a bug or security vulnerability  | Pode encontrar uma lista de todos os problemas conhecidos no nosso % 1 no Github. Se descobrir um erro ou vuln |
| el | A list of all known issues may be found at our «A» at Github. If you discover a bug or security vulnerability  | Μια λίστα με όλα τα γνωστά θέματα μπορεί να βρεθεί στο «A» μας στο Github. Αν ανακαλύψετε κάποιο σφάλμα ή κενό |
| ko | A list of all known issues may be found at our «A» at Github. If you discover a bug or security vulnerability  | «A» 에서 qTox의 알려진 문제들을 확인할 수 있습니다. 버그나 보안 취약점을 발견하면 «B» 위키 가이드라인에 따라 %3. |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| pt_BR | 3 | [L144](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/pt_BR.ts#L144), [L145](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/pt.ts#L145), [L278](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/pt_BR.ts#L278) |
| el | 2 | [L145](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/el.ts#L145), [L1343](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/el.ts#L1343) |
| ko | 1 | [L143](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/ko.ts#L143) |
| mk | 1 | [L429](https://github.com/qTox/qTox/blob/54345d1085628950af4176e6b4873513db0de4f3/translations/mk.ts#L429) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 5 placeholder missing or mistyped; 1 placeholder the code never fills; 1 empty form.

### How I checked

I compiled each shipped .ts file at v1.17.6 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 7 are still the same on `master` as of 2b9cbdca.

### Fix

Translations come from Weblate (.weblate); its `qt-format` check flags this kind of mismatch.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
