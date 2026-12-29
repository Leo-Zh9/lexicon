package validate

import (
	"slices"
	"testing"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
)

func rules(in Input) map[string]Severity {
	out := map[string]Severity{}
	for _, i := range Check(in) {
		out[i.Rule] = i.Severity
	}
	return out
}

func TestRules(t *testing.T) {
	ts := func(src string, forms ...string) Input {
		return Input{Format: l10n.FormatTS, Locale: "de", Source: src, Forms: forms}
	}
	cases := []struct {
		name string
		in   Input
		rule string
		sev  Severity
	}{
		{"missing placeholder", ts("Open %1", "Öffnen"), RulePlaceholderMiss, Error},
		{"lookalike placeholder", ts("Open %1", "Öffnen 1%"), RulePlaceholderMiss, Error},
		{"extra placeholder", ts("Open", "Öffnen %1"), RulePlaceholderExtra, Error},
		{"multiplicity", ts("%1 or %1", "%1"), RulePlaceholderCount, Warning},
		{"empty", ts("Open", ""), RuleEmptyForm, Error},
		{"unbalanced", ts("<b>Open</b>", "<b>Öffnen"), RuleMarkupBroken, Error},
		{"tags differ", ts("<b>Open</b>", "<i>Öffnen</i>"), RuleMarkupDiffers, Review},
		{"whitespace", ts("Open ", "Öffnen"), RuleWhitespace, Warning},
		{"locale", Input{Format: l10n.FormatTS, Locale: "Deutsch!", Source: "a", Forms: []string{"a"}}, RuleLocale, Error},
		{"too few plural forms", Input{Format: l10n.FormatTS, Locale: "ru", Source: "%n file(s)", Numerus: true, Forms: []string{"%n файл", "%n файла"}}, RulePluralForms, Error},
		{"extra plural forms", Input{Format: l10n.FormatTS, Locale: "fr", Source: "%n file(s)", Numerus: true, Forms: []string{"%n fichier", "%n de fichiers", "%n fichiers"}}, RulePluralExtra, Review},
		{"plural without count", Input{Format: l10n.FormatTS, Locale: "fr", Source: "%n file(s)", Numerus: true, Forms: []string{"un fichier", "%n fichiers"}}, RulePluralCountRef, Error},
		{"one-form language without count", Input{Format: l10n.FormatTS, Locale: "ja", Source: "%n file(s)", Numerus: true, Forms: []string{"ファイル"}}, RulePluralCountRef, Error},
		{"printf type", Input{Format: l10n.FormatXLIFF, Locale: "de", Source: "%1$@ in %2$d min", Forms: []string{"%1$d in %2$d Min."}}, RulePlaceholderType, Error},
		{"printf order without positions", Input{Format: l10n.FormatXLIFF, Locale: "de", Source: "%@ has %d", Forms: []string{"%d hat %@"}}, RulePlaceholderType, Error},
		{"inline tags", Input{Format: l10n.FormatXLIFF, Locale: "de", Source: `A <x id="1"/>`, Forms: []string{"A"}}, RuleInlineTags, Error},
		{"broken xml", Input{Format: l10n.FormatXLIFF, Locale: "de", Source: `A <x id="1"/>`, Forms: []string{`A <x id="1">`}}, RuleXMLInvalid, Error},
		{"glossary", Input{Format: l10n.FormatTS, Locale: "de", Source: "Open the database", Forms: []string{"Öffne die Datei"}, Glossary: []GlossaryTerm{{Source: "database", Target: "Datenbank"}}}, RuleGlossary, Review},
	}
	for _, c := range cases {
		got := rules(c.in)
		if sev, ok := got[c.rule]; !ok || sev != c.sev {
			t.Errorf("%s: got %v, want %s/%s", c.name, got, c.rule, c.sev)
		}
	}
}

