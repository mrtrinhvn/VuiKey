package engine

import (
	"strings"
	"unicode"
)

// decomposedSyllable splits a Vietnamese syllable into:
// - initial consonant cluster (phụ âm đầu)
// - vowel cluster (vần nguyên âm)
// - final consonant cluster (phụ âm cuối)
type decomposedSyllable struct {
	initial    []rune
	vowels     []rune
	final      []rune
	vowelStart int
	vowelEnd   int // exclusive
}

func decompose(syl []rune) decomposedSyllable {
	n := len(syl)
	if n == 0 {
		return decomposedSyllable{}
	}

	// Find first vowel
	vStart := -1
	for i, r := range syl {
		if isVietnameseVowel(r) {
			// Special case: "qu" and "gi" followed by another vowel -> 'u' or 'i' is part of initial consonant!
			if i == 1 && i+1 < n && isVietnameseVowel(syl[i+1]) {
				firstLower := unicode.ToLower(syl[0])
				curASCII := runeToMeta[r].ascii
				if (firstLower == 'q' && curASCII == 'u') || (firstLower == 'g' && curASCII == 'i') {
					continue
				}
			}
			vStart = i
			break
		}
	}

	if vStart == -1 {
		return decomposedSyllable{
			initial:    syl,
			vowelStart: n,
			vowelEnd:   n,
		}
	}

	vEnd := vStart
	for vEnd < n && isVietnameseVowel(syl[vEnd]) {
		vEnd++
	}

	return decomposedSyllable{
		initial:    syl[:vStart],
		vowels:     syl[vStart:vEnd],
		final:      syl[vEnd:],
		vowelStart: vStart,
		vowelEnd:   vEnd,
	}
}

// Valid Vietnamese initial consonants
var validInitials = map[string]bool{
	"": true, "b": true, "c": true, "ch": true, "d": true, "đ": true,
	"g": true, "gh": true, "gi": true, "h": true, "k": true, "kh": true,
	"l": true, "m": true, "n": true, "ng": true, "ngh": true, "nh": true,
	"p": true, "ph": true, "qu": true, "r": true, "s": true, "t": true,
	"th": true, "tr": true, "v": true, "x": true,
}

// Valid Vietnamese final consonants
var validFinals = map[string]bool{
	"": true, "c": true, "ch": true, "m": true, "n": true, "ng": true, "nh": true, "p": true, "t": true,
}

// Diphthongs/triphthongs that are ALREADY closed (end in semivowel i/y/u/o and cannot accept any final consonant)
var closedVowelNuclei = map[string]bool{
	"ai": true, "ao": true, "au": true, "ay": true, "âu": true, "ây": true,
	"eo": true, "êu": true, "iu": true, "oi": true, "ôi": true, "ơi": true,
	"ui": true, "ưa": true, "ưi": true, "ưu": true, "uya": true, "uyu": true,
	"oai": true, "oao": true, "oay": true, "oeo": true, "uây": true, "uôi": true, "ươi": true, "ươu": true,
}

// validVowelClusters contains all valid 1-, 2-, and 3-vowel ASCII nuclei in Vietnamese orthography.
// Any vowel cluster outside this set (such as "ea" in "year"/"hear"/"search", "ou" in "house"/"your"/"source",
// "ei"/"ey" in "weird"/"they", "io" in "audio"/"video"/"action", "oy" in "boy"/"enjoy") never exists in Vietnamese.
var validVowelClusters = map[string]bool{
	// 1 vowel
	"a": true, "e": true, "i": true, "o": true, "u": true, "y": true,
	// 2 vowels
	"ai": true, "ao": true, "au": true, "ay": true,
	"eo": true, "eu": true,
	"ia": true, "ie": true, "iu": true,
	"oa": true, "oe": true, "oi": true, "oo": true,
	"ua": true, "ue": true, "ui": true, "uo": true, "uu": true, "uy": true,
	"ye": true,
	// 3 vowels
	"ieu": true, "yeu": true,
	"oai": true, "oay": true, "oao": true, "oeo": true,
	"uai": true, "uay": true, "uoi": true, "uou": true,
	"uya": true, "uye": true, "uyu": true,
}

// openMultiVowelNuclei contains the only 2- or 3-vowel ASCII clusters that can take a final consonant in Vietnamese.
var openMultiVowelNuclei = map[string]bool{
	"ie": true, "ye": true, "oa": true, "oe": true, "oo": true,
	"ua": true, "ue": true, "uo": true, "uy": true, "uye": true,
}

// validBaseVowelClusters contains all valid 2- and 3-vowel Vietnamese nuclei INCLUDING vowel diacritics
// (ă, â, ê, ô, ơ, ư). Clusters outside this set — such as "êo" (from "before" = b-e-f-o-r-e -> "bểo"),
// "ơe" (from "however"/"towel"/"vowel"), or "ơo" (from "coworker") — never occur in Vietnamese.
var validBaseVowelClusters = map[string]bool{
	// Plain 2-vowel clusters
	"ai": true, "ao": true, "au": true, "ay": true,
	"eo": true, "eu": true,
	"ia": true, "ie": true, "iu": true,
	"oa": true, "oe": true, "oi": true, "oo": true,
	"ua": true, "ue": true, "ui": true, "uo": true, "uu": true, "uy": true,
	"ye": true,
	// Diacritic 2-vowel clusters (including valid intermediate typing states like "ưo")
	"âu": true, "ây": true,
	"êu": true, "iê": true, "yê": true,
	"oă": true, "oâ": true,
	"ôi": true, "ơi": true,
	"uă": true, "uâ": true, "uê": true, "uô": true, "uơ": true,
	"ưa": true, "ưi": true, "ươ": true, "ưo": true, "ưu": true,
	// Plain 3-vowel clusters
	"ieu": true, "yeu": true,
	"oai": true, "oay": true, "oao": true, "oeo": true,
	"uai": true, "uay": true, "uoi": true, "uou": true,
	"uya": true, "uye": true, "uyu": true,
	// Diacritic 3-vowel clusters
	"iêu": true, "yêu": true,
	"uây": true, "uôi": true, "uơi": true, "uơu": true,
	"uyê": true, "ươi": true, "ươu": true,
}

