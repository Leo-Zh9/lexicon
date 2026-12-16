package l10n

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// TS styles. lupdate writes numerus forms on their own lines; Transifex
// writes them inline and drops the final newline.
const (
	StyleQt      = "qt"
	StyleCompact = "compact"
)

// ParseTS reads a Qt Linguist TS file (format 2.1).
func ParseTS(data []byte) (*Document, error) {
	r, err := newReader(data, "TS")
	if err != nil {
		return nil, err
	}
	root, prolog, err := r.root("TS")
	if err != nil {
		return nil, err
	}
	d := &Document{Format: FormatTS, Prolog: prolog, Style: StyleQt}
	if strings.Contains(string(data), "<translation><numerusform>") || strings.Contains(string(data), "<translation type=\"unfinished\"><numerusform>") ||
		strings.Contains(string(data), "<translation type=\"unfinished\"/>") {
		d.Style = StyleCompact
	}
	for _, a := range root.Attr {
		switch a.Name.Local {
		case "version":
			d.Version = a.Value
		case "language":
			d.Language = a.Value
		case "sourcelanguage":
			d.SourceLanguage = a.Value
		default:
			return nil, r.errf(ErrCodeUnsupported, "unknown <TS> attribute %q", a.Name.Local)
		}
	}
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
			switch v.Name.Local {
			case "context":
				if err := r.tsContext(d); err != nil {
					return nil, err
				}
			case "dependencies":
				if err := r.tsDependencies(d); err != nil {
					return nil, err
				}
			default:
				return nil, r.errf(ErrCodeUnsupported, "unknown element <%s> in <TS>", v.Name.Local)
			}
		}
	}
}

func (r *reader) tsDependencies(d *Document) error {
	for {
		t, err := r.next()
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.EndElement:
			return nil
		case xml.StartElement:
			if v.Name.Local != "dependency" {
				return r.errf(ErrCodeUnsupported, "unknown element <%s> in <dependencies>", v.Name.Local)
			}
			c, _ := attrValue(v, "catalog")
			d.Dependencies = append(d.Dependencies, c)
			if err := r.dec.Skip(); err != nil {
				return r.errf(ErrCodeSyntax, "%v", err)
			}
		}
	}
}

func (r *reader) tsContext(d *Document) error {
	var name string
	var named bool
	var msgs []Unit
	for {
		t, err := r.next()
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.EndElement:
			if !named {
				return r.errf(ErrCodeUnsupported, "<context> without <name>")
			}
			for i := range msgs {
				msgs[i].Context = name
			}
			d.Units = append(d.Units, msgs...)
			return nil
		case xml.StartElement:
			switch v.Name.Local {
			case "name":
				if name, err = r.tsText(); err != nil {
					return err
				}
				named = true
			case "comment":
				c, err := r.tsText()
				if err != nil {
					return err
				}
				if d.ContextComment == nil {
					d.ContextComment = map[string]string{}
				}
				d.ContextComment[name] = c
			case "message":
				u, err := r.tsMessage(v)
				if err != nil {
					return err
				}
				msgs = append(msgs, u)
			default:
				return r.errf(ErrCodeUnsupported, "unknown element <%s> in <context>", v.Name.Local)
			}
		}
	}
}

