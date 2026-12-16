<!-- draft for Mudlet/Mudlet, template: 01-bug-report.md; fix path: Crowdin -->
<!-- AI policy: disclosure required -->
**Title:** 14 translations in Mudlet-5.1.2 show placeholders Qt can't fill (6 languages)

### Describe the bug

In the translation files shipped with Mudlet-5.1.2, 14 translated strings in 6 languages don't show what the English shows: 13 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 1 are plural forms that leave out or mistype the count.

### What users see

| language | English | translation as shown |
|---|---|---|
| zh-CN | Type in text to send to the game server for the "«A»" profile, or enter an alias to run commands locally. | 输入要发送到游戏服务器的配置，或输入别名(alias)以在本地运行命令。 |
| zh-TW | [ERROR] Unknown command: «A» | [ 错误 ] 无效命令: %s |
| de | Review 3 update(s)... | 1 Update vorhanden... (n = 3) |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| zh-CN | 5 | [L3512](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_CN.ts#L3512), [L11181](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_CN.ts#L11181), [L12400](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_CN.ts#L12400), [L12410](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_CN.ts#L12410), [L12415](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_CN.ts#L12415) |
| zh-TW | 5 | [L11176](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_TW.ts#L11176), [L12373](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_TW.ts#L12373), [L12394](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_TW.ts#L12394), [L12404](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_TW.ts#L12404), [L12409](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_zh_TW.ts#L12409) |
| de | 1 | [L19029](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_de_DE.ts#L19029) |
| es-ES | 1 | [L5346](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_es_ES.ts#L5346) |
| ko | 1 | [L7076](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_ko_KR.ts#L7076) |
| pt-BR | 1 | [L11887](https://github.com/Mudlet/Mudlet/blob/f1ea3859175d4600d69c5ad427dbf420c1515e71/translations/translated/mudlet_pt_BR.ts#L11887) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 13 placeholder missing or mistyped; 1 plural form without the count.

### How I checked

I compiled each shipped .ts file at Mudlet-5.1.2 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 14 are still the same on `development` as of e78d5751.

### Fix

Translations come from Crowdin, so they need fixing there.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
