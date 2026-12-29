// Package validate checks translations deterministically. It enforces
// structure and explicit constraints; it cannot judge whether a translation
// is linguistically right.
package validate

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Leo-Zh9/lexicon/internal/l10n"
)

type Severity string

const (
	Error   Severity = "error"   // blocks approval and export
	Warning Severity = "warning" // shown, does not block
	Review  Severity = "review"  // needs a human decision
)

// Rules. Each issue names one.
const (
	RuleMissing          = "missing_translation"
	RuleEmptyForm        = "empty_form"
	RulePlaceholderMiss  = "placeholder_missing"
	RulePlaceholderExtra = "placeholder_extra"
	RulePlaceholderCount = "placeholder_count"
	RulePlaceholderType  = "placeholder_type"
	RulePluralCountRef   = "plural_count_missing"
	RulePluralForms      = "plural_forms"
	RulePluralExtra      = "plural_forms_extra"
	RuleXMLInvalid       = "xml_invalid"
	RuleInlineTags       = "inline_tags"
	RuleMarkupBroken     = "markup_unbalanced"
	RuleMarkupDiffers    = "markup_differs"
	RuleLocale           = "locale_invalid"
	RuleGlossary         = "glossary_term"
	RuleLength           = "length"
	RuleWhitespace       = "whitespace"
	RuleNewlines         = "newlines"
	RuleUnapproved       = "unapproved"
	RuleStale            = "stale"
)

type Issue struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Form     int      `json:"form"`
	Message  string   `json:"message"`
}

type GlossaryTerm struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// Input is one translation to check.
type Input struct {
	Format       l10n.Format
	Placeholders string // l10n.PlaceholdersQt or PlaceholdersPrintf
	Locale       string
	Source       string
	Numerus      bool
	Forms        []string
	Glossary     []GlossaryTerm
	// MaxLengthRatio warns when a form is longer than this multiple of the
	// source (plus a small allowance for short strings). 0 disables it.
	MaxLengthRatio float64
}

var localeRe = regexp.MustCompile(`^[a-z]{2,3}([_-][A-Za-z0-9]{2,8})*(@[A-Za-z]+)?$`)

func ValidLocale(l string) bool { return localeRe.MatchString(l) }

// Check returns every issue found, errors first.
func Check(in Input) []Issue {
	var out []Issue
	add := func(rule string, sev Severity, form int, format string, args ...any) {
		out = append(out, Issue{Rule: rule, Severity: sev, Form: form, Message: fmt.Sprintf(format, args...)})
	}
	if !ValidLocale(in.Locale) {
		add(RuleLocale, Error, -1, "locale %q is not a valid locale tag", in.Locale)
	}
	if len(in.Forms) == 0 {
		add(RuleMissing, Error, -1, "no translation")
		return out
	}
	rule, _ := l10n.PluralRuleFor(in.Locale)
	if in.Numerus {
		switch {
		case len(in.Forms) < rule.N():
			add(RulePluralForms, Error, -1, "%s needs %d plural forms (%s), got %d", in.Locale, rule.N(), strings.Join(rule.Forms, ", "), len(in.Forms))
		case len(in.Forms) > rule.N():
			// Usually CLDR categories from a translation platform. Qt picks
			// forms by position and ignores the rest, so whether the result
			// is right depends on which category sits in each position.
			add(RulePluralExtra, Review, -1, "%s uses %d plural forms (%s), got %d; Qt ignores forms after the %s one, check that each position holds the right form",
				in.Locale, rule.N(), strings.Join(rule.Forms, ", "), len(in.Forms), ordinal(rule.N()))
		}
	} else if len(in.Forms) != 1 {
		add(RulePluralForms, Error, -1, "message is not plural but has %d forms", len(in.Forms))
	}
	style := in.Placeholders
	if style == "" {
		style = l10n.DefaultPlaceholderStyle(in.Format)
	}
	src, percents := l10n.SourcePlaceholders(style, in.Source)
	// A source that a formatter reads and that has no bare percent sign.
	escaped := len(percents) == 0 && (len(src) > 0 || strings.Contains(in.Source, "%%"))
	srcTags := sourceMarkup(in)
	for i, f := range in.Forms {
		if strings.TrimSpace(f) == "" {
			// An empty source (a placeholder message some tools emit) may
			// have an empty translation.
			if strings.TrimSpace(in.Source) != "" {
				add(RuleEmptyForm, Error, i, "form %d is empty", i)
			}
			continue
		}
		countOptional := in.Numerus && i < len(rule.CountOptional) && rule.CountOptional[i]
		checkPlaceholders(style, src, in.Source, f, i, escaped, countOptional, in.Numerus, add)
		checkMarkup(in, srcTags, f, i, add)
		checkText(in, f, i, add)
	}
	for _, g := range in.Glossary {
		if !containsTerm(in.Source, g.Source) {
			continue
		}
		for i, f := range in.Forms {
			if !strings.Contains(strings.ToLower(f), strings.ToLower(g.Target)) {
				add(RuleGlossary, Review, i, "source uses %q; glossary requires %q", g.Source, g.Target)
			}
		}
	}
	sort.SliceStable(out, func(a, b int) bool { return rank(out[a].Severity) < rank(out[b].Severity) })
	return out
}

