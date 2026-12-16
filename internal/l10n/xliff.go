package l10n

import (
	"encoding/xml"
	"strings"
)

const nsXLIFF12 = "urn:oasis:names:tc:xliff:document:1.2"

// Inline elements XLIFF 1.2 allows inside <source> and <target>.
var xliffInline = map[string]bool{
	"g": true, "x": true, "bx": true, "ex": true, "ph": true,
	"bpt": true, "ept": true, "it": true, "sub": true, "mrk": true,
}

// ParseXLIFF reads XLIFF 1.2. Groups, alternative translations, segmented
// sources and binary units are rejected rather than dropped.
func ParseXLIFF(data []byte) (*Document, error) {
	r, err := newReader(data, "")
	if err != nil {
		return nil, err
	}
	root, prolog, err := r.root("xliff")
	if err != nil {
		return nil, err
	}
	d := &Document{Format: FormatXLIFF, Prolog: prolog}
	ver, _ := attrValue(root, "version")
	if ver != "1.2" {
		return nil, r.errf(ErrCodeUnsupported, "XLIFF version %q; only 1.2 is supported", ver)
	}
	if root.Name.Space != nsXLIFF12 {
		return nil, r.errf(ErrCodeUnsupported, "root namespace %q, expected %s", root.Name.Space, nsXLIFF12)
	}
	prefixes := map[string]string{}
	for _, a := range root.Attr {
		if a.Name.Space == "xmlns" {
			prefixes[a.Value] = a.Name.Local
		}
	}
	d.RootAttrs = attrsOf(root, prefixes)
	d.Version = ver
	for {
		t, err := r.next()
		if err != nil {
			return nil, err
		}
		switch v := t.(type) {
		case xml.EndElement:
			if d.Trailer, err = r.trailer(); err != nil {
				return nil, err
			}
			if err := checkDuplicates(d.Units); err != nil {
				return nil, err
			}
			return d, nil
		case xml.StartElement:
			if v.Name.Local != "file" {
				return nil, r.errf(ErrCodeUnsupported, "unknown element <%s> in <xliff>", v.Name.Local)
			}
			if err := r.xliffFile(d, v, prefixes); err != nil {
				return nil, err
			}
		}
	}
}

func (r *reader) xliffFile(d *Document, se xml.StartElement, prefixes map[string]string) error {
	fm := FileMeta{Attrs: attrsOf(se, prefixes, "target-language")}
	fm.Original, _ = attrValue(se, "original")
	if sl, ok := attrValue(se, "source-language"); ok && d.SourceLanguage == "" {
		d.SourceLanguage = sl
	}
	if tl, ok := attrValue(se, "target-language"); ok && d.Language == "" {
		d.Language = tl
	}
	for {
		t, err := r.next()
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.EndElement:
			d.Files = append(d.Files, fm)
			return nil
		case xml.StartElement:
			switch v.Name.Local {
			case "header":
				fm.HasHeader = true
				if fm.HeaderXML, err = r.inner(prefixes, nil); err != nil {
					return err
				}
			case "body":
				if err := r.xliffBody(d, fm.Original, prefixes); err != nil {
					return err
				}
			default:
				return r.errf(ErrCodeUnsupported, "unknown element <%s> in <file>", v.Name.Local)
			}
		}
	}
}

func (r *reader) xliffBody(d *Document, original string, prefixes map[string]string) error {
	for {
		t, err := r.next()
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.EndElement:
			return nil
		case xml.StartElement:
			if v.Name.Local != "trans-unit" {
				return r.errf(ErrCodeUnsupported, "<%s> in <body> is not supported", v.Name.Local)
			}
			u, err := r.xliffUnit(v, prefixes)
			if err != nil {
				return err
			}
			u.File = original
			u.Context = original
			d.Units = append(d.Units, u)
		}
	}
}

func (r *reader) xliffUnit(se xml.StartElement, prefixes map[string]string) (Unit, error) {
	u := Unit{Line: r.line()}
	u.ID, _ = attrValue(se, "id")
	if u.ID == "" {
		return u, r.errf(ErrCodeUnsupported, "<trans-unit> without id")
	}
	u.Attrs = attrsOf(se, prefixes, "id")
	var hasSource bool
	for {
		t, err := r.next()
		if err != nil {
			return u, err
		}
		switch v := t.(type) {
		case xml.EndElement:
			if !hasSource {
				return u, r.errf(ErrCodeUnsupported, "<trans-unit> %q without <source>", u.ID)
			}
			return u, nil
		case xml.StartElement:
			switch v.Name.Local {
			case "source":
				if u.Source, err = r.inner(prefixes, xliffInline); err != nil {
					return u, err
				}
				hasSource = true
			case "target":
				u.TargetAttrs = attrsOf(v, prefixes, "state")
				u.State, _ = attrValue(v, "state")
				s, err := r.inner(prefixes, xliffInline)
				if err != nil {
					return u, err
				}
				u.HasTranslation = true
				u.Forms = []string{s}
			case "note":
				n := Note{Attrs: attrsOf(v, prefixes)}
				if n.Text, err = r.inner(prefixes, map[string]bool{}); err != nil {
					return u, err
				}
				n.Text = unescapeXML(n.Text)
				u.Notes = append(u.Notes, n)
				if u.ExtraComment == "" {
					u.ExtraComment = n.Text
				}
			default:
				return u, r.errf(ErrCodeUnsupported, "<%s> in <trans-unit> is not supported", v.Name.Local)
			}
		}
	}
}

