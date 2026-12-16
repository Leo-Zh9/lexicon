<!-- draft for musescore/MuseScore, template: bug-report.yml; fix path: Transifex -->
**Title:** 66 translations in v4.7.8 show placeholders Qt can't fill (25 languages)

### Describe the bug

In the translation files shipped with v4.7.8, 66 translated strings in 25 languages don't show what the English shows: 35 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 16 have a placeholder the code never fills, so users see `%1` or `%n` as text; 15 are plural forms that leave out or mistype the count.

### What users see

| language | English | translation as shown |
|---|---|---|
| ru | 21 dot(s) on fret(s) «A» | Точка на ладу «A» (n = 21) |
| pt_BR | Top pitch: «A»; Bottom pitch: «B» | «A»; Maior altura: «B»%3; Menor altura: %4%5 |
| he | Insert «A» | הכנסת 1% |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| ru | 7 | [L10975](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ru.ts#L10975), [L21347](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ru.ts#L21347), [L21357](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ru.ts#L21357), [L21367](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ru.ts#L21367), [L21372](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ru.ts#L21372) … |
| pt_BR | 6 | [L10756](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt_BR.ts#L10756), [L33698](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt_BR.ts#L33698), [L34873](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt_BR.ts#L34873), [L34883](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt_BR.ts#L34883), [L35579](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt_BR.ts#L35579) … |
| he | 5 | [L5985](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_he.ts#L5985), [L21341](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_he.ts#L21341), [L21351](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_he.ts#L21351), [L21361](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_he.ts#L21361), [L21366](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_he.ts#L21366) |
| sl | 5 | [L5370](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sl.ts#L5370), [L26908](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sl.ts#L26908), [L35751](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sl.ts#L35751), [L35757](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sl.ts#L35757), [L36287](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sl.ts#L36287) |
| da | 4 | [L11526](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_da.ts#L11526), [L35261](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_da.ts#L35261), [L35523](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_da.ts#L35523), [L36225](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_da.ts#L36225) |
| nl | 4 | [L21345](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_nl.ts#L21345), [L21355](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_nl.ts#L21355), [L35524](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_nl.ts#L35524), [L35732](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_nl.ts#L35732) |
| af | 3 | [L5968](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_af.ts#L5968), [L10879](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_af.ts#L10879), [L34080](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_af.ts#L34080) |
| cs | 3 | [L36228](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_cs.ts#L36228), [L36235](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_cs.ts#L36235), [L36243](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_cs.ts#L36243) |
| de | 3 | [L10573](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_de.ts#L10573), [L35528](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_de.ts#L35528), [L36484](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_de.ts#L36484) |
| gl | 3 | [L37325](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_gl.ts#L37325), [L37565](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_gl.ts#L37565), [L37581](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_gl.ts#L37581) |
| sr | 3 | [L10732](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sr.ts#L10732), [L28354](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sr.ts#L28354), [L31125](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sr.ts#L31125) |
| zh_CN | 3 | [L11586](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_zh_CN.ts#L11586), [L23100](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_zh_CN.ts#L23100), [L36479](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_zh_CN.ts#L36479) |
| fa | 2 | [L10732](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_fa.ts#L10732), [L28354](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_fa.ts#L28354) |
| hu | 2 | [L10832](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_hu.ts#L10832), [L10972](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_hu.ts#L10972) |
| pt | 2 | [L10753](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt.ts#L10753), [L36500](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_pt.ts#L36500) |
| sk | 2 | [L21349](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sk.ts#L21349), [L30859](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sk.ts#L30859) |
| ar_SD | 1 | [L10732](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ar_SD.ts#L10732) |
| be | 1 | [L10823](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_be.ts#L10823) |
| eu | 1 | [L30781](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_eu.ts#L30781) |
| fo | 1 | [L11000](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_fo.ts#L11000) |
| it | 1 | [L36509](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_it.ts#L36509) |
| ja | 1 | [L10753](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ja.ts#L10753) |
| ro | 1 | [L28648](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_ro.ts#L28648) |
| sv | 1 | [L36478](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sv.ts#L36478) |
| sv_SE | 1 | [L36478](https://github.com/musescore/MuseScore/blob/f40e076428f6d549a05bb20cba7ac155c449a057/share/locale/musescore_sv_SE.ts#L36478) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 35 placeholder missing or mistyped; 16 placeholder the code never fills; 15 plural form without the count.

### How I checked

I compiled each shipped .ts file at v4.7.8 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 66 are still the same on `main` as of cd76be8e.

### Fix

Translations come from Transifex through the weekly workflow, so they need fixing there.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