func ordinal(n int) string {
	switch n {
	case 1:
		return "first"
	case 2:
		return "second"
	case 3:
		return "third"
	}
	return fmt.Sprintf("%dth", n)
}

func rank(s Severity) int {
	switch s {
	case Error:
		return 0
	case Review:
		return 1
	}
	return 2
}

type addFn func(rule string, sev Severity, form int, format string, args ...any)

// lookalike matches markers that read like a placeholder but are not
// substituted: the Arabic percent sign, a full-width percent, digit before
// the percent (right-to-left typing), or a dollar sign.
var lookalike = regexp.MustCompile(`[٪﹪％]L?[0-9]+|[0-9]+[%٪]|\$[0-9]+|% [0-9]+`)

var percentNumber = regexp.MustCompile(`%(L?[0-9]+)`)

// percentNumbers maps each Qt-looking token in text ("%10") to the whole
// number written after the sign ("100" in "%100").
func percentNumbers(text string) map[string]string {
	out := map[string]string{}
	for _, m := range percentNumber.FindAllStringSubmatch(text, -1) {
		num := strings.TrimPrefix(m[1], "L")
		for _, p := range l10n.Placeholders(l10n.PlaceholdersQt, m[0]) {
			out[p.Token] = num
		}
	}
	return out
}

// percentLiteral reports whether the source writes number as a percentage.
func percentLiteral(source, number string) bool {
	// Also a range: "80/90%" is written "%80/90" in Turkish.
	return regexp.MustCompile(`(^|[^%0-9])` + number + `( ?%|[/–-][0-9]+ ?%)`).MatchString(source)
}

