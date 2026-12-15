package l10n

import "strings"

// PluralRule is Qt Linguist's numerus rule for a language: how many forms a
// translation needs, and which forms cover exactly one number and so may
// leave out %n. Taken from qttools src/linguist/shared/numerus.cpp.
type PluralRule struct {
	Forms         []string
	CountOptional []bool
}

func (p PluralRule) N() int { return len(p.Forms) }

var (
	ruleJapanese   = PluralRule{[]string{"Universal Form"}, []bool{false}}
	ruleEnglish    = PluralRule{[]string{"Singular", "Plural"}, []bool{true, false}}
	ruleFrench     = PluralRule{[]string{"Singular", "Plural"}, []bool{false, false}}
	ruleLatvian    = PluralRule{[]string{"Singular", "Plural", "Nullar"}, []bool{false, false, false}}
	ruleIcelandic  = PluralRule{[]string{"Singular", "Plural"}, []bool{false, false}}
	ruleIrish      = PluralRule{[]string{"Singular", "Dual", "Plural"}, []bool{true, true, false}}
	ruleGaelic     = PluralRule{[]string{"1/11", "2/12", "Few", "Many"}, []bool{false, false, false, false}}
	ruleSlovak     = PluralRule{[]string{"Singular", "Paucal", "Plural"}, []bool{true, false, false}}
	ruleMacedonian = PluralRule{[]string{"Singular", "Dual", "Plural"}, []bool{false, false, false}}
	ruleLithuanian = PluralRule{[]string{"Singular", "Paucal", "Plural"}, []bool{false, false, false}}
	ruleRussian    = PluralRule{[]string{"Singular", "Dual", "Plural"}, []bool{false, false, false}}
	rulePolish     = PluralRule{[]string{"Singular", "Paucal", "Plural"}, []bool{true, false, false}}
	ruleRomanian   = PluralRule{[]string{"Singular", "Paucal", "Plural"}, []bool{true, false, false}}
	ruleSlovenian  = PluralRule{[]string{"Singular", "Dual", "Trial", "Plural"}, []bool{false, false, false, false}}
	ruleMaltese    = PluralRule{[]string{"Singular", "Paucal", "Greater Paucal", "Plural"}, []bool{true, false, false, false}}
	ruleWelsh      = PluralRule{[]string{"Nullar", "Singular", "Dual", "Sexal", "Plural"}, []bool{true, true, false, true, false}}
	ruleArabic     = PluralRule{[]string{"Nullar", "Singular", "Dual", "Minority Plural", "Plural", "Plural (100-102, ...)"}, []bool{true, true, true, false, false, false}}
)

var pluralByLang = map[string]PluralRule{}

func init() {
	add := func(r PluralRule, langs ...string) {
		for _, l := range langs {
			pluralByLang[l] = r
		}
	}
	add(ruleJapanese, "bi", "my", "zh", "dz", "fj", "gn", "hu", "id", "ja", "jv", "ko", "ms", "na", "om", "fa", "su", "tt", "th", "bo", "tr", "vi", "yo", "za")
	add(ruleEnglish, "ab", "aa", "af", "sq", "am", "as", "ay", "az", "ba", "eu", "bn", "bg", "ca", "kw", "co", "da", "nl", "en", "eo", "et", "fo", "fi", "fur", "fy", "gl", "lg", "ka", "de", "el", "kl", "gu", "ha", "he", "hi", "ia", "ie", "it", "kn", "ks", "kk", "km", "rw", "ky", "ku", "lo", "la", "ln", "lb", "mg", "ml", "mr", "mn", "ne", "nso", "nb", "nn", "no", "oc", "or", "ps", "pt", "pa", "qu", "rm", "rn", "sn", "sd", "si", "so", "st", "es", "sw", "ss", "sv", "tg", "ta", "te", "to", "ts", "tn", "tk", "ug", "ur", "uz", "vo", "wo", "xh", "yi", "zu")
	add(ruleFrench, "hy", "br", "fr", "fil", "tl", "ti", "wa", "pt_BR")
	add(ruleLatvian, "lv")
	add(ruleIcelandic, "is")
	add(ruleIrish, "dv", "iu", "ik", "ga", "gv", "mi", "se", "sm", "sa")
	add(ruleGaelic, "gd")
	add(ruleSlovak, "sk", "cs")
	add(ruleMacedonian, "mk")
	add(ruleLithuanian, "lt")
	add(ruleRussian, "bs", "be", "hr", "ru", "sr", "uk")
	add(rulePolish, "pl")
	add(ruleRomanian, "ro")
	add(ruleSlovenian, "sl")
	add(ruleMaltese, "mt")
	add(ruleWelsh, "cy")
	add(ruleArabic, "ar")
}

// PluralRuleFor resolves a Qt or BCP 47 locale ("pt_BR", "sr@latin",
// "zh-Hans") to its rule. Unknown languages fall back to English-style rules
// and report ok=false.
func PluralRuleFor(locale string) (PluralRule, bool) {
	l := strings.ReplaceAll(locale, "-", "_")
	if i := strings.IndexByte(l, '@'); i >= 0 {
		l = l[:i]
	}
	if r, ok := pluralByLang[l]; ok {
		return r, true
	}
	lang := l
	if i := strings.IndexByte(l, '_'); i >= 0 {
		lang = l[:i]
	}
	if r, ok := pluralByLang[strings.ToLower(lang)]; ok {
		return r, true
	}
	return ruleEnglish, false
}
