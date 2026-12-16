// Package l10n reads and writes localization files (Qt Linguist TS, XLIFF 1.2)
// into one unit model, and holds the format rules the validator needs.
package l10n

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

type Format string

const (
	FormatTS    Format = "ts"
	FormatXLIFF Format = "xliff"
)

// MaxFileBytes caps a single localization file. The largest real file in the
// evaluation datasets is under 1 MB.
const MaxFileBytes = 16 << 20

type Attr struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type Location struct {
	File string `json:"file,omitempty"`
	Line string `json:"line,omitempty"`
}

// Note is an XLIFF <note>, kept with its attributes.
type Note struct {
	Attrs []Attr `json:"attrs,omitempty"`
	Text  string `json:"text"`
}

// Extra is a TS <userdata> or <extra-*> element.
type Extra struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Unit is one translatable message.
//
// Source and Forms hold format-native content: plain text for TS, canonical
// inner XML for XLIFF (text escaped, inline elements kept).
type Unit struct {
	File              string     `json:"file,omitempty"`
	Context           string     `json:"context"`
	ID                string     `json:"id,omitempty"`
	Source            string     `json:"source"`
	OldSource         string     `json:"old_source,omitempty"`
	Comment           string     `json:"comment,omitempty"`
	OldComment        string     `json:"old_comment,omitempty"`
	ExtraComment      string     `json:"extra_comment,omitempty"`
	TranslatorComment string     `json:"translator_comment,omitempty"`
	Notes             []Note     `json:"notes,omitempty"`
	Locations         []Location `json:"locations,omitempty"`
	Numerus           bool       `json:"numerus,omitempty"`
	HasTranslation    bool       `json:"has_translation,omitempty"`
	Forms             []string   `json:"forms,omitempty"`
	State             string     `json:"state,omitempty"`
	Attrs             []Attr     `json:"attrs,omitempty"`
	TargetAttrs       []Attr     `json:"target_attrs,omitempty"`
	Extras            []Extra    `json:"extras,omitempty"`
	// Line is where the unit starts in the file it was read from, for
	// reports. It is not part of the unit's content.
	Line int `json:"line,omitempty"`
}

// Obsolete reports TS messages that lupdate kept only for history.
func (u *Unit) Obsolete() bool { return u.State == "obsolete" || u.State == "vanished" }

// Key is the stable identity of a unit inside one resource. TS messages
// without an id are identified the way Qt identifies them: context, source
// and disambiguation comment. XLIFF units by file and id.
func (u *Unit) Key() string {
	if u.ID != "" {
		return u.File + "\x1f" + u.Context + "\x1fid\x1f" + u.ID
	}
	return u.File + "\x1f" + u.Context + "\x1fsrc\x1f" + u.Source + "\x1f" + u.Comment
}

// ContentHash covers what a translator translates. Comments and locations
// are metadata: a changed comment does not invalidate a translation.
func (u *Unit) ContentHash() string {
	h := sha256.New()
	fmt.Fprintf(h, "%t\x1f%s", u.Numerus, u.Source)
	return hex.EncodeToString(h.Sum(nil))
}

// FileMeta is an XLIFF <file> element without its body.
type FileMeta struct {
	Original  string `json:"original"`
	Attrs     []Attr `json:"attrs"`
	HeaderXML string `json:"header_xml,omitempty"`
	HasHeader bool   `json:"has_header,omitempty"`
}

type Document struct {
	Format         Format            `json:"format"`
	Version        string            `json:"version,omitempty"`
	Language       string            `json:"language,omitempty"`
	SourceLanguage string            `json:"source_language,omitempty"`
	Prolog         string            `json:"prolog,omitempty"`
	Trailer        string            `json:"trailer,omitempty"`
	Style          string            `json:"style,omitempty"`
	RootAttrs      []Attr            `json:"root_attrs,omitempty"`
	Files          []FileMeta        `json:"files,omitempty"`
	Dependencies   []string          `json:"dependencies,omitempty"`
	ContextComment map[string]string `json:"context_comment,omitempty"`
	Units          []Unit            `json:"units"`
}

// ParseError is a structured parse failure.
type ParseError struct {
	Code    string `json:"code"`
	Line    int    `json:"line,omitempty"`
	Message string `json:"message"`
}

func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s at line %d: %s", e.Code, e.Line, e.Message)
	}
	return e.Code + ": " + e.Message
}

const (
	ErrCodeSyntax      = "xml_syntax"
	ErrCodeUnsupported = "unsupported_structure"
	ErrCodeDTD         = "dtd_rejected"
	ErrCodeTooLarge    = "too_large"
	ErrCodeDuplicate   = "duplicate_unit"
	ErrCodeEncoding    = "invalid_encoding"
)

var ErrUnknownFormat = errors.New("unknown localization format")

// Parse detects the format from the root element.
func Parse(data []byte) (*Document, error) {
	if len(data) > MaxFileBytes {
		return nil, &ParseError{Code: ErrCodeTooLarge, Message: fmt.Sprintf("%d bytes exceeds limit of %d", len(data), MaxFileBytes)}
	}
	head := string(data)
	if len(head) > 4096 {
		head = head[:4096]
	}
	switch {
	case strings.Contains(head, "<TS"):
		return ParseTS(data)
	case strings.Contains(head, "<xliff"):
		return ParseXLIFF(data)
	}
	return nil, ErrUnknownFormat
}

// Write serializes a document in its own format.
func Write(d *Document) ([]byte, error) {
	switch d.Format {
	case FormatTS:
		return WriteTS(d)
	case FormatXLIFF:
		return WriteXLIFF(d)
	}
	return nil, ErrUnknownFormat
}

func checkDuplicates(units []Unit) error {
	seen := make(map[string]int, len(units))
	for i := range units {
		if units[i].Obsolete() {
			continue
		}
		k := units[i].Key()
		if j, ok := seen[k]; ok {
			return &ParseError{Code: ErrCodeDuplicate, Message: fmt.Sprintf("units %d and %d share context %q and key", j, i, units[i].Context)}
		}
		seen[k] = i
	}
	return nil
}