func (r *reader) tsMessage(se xml.StartElement) (Unit, error) {
	u := Unit{Line: r.line()}
	for _, a := range se.Attr {
		switch a.Name.Local {
		case "id":
			u.ID = a.Value
		case "numerus":
			u.Numerus = a.Value == "yes"
		default:
			u.Attrs = append(u.Attrs, Attr{Name: a.Name.Local, Value: a.Value})
		}
	}
	var hasSource bool
	for {
		t, err := r.next()
		if err != nil {
			return u, err
		}
		switch v := t.(type) {
		case xml.EndElement:
			if !hasSource {
				return u, r.errf(ErrCodeUnsupported, "<message> without <source>")
			}
			return u, nil
		case xml.StartElement:
			var s string
			switch name := v.Name.Local; {
			case name == "location":
				var loc Location
				for _, a := range v.Attr {
					switch a.Name.Local {
					case "filename":
						loc.File = a.Value
					case "line":
						loc.Line = a.Value
					default:
						return u, r.errf(ErrCodeUnsupported, "unknown <location> attribute %q", a.Name.Local)
					}
				}
				u.Locations = append(u.Locations, loc)
				if err := r.dec.Skip(); err != nil {
					return u, r.errf(ErrCodeSyntax, "%v", err)
				}
			case name == "source":
				if u.Source, err = r.tsText(); err != nil {
					return u, err
				}
				hasSource = true
			case name == "oldsource":
				u.OldSource, err = r.tsText()
			case name == "comment":
				u.Comment, err = r.tsText()
			case name == "oldcomment":
				u.OldComment, err = r.tsText()
			case name == "extracomment":
				u.ExtraComment, err = r.tsText()
			case name == "translatorcomment":
				u.TranslatorComment, err = r.tsText()
			case name == "translation":
				err = r.tsTranslation(v, &u)
			case name == "userdata" || strings.HasPrefix(name, "extra-"):
				s, err = r.tsText()
				u.Extras = append(u.Extras, Extra{Name: name, Value: s})
			default:
				return u, r.errf(ErrCodeUnsupported, "unknown element <%s> in <message>", name)
			}
			if err != nil {
				return u, err
			}
		}
	}
}

func (r *reader) tsTranslation(se xml.StartElement, u *Unit) error {
	for _, a := range se.Attr {
		switch a.Name.Local {
		case "type":
			switch a.Value {
			case "unfinished", "obsolete", "vanished", "finished":
				if a.Value != "finished" {
					u.State = a.Value
				}
			default:
				return r.errf(ErrCodeUnsupported, "unknown translation type %q", a.Value)
			}
		case "variants":
			if a.Value == "yes" {
				return r.errf(ErrCodeUnsupported, "length variants are not supported")
			}
		default:
			return r.errf(ErrCodeUnsupported, "unknown <translation> attribute %q", a.Name.Local)
		}
	}
	u.HasTranslation = true
	if !u.Numerus {
		s, err := r.tsText()
		if err != nil {
			return err
		}
		u.Forms = []string{s}
		return nil
	}
	u.Forms = []string{}
	for {
		t, err := r.token()
		if err != nil {
			return err
		}
		switch v := t.(type) {
		case xml.CharData:
			if strings.TrimSpace(string(v)) != "" {
				return r.errf(ErrCodeUnsupported, "text outside <numerusform> in a plural translation")
			}
		case xml.EndElement:
			return nil
		case xml.StartElement:
			if v.Name.Local != "numerusform" {
				return r.errf(ErrCodeUnsupported, "unknown element <%s> in plural <translation>", v.Name.Local)
			}
			if val, ok := attrValue(v, "variants"); ok && val == "yes" {
				return r.errf(ErrCodeUnsupported, "length variants are not supported")
			}
			s, err := r.tsText()
			if err != nil {
				return err
			}
			u.Forms = append(u.Forms, s)
		}
	}
}

// tsText reads character data up to the end of the current element.
// <byte value="..."/> encodes characters XML 1.0 cannot carry.
func (r *reader) tsText() (string, error) {
	var b strings.Builder
	for {
		t, err := r.token()
		if err != nil {
			return "", err
		}
		switch v := t.(type) {
		case xml.CharData:
			b.Write(v)
		case xml.EndElement:
			return b.String(), nil
		case xml.StartElement:
			if v.Name.Local != "byte" {
				if v.Name.Local == "lengthvariant" {
					return "", r.errf(ErrCodeUnsupported, "length variants are not supported")
				}
				return "", r.errf(ErrCodeUnsupported, "unknown element <%s> in text", v.Name.Local)
			}
			val, _ := attrValue(v, "value")
			var n int64
			if strings.HasPrefix(val, "x") {
				n, err = strconv.ParseInt(val[1:], 16, 32)
			} else {
				n, err = strconv.ParseInt(val, 10, 32)
			}
			if err != nil {
				return "", r.errf(ErrCodeSyntax, "bad <byte> value %q", val)
			}
			b.WriteRune(rune(n))
			if err := r.dec.Skip(); err != nil {
				return "", r.errf(ErrCodeSyntax, "%v", err)
			}
		case xml.Comment:
		default:
			return "", r.errf(ErrCodeUnsupported, "unexpected token in text")
		}
	}
}