func TestValid(t *testing.T) {
	ok := []Input{
		{Format: l10n.FormatTS, Locale: "de", Source: "%1 of %2", Forms: []string{"%2 von %1"}},
		{Format: l10n.FormatTS, Locale: "en", Source: "%n file(s)", Numerus: true, Forms: []string{"one file", "%n files"}},
		{Format: l10n.FormatXLIFF, Locale: "de", Source: "%@ of %@", Forms: []string{"%2$@ von %1$@"}},
		{Format: l10n.FormatXLIFF, Locale: "de", Source: `Go <g id="1">now</g>`, Forms: []string{`<g id="1">Jetzt</g> los`}},
		{Format: l10n.FormatTS, Locale: "de", Source: "<empty URL>", Forms: []string{"<leere URL>"}},
		{Format: l10n.FormatTS, Locale: "tr", Source: "More than 10% are reused.", Forms: []string{"%10 oranında fazlası."}},
		{Format: l10n.FormatTS, Locale: "tr", Source: "Zoom 100%", Forms: []string{"%100 yakınlaştır"}},
		{Format: l10n.FormatTS, Locale: "tr", Source: "80/90% Safe Areas", Forms: []string{"%80/90 güvenli bölge"}},
		{Format: l10n.FormatTS, Locale: "de", Source: "", Forms: []string{" "}},
		{Format: l10n.FormatTS, Locale: "fr", Source: "Unread message(s)", Numerus: true, Forms: []string{"%n message non lu", "%n messages non lus"}},
		{Format: l10n.FormatTS, Locale: "uz@Latn", Source: "Open", Forms: []string{"Ochish"}},
		{Format: l10n.FormatTS, Locale: "ro", Source: "<html><body><p>A</p></body></html>", Forms: []string{"<html><body><p>B"}},
	}
	for _, in := range ok {
		if is := Check(in); len(is) > 0 {
			t.Errorf("%q -> %q: unexpected %v", in.Source, in.Forms, is)
		}
	}
}

// found formats a check's result as "rule/severity" in the order returned.
func found(in Input) []string {
	var out []string
	for _, i := range Check(in) {
		out = append(out, i.Rule+"/"+string(i.Severity))
	}
	return out
}

