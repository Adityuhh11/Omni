package scripts

import (
	"strings"
	"unicode"
)

// Always is the @omni.dictation value of a script that gets every dictation no other script's phrase claims.
const Always = "always"

// ForDictation picks the script that gets a dictation before it is pasted: the one whose phrase (`@omni.dictation todo`) begins
// what was said, the longest phrase when two do, with the rest of it as its input; else the first, by title, marked
// `@omni.dictation always`, with all of it. ok is false when no script wants it.
func ForDictation(list []Script, text string) (s Script, input string, ok bool) {
	said := words(text)
	best := -1
	for i, sc := range list {
		phrase := words(sc.Dictation)
		if len(phrase) == 0 || strings.EqualFold(sc.Dictation, Always) || len(phrase) > len(said) {
			continue
		}
		if equal(said[:len(phrase)], phrase) && (best < 0 || len(phrase) > len(words(list[best].Dictation))) {
			best = i
		}
	}
	if best >= 0 {
		return list[best], afterWords(text, len(words(list[best].Dictation))), true
	}
	for _, sc := range list {
		if strings.EqualFold(sc.Dictation, Always) {
			return sc, strings.TrimSpace(text), true
		}
	}
	return Script{}, "", false
}

// words are the words of text in lower case without the punctuation around them, as a speech model's "Todo, buy milk." is heard.
func words(text string) []string {
	var out []string
	for w := range strings.FieldsSeq(text) {
		if w = strings.ToLower(strings.TrimFunc(w, unicode.IsPunct)); w != "" {
			out = append(out, w)
		}
	}
	return out
}

func equal(a, b []string) bool {
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return len(a) == len(b)
}

// afterWords is text after its first n words, without the space and punctuation that followed them.
func afterWords(text string, n int) string {
	rest := text
	for range n {
		for {
			rest = strings.TrimLeftFunc(rest, unicode.IsSpace)
			end := strings.IndexFunc(rest, unicode.IsSpace)
			word := rest
			if end >= 0 {
				word, rest = rest[:end], rest[end:]
			} else {
				rest = ""
			}
			if strings.TrimFunc(word, unicode.IsPunct) != "" || rest == "" {
				break // a lone dash or comma is not a word: words() skipped it too
			}
		}
	}
	return strings.TrimLeftFunc(rest, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) })
}