// WriteTS writes TS in lupdate's layout, or Transifex's compact layout when
// the document came from one. The prolog of the parsed file is reused when
// present so the XML declaration and DOCTYPE stay as they were.
func WriteTS(d *Document) ([]byte, error) {
	var b strings.Builder
	if d.Prolog != "" {
		b.WriteString(d.Prolog)
	} else {
		b.WriteString("<?xml version=\"1.0\" encoding=\"utf-8\"?>\n<!DOCTYPE TS>\n<TS version=\"")
		v := d.Version
		if v == "" {
			v = "2.1"
		}
		b.WriteString(v)
		b.WriteString(`"`)
		if d.Language != "" {
			b.WriteString(` language="` + escapeAttr(d.Language) + `"`)
		}
		if d.SourceLanguage != "" {
			b.WriteString(` sourcelanguage="` + escapeAttr(d.SourceLanguage) + `"`)
		}
		b.WriteString(">")
	}
	b.WriteString("\n")
	if len(d.Dependencies) > 0 {
		b.WriteString("<dependencies>\n")
		for _, c := range d.Dependencies {
			b.WriteString(`<dependency catalog="` + escapeAttr(c) + "\"/>\n")
		}
		b.WriteString("</dependencies>\n")
	}
	for i := 0; i < len(d.Units); {
		ctx := d.Units[i].Context
		b.WriteString("<context>\n    <name>" + escapeTS(ctx) + "</name>\n")
		if c, ok := d.ContextComment[ctx]; ok {
			b.WriteString("    <comment>" + escapeTS(c) + "</comment>\n")
		}
		for ; i < len(d.Units) && d.Units[i].Context == ctx; i++ {
			writeTSMessage(&b, &d.Units[i], d.Style)
		}
		b.WriteString("</context>\n")
	}
	b.WriteString("</TS>")
	if d.Prolog != "" {
		b.WriteString(d.Trailer)
	} else {
		b.WriteString("\n")
	}
	return []byte(b.String()), nil
}

func writeTSMessage(b *strings.Builder, u *Unit, style string) {
	b.WriteString("    <message")
	if u.ID != "" {
		b.WriteString(` id="` + escapeAttr(u.ID) + `"`)
	}
	if u.Numerus {
		b.WriteString(` numerus="yes"`)
	}
	writeAttrs(b, u.Attrs)
	b.WriteString(">\n")
	for _, l := range u.Locations {
		b.WriteString("        <location")
		if l.File != "" {
			b.WriteString(` filename="` + escapeAttr(l.File) + `"`)
		}
		if l.Line != "" {
			b.WriteString(` line="` + escapeAttr(l.Line) + `"`)
		}
		b.WriteString("/>\n")
	}
	el := func(name, v string) {
		if v != "" {
			b.WriteString("        <" + name + ">" + escapeTS(v) + "</" + name + ">\n")
		}
	}
	b.WriteString("        <source>" + escapeTS(u.Source) + "</source>\n")
	el("oldsource", u.OldSource)
	el("comment", u.Comment)
	el("oldcomment", u.OldComment)
	el("extracomment", u.ExtraComment)
	el("translatorcomment", u.TranslatorComment)
	if u.HasTranslation {
		b.WriteString("        <translation")
		if u.State != "" {
			b.WriteString(` type="` + u.State + `"`)
		}
		// Transifex writes an empty translation as a self-closing element.
		if style == StyleCompact && !u.Numerus && (len(u.Forms) == 0 || u.Forms[0] == "") {
			b.WriteString("/>\n")
			goto extras
		}
		b.WriteString(">")
		if !u.Numerus {
			if len(u.Forms) > 0 {
				b.WriteString(escapeTS(u.Forms[0]))
			}
		} else if style == StyleCompact {
			for _, f := range u.Forms {
				b.WriteString("<numerusform>" + escapeTS(f) + "</numerusform>")
			}
		} else {
			for _, f := range u.Forms {
				b.WriteString("\n            <numerusform>" + escapeTS(f) + "</numerusform>")
			}
			if len(u.Forms) > 0 {
				b.WriteString("\n        ")
			}
		}
		b.WriteString("</translation>\n")
	}
extras:
	for _, e := range u.Extras {
		b.WriteString("        <" + e.Name + ">" + escapeTS(e.Value) + "</" + e.Name + ">\n")
	}
	b.WriteString("    </message>\n")
}