func TestExactIssues(t *testing.T) {
	ts := func(src string, forms ...string) Input {
		return Input{Format: l10n.FormatTS, Locale: "de", Source: src, Forms: forms}
	}
	apple := func(src, form string) Input {
		return Input{Format: l10n.FormatXLIFF, Locale: "de", Source: src, Forms: []string{form}}
	}
	plural := func(locale, src string, forms ...string) Input {
		return Input{Format: l10n.FormatTS, Locale: locale, Source: src, Numerus: true, Forms: forms}
	}
	glossary := func(term, src, form string) Input {
		in := ts(src, form)
		in.Glossary = []GlossaryTerm{{Source: term, Target: "X"}}
		return in
	}
	cases := []struct {
		name string
		in   Input
		want []string
	}{
		// A percent sign before a word is not a printf specifier.
		{"percent off", apple("Save 50% off today", "Heute 50% sparen"), nil},
		{"percent off, French spacing", apple("Save 50% off today", "50 % de remise"), nil},
		{"percent complete", apple("100% complete", "100% abgeschlossen"), nil},
		{"percent of", apple("Show the % of files", "Anteil der Dateien in % anzeigen"), nil},
		{"German percent adjective", apple("50% larger", "50%iger Zuwachs"), nil},
		{"space flag alone is still a specifier", apple("Items: % d", "Elemente"), []string{"placeholder_missing/error"}},
		{"specifier after a digit", apple("v2 has %d", "v2"), []string{"placeholder_missing/error"}},
		{"specifier before a Chinese counter", apple("%d items", "共2 %d个"), nil},
		{"percent before a width", apple("Get a 10% 3D bonus", "10% Bonus"), nil},
		{"percent range, Spanish spacing", apple("From 50% to 60%", "Del 50 % a 60 %"), nil},
		{"Estonian percent suffix", apple("50% larger", "50%line kasv"), nil},

		{"space flag before a Chinese counter", apple("Items: % d", "% d个"), nil},
		{"bare percent in the source as well", apple("50% off %@", "50% auf %@"), nil},
		{"object specifier with a space", apple("Room 5 %@", "Raum 5 % @"), nil},

		// Broken translations that must not pass as percentages.
		{"typed percentage instead of specifier", apple("%d and others", "a 1% dalších"), []string{"placeholder_extra/error", "placeholder_missing/error"}},
		{"unescaped percent next to a specifier", apple("%d%% done", "%d% abgeschlossen"), []string{"placeholder_extra/error"}},
		{"unescaped percent", apple("100%% complete", "100% abgeschlossen"), []string{"placeholder_extra/error"}},
		{"unescaped percent, French spacing", apple("%1$d%% of %2$@", "%1$d % de %2$@"), []string{"placeholder_extra/error"}},
		{"unescaped percent suffix", apple("50%% more %@", "50%iger Zuwachs %@"), []string{"placeholder_extra/error"}},
		{"specifier between a digit and a letter dropped", apple("x2%dpx", "x2 px"), []string{"placeholder_missing/error"}},
		{"specifier between a digit and a letter added", apple("2 px", "2%dpx"), []string{"placeholder_extra/error"}},
		{"specifier after a digit added", apple("Level 2", "Stufe 2%i"), []string{"placeholder_extra/error"}},
		{"specifier between a digit and a letter kept", apple("x2%ipx", "x2%ipx"), nil},
		{"space flag with a precision dropped", apple("Off by % .2fkm", "Abweichung"), []string{"placeholder_missing/error"}},

		{"integer spellings match", apple("%lu items", "%d Elemente"), nil},
		{"integer spellings, positions", apple("%1$u of %2$d", "%2$u von %1$d"), nil},
		{"integer for object", apple("%@ items", "%d Elemente"), []string{"placeholder_type/error"}},

		// "50%" and "$5" from the English are not mistyped placeholders, so
		// leaving %1 out of a one-count form stays a warning.
		{"literal percent in a one-count form", plural("de", "%1: %n file(s), 50% done", "Eine Datei, 50% fertig", "%1: %n Dateien, 50% fertig"), []string{"plural_count_missing/warning"}},
		{"literal price in a one-count form", plural("de", "%1: %n file(s) for $5", "Eine Datei für $5", "%1: %n Dateien für $5"), []string{"plural_count_missing/warning"}},
		{"lookalike next to a literal", plural("de", "%1: %n file(s), 50% done", "1%: eine Datei, 50% fertig", "%1: %n Dateien, 50% fertig"), []string{"placeholder_missing/error"}},
		{"literal with the placeholder's number", plural("de", "%1: %n file(s), 1% done", "1%: eine Datei", "%1: %n Dateien, 1% fertig"), []string{"placeholder_missing/error"}},
		{"percent sign dropped after a placeholder", plural("de", "%1%: %n file(s)", "1%: eine Datei", "%1%: %n Dateien"), []string{"placeholder_missing/error"}},

		{"no forms", ts("Open"), []string{"missing_translation/error"}},
		{"two forms, not plural", ts("Open", "Öffnen", "Auf"), []string{"plural_forms/error"}},
		{"count left out of a one-count form", plural("de", "%n file(s)", "Eine Datei", "%n Dateien"), nil},
		{"Arabic plural, two forms short", plural("ar", "%n file(s)", "%n", "%n", "%n", "%n"), []string{"plural_forms/error"}},
		{"line breaks lost", ts("One\nTwo", "Eins Zwei"), []string{"newlines/warning"}},
		{"omitted end tag", ts("<p>A</p>", "<p>B"), nil},
		{"angle brackets that are not tags", ts("Press <Enter>", "<Eingabe> drücken"), nil},
		{"errors come first", ts("Open %1 ", "Öffnen"), []string{"placeholder_missing/error", "whitespace/warning"}},

		{"glossary term with an accent", glossary("café", "Find a café nearby", "Suchen"), []string{"glossary_term/review"}},
		{"glossary term with punctuation", glossary("C++", "Write C++ code", "Code"), []string{"glossary_term/review"}},
		{"glossary term before a number", glossary("C++", "Needs C++20", "Code"), []string{"glossary_term/review"}},
		{"glossary term starting with a symbol", glossary(".NET", "An ASP.NET page", "Seite"), []string{"glossary_term/review"}},
		{"glossary term inside an accented word", glossary("caf", "Find a café", "Suchen"), nil},
		{"glossary term inside a word", glossary("log", "Open the dialog", "Öffnen"), nil},
	}
	for _, c := range cases {
		if got := found(c.in); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q -> %q: got %v, want %v", c.name, c.in.Source, c.in.Forms, got, c.want)
		}
	}
}

func TestLength(t *testing.T) {
	in := Input{Format: l10n.FormatTS, Locale: "de", Source: "OK", Forms: []string{"Einverstanden und weiter"}}
	if got := found(in); got != nil {
		t.Errorf("no limit: got %v", got)
	}
	in.MaxLengthRatio = 2
	if got := found(in); !slices.Equal(got, []string{"length/warning"}) {
		t.Errorf("limit 2: got %v", got)
	}
}

// Blocking decides what the export gate and the review UI refuse; Status is
// what the review table shows.
func TestBlockingAndStatus(t *testing.T) {
	issue := func(s Severity) Issue { return Issue{Severity: s} }
	cases := []struct {
		issues   []Issue
		blocking bool
		status   string
	}{
		{nil, false, "ok"},
		{[]Issue{issue(Warning)}, false, "warning"},
		{[]Issue{issue(Warning), issue(Review)}, false, "review"},
		{[]Issue{issue(Review), issue(Warning)}, false, "review"},
		{[]Issue{issue(Warning), issue(Error)}, true, "error"},
	}
	for _, c := range cases {
		if b, s := Blocking(c.issues), Status(c.issues); b != c.blocking || s != c.status {
			t.Errorf("%v: blocking %t status %q, want %t %q", c.issues, b, s, c.blocking, c.status)
		}
	}
}