func isStopFinal(finalLower string) bool {
	return finalLower == "c" || finalLower == "ch" || finalLower == "p" || finalLower == "t"
}

func syllableTone(syl []rune) Tone {
	for _, r := range syl {
		if meta, ok := runeToMeta[r]; ok && meta.tone != ToneNone {
			return meta.tone
		}
	}
	return ToneNone
}

func hasVietnameseMarkOrTone(syl []rune) bool {
	for _, r := range syl {
		if r == 'đ' || r == 'Đ' {
			return true
		}
		if meta, ok := runeToMeta[r]; ok {
			if meta.tone != ToneNone || unicode.ToLower(meta.base) != meta.ascii {
				return true
			}
		}
	}
	return false
}

func violatesOrthographicInitialVowel(initLower string, firstVowel rune) bool {
	meta, ok := runeToMeta[firstVowel]
	if !ok {
		return false
	}
	vAsc := meta.ascii
	switch initLower {
	case "c":
		// In Vietnamese, /k/ before e, ê, i, y is always written 'k', never 'c' (protects center, city, cyber, cell...)
		return vAsc == 'e' || vAsc == 'i' || vAsc == 'y'
	case "g":
		// In Vietnamese, /ɣ/ before e, ê is always written 'gh', never 'g' (protects get, gen, general, gear, gemini...)
		return vAsc == 'e'
	case "gh", "ngh":
		// In Vietnamese, 'gh' and 'ngh' only precede e, ê, i (protects ghost, github, ghana...)
		return vAsc != 'e' && vAsc != 'i'
	case "ng":
		// In Vietnamese, /ŋ/ before e, ê, i, y is always written 'ngh', never 'ng'
		return vAsc == 'e' || vAsc == 'i' || vAsc == 'y'
	}
	return false
}

func lowerASCIIString(runes []rune) string {
	var b strings.Builder
	for _, r := range runes {
		if meta, ok := runeToMeta[r]; ok {
			b.WriteRune(meta.ascii)
		} else {
			lc := unicode.ToLower(r)
			if lc == 'đ' {
				b.WriteRune('d')
			} else {
				b.WriteRune(lc)
			}
		}
	}
	return b.String()
}

