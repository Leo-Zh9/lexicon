package validate

import (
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