func checkPlaceholders(style string, src []l10n.Placeholder, source, text string, form int, escaped, countOptional, numerus bool, add addFn) {
	dst, percents := l10n.TranslationPlaceholders(style, text, src)
	if escaped {
		// "100% fertig" for "100%% done" makes the formatter read "% f".
		for _, p := range percents {
			add(RulePlaceholderExtra, Error, form, "%q is read as a placeholder; write %%%% for a percent sign", p)
		}
	}
	// Some languages write the percent sign before the number ("%10" for
	// "10%" in Turkish). A %N whose number the source writes as a literal
	// percentage, and that is not a source argument, is that.
	srcArgs := map[int]bool{}
	for _, p := range src {
		srcArgs[p.Arg] = true
	}
	kept := dst[:0:0]
	literal := percentNumbers(text)
	for _, p := range dst {
		if style == l10n.PlaceholdersQt && p.Conv == "" && !srcArgs[p.Arg] && literal[p.Token] != "" && percentLiteral(source, literal[p.Token]) {
			continue
		}
		kept = append(kept, p)
	}
	dst = kept
	looks := lookalikes(src, source, text)
	count := func(ps []l10n.Placeholder) (map[string]int, map[int]string) {
		m := map[string]int{}
		conv := map[int]string{}
		for _, p := range ps {
			m[l10n.PlaceholderKey(p)]++
			if p.Conv != "" && p.Conv != "n" {
				conv[p.Arg] = p.Conv
			}
		}
		return m, conv
	}
	sm, sconv := count(src)
	dm, dconv := count(dst)
	if style == l10n.PlaceholdersPrintf {
		// A conversion change on the same argument is its own error, not a
		// missing plus an extra placeholder.
		for arg, c := range dconv {
			sc, ok := sconv[arg]
			if !ok || sc == c {
				continue
			}
			from, to := fmt.Sprintf("%%%d$%s", arg, c), fmt.Sprintf("%%%d$%s", arg, sc)
			if compatible(sc, c) {
				// Another spelling of the same argument: count it as the source's.
				dm[to] += dm[from]
			} else {
				add(RulePlaceholderType, Error, form, "argument %d is %%%s in the source but %%%s here", arg, sc, c)
				delete(sm, to)
			}
			delete(dm, from)
		}
	}
	keys := make([]string, 0, len(sm))
	for k := range sm {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		n := sm[k]
		switch d := dm[k]; {
		case d == 0 && k == "%n" && countOptional:
		case d == 0 && k == "%n" && numerus:
			// The form covers more than one number, so without %n the
			// reader cannot tell which; Qt Linguist reports this too.
			add(RulePluralCountRef, Error, form, "plural form %d covers more than one number but does not show the count (%%n)", form)
		case d == 0 && countOptional && len(looks) == 0:
			// A form that covers one number ("once", "twice") may spell
			// the count out; the missing argument may be that count.
			add(RulePluralCountRef, Warning, form, "placeholder %s is missing in a plural form that covers one number", display(src, k))
		case d == 0 && len(looks) > 0:
			add(RulePlaceholderMiss, Error, form, "placeholder %s is missing; found %q, which is not substituted", display(src, k), looks[0])
		case d == 0:
			add(RulePlaceholderMiss, Error, form, "placeholder %s is missing", display(src, k))
		case d != n && style == l10n.PlaceholdersPrintf:
			add(RulePlaceholderCount, Error, form, "placeholder %s appears %d times, source has %d", display(src, k), d, n)
		case d != n:
			add(RulePlaceholderCount, Warning, form, "placeholder %s appears %d times, source has %d", display(src, k), d, n)
		}
	}
	extra := []string{}
	for k := range dm {
		if _, ok := sm[k]; !ok {
			// Qt fills %n in any plural message, so showing the count where
			// the English does not is a choice, not a defect.
			if k == "%n" && numerus {
				continue
			}
			extra = append(extra, display(dst, k))
		}
	}
	sort.Strings(extra)
	for _, k := range extra {
		add(RulePlaceholderExtra, Error, form, "placeholder %s is not in the source", k)
	}
}

// lookalikes finds markers in a translation that Qt will not substitute.
// Text the source also shows ("50%", "$5") is not evidence that a placeholder
// was mistyped, unless it has a placeholder's number: "1%" may be a mistyped
// %1.
func lookalikes(src []l10n.Placeholder, source, text string) []string {
	inSource := map[string]bool{}
	for _, l := range lookalike.FindAllString(source, -1) {
		inSource[l] = true
	}
	var out []string
	for _, l := range lookalike.FindAllString(text, -1) {
		n, _ := strconv.Atoi(strings.Trim(l, "٪﹪％%$ L"))
		isArg := slices.ContainsFunc(src, func(p l10n.Placeholder) bool { return p.Conv != "n" && p.Arg == n })
		if isArg || !inSource[l] {
			out = append(out, l)
		}
	}
	return out
}

// %d and %ld (both stored as "d") or %@ and %s are not interchangeable, but
// integer spellings are.
func compatible(a, b string) bool {
	ints := "diu"
	return strings.Contains(ints, a) && strings.Contains(ints, b)
}

func display(ps []l10n.Placeholder, key string) string {
	for _, p := range ps {
		if l10n.PlaceholderKey(p) == key {
			return p.Token
		}
	}
	return key
}

type markupInfo struct {
	html      []l10n.Tag
	htmlOK    bool
	inline    []l10n.InlineElement
	inlineErr error
}

