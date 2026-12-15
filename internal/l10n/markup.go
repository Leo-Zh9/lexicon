package l10n

import (
	"encoding/xml"
	"regexp"
	"strings"
)

// Rich text tags inside TS strings (Qt renders these as HTML).
var htmlTag = regexp.MustCompile(`<(/?)([A-Za-z][A-Za-z0-9]*)\b[^<>]*?(/?)>`)

var htmlVoid = map[string]bool{"br": true, "img": true, "hr": true, "input": true, "meta": true, "link": true, "col": true, "wbr": true}

// Only names Qt's rich text engine knows count as tags, so "<empty URL>" or
// "<username>" in a message stay text.
var htmlNames = map[string]bool{}

func init() {
	for _, n := range strings.Fields("a address b big blockquote body br center cite code dd dfn div dl dt em font h1 h2 h3 h4 h5 h6 head hr html i img kbd li meta nobr ol p pre qt s samp small span strong style sub sup table tbody td tfoot th thead title tr tt u ul var col colgroup caption wbr input link") {
		htmlNames[n] = true
	}
}

type Tag struct {
	Name    string
	Closing bool
	Self    bool
}

func HTMLTags(s string) []Tag {
	var out []Tag
	for _, m := range htmlTag.FindAllStringSubmatch(s, -1) {
		if !htmlNames[strings.ToLower(m[2])] {
			continue
		}
		out = append(out, Tag{Name: strings.ToLower(m[2]), Closing: m[1] == "/", Self: m[3] == "/" || htmlVoid[strings.ToLower(m[2])]})
	}
	return out
}

// optionalEnd are elements whose end tag HTML lets you omit.
var optionalEnd = map[string]bool{"p": true, "li": true, "html": true, "head": true, "body": true, "dt": true, "dd": true,
	"tr": true, "td": true, "th": true, "thead": true, "tbody": true, "tfoot": true, "colgroup": true, "caption": false}

// HTMLBalanced reports whether every non-void tag is closed in order. End
// tags HTML allows to omit (</p>, </li>, </body>, ...) may be missing.
func HTMLBalanced(tags []Tag) bool {
	var stack []string
	for _, t := range tags {
		if t.Self {
			continue
		}
		if !t.Closing {
			stack = append(stack, t.Name)
			continue
		}
		for len(stack) > 0 && stack[len(stack)-1] != t.Name && optionalEnd[stack[len(stack)-1]] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 || stack[len(stack)-1] != t.Name {
			return false
		}
		stack = stack[:len(stack)-1]
	}
	for _, n := range stack {
		if !optionalEnd[n] {
			return false
		}
	}
	return true
}

// InlineElement is an XLIFF inline element inside source or target content.
type InlineElement struct {
	Name string
	ID   string
}

// ParseInline checks XLIFF inline markup for well-formedness and returns its
// inline elements in document order.
func ParseInline(markup string) ([]InlineElement, error) {
	dec := xml.NewDecoder(strings.NewReader("<r>" + markup + "</r>"))
	dec.Strict = true
	var out []InlineElement
	depth := 0
	for {
		t, err := dec.Token()
		if err != nil {
			if depth == 0 && err.Error() == "EOF" {
				return out, nil
			}
			return out, err
		}
		switch v := t.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				continue
			}
			if !xliffInline[v.Name.Local] {
				return out, &ParseError{Code: ErrCodeUnsupported, Message: "element <" + v.Name.Local + "> is not an XLIFF inline element"}
			}
			id, _ := attrValue(v, "id")
			out = append(out, InlineElement{Name: v.Name.Local, ID: id})
		case xml.EndElement:
			depth--
		}
	}
}

// HasInline reports whether XLIFF content carries inline elements.
func HasInline(markup string) bool { return strings.Contains(markup, "<") }

// DisplayText turns stored content into what a reviewer or model sees. TS
// content is already text. XLIFF content without inline elements is
// unescaped; content with inline elements stays markup.
func DisplayText(f Format, content string) string {
	if f == FormatXLIFF && !HasInline(content) {
		return unescapeXML(content)
	}
	return content
}

// ContentFromDisplay is the inverse of DisplayText for a translation, using
// the source to decide whether markup is expected.
func ContentFromDisplay(f Format, source, text string) string {
	if f == FormatXLIFF && !HasInline(source) {
		return escapeXMLText(text)
	}
	return text
}
