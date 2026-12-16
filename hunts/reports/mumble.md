<!-- draft for mumble-voip/mumble, template: bug_report.yml; fix path: Hosted Weblate -->
**Title:** 69 translations in v1.5.939 show placeholders Qt can't fill (13 languages)

### Describe the bug

In the translation files shipped with v1.5.939, 69 translated strings in 13 languages don't show what the English shows: 56 have a placeholder written so Qt can't fill it (`% 1`, `1%`, `٪1`, `$1`) or left out, so users see that text or miss the value; 7 have a placeholder the code never fills, so users see `%1` or `%n` as text; 6 also break rich-text tags.

### What users see

| language | English | translation as shown |
|---|---|---|
| sq_AL | Deny «A» | Mohoje |
| eu | <b>Inherit</b><br />This inherits all the members in the group from the parent, if the group is marked as <i>I | <b> Oinordetza </ b> <br /> Honek gurasoaren taldeko kide guztiak heredatuko ditu, taldea <i> Heredagarri </ i |
| hu | <b>This adjusts the volume of incoming speech.</b><br />Note that if you increase this beyond 100%, audio will | <b>A bejövő beszéd hangerejét állítja.</p><br />Figyelem, ha 100% fölé erősíti, akkor a hang torzítani fog. |

«A», «B» stand for the values the code passes with `arg()`.

### Affected strings

| language | strings | first few |
|---|---|---|
| sq_AL | 45 | [L408](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_sq.ts#L408), [L4062](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_sq.ts#L4062), [L4068](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_sq.ts#L4068), [L4225](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_sq.ts#L4225), [L4265](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_sq.ts#L4265) … |
| eu | 5 | [L345](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_eu.ts#L345), [L1379](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_eu.ts#L1379), [L6103](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_eu.ts#L6103), [L6140](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_eu.ts#L6140), [L6144](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_eu.ts#L6144) |
| hu | 4 | [L1373](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_hu.ts#L1373), [L5495](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_hu.ts#L5495), [L6090](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_hu.ts#L6090), [L7212](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_hu.ts#L7212) |
| ca | 3 | [L6157](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_ca.ts#L6157), [L6512](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_ca.ts#L6512), [L7586](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_ca.ts#L7586) |
| cy | 3 | [L14](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_cy.ts#L14), [L34](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_cy.ts#L34), [L38](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_cy.ts#L38) |
| oc | 2 | [L9209](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_oc.ts#L9209), [L9213](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_oc.ts#L9213) |
| fi | 1 | [L521](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_fi.ts#L521) |
| nl | 1 | [L5895](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_nl.ts#L5895) |
| pt_BR | 1 | [L8477](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_pt_BR.ts#L8477) |
| pt_PT | 1 | [L8478](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_pt_PT.ts#L8478) |
| te | 1 | [L42](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_te.ts#L42) |
| uk | 1 | [L8255](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_uk.ts#L8255) |
| zh_CN | 1 | [L8584](https://github.com/mumble-voip/mumble/blob/dfbac8d3d9c967003e74b4ffc5610f7d45e8f666/src/mumble/mumble_zh_CN.ts#L8584) |

The attached CSV lists every string with its file, line, English text, translation and what Qt shows. 56 placeholder missing or mistyped; 7 placeholder the code never fills; 6 broken rich-text tags.

### How I checked

I compiled each shipped .ts file at v1.5.939 with Qt's lrelease (Qt 6.12) and looked every listed string up through QTranslator the way `tr()` does, then filled `arg()` values. Each one shows a raw marker, loses a value, or falls back to English. All 69 are still the same on `master` as of db58a0fd.

### Fix

Translations come from Hosted Weblate. Weblate's Qt format check (the `qt-format` and `qt-plural-format` flags on the component) flags this kind of mismatch for translators.

Found while bug hunting translation files with lexicon (https://github.com/Leo-Zh9/lexicon), a tool I built.