// inner serializes the content of the current element canonically. allowed
// limits which child elements may appear; nil allows any (headers).
func (r *reader) inner(prefixes map[string]string, allowed map[string]bool) (string, error) {
	var b strings.Builder
	type open struct {
		name  string
		empty bool
		pos   int
	}
	var stack []open
	for {
		t, err := r.token()
		if err != nil {
			return "", err
		}
		switch v := t.(type) {
		case xml.CharData:
			if len(stack) > 0 {
				stack[len(stack)-1].empty = false
			}
			b.WriteString(escapeXMLText(string(v)))
		case xml.StartElement:
			if allowed != nil && !allowed[v.Name.Local] {
				return "", r.errf(ErrCodeUnsupported, "element <%s> is not allowed here", v.Name.Local)
			}
			if v.Name.Space != "" && v.Name.Space != nsXLIFF12 && prefixes[v.Name.Space] == "" {
				return "", r.errf(ErrCodeUnsupported, "element <%s> from namespace %q", v.Name.Local, v.Name.Space)
			}
			if len(stack) > 0 {
				stack[len(stack)-1].empty = false
			}
			name := v.Name.Local
			if p := prefixes[v.Name.Space]; p != "" && v.Name.Space != nsXLIFF12 {
				name = p + ":" + name
			}
			stack = append(stack, open{name: name, empty: true, pos: b.Len()})
			b.WriteString("<" + name)
			writeAttrs(&b, attrsOf(v, prefixes))
			b.WriteString(">")
		case xml.EndElement:
			if len(stack) == 0 {
				return b.String(), nil
			}
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if top.empty {
				s := b.String()
				b.Reset()
				b.WriteString(s[:len(s)-1] + "/>")
			} else {
				b.WriteString("</" + top.name + ">")
			}
		case xml.Comment:
		default:
			return "", r.errf(ErrCodeUnsupported, "unexpected token in element content")
		}
	}
}

func unescapeXML(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&#xD;", "\r", "&amp;", "&").Replace(s)
}

// WriteXLIFF writes XLIFF 1.2 with Xcode's two-space layout. Language is
// written as each file's target-language.
func WriteXLIFF(d *Document) ([]byte, error) {
	var b strings.Builder
	b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<xliff")
	attrs := d.RootAttrs
	if len(attrs) == 0 {
		attrs = []Attr{{Name: "xmlns", Value: nsXLIFF12}, {Name: "version", Value: "1.2"}}
	}
	writeAttrs(&b, attrs)
	b.WriteString(">\n")
	files := d.Files
	if len(files) == 0 {
		seen := map[string]bool{}
		for _, u := range d.Units {
			if !seen[u.File] {
				seen[u.File] = true
				files = append(files, FileMeta{Original: u.File, Attrs: []Attr{
					{Name: "original", Value: u.File}, {Name: "source-language", Value: d.SourceLanguage}, {Name: "datatype", Value: "plaintext"}}})
			}
		}
	}
	byFile := map[string][]*Unit{}
	for i := range d.Units {
		byFile[d.Units[i].File] = append(byFile[d.Units[i].File], &d.Units[i])
	}
	for _, f := range files {
		b.WriteString("  <file")
		for _, a := range f.Attrs {
			writeAttrs(&b, []Attr{a})
			if a.Name == "source-language" && d.Language != "" {
				writeAttrs(&b, []Attr{{Name: "target-language", Value: d.Language}})
			}
		}
		b.WriteString(">\n")
		if f.HasHeader {
			b.WriteString("    <header>" + f.HeaderXML + "</header>\n")
		}
		b.WriteString("    <body>\n")
		for _, u := range byFile[f.Original] {
			b.WriteString(`      <trans-unit id="` + escapeAttr(u.ID) + `"`)
			writeAttrs(&b, u.Attrs)
			b.WriteString(">\n        <source>" + u.Source + "</source>\n")
			if u.HasTranslation {
				b.WriteString("        <target")
				if u.State != "" {
					writeAttrs(&b, []Attr{{Name: "state", Value: u.State}})
				}
				writeAttrs(&b, u.TargetAttrs)
				b.WriteString(">")
				if len(u.Forms) > 0 {
					b.WriteString(u.Forms[0])
				}
				b.WriteString("</target>\n")
			}
			for _, n := range u.Notes {
				b.WriteString("        <note")
				writeAttrs(&b, n.Attrs)
				b.WriteString(">" + escapeXMLText(n.Text) + "</note>\n")
			}
			b.WriteString("      </trans-unit>\n")
		}
		b.WriteString("    </body>\n  </file>\n")
	}
	b.WriteString("</xliff>\n")
	return []byte(b.String()), nil
}