func sourceMarkup(in Input) markupInfo {
	var m markupInfo
	if in.Format == l10n.FormatXLIFF {
		m.inline, m.inlineErr = l10n.ParseInline(in.Source)
	} else {
		m.html = l10n.HTMLTags(in.Source)
		m.htmlOK = l10n.HTMLBalanced(m.html)
	}
	return m
}

func checkMarkup(in Input, src markupInfo, f string, form int, add addFn) {
	if in.Format == l10n.FormatXLIFF {
		els, err := l10n.ParseInline(f)
		if err != nil {
			add(RuleXMLInvalid, Error, form, "content is not well-formed XLIFF inline markup: %v", err)
			return
		}
		if src.inlineErr == nil && inlineSig(els) != inlineSig(src.inline) {
			add(RuleInlineTags, Error, form, "inline elements %s do not match the source's %s", inlineSig(els), inlineSig(src.inline))
		}
		return
	}
	tags := l10n.HTMLTags(f)
	if src.htmlOK && !l10n.HTMLBalanced(tags) {
		add(RuleMarkupBroken, Error, form, "rich-text tags are not balanced")
		return
	}
	if tagSig(tags) != tagSig(src.html) {
		add(RuleMarkupDiffers, Review, form, "rich-text tags %s differ from the source's %s", tagSig(tags), tagSig(src.html))
	}
}

func inlineSig(els []l10n.InlineElement) string {
	s := make([]string, len(els))
	for i, e := range els {
		s[i] = e.Name + "#" + e.ID
	}
	sort.Strings(s)
	return "[" + strings.Join(s, " ") + "]"
}

func tagSig(tags []l10n.Tag) string {
	s := make([]string, 0, len(tags))
	for _, t := range tags {
		if t.Closing {
			continue
		}
		s = append(s, t.Name)
	}
	sort.Strings(s)
	return "[" + strings.Join(s, " ") + "]"
}

func checkText(in Input, f string, form int, add addFn) {
	src := l10n.DisplayText(in.Format, in.Source)
	dst := l10n.DisplayText(in.Format, f)
	if lead(src) != lead(dst) || trail(src) != trail(dst) {
		add(RuleWhitespace, Warning, form, "leading or trailing whitespace differs from the source")
	}
	if strings.Count(src, "\n") > 0 && strings.Count(dst, "\n") == 0 {
		add(RuleNewlines, Warning, form, "source has %d line breaks, translation has none", strings.Count(src, "\n"))
	}
	if in.MaxLengthRatio > 0 {
		s, d := utf8.RuneCountInString(src), utf8.RuneCountInString(dst)
		if float64(d) > in.MaxLengthRatio*float64(s)+10 {
			add(RuleLength, Warning, form, "translation is %d characters, source is %d", d, s)
		}
	}
}

func lead(s string) string  { return s[:len(s)-len(strings.TrimLeft(s, " \t\n"))] }
func trail(s string) string { return s[len(strings.TrimRight(s, " \t\n")):] }

// containsTerm matches a whole word or phrase. It spells out the boundaries
// because \b knows only ASCII letters and would never match "café". A term that
// ends in a symbol needs no boundary there: "C++" is in "C++20".
func containsTerm(text, term string) bool {
	const notWord = `[^\p{L}\p{M}\p{N}_]`
	pattern := regexp.QuoteMeta(term)
	if r, _ := utf8.DecodeRuneInString(term); isWord(r) {
		pattern = `(^|` + notWord + `)` + pattern
	}
	if r, _ := utf8.DecodeLastRuneInString(term); isWord(r) {
		pattern += `($|` + notWord + `)`
	}
	re, err := regexp.Compile(`(?i)` + pattern)
	return err == nil && term != "" && re.MatchString(text)
}

func isWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) || r == '_'
}

// Blocking reports whether any issue blocks approval or export.
func Blocking(issues []Issue) bool {
	for _, i := range issues {
		if i.Severity == Error {
			return true
		}
	}
	return false
}

// Status summarizes issues for the review table.
func Status(issues []Issue) string {
	st := "ok"
	for _, i := range issues {
		switch i.Severity {
		case Error:
			return "error"
		case Review:
			st = "review"
		case Warning:
			if st == "ok" {
				st = "warning"
			}
		}
	}
	return st
}
