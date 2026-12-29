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

// Placeholders returns the placeholders in a source text.
func Placeholders(style, s string) []Placeholder {
	out, _ := SourcePlaceholders(style, s)
	return out
}

// SourcePlaceholders returns the placeholders in a source text and the printf
// matches taken for a percent sign and a word, such as "% o" in "50% off".
func SourcePlaceholders(style, s string) (out []Placeholder, percents []string) {
	return parsePlaceholders(style, s, nil)
}

// TranslationPlaceholders does the same for a translation of a source with
// the placeholders src. Here a percent sign can also carry a suffix, as in
// German "50%iger" and Estonian "50%line", unless the source has that specifier.
func TranslationPlaceholders(style, s string, src []Placeholder) (out []Placeholder, percents []string) {
	suffixes := map[string]bool{"%i": true, "%li": true}
	for _, p := range src {
		delete(suffixes, p.Token)
	}
	return parsePlaceholders(style, s, suffixes)
}

func parsePlaceholders(style, s string, suffixes map[string]bool) (out []Placeholder, percents []string) {
	if style != PlaceholdersPrintf {
		for _, m := range qtArg.FindAllStringSubmatch(s, -1) {
			p := Placeholder{Token: m[0], Positional: true, Localized: m[1] == "L"}
			if m[2] == "n" {
				p.Conv = "n"
			} else {
				p.Arg, _ = strconv.Atoi(m[2])
			}
			out = append(out, p)
		}
		return out, nil
	}
	implicit := 0
	for _, loc := range printfArg.FindAllStringSubmatchIndex(s, -1) {
		tok := s[loc[0]:loc[1]]
		if tok == "%%" {
			continue
		}
		if isPercentage(s, loc[0], loc[1], suffixes) {
			percents = append(percents, tok)
			continue
		}
		p := Placeholder{Token: tok}
		if strings.HasPrefix(tok, "%#@") {
			p.Conv = "#@"
			p.Positional = true
			out = append(out, p)
			continue
		}
		p.Conv = s[loc[4]:loc[5]]
		switch p.Conv {
		case "D", "i":
			p.Conv = "d"
		case "U":
			p.Conv = "u"
		}
		if loc[2] >= 0 {
			p.Arg, _ = strconv.Atoi(s[loc[2]:loc[3]])
			p.Positional = true
		} else {
			implicit++
			p.Arg = implicit
		}
		out = append(out, p)
	}
	return out, percents
}

// spacedWord is a match such as "% o" that has nothing but letters after the
// space, so it can be the start of a word.
var spacedWord = regexp.MustCompile(`^% +[a-zA-Z]+$`)

// isPercentage reports whether the printf match at s[start:end] reads as a
// percent sign and a word: there is a space after the sign ("50% off", "the %
// of files") or the match is one of suffixes. Any other specifier between a
// digit and a letter ("x2%dpx") is a placeholder.
func isPercentage(s string, start, end int, suffixes map[string]bool) bool {
	tok := s[start:end]
	if strings.HasSuffix(tok, "@") {
		return false
	}
	before, size := utf8.DecodeLastRuneInString(s[:start])
	if unicode.IsSpace(before) { // French writes "50 %".
		before, _ = utf8.DecodeLastRuneInString(s[:start-size])
	}
	after, _ := utf8.DecodeRuneInString(s[end:])
	// Latin only: Chinese and Japanese write a word right after a specifier.
	number, word := unicode.IsDigit(before), unicode.Is(unicode.Latin, after)
	if strings.HasPrefix(tok, "% ") {
		return number || word && spacedWord.MatchString(tok)
	}
	return number && word && suffixes[tok]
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
