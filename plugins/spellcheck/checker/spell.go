package checker

import (
	"regexp"
	"strings"
)

// reWord is the spell rule's own tokenizer: a word may carry an apostrophe or
// a hyphen ("couldn't", "hand-drawn"), which the identifier tokenizer splits.
var reWord = regexp.MustCompile(`[A-Za-z]+(?:['’\-][A-Za-z]+)*`)

// spellCandidates asks the dictionary about Latin words the other rules left
// alone. The skips below are what makes the rule usable: on the two English
// READMEs of this repo 104 of 2405 tokens were unknown, and nearly all of them
// were product names, acronyms or file names.
func spellCandidates(lineNo int, line string, runes []rune, masked [][2]int, opt Options) []cand {
	if opt.Words == nil {
		return nil
	}
	var out []cand
	for _, m := range reWord.FindAllStringIndex(line, -1) {
		tok := line[m[0]:m[1]]
		if len([]rune(tok)) < 3 {
			continue
		}
		// A hyphenated coinage ("Feishu-inspired", "hand-drawn") is a compound
		// name, not a word: checking its halves only produces noise.
		if strings.ContainsAny(tok, "-") {
			continue
		}
		// An apostrophe stays: the dictionary knows "couldn't", "didn't".
		if strings.ContainsAny(tok, "'’") && !strings.ContainsAny(tok, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ'’") {
			continue
		}
		// Part of an identifier (foo_bar, build.yml, uint32, a/b): not a word.
		if identNeighbour(line, m[0], m[1]) {
			continue
		}
		// A capitalised unknown token is a name far more often than a typo:
		// on this repo's docs, 66 of 79 findings were product names (Lucide,
		// Cra, Esc). Typos still surface wherever the word appears lowercase.
		if isCapitalized(tok) {
			continue
		}
		// camelCase / PascalCase is a product name or an identifier.
		if hasInnerUpper(tok) {
			continue
		}
		// An all-caps run is an acronym: CLI, CSV, PNG, IME.
		if isAcronym(tok) {
			continue
		}
		lower := strings.ToLower(tok)
		// term-case and the fix list own their words; never report twice.
		if _, ok := opt.Terms[lower]; ok {
			continue
		}
		if _, ok := opt.Glossary[lower]; ok {
			continue
		}
		lo, hi := runeIndex(line, m[0]), runeIndex(line, m[1])
		if maskedRune(masked, lo, hi) {
			continue
		}
		if opt.Words.Known(tok) {
			continue
		}
		note := "词典不认识"
		if sugs := opt.Words.Suggest(tok, 3); len(sugs) > 0 {
			note = "词典不认识，建议：" + strings.Join(sugs, " / ")
		}
		out = append(out, cand{
			rule: RuleSpell, line: lineNo, lo: lo, hi: hi, repl: "", conf: Certain, note: note, reportOnly: true,
		})
	}
	return out
}

// identNeighbour reports whether the match sits inside something identifier
// shaped, judged by the bytes on either side.
func identNeighbour(line string, start, end int) bool {
	const ident = "0123456789_.@/"
	if start > 0 && strings.ContainsRune(ident, rune(line[start-1])) {
		return true
	}
	return end < len(line) && strings.ContainsRune(ident, rune(line[end]))
}

// isCapitalized reports an uppercase first letter.
func isCapitalized(s string) bool {
	for _, r := range s {
		return r >= 'A' && r <= 'Z'
	}
	return false
}

// hasInnerUpper reports an uppercase letter after the first character.
func hasInnerUpper(s string) bool {
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			return true
		}
	}
	return false
}

// isAcronym reports two or more letters, all uppercase.
func isAcronym(s string) bool {
	if len(s) < 2 {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
