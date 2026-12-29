package l10n

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Placeholder syntax depends on the file: Qt's QString::arg() markers in TS,
// printf/Foundation format specifiers in Xcode XLIFF.
const (
	PlaceholdersQt     = "qt"
	PlaceholdersPrintf = "printf"
)

type Placeholder struct {
	Token string `json:"token"`
	// Arg is the argument the placeholder consumes. Qt: the number in %1, 0
	// for %n. printf: the explicit position, or the implicit one counted
	// left to right.
	Arg int `json:"arg"`
	// Conv is the printf conversion ("@", "d", ...) or "n" / "" for Qt.
	Conv string `json:"conv,omitempty"`
	// Positional is true for %1$@ style specifiers; Qt markers are always
	// positional.
	Positional bool `json:"positional"`
	Localized  bool `json:"localized,omitempty"`
}

var (
	qtArg     = regexp.MustCompile(`%(L?)([1-9][0-9]?|n)`)
	printfArg = regexp.MustCompile(`%(?:%|#@[A-Za-z0-9_]+@|(?:([1-9][0-9]*)\$)?[-+ #0']*(?:[0-9]+|\*)?(?:\.(?:[0-9]+|\*))?(?:hh|h|ll|l|L|q|j|z|t)?([@dDiuUxXoOfFeEgGaAcCsSp]))`)
)

// DefaultPlaceholderStyle is what a format uses unless a project says
// otherwise.
func DefaultPlaceholderStyle(f Format) string {
	if f == FormatXLIFF {
		return PlaceholdersPrintf
	}
	return PlaceholdersQt
}

func Placeholders(style, s string) []Placeholder {
	var out []Placeholder
	switch style {
	case PlaceholdersPrintf:
		implicit := 0
		for _, loc := range printfArg.FindAllStringSubmatchIndex(s, -1) {
			m := make([]string, len(loc)/2)
			for i := range m {
				if loc[2*i] >= 0 {
					m[i] = s[loc[2*i]:loc[2*i+1]]
				}
			}
			tok := m[0]
			if tok == "%%" || isPercentage(s, loc[0], loc[1], m[1] != "", m[2]) {
				continue
			}
			p := Placeholder{Token: tok}
			if strings.HasPrefix(tok, "%#@") {
				p.Conv = "#@"
				p.Positional = true
				out = append(out, p)
				continue
			}
			p.Conv = m[2]
			switch p.Conv {
			case "D":
				p.Conv = "d"
			case "U":
				p.Conv = "u"
			case "i":
				p.Conv = "d"
			}
			if m[1] != "" {
				p.Arg, _ = strconv.Atoi(m[1])
				p.Positional = true
			} else {
				implicit++
				p.Arg = implicit
			}
			out = append(out, p)
		}
	default:
		for _, m := range qtArg.FindAllStringSubmatch(s, -1) {
			p := Placeholder{Token: m[0], Positional: true, Localized: m[1] == "L"}
			if m[2] == "n" {
				p.Conv = "n"
			} else {
				p.Arg, _ = strconv.Atoi(m[2])
			}
			out = append(out, p)
		}
	}
	return out
}

// isPercentage reports whether a printf match at s[start:end] is really a
// percent sign followed by a word. "50% off" reads as the specifier "% o" and
// German "50%iger" as "%i". Positional specifiers and %@ are never taken for
// text.
func isPercentage(s string, start, end int, positional bool, conv string) bool {
	if positional || conv == "@" || conv == "" {
		return false
	}
	before, size := utf8.DecodeLastRuneInString(s[:start])
	if unicode.IsSpace(before) { // French writes "50 %".
		before, _ = utf8.DecodeLastRuneInString(s[:start-size])
	}
	after, _ := utf8.DecodeRuneInString(s[end:])
	// Latin only: Chinese and Japanese write a word right after a specifier.
	number, word := unicode.IsDigit(before), unicode.Is(unicode.Latin, after)
	if strings.HasPrefix(s[start:end], "% ") {
		return number || word
	}
	return number && word
}

// PlaceholderKey identifies the argument a placeholder consumes, ignoring
// spelling that does not change it (%L1 vs %1, %1$@ vs %@ in first position).
func PlaceholderKey(p Placeholder) string {
	if p.Conv == "n" {
		return "%n"
	}
	if p.Conv == "#@" {
		return p.Token
	}
	if p.Conv == "" {
		return "%" + strconv.Itoa(p.Arg)
	}
	return "%" + strconv.Itoa(p.Arg) + "$" + p.Conv
}
