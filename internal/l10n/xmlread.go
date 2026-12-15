package l10n

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

const nsXML = "http://www.w3.org/XML/1998/namespace"

// reader wraps encoding/xml with the safety rules every format shares:
// strict parsing, no DTD beyond a bare DOCTYPE name, no custom entities, UTF-8
// only. encoding/xml never fetches external entities; rejecting the internal
// subset also rules out entity expansion.
type reader struct {
	dec     *xml.Decoder
	data    []byte
	doctype string
}

func newReader(data []byte, doctype string) (*reader, error) {
	if !utf8.Valid(data) {
		return nil, &ParseError{Code: ErrCodeEncoding, Message: "file is not valid UTF-8"}
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	dec.CharsetReader = func(label string, in io.Reader) (io.Reader, error) {
		if strings.EqualFold(label, "utf-8") || strings.EqualFold(label, "utf8") {
			return in, nil
		}
		return nil, fmt.Errorf("encoding %q not supported", label)
	}
	return &reader{dec: dec, data: data, doctype: doctype}, nil
}

func (r *reader) line() int {
	l, _ := r.dec.InputPos()
	return l
}

func (r *reader) errf(code, format string, args ...any) error {
	return &ParseError{Code: code, Line: r.line(), Message: fmt.Sprintf(format, args...)}
}

func (r *reader) token() (xml.Token, error) {
	t, err := r.dec.Token()
	if err != nil {
		if err == io.EOF {
			return nil, r.errf(ErrCodeSyntax, "unexpected end of file")
		}
		if pe, ok := err.(*ParseError); ok {
			return nil, pe
		}
		return nil, r.errf(ErrCodeSyntax, "%v", err)
	}
	if d, ok := t.(xml.Directive); ok {
		s := strings.TrimSpace(string(d))
		if s != "DOCTYPE "+r.doctype || r.doctype == "" {
			return nil, r.errf(ErrCodeDTD, "document type declarations are not accepted: <!%s>", truncate(s, 60))
		}
	}
	return t, nil
}

// root reads up to the root element and returns it with the raw prolog bytes
// (everything up to and including the root start tag).
func (r *reader) root(name string) (xml.StartElement, string, error) {
	for {
		t, err := r.token()
		if err != nil {
			return xml.StartElement{}, "", err
		}
		if se, ok := t.(xml.StartElement); ok {
			if se.Name.Local != name {
				return se, "", r.errf(ErrCodeUnsupported, "root element <%s>, expected <%s>", se.Name.Local, name)
			}
			return se, string(r.data[:r.dec.InputOffset()]), nil
		}
	}
}

// trailer returns the bytes after the root end tag, which must be whitespace.
func (r *reader) trailer() (string, error) {
	off := r.dec.InputOffset()
	rest := r.data[off:]
	if len(bytes.TrimSpace(rest)) != 0 {
		return "", r.errf(ErrCodeSyntax, "content after the root element")
	}
	return string(rest), nil
}

// skipSpace reads the next token that is not whitespace character data or a
// comment. XML comments between elements are not preserved.
func (r *reader) next() (xml.Token, error) {
	for {
		t, err := r.token()
		if err != nil {
			return nil, err
		}
		switch v := t.(type) {
		case xml.CharData:
			if len(bytes.TrimSpace(v)) == 0 {
				continue
			}
			return nil, r.errf(ErrCodeUnsupported, "unexpected text %q", truncate(string(v), 40))
		case xml.Comment, xml.ProcInst:
			continue
		}
		return t, nil
	}
}

func attrName(a xml.Name, prefixes map[string]string) string {
	switch {
	case a.Space == "":
		return a.Local
	case a.Space == "xmlns":
		return "xmlns:" + a.Local
	case a.Space == nsXML:
		return "xml:" + a.Local
	}
	if p, ok := prefixes[a.Space]; ok && p != "" {
		return p + ":" + a.Local
	}
	return a.Local
}

func attrsOf(se xml.StartElement, prefixes map[string]string, skip ...string) []Attr {
	var out []Attr
outer:
	for _, a := range se.Attr {
		n := attrName(a.Name, prefixes)
		for _, s := range skip {
			if s == n {
				continue outer
			}
		}
		out = append(out, Attr{Name: n, Value: a.Value})
	}
	return out
}

func attrValue(se xml.StartElement, local string) (string, bool) {
	for _, a := range se.Attr {
		if a.Name.Local == local && (a.Name.Space == "" || a.Name.Space == nsXML) {
			return a.Value, true
		}
	}
	return "", false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// escapeText escapes character data the way Qt's TS writer does.
func escapeTS(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
		case '"':
			b.WriteString("&quot;")
		case '&':
			b.WriteString("&amp;")
		case '>':
			b.WriteString("&gt;")
		case '<':
			b.WriteString("&lt;")
		case '\'':
			b.WriteString("&apos;")
		default:
			if (c < 0x20 && c != '\n' && c != '\r' && c != '\t') || (c >= 0x7f && c <= 0x9f) {
				fmt.Fprintf(&b, `<byte value="x%x"/>`, c)
			} else {
				b.WriteRune(c)
			}
		}
	}
	return b.String()
}

// escapeXMLText is minimal escaping for XLIFF character data.
func escapeXMLText(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '\r':
			b.WriteString("&#xD;")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

func escapeAttr(s string) string {
	var b strings.Builder
	for _, c := range s {
		switch c {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\n':
			b.WriteString("&#10;")
		case '\r':
			b.WriteString("&#13;")
		case '\t':
			b.WriteString("&#9;")
		default:
			b.WriteRune(c)
		}
	}
	return b.String()
}

func writeAttrs(b *strings.Builder, attrs []Attr) {
	for _, a := range attrs {
		b.WriteString(" ")
		b.WriteString(a.Name)
		b.WriteString(`="`)
		b.WriteString(escapeAttr(a.Value))
		b.WriteString(`"`)
	}
}
