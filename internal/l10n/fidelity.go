package l10n

import (
	"bytes"
	"fmt"
	"reflect"
)

// RoundTrip is the result of parsing a file, writing it back and parsing the
// output again.
type RoundTrip struct {
	Units          int
	Structural     bool
	BytesIdentical bool
	Diffs          []string
}

// CheckRoundTrip compares the parsed model of a file with the parsed model of
// its re-serialization, field by field, and separately reports byte identity.
func CheckRoundTrip(data []byte) (*RoundTrip, error) {
	a, err := Parse(data)
	if err != nil {
		return nil, err
	}
	out, err := Write(a)
	if err != nil {
		return nil, err
	}
	b, err := Parse(out)
	if err != nil {
		return nil, fmt.Errorf("re-parse of written file: %w", err)
	}
	r := &RoundTrip{Units: len(a.Units), BytesIdentical: bytes.Equal(data, out)}
	r.Diffs = CompareDocuments(a, b)
	r.Structural = len(r.Diffs) == 0
	return r, nil
}

// CompareDocuments lists differences in units and file-level metadata.
func CompareDocuments(a, b *Document) []string {
	var d []string
	if a.Language != b.Language || a.SourceLanguage != b.SourceLanguage || a.Version != b.Version {
		d = append(d, fmt.Sprintf("header: %q/%q/%q vs %q/%q/%q", a.Language, a.SourceLanguage, a.Version, b.Language, b.SourceLanguage, b.Version))
	}
	if !reflect.DeepEqual(a.Files, b.Files) {
		d = append(d, "file metadata differs")
	}
	if len(a.Units) != len(b.Units) {
		d = append(d, fmt.Sprintf("unit count %d vs %d", len(a.Units), len(b.Units)))
		return d
	}
	for i := range a.Units {
		a.Units[i].Line, b.Units[i].Line = 0, 0
		if !reflect.DeepEqual(a.Units[i], b.Units[i]) {
			d = append(d, fmt.Sprintf("unit %d (%s): %s", i, a.Units[i].Context, unitDiff(&a.Units[i], &b.Units[i])))
		}
	}
	return d
}

func unitDiff(a, b *Unit) string {
	va, vb := reflect.ValueOf(*a), reflect.ValueOf(*b)
	t := va.Type()
	for i := 0; i < t.NumField(); i++ {
		if !reflect.DeepEqual(va.Field(i).Interface(), vb.Field(i).Interface()) {
			return fmt.Sprintf("%s %v vs %v", t.Field(i).Name, va.Field(i).Interface(), vb.Field(i).Interface())
		}
	}
	return ""
}
