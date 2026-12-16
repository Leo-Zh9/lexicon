package l10n

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func read(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "fixtures", rel))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRoundTripFixtures(t *testing.T) {
	for _, f := range []string{"ts/demo_en.ts", "ts/demo_de.ts", "ts/demo_en_v2.ts", "xliff/demo_de.xliff"} {
		r, err := CheckRoundTrip(read(t, f))
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		if !r.Structural || !r.BytesIdentical {
			t.Errorf("%s: structural=%t bytes=%t diffs=%v", f, r.Structural, r.BytesIdentical, r.Diffs)
		}
	}
}

func TestTSModel(t *testing.T) {
	d, err := ParseTS(read(t, "ts/demo_de.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Language != "de" || len(d.Units) != 7 {
		t.Fatalf("language %q units %d", d.Language, len(d.Units))
	}
	plural := d.Units[2]
	if !plural.Numerus || !reflect.DeepEqual(plural.Forms, []string{"Noch %n Minute", "Noch %n Minuten"}) || plural.TranslatorComment == "" {
		t.Errorf("plural unit: %+v", plural)
	}
	if d.Units[3].State != "unfinished" || d.Units[3].Source != "Charge limit set to <b>%1%</b>" {
		t.Errorf("escaped rich text or state lost: %+v", d.Units[3])
	}
	if !d.Units[6].Obsolete() {
		t.Error("vanished message not marked obsolete")
	}
	// The same English text in two contexts is two units; a disambiguation
	// comment and an explicit id are part of identity.
	if d.Units[0].Key() == d.Units[4].Key() {
		t.Error("identical source in different contexts shares a key")
	}
	if !strings.Contains(d.Units[5].Key(), "climate.defrost") {
		t.Error("explicit id not used as key")
	}
}

func TestXLIFFModel(t *testing.T) {
	d, err := ParseXLIFF(read(t, "xliff/demo_de.xliff"))
	if err != nil {
		t.Fatal(err)
	}
	if d.Language != "de" || d.SourceLanguage != "en" || len(d.Files) != 1 || len(d.Units) != 4 {
		t.Fatalf("header %q %q files %d units %d", d.Language, d.SourceLanguage, len(d.Files), len(d.Units))
	}
	u := d.Units[1]
	if u.Source != `Rerouting <g id="1">around traffic</g> &amp; closures<x id="2"/>` {
		t.Errorf("inline markup: %q", u.Source)
	}
	els, err := ParseInline(u.Forms[0])
	if err != nil || len(els) != 2 {
		t.Errorf("inline elements %v %v", els, err)
	}
	if d.Units[3].HasTranslation {
		t.Error("unit without target reported as translated")
	}
	if DisplayText(FormatXLIFF, "A &amp; B") != "A & B" || ContentFromDisplay(FormatXLIFF, "A &amp; B", "C & D") != "C &amp; D" {
		t.Error("display conversion")
	}
}

func TestRejects(t *testing.T) {
	cases := map[string]string{
		"invalid/entity.ts":        ErrCodeDTD,
		"invalid/xliff2.xliff":     ErrCodeUnsupported,
		"invalid/lengthvariant.ts": ErrCodeUnsupported,
		"invalid/group.xliff":      ErrCodeUnsupported,
		"invalid/duplicate.ts":     ErrCodeDuplicate,
	}
	for f, code := range cases {
		_, err := Parse(read(t, f))
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Code != code {
			t.Errorf("%s: got %v, want %s", f, err, code)
		}
	}
	if _, err := Parse([]byte("<TS version=\"2.1\"><context><name>x</name>\xff</context></TS>")); err == nil {
		t.Error("invalid UTF-8 accepted")
	}
	if _, err := Parse(make([]byte, MaxFileBytes+1)); err == nil {
		t.Error("oversized input accepted")
	}
}

func TestPlaceholders(t *testing.T) {
	qt := Placeholders(PlaceholdersQt, "%1 of %L2, %n left, 100%")
	if len(qt) != 3 || PlaceholderKey(qt[1]) != "%2" || PlaceholderKey(qt[2]) != "%n" {
		t.Errorf("qt: %+v", qt)
	}
	pf := Placeholders(PlaceholdersPrintf, "%@ and %2$d of %ld, 50%% done")
	keys := []string{}
	for _, p := range pf {
		keys = append(keys, PlaceholderKey(p))
	}
	if !reflect.DeepEqual(keys, []string{"%1$@", "%2$d", "%2$d"}) {
		t.Errorf("printf keys %v", keys)
	}
}

func TestPluralRules(t *testing.T) {
	cases := map[string]int{"de": 2, "fr": 2, "pt_BR": 2, "ja": 1, "zh_CN": 1, "ru": 3, "pl": 3, "cs": 3, "ar": 6, "sl": 4, "cy": 5, "sr@latin": 3, "es-ES": 2}
	for l, n := range cases {
		if r, _ := PluralRuleFor(l); r.N() != n {
			t.Errorf("%s: %d forms, want %d", l, r.N(), n)
		}
	}
	if r, _ := PluralRuleFor("en"); !r.CountOptional[0] || r.CountOptional[1] {
		t.Error("English singular should not need %n, plural should")
	}
	if r, _ := PluralRuleFor("fr"); r.CountOptional[0] {
		t.Error("French singular covers 0 and 1, so it needs %n")
	}
}

func TestDiff(t *testing.T) {
	a, _ := ParseTS(read(t, "ts/demo_en.ts"))
	b, _ := ParseTS(read(t, "ts/demo_en_v2.ts"))
	changes, removed := Diff(a, b)
	got := map[string]int{}
	sim := 0
	for _, c := range changes {
		got[c.Kind]++
		if c.BySimilarity {
			sim++
		}
	}
	if got[ChangeUnchanged] != 3 || got[ChangeModified] != 2 || got[ChangeAdded] != 1 || len(removed) != 1 || sim != 1 {
		t.Errorf("diff: %v removed=%d similar=%d", got, len(removed), sim)
	}
}