func lowerBaseString(runes []rune) string {
	var b strings.Builder
	for _, r := range runes {
		if meta, ok := runeToMeta[r]; ok {
			b.WriteRune(unicode.ToLower(meta.base))
		} else {
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// isEnglishOnlyPrefix detects non-Vietnamese prefixes using Vietnamese initial consonant phonotactics
// (such as "mm" in "mmopot", "cl", "br", "st", "sh", "str", "f", "j", "w", "z", "ce", "ci", "ge", "gho").
func isEnglishOnlyPrefix(syl []rune, nextCh rune) bool {
	if unicode.IsDigit(nextCh) {
		return false
	}
	combined := append(append([]rune(nil), syl...), nextCh)
	dec := decompose(combined)
	initLower := lowerBaseString(dec.initial)

	if len(dec.vowels) == 0 {
		// Allow "dd"/"đd" (Telex prefix/undo before tryTransform) and "q" (waiting for 'u')
		if initLower == "dd" || initLower == "đd" || initLower == "q" {
			return false
		}
		// Allow shorthand 'w' -> 'ư' after valid Vietnamese initial consonants (e.g. "phw", "nhw", "thw"),
		// EXCEPT "sw", "tw", "dw" which are productive English consonant clusters
		// (switch, swift, swap, sweet, swing, swim, two, twice, twin, twist, tweet, twelve, twenty, dwell, dwarf).
		// Vietnamese users still type "sư/tư/dư" normally via "suw/tuw/duw".
		if unicode.ToLower(nextCh) == 'w' && len(syl) > 0 {
			prevInit := lowerBaseString(syl)
			if prevInit != "s" && prevInit != "t" && prevInit != "d" && validInitials[prevInit] {
				return false
			}
		}
		return !validInitials[initLower]
	}

	// Allow "qu" prefix when 'u' is the only vowel typed so far (before the main vowel arrives)
	if initLower == "q" && len(dec.vowels) == 1 && runeToMeta[dec.vowels[0]].ascii == 'u' && len(dec.final) == 0 {
		return false
	}

	if !validInitials[initLower] {
		return true
	}
	if violatesOrthographicInitialVowel(initLower, dec.vowels[0]) {
		return true
	}
	if len(combined) == 2 {
		s := lowerBaseString(combined)
		switch s {
		case "ab", "ad", "ag", "ak", "al", "ar", "av":
			return true
		}
	}
	return false
}

// commonEnglishTechWords contains high-frequency English words whose keystrokes collide with Telex
// (e.g. "test" = t-e-s-t -> "tét", "list" = l-i-s-t -> "lít", "post" = p-o-s-t -> "pót", "reset" = r-e-s-e-t -> "rết").
var commonEnglishTechWords = map[string]bool{
	"test": true, "tests": true, "testing": true, "tested": true, "tester": true,
	"best": true, "rest": true, "list": true, "lists": true, "last": true,
	"post": true, "posts": true, "host": true, "hosts": true, "cost": true, "costs": true,
	"most": true, "lost": true, "must": true, "rust": true, "dust": true,
	"user": true, "users": true, "use": true, "used": true, "uses": true,
	"server": true, "servers": true, "service": true, "services": true,
	"system": true, "systems": true, "status": true, "static": true,
	"linux": true, "ubuntu": true, "debian": true, "fedora": true, "arch": true,
	"docker": true, "github": true, "gitlab": true, "google": true, "chrome": true,
	"python": true, "golang": true, "node": true, "nodes": true, "code": true, "codes": true,
	"mode": true, "modes": true, "model": true, "models": true, "module": true, "modules": true,
	"file": true, "files": true, "folder": true, "folders": true, "filter": true, "filters": true,
	"master": true, "worker": true, "router": true, "render": true, "buffer": true,
	"number": true, "member": true, "driver": true, "player": true, "super": true,
	"power": true, "tower": true, "lower": true, "upper": true, "inner": true, "outer": true,
	"other": true, "after": true, "under": true, "over": true, "never": true, "ever": true,
	"enter": true, "center": true, "header": true, "footer": true, "layer": true,
	"table": true, "enable": true, "disable": true, "value": true, "values": true,
	"issue": true, "issues": true, "true": true, "false": true, "style": true, "title": true,
	"time": true, "times": true, "name": true, "names": true, "game": true, "games": true,
	"same": true, "state": true, "date": true, "rate": true, "create": true, "update": true,
	"delete": true, "remote": true, "note": true, "notes": true, "size": true, "type": true,
	"types": true, "byte": true, "bytes": true, "site": true, "sites": true, "core": true,
	"more": true, "store": true, "score": true, "pure": true, "sure": true, "fire": true,
	"wire": true, "base": true, "case": true, "cases": true, "close": true, "mouse": true,
	"house": true, "route": true, "rule": true, "rules": true, "role": true, "roles": true,
	"scale": true, "sale": true, "mile": true, "profile": true, "mobile": true,
	"task": true, "tasks": true, "mask": true, "desk": true, "disk": true, "risk": true,
	"dark": true, "mark": true, "park": true, "card": true, "hard": true, "bird": true,
	"port": true, "ports": true, "sort": true, "part": true, "parts": true, "cart": true,
	"hurt": true, "next": true, "text": true, "texts": true, "left": true, "soft": true,
	"lift": true, "self": true, "half": true, "golf": true, "help": true, "hold": true,
	"cold": true, "gold": true, "bold": true, "told": true, "sold": true, "open": true,
	"item": true, "items": true, "icon": true, "icons": true, "edit": true, "init": true,
	"unit": true, "exit": true, "admin": true, "login": true, "token": true, "panel": true,
	"level": true, "levels": true, "hotel": true, "pixel": true, "local": true, "total": true, "final": true,
	"arrow": true, "arrows": true, "array": true, "arrays": true, "error": true, "errors": true,
	"allow": true, "asset": true, "assets": true, "async": true, "audio": true, "about": true,
	"reset": true, "resets": true, "select": true, "selects": true,
	"inter": true, "internet": true, "interface": true, "internal": true,
	"robot": true, "robots": true, "motor": true, "motors": true,
	"doctor": true, "doctors": true, "color": true, "colors": true,
	"editor": true, "editors": true, "monitor": true, "monitors": true,
	"data": true, "photo": true, "photos": true, "develop": true, "develops": true,
	"event": true, "events": true, "element": true, "elements": true, "general": true,
	"cursor": true, "cursors": true,
}

// checkAutoRestoreEnglish evaluates the whole current word ("chỉnh thể từ") against Vietnamese phonotactic laws.
// If the word violates Vietnamese syllable structure (such as "inter", "mmopot", "mopot", "robot", "select",
// "hear", "year", "house", "points", "mains", "left", "port", "text", "Linux"), it returns true so the word
// is restored to raw ASCII (`rawHistory`) and sealed as non-Vietnamese.
func checkAutoRestoreEnglish(currentSyl []rune, rawHistory []rune) bool {
	if len(rawHistory) < 2 {
		return false
	}
	var b strings.Builder
	for _, r := range rawHistory {
		b.WriteRune(unicode.ToLower(r))
	}
	rawLower := b.String()

	if len(rawHistory) >= 3 && commonEnglishTechWords[rawLower] {
		return true
	}

	dec := decompose(currentSyl)
	initLower := lowerBaseString(dec.initial)
	if len(dec.vowels) == 0 {
		if initLower != "dd" && initLower != "đd" && initLower != "q" && !validInitials[initLower] {
			return true
		}
		return false
	}

	// Allow "qu" prefix when 'u' is the only vowel typed so far (before the main vowel arrives)
	if initLower == "q" && len(dec.vowels) == 1 && runeToMeta[dec.vowels[0]].ascii == 'u' && len(dec.final) == 0 {
		return false
	}

	// Law 1: Initial consonant must be valid in Vietnamese and compatible with the first vowel
	if !validInitials[initLower] || violatesOrthographicInitialVowel(initLower, dec.vowels[0]) {
		return true
	}

	// Law 2: Vowel nucleus must be a valid Vietnamese vowel cluster (both ASCII shape and diacritic shape)
	if len(dec.vowels) > 3 {
		return true
	}
	vASC := lowerASCIIString(dec.vowels)
	if !validVowelClusters[vASC] {
		return true
	}
	if len(dec.vowels) >= 2 {
		vBase := lowerBaseString(dec.vowels)
		if !validBaseVowelClusters[vBase] {
			return true
		}
	}

	// Law 3: Final consonant & syllable closure laws
	if len(dec.final) > 0 {
		// 3a. Vowel + Consonant + Vowel (VCV, like "inte" in "inter", "Linu" in "Linux", "mode", "code")
		// or 'đ' in final position never exists in a single Vietnamese syllable!
		for _, r := range dec.final {
			if isVietnameseVowel(r) || r == 'đ' || r == 'Đ' {
				return true
			}
		}

		// 3b. Final consonant cluster must be one of the 8 valid Vietnamese finals (c, ch, m, n, ng, nh, p, t)
		finalLower := lowerASCIIString(dec.final)
		if !validFinals[finalLower] {
			return true
		}

		// 3c. Closed diphthongs/triphthongs (ai, ao, au, ay, eo, eu, iu, oi, ui, uu, oai, uoi...)
		// and non-open multi-vowel clusters (ia) cannot take any final consonant in Vietnamese!
		if len(dec.vowels) >= 2 {
			vBase := lowerBaseString(dec.vowels)
			if closedVowelNuclei[vBase] || !openMultiVowelNuclei[vASC] {
				return true
			}
		}

		// 3d. Stop-final Tone Law: A Vietnamese syllable ending in c, ch, p, t can ONLY carry ToneSac or ToneNang.
		// If a stop consonant (c, p, t) was typed AFTER a Huyền/Hỏi/Ngã tone key on a plain ASCII vowel (e.g. "left", "soft",
		// "port", "sort", "part", "cart", "dart", "hurt", "dirt", "text", "next"), it is 100% a foreign word!
		if isStopFinal(finalLower) && !strings.ContainsAny(lowerBaseString(currentSyl), "ăâđêôơư") {
			tone := syllableTone(currentSyl)
			if tone == ToneHuyen || tone == ToneHoi || tone == ToneNga {
				lastRaw := unicode.ToLower(rawHistory[len(rawHistory)-1])
				if lastRaw == 'c' || lastRaw == 'p' || lastRaw == 't' || lastRaw == 'h' {
					return true
				}
			}
		}
	}

	return false
}

// isModifierForSyllable returns true if `ch` is a Telex/VNI modifier that applies to `dec`.
func isModifierForSyllable(dec decomposedSyllable, ch rune, mode InputMode) bool {
	lc := unicode.ToLower(ch)

	// 'd' is a modifier in Telex if the syllable starts with 'd'/'D' (allowing free-style delayed 'd' like "dodongj", "doongdj", "doongjd" -> "động"),
	// or if the syllable is literally "đ"/"Đ" (for immediate double-'d' undo "dd" -> "d").
	if lc == 'd' && (mode == ModeTelex || mode == ModeTelexVNI) {
		if len(dec.initial) == 1 {
			first := unicode.ToLower(dec.initial[0])
			if first == 'd' {
				return true
			}
			if first == 'đ' && len(dec.vowels) == 0 {
				return true
			}
		}
		return false
	}

	if len(dec.vowels) == 0 {
		return false
	}

	if mode == ModeTelex || mode == ModeTelexVNI {
		switch lc {
		case 's', 'f', 'r', 'x', 'j', 'z':
			return true
		case 'w':
			// 'w' modifies a, o, u
			vStr := lowerASCIIString(dec.vowels)
			return strings.ContainsAny(vStr, "aou")
		case 'a':
			// 'a' only modifies if there's already an 'a' in vowels (e.g. "nha" + 'a' -> "nhâ", "toan" + 'a' -> "toân" / wait: only when final is empty or valid with â)
			vBase := lowerBaseString(dec.vowels)
			return strings.Contains(vBase, "a") || strings.Contains(vBase, "â")
		case 'e':
			vBase := lowerBaseString(dec.vowels)
			return strings.Contains(vBase, "e") || strings.Contains(vBase, "ê")
		case 'o':
			vBase := lowerBaseString(dec.vowels)
			return strings.Contains(vBase, "o") || strings.Contains(vBase, "ô")
		}
	}

	if mode == ModeVNI || mode == ModeTelexVNI {
		switch lc {
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			return true
		}
	}

	return false
}

// shouldSplitNewSyllable determines if typing `ch` after `syl` begins a brand new Vietnamese syllable
// in an unspaced compound string like `nhacjdiujdangfnhacjtieengschoitai`.
func shouldSplitNewSyllable(syl []rune, ch rune, mode InputMode) bool {
	if len(syl) == 0 {
		return false
	}
	dec := decompose(syl)
	if len(dec.vowels) == 0 {
		return false
	}

	// Crucial Whole-Word Principle ("Chỉnh thể từ"):
	// Never split a pure-ASCII syllable that has NO Vietnamese mark or tone (such as "in" in "inter",
	// "un" in "under", "con" in "context", "co" in "color", "ro" in "robot", "se" in "select")!
	// Keeping plain-ASCII prefixes unified allows Whole-Word Phonotactic Validation to recognize foreign words.
	if !hasVietnameseMarkOrTone(syl) {
		return false
	}

	// Also never split a stop-final syllable (ending in c, ch, p, t) that has ToneNone (such as "môp" in "mopot"),
	// because in Vietnamese phonology a stop-final syllable is never complete without a Sắc or Nặng tone!
	if len(dec.final) > 0 && isStopFinal(lowerASCIIString(dec.final)) && syllableTone(syl) == ToneNone {
		return false
	}

	// If `ch` is a valid Telex/VNI modifier for the current syllable, do NOT split!
	if isModifierForSyllable(dec, ch, mode) {
		return false
	}

	lc := unicode.ToLower(ch)

	// Consonants 'f', 'j', 'w', 'z' never start a Vietnamese syllable
	if lc == 'f' || lc == 'j' || lc == 'w' || lc == 'z' {
		return false
	}

	// Case 1: The syllable ALREADY has a final consonant (e.g., `nhạc`, `dàng`, `tiếng`).
	if len(dec.final) > 0 {
		newFinal := lowerASCIIString(dec.final) + string(lc)
		// Only "ch", "nh", "ng" can extend a 1-char final consonant ("c"->"ch", "n"->"nh", "n"->"ng")!
		if validFinals[newFinal] {
			return false
		}
		return true
	}

	// Case 2: The syllable has vowels and NO final consonant yet (e.g., `di`, `choi`, `tai`).
	if !isVietnameseVowel(ch) {
		// `ch` is a consonant after a vowel nucleus.
		// Check 2a: Can `ch` even be the start of a valid Vietnamese final consonant?
		// Only c, m, n, p, t can start a final consonant!
		// Consonants like b, d, g, h, k, l, q, r, s, v, x, f, j, w, z can NEVER start a final consonant after a vowel!
		switch lc {
		case 'c', 'm', 'n', 'p', 't':
			// Check 2b: Even if `lc` is c/m/n/p/t, is the current vowel nucleus ALREADY closed (like `choi`, `tai`, `nhau`, `kêu`)?
			vBase := lowerBaseString(dec.vowels)
			if closedVowelNuclei[vBase] {
				// Example: `choi` + `t` -> `oi` is a closed diphthong, cannot take `t` -> SPLITS into `choi` | `t`!
				return true
			}
			return false
		default:
			// Example: `di` + `d` -> `d` cannot be a final consonant -> SPLITS into `di` | `d`!
			return true
		}
	}

	// Case 3: `ch` is another vowel after an existing vowel nucleus (e.g., `nha` + `i` -> `nhai`, or `tai` + `a` -> `tai` | `a`).
	if len(dec.vowels) >= 3 {
		return true
	}
	vBase := lowerBaseString(dec.vowels)
	if closedVowelNuclei[vBase] {
		return true
	}

	return false
}

// findToneTargetIndex returns the index within `syl` (between `dec.vowelStart` and `dec.vowelEnd-1`)
// where the Vietnamese tone mark belongs according to standard orthography.
func findToneTargetIndex(dec decomposedSyllable, modernStyle bool) int {
	vCount := len(dec.vowels)
	if vCount == 0 {
		return -1
	}
	if vCount == 1 {
		return dec.vowelStart
	}

	// Rule 1: If any vowel already carries a diacritic (ă, â, ê, ô, ơ, ư), it takes the tone!
	// If there are two (like "ươ" in "trường", "uơ"), the second one ("ơ") takes the tone!
	lastSpecial := -1
	for i, r := range dec.vowels {
		meta := runeToMeta[r]
		lb := unicode.ToLower(meta.base)
		if lb == 'ă' || lb == 'â' || lb == 'ê' || lb == 'ô' || lb == 'ơ' || lb == 'ư' {
			lastSpecial = dec.vowelStart + i
		}
	}
	if lastSpecial != -1 {
		return lastSpecial
	}

	// Rule 2: 3 vowels without diacritics (e.g., "oai", "uay", "uya") -> middle vowel takes the tone
	if vCount == 3 {
		return dec.vowelStart + 1
	}

	// Rule 3: 2 vowels without diacritics (e.g., "ai", "ao", "oa", "oe", "uy", "ia", "ua")
	// If there is a final consonant (e.g., "hoan", "toan", "quyen"), the second vowel takes the tone!
	if len(dec.final) > 0 {
		return dec.vowelStart + 1
	}

	// Open syllable with 2 vowels:
	vStr := lowerASCIIString(dec.vowels)
	if modernStyle && (vStr == "oa" || vStr == "oe" || vStr == "uy") {
		return dec.vowelStart + 1
	}
	return dec.vowelStart
}

// rebalanceTone ensures the syllable's tone is on the correct vowel after adding vowels/final consonants,
// and also normalizes "ưo" + final/i/u -> "ươ" (e.g., dduwocj -> được, truwongf -> trường, nguwoif -> người).
func rebalanceTone(syl []rune, modernStyle bool) []rune {
	dec := decompose(syl)
	if len(dec.vowels) == 0 {
		return syl
	}

	// Auto-normalize "ưo" / "uơ" based on syllable structure:
	// - When followed by a final consonant or 3rd vowel (i/u): always "ươ" (được, trường, người, thương, hươu)
	// - When in an open 2-vowel syllable (no final consonant, no 3rd vowel): always "uơ" (thuở, huơ, khuơ)
	if len(dec.vowels) >= 2 {
		if len(dec.final) > 0 || len(dec.vowels) >= 3 {
			for i := dec.vowelStart; i+1 < dec.vowelEnd; i++ {
				m1 := runeToMeta[syl[i]]
				m2 := runeToMeta[syl[i+1]]
				b1 := unicode.ToLower(m1.base)
				b2 := unicode.ToLower(m2.base)
				if (b1 == 'ư' && b2 == 'o') || (b1 == 'u' && b2 == 'ơ') {
					syl[i] = changeVowelShape(syl[i], 'ư')
					syl[i+1] = changeVowelShape(syl[i+1], 'ơ')
				}
			}
		} else if len(dec.vowels) == 2 && len(dec.final) == 0 {
			i := dec.vowelStart
			m1 := runeToMeta[syl[i]]
			m2 := runeToMeta[syl[i+1]]
			if unicode.ToLower(m1.base) == 'ư' && unicode.ToLower(m2.base) == 'o' {
				syl[i] = changeVowelShape(syl[i], 'u')
				syl[i+1] = changeVowelShape(syl[i+1], 'ơ')
			}
		}
	}

	currentTone := ToneNone
	// Scan from index 0 (including "gi"/"qu" in case tone was placed on "gì" before 'a' was typed)
	for i := 0; i < dec.vowelEnd; i++ {
		if meta, ok := runeToMeta[syl[i]]; ok && meta.tone != ToneNone {
			currentTone = meta.tone
			syl[i] = applyToneToBase(meta.base, ToneNone)
		}
	}
	if currentTone != ToneNone {
		target := findToneTargetIndex(decompose(syl), modernStyle)
		if target >= 0 {
			meta := runeToMeta[syl[target]]
			syl[target] = applyToneToBase(meta.base, currentTone)
		}
	}
	return syl
}

// tryTransform attempts to apply a Telex or VNI modifier `ch` to `oldSyl`.
// Returns (newSyllable, transformed, undone).
func (e *Engine) tryTransform(oldSyl []rune, ch rune) ([]rune, bool, bool) {
	if len(oldSyl) == 0 {
		return nil, false, false
	}

	syl := append([]rune(nil), oldSyl...)
	dec := decompose(syl)
	lc := unicode.ToLower(ch)

	useTelex := e.Cfg.Mode == ModeTelex || e.Cfg.Mode == ModeTelexVNI
	useVNI := e.Cfg.Mode == ModeVNI || e.Cfg.Mode == ModeTelexVNI

	// 1. Handle 'd' -> 'đ' anywhere in the syllable (Telex free-style: "dd...", "dodongj", "doongdj", "doongjd" -> "động") or '9' -> 'đ' (VNI)
	if (useTelex && lc == 'd' && len(dec.initial) == 1) ||
		(useVNI && lc == '9' && len(dec.initial) >= 1) {
		first := syl[0]
		prevWasD := len(e.rawHistory) >= 2 && (unicode.ToLower(e.rawHistory[len(e.rawHistory)-2]) == 'd' || e.rawHistory[len(e.rawHistory)-2] == '9')
		switch first {
		case 'd':
			syl[0] = 'đ'
			e.delayedD = len(dec.vowels) > 0
			return syl, true, false
		case 'D':
			syl[0] = 'Đ'
			e.delayedD = len(dec.vowels) > 0
			return syl, true, false
		case 'đ':
			if len(dec.vowels) == 0 || prevWasD {
				// Double-key undo: đ + d -> dd (or dod + d -> dod)
				syl[0] = 'd'
				if len(dec.vowels) == 0 {
					syl = append(syl, ch)
				}
				return syl, true, true
			}
		case 'Đ':
			if len(dec.vowels) == 0 || prevWasD {
				syl[0] = 'D'
				if len(dec.vowels) == 0 {
					syl = append(syl, ch)
				}
				return syl, true, true
			}
		}
	}

	if len(dec.vowels) == 0 {
		// Support 'w' -> 'ư' after valid Vietnamese initial consonants (e.g. "phw" -> "phư", "nhw" -> "như", "thw" -> "thư")
		// This also fixes rollover typing when 'w' is pressed 1ms before 'u' in "phức" (p-h-w-u-c-s)!
		if useTelex && lc == 'w' && len(dec.initial) > 0 {
			initLower := lowerBaseString(dec.initial)
			if validInitials[initLower] {
				if unicode.IsUpper( ch ) {
					syl = append(syl, 'Ư')
				} else {
					syl = append(syl, 'ư')
				}
				return syl, true, false
			}
		}
		return nil, false, false
	}

	// If 'u' is typed right after 'ư' that was created by shorthand/rollover 'w' (e.g. p-h-w-u-c-s -> "phức"),
	// absorb the 'u' into 'ư' so it stays "phư" instead of becoming "phưu"!
	if useTelex && lc == 'u' && len(dec.vowels) == 1 && len(dec.final) == 0 && unicode.ToLower(runeToMeta[dec.vowels[0]].base) == 'ư' {
		if len(e.rawHistory) >= 2 && unicode.ToLower(e.rawHistory[len(e.rawHistory)-2]) == 'w' {
			return syl, true, false
		}
	}

	// 2. Tone keys: s/1 (Sắc), f/2 (Huyền), r/3 (Hỏi), x/4 (Ngã), j/5 (Nặng), z/0 (Xóa dấu)
	var wantedTone Tone = -1
	isToneKey := false
	if useTelex {
		switch lc {
		case 's':
			wantedTone, isToneKey = ToneSac, true
		case 'f':
			wantedTone, isToneKey = ToneHuyen, true
		case 'r':
			wantedTone, isToneKey = ToneHoi, true
		case 'x':
			wantedTone, isToneKey = ToneNga, true
		case 'j':
			wantedTone, isToneKey = ToneNang, true
		case 'z':
			wantedTone, isToneKey = ToneNone, true
		}
	}
	if !isToneKey && useVNI {
		switch lc {
		case '1':
			wantedTone, isToneKey = ToneSac, true
		case '2':
			wantedTone, isToneKey = ToneHuyen, true
		case '3':
			wantedTone, isToneKey = ToneHoi, true
		case '4':
			wantedTone, isToneKey = ToneNga, true
		case '5':
			wantedTone, isToneKey = ToneNang, true
		case '0':
			wantedTone, isToneKey = ToneNone, true
		}
	}

	if isToneKey {
		// Check current tone on syllable (including initial "gi"/"qu" in case a tone was placed on 'i'/'u')
		curTone := ToneNone
		curToneIdx := -1
		for i := 0; i < dec.vowelEnd; i++ {
			if meta, ok := runeToMeta[syl[i]]; ok && meta.tone != ToneNone {
				curTone = meta.tone
				curToneIdx = i
				break
			}
		}

		if wantedTone == ToneNone {
			if curTone != ToneNone {
				meta := runeToMeta[syl[curToneIdx]]
				syl[curToneIdx] = applyToneToBase(meta.base, ToneNone)
				return syl, true, false
			}
			// Second-stage 'z'/'0': if syllable has no tone, strip Vietnamese vowel hats/horns/breve (ă, â, ê, ô, ơ, ư) or đ/Đ
			stripped := false
			for i, r := range syl {
				if r == 'đ' {
					syl[i] = 'd'
					stripped = true
				} else if r == 'Đ' {
					syl[i] = 'D'
					stripped = true
				} else if meta, ok := runeToMeta[r]; ok && unicode.ToLower(meta.base) != meta.ascii {
					syl[i] = changeVowelShape(r, meta.ascii)
					stripped = true
				}
			}
			if stripped {
				return syl, true, false
			}
			return nil, false, false
		}

		// Double-key undo: pressing the same tone key twice removes the tone and appends the raw key!
		if curTone == wantedTone {
			meta := runeToMeta[syl[curToneIdx]]
			syl[curToneIdx] = applyToneToBase(meta.base, ToneNone)
			syl = append(syl, ch)
			e.lastUndoKey = lc
			return syl, true, true
		}

		// Clear old tone if any
		if curToneIdx != -1 {
			meta := runeToMeta[syl[curToneIdx]]
			syl[curToneIdx] = applyToneToBase(meta.base, ToneNone)
		}

		targetIdx := findToneTargetIndex(decompose(syl), e.Cfg.ModernToneStyle)
		if targetIdx >= 0 {
			meta := runeToMeta[syl[targetIdx]]
			syl[targetIdx] = applyToneToBase(meta.base, wantedTone)
			return syl, true, false
		}
	}

	// 3. Vowel shape modifiers:
	// Telex 'a', 'e', 'o' or VNI '6' (circumflex ^ on a/e/o)
	if (useTelex && (lc == 'a' || lc == 'e' || lc == 'o')) || (useVNI && lc == '6') {
		// In Telex, if the syllable has a single vowel already closed by a stop final (c, ch, p, t) with ToneNone
		// (such as "dat" + 'a' in "data", "phot" + 'o' in "photo", "mot" + 'o' in "motor", "mop" + 'o' in "mopot"),
		// typing the same vowel after the stop consonant is a V+C+V foreign word, not a circumflex modifier!
		skipStopVCV := lc != '6' && len(dec.final) > 0 && len(dec.vowels) == 1 &&
			isStopFinal(lowerASCIIString(dec.final)) && syllableTone(syl) == ToneNone
		if !skipStopVCV {
			for i := dec.vowelEnd - 1; i >= dec.vowelStart; i-- {
				meta := runeToMeta[syl[i]]
				if lc != '6' && meta.ascii != lc {
					continue
				}
				lb := unicode.ToLower(meta.base)
				switch lb {
				case 'a', 'e', 'o':
					var newBase rune
					switch lb {
					case 'a':
						newBase = 'â'
					case 'e':
						newBase = 'ê'
					case 'o':
						newBase = 'ô'
					}
					cand := append([]rune(nil), syl...)
					cand[i] = changeVowelShape(cand[i], newBase)
					// Never apply circumflex if the resulting multi-vowel nucleus doesn't exist in Vietnamese
					// (e.g. "ngoe" + 'o' -> "ngôe" is invalid, so 'o' must append to form triphthong "ngoeo" -> "ngoẹo";
					// "ngoa" + 'o' -> "ngôa" is invalid, so 'o' must append to form triphthong "ngoao" -> "ngoào").
					if len(dec.vowels) >= 2 {
						cDec := decompose(cand)
						if !validBaseVowelClusters[lowerBaseString(cDec.vowels)] {
							continue
						}
					}
					return rebalanceTone(cand, e.Cfg.ModernToneStyle), true, false
				case 'â', 'ê', 'ô':
					// Double-key undo (e.g. aa + a -> aa, ee + e -> ee, oo + o -> oo)
					syl[i] = changeVowelShape(syl[i], meta.ascii)
					syl = append(syl, ch)
					return syl, true, true
				}
			}
		}
	}

	// 4. Telex 'w' or VNI '7' / '8' (horn ơ/ư and breve ă)
	if (useTelex && lc == 'w') || (useVNI && (lc == '7' || lc == '8')) {
		vASC := lowerASCIIString(dec.vowels)
		vBase := lowerBaseString(dec.vowels)

		// Count how many times 'w'/'7'/'8' was previously typed in rawHistory (excluding the current key `ch` which was just appended)
		prevWCount := 0
		prevWasW := false
		if len(e.rawHistory) >= 2 {
			prevKey := unicode.ToLower(e.rawHistory[len(e.rawHistory)-2])
			prevWasW = (prevKey == 'w' || prevKey == '7' || prevKey == '8')
			for _, rk := range e.rawHistory[:len(e.rawHistory)-1] {
				rl := unicode.ToLower(rk)
				if rl == 'w' || rl == '7' || rl == '8' {
					prevWCount++
				}
			}
		}

		// If vBase is ALREADY "ươ" or "uơ" because the user typed "uw" earlier and auto-normalization turned "ưo" -> "ươ"/"uơ",
		// and the user now presses a second 'w' (not immediately after the first 'w', e.g. dduwocwj, truwongwf, thuwowr),
		// treat this second 'w' as confirming "ươ"/"uơ" (swallow with no change) rather than undoing it!
		if (vBase == "ươ" || vBase == "uơ") && prevWCount == 1 && !prevWasW {
			return syl, true, false
		}

		// Undo if already has horn/breve and user pressed 'w' again immediately (or after already finished)
		if vBase == "ă" || vBase == "ơ" || vBase == "ư" || vBase == "ươ" || vBase == "uơ" ||
			(prevWasW && (strings.ContainsRune(vBase, 'ă') || strings.ContainsRune(vBase, 'ơ') || strings.ContainsRune(vBase, 'ư'))) {
			// If the single 'ư'/'Ư' was synthesized purely from shorthand 'w' (no 'u'/'U' was ever typed in rawHistory),
			// remove the synthesized 'ư' instead of fabricating a ghost 'u' (so "phww" -> "phw", "sww" -> "sw", NOT "suw")!
			shorthandU := len(dec.vowels) == 1 && vBase == "ư" &&
				!strings.ContainsAny(strings.ToLower(string(e.rawHistory)), "u")
			if shorthandU {
				syl = append(syl[:dec.vowelStart], syl[dec.vowelEnd:]...)
				syl = append(syl, ch)
				return syl, true, true
			}
			for i := dec.vowelStart; i < dec.vowelEnd; i++ {
				meta := runeToMeta[syl[i]]
				syl[i] = changeVowelShape(syl[i], meta.ascii)
			}
			syl = append(syl, ch)
			return syl, true, true
		}

		// Special pair "uo" -> "ươ" when followed by a final consonant or 3rd vowel (e.g., "truong" + "w" -> "trương", "huou" + "w" -> "hươu"),
		// or "uo" -> "uơ" in an open 2-vowel syllable (e.g., "thuo" + "w" + "r" -> "thuở", "huo" + "w" -> "huơ")!
		if strings.Contains(vASC, "uo") && lc != '8' {
			for i := dec.vowelStart; i+1 < dec.vowelEnd; i++ {
				m1 := runeToMeta[syl[i]]
				m2 := runeToMeta[syl[i+1]]
				if m1.ascii == 'u' && m2.ascii == 'o' {
					if len(dec.final) > 0 || len(dec.vowels) >= 3 {
						syl[i] = changeVowelShape(syl[i], 'ư')
						syl[i+1] = changeVowelShape(syl[i+1], 'ơ')
					} else {
						syl[i] = changeVowelShape(syl[i], 'u')
						syl[i+1] = changeVowelShape(syl[i+1], 'ơ')
					}
					return rebalanceTone(syl, e.Cfg.ModernToneStyle), true, false
				}
			}
		}

		// Single vowel modification (right-to-left search for u, o, a)
		for i := dec.vowelEnd - 1; i >= dec.vowelStart; i-- {
			meta := runeToMeta[syl[i]]
			if lc == '7' && meta.ascii == 'a' {
				continue
			}
			if lc == '8' && meta.ascii != 'a' {
				continue
			}
			switch meta.ascii {
			case 'a':
				// In "ua" (like "mua" + "w" -> "mưa"), 'u' takes the horn, not 'a' (unless "qua" + "w" -> "quă" where 'u' is in initial)
				if i > dec.vowelStart && runeToMeta[syl[i-1]].ascii == 'u' && len(dec.final) == 0 {
					syl[i-1] = changeVowelShape(syl[i-1], 'ư')
					return rebalanceTone(syl, e.Cfg.ModernToneStyle), true, false
				}
				syl[i] = changeVowelShape(syl[i], 'ă')
				return rebalanceTone(syl, e.Cfg.ModernToneStyle), true, false
			case 'o':
				syl[i] = changeVowelShape(syl[i], 'ơ')
				return rebalanceTone(syl, e.Cfg.ModernToneStyle), true, false
			case 'u':
				syl[i] = changeVowelShape(syl[i], 'ư')
				return rebalanceTone(syl, e.Cfg.ModernToneStyle), true, false
			}
		}
	}

	//Also rebalance tone if user just added a vowel or final consonant?
	//Wait: what if user typed "ho" + "f" -> "hò", and then typed "a" -> should become "hòa" or "hoà", and then typed "n" -> MUST become "hoàn"!
	if isVietnameseVowel(ch) || (len(dec.vowels) > 0 && validFinals[lowerASCIIString(dec.final)+string(lc)]) {
		candidate := append(append([]rune(nil), oldSyl...), ch)
		rebalanced := rebalanceTone(append([]rune(nil), candidate...), e.Cfg.ModernToneStyle)
		if string(rebalanced) != string(candidate) {
			return rebalanced, true, false
		}
	}

	return nil, false, false
}
