Khmer plural messages always show in English, and 61 translated strings show "1%", "% 1" or "٪n" instead of values

### Have you searched for an existing issue?

- [x] Yes, I tried searching and reviewed the pinned issues

### Brief Summary

Two problems in the 2.8.0 translations, both still on `develop`:

1. **Khmer: 41 translated plural messages show in English.** Qt's plural rules (`numerus.cpp` in qttools) give Khmer two forms, like English. Transifex follows CLDR, which gives Khmer one, so `keepassxc_km.ts` has one `<numerusform>` per message and Qt ignores the translation at every count. The Khmer team can't fix this on Transifex, since it only offers one form. Khmer doesn't inflect for number, so copying the form into a second one when the files are pulled would fix them.
2. **61 strings in 19 languages show a placeholder as typed, or drop the value** (ar 17, th 10, sl 5, fi 4, …). Qt only fills `%` followed by a number (or `%n` in plurals), so `% 1`, `1%`, `$1` and the Arabic `٪n` stay on screen as typed. These need fixing on Transifex.

| language | English | what is shown |
|---|---|---|
| ar | The database file "%1" was modified externally | عُدّل ملف قاعدة البيانات "1%" خارجيًا |
| sk | Expires in <b>%n</b> second(s) | Uplynie v <b>% n</b> sekunda (s) |
| th | Imported from %1 | นำเข้า จาก 1% |
| fr | Failed to parse CSV file: %1 | Échec d’analyse du fichier CSV : $1 |

Every string listed is still used by the 2.8.0 code, and every language here is in the language list.

### Steps to Reproduce

1. Settings → General → Basic Settings → Language: Khmer, then restart KeePassXC.
2. Open any database. The status bar at the bottom right reads "4 Entry(s)" in English, though `keepassxc_km.ts` translates it (line 6149).
3. Select an entry with TOTP and open Entries → TOTP → Show TOTP (Ctrl+Shift+T). The title and Copy button are Khmer, but the countdown reads "Expires in 30 second(s)" in English (line 10433).
4. With Language: Slovak, the same TOTP dialog reads "Uplynie v **% n** sekunda (s)" instead of the seconds left.

Reproduced in the official 2.8.0 AppImage (aarch64) on Linux; the translation files are the same on every platform. Screenshots: status bar and TOTP dialog in Khmer, TOTP dialog in Slovak.

### Expected Versus Actual Behavior

Expected: the translated text with the number or name filled in. Actual: English (Khmer), or the placeholder as typed (the other languages).

### KeePassXC Debug Information

```text
KeePassXC 2.8.0; the strings are unchanged on develop at ba978178b.
Checked by compiling the shipped .ts files with lrelease and looking them up with QTranslator (Qt 6.12.1).
```

### Operating System

All (the strings are in the shipped translation files)

<details><summary>All affected strings by language (line numbers in the translation files at 2.8.0)</summary>

**km** (43, `keepassxc_km.ts`): 195, 1064, 1576, 1604, 1609, 1986, 2004, 2227, 2509, 2777, 3140, 3144, 3148, 3152, 3947, 3955, 3959, 4170, 4208, 4666, 6109, 6121, 6149, 7746, 7896, 8755, 8775, 8839, 8843, 8847, 8851, 8855, 8859, 8951, 8991, 8996, 9005, 9009, 9607, 9702, 9805, 9852, 10433

**ar** (17, `keepassxc_ar.ts`): 1575, 1604, 1994, 2012, 2517, 2924, 2948, 2952, 3963, 4682, 7763, 7913, 8791, 8859, 8871, 8967, 10449

**th** (10, `keepassxc_th.ts`): 804, 812, 3945, 4182, 5602, 10336, 10340, 10344, 10750, 10754

**sl** (5, `keepassxc_sl.ts`): 2252, 3472, 6611, 8387, 8457

**fi** (4, `keepassxc_fi.ts`): 2518, 2616, 4692, 8825

**es** (3, `keepassxc_es.ts`): 1154, 1937, 8263

**hu** (3, `keepassxc_hu.ts`): 988, 2710, 8034

**lt** (3, `keepassxc_lt.ts`): 4040, 8856, 10347

**my** (3, `keepassxc_my.ts`): 7779, 7803, 7811

**sk** (2, `keepassxc_sk.ts`): 7749, 10431

**fr** (1, `keepassxc_fr.ts`): 1596

**fr_CA** (1, `keepassxc_fr_CA.ts`): 1596

**he** (1, `keepassxc_he.ts`): 3168

**id** (1, `keepassxc_id.ts`): 6175

**kab** (1, `keepassxc_kab.ts`): 10397

**nb** (1, `keepassxc_nb.ts`): 1819

**pt_PT** (1, `keepassxc_pt_PT.ts`): 8906

**ru** (1, `keepassxc_ru.ts`): 9490

**tr** (1, `keepassxc_tr.ts`): 9055

</details>

Found while bug hunting translation files with lexicon, a tool I built.
