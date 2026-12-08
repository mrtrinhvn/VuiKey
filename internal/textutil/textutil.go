package textutil

import (
	"fmt"
	"strings"
	"unicode"
)

// Encoding represents a Vietnamese character encoding.
type Encoding int

const (
	EncAuto Encoding = iota
	EncUnicodeNFC
	EncTCVN3
	EncVNI
	EncUnicodeNFD
)

func (e Encoding) String() string {
	switch e {
	case EncAuto:
		return "Tự động nhận diện"
	case EncUnicodeNFC:
		return "Unicode (Dựng sẵn)"
	case EncTCVN3:
		return "TCVN3 (ABC)"
	case EncVNI:
		return "VNI Windows"
	case EncUnicodeNFD:
		return "Unicode tổ hợp (NFD)"
	default:
		return "Unicode (Dựng sẵn)"
	}
}

// ParseEncoding parses CLI/config encoding names into Encoding.
func ParseEncoding(name string) (Encoding, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "auto":
		return EncAuto, true
	case "unicode", "nfc", "unicode-nfc", "utf8", "utf-8":
		return EncUnicodeNFC, true
	case "tcvn3", "tcvn", "abc", "vntime":
		return EncTCVN3, true
	case "vni", "vni-win", "vni-windows":
		return EncVNI, true
	case "nfd", "unicode-nfd", "tohop", "to-hop":
		return EncUnicodeNFD, true
	default:
		return EncAuto, false
	}
}

// TextStats holds basic text metrics.
type TextStats struct {
	Chars        int
	CharsNoSpace int
	Words        int
	Lines        int
}

type vowelInfo struct {
	nfc   rune
	ascii rune // 'a', 'e', 'i', 'o', 'u', 'y', 'A', 'E', 'I', 'O', 'U', 'Y'
	shape rune // 0, '\u0302' (^), '\u0306' (breve), '\u031B' (horn)
	tone  rune // 0, '\u0301' (sac), '\u0300' (huyen), '\u0309' (hoi), '\u0303' (nga), '\u0323' (nang)
}

var (
	nfcToInfo      = map[rune]vowelInfo{}
	keyToNFC       = map[[3]rune]rune{} // [ascii, shape, tone] -> nfc
	stripMap       = map[rune]rune{}
	tcvn3ToUnicode = map[rune]rune{}
	unicodeToTCVN3 = map[rune]rune{}
	vni2ToUnicode  = map[[2]rune]rune{}
	vni1ToUnicode  = map[rune]rune{}
	unicodeToVNI   = map[rune]string{}
)

func init() {
	type shapeDef struct {
		base  rune
		ascii rune
		shape rune
		tones [5]rune // sac, huyen, hoi, nga, nang
	}
	toneMarks := [5]rune{'\u0301', '\u0300', '\u0309', '\u0303', '\u0323'}

	defs := []shapeDef{
		{'a', 'a', 0, [5]rune{'á', 'à', 'ả', 'ã', 'ạ'}},
		{'ă', 'a', '\u0306', [5]rune{'ắ', 'ằ', 'ẳ', 'ẵ', 'ặ'}},
		{'â', 'a', '\u0302', [5]rune{'ấ', 'ầ', 'ẩ', 'ẫ', 'ậ'}},
		{'e', 'e', 0, [5]rune{'é', 'è', 'ẻ', 'ẽ', 'ẹ'}},
		{'ê', 'e', '\u0302', [5]rune{'ế', 'ề', 'ể', 'ễ', 'ệ'}},
		{'i', 'i', 0, [5]rune{'í', 'ì', 'ỉ', 'ĩ', 'ị'}},
		{'o', 'o', 0, [5]rune{'ó', 'ò', 'ỏ', 'õ', 'ọ'}},
		{'ô', 'o', '\u0302', [5]rune{'ố', 'ồ', 'ổ', 'ỗ', 'ộ'}},
		{'ơ', 'o', '\u031B', [5]rune{'ớ', 'ờ', 'ở', 'ỡ', 'ợ'}},
		{'u', 'u', 0, [5]rune{'ú', 'ù', 'ủ', 'ũ', 'ụ'}},
		{'ư', 'u', '\u031B', [5]rune{'ứ', 'ừ', 'ử', 'ữ', 'ự'}},
		{'y', 'y', 0, [5]rune{'ý', 'ỳ', 'ỷ', 'ỹ', 'ỵ'}},

		{'A', 'A', 0, [5]rune{'Á', 'À', 'Ả', 'Ã', 'Ạ'}},
		{'Ă', 'A', '\u0306', [5]rune{'Ắ', 'Ằ', 'Ẳ', 'Ẵ', 'Ặ'}},
		{'Â', 'A', '\u0302', [5]rune{'Ấ', 'Ầ', 'Ẩ', 'Ẫ', 'Ậ'}},
		{'E', 'E', 0, [5]rune{'É', 'È', 'Ẻ', 'Ẽ', 'Ẹ'}},
		{'Ê', 'E', '\u0302', [5]rune{'Ế', 'Ề', 'Ể', 'Ễ', 'Ệ'}},
		{'I', 'I', 0, [5]rune{'Í', 'Ì', 'Ỉ', 'Ĩ', 'Ị'}},
		{'O', 'O', 0, [5]rune{'Ó', 'Ò', 'Ỏ', 'Õ', 'Ọ'}},
		{'Ô', 'O', '\u0302', [5]rune{'Ố', 'Ồ', 'Ổ', 'Ỗ', 'Ộ'}},
		{'Ơ', 'O', '\u031B', [5]rune{'Ớ', 'Ờ', 'Ở', 'Ỡ', 'Ợ'}},
		{'U', 'U', 0, [5]rune{'Ú', 'Ù', 'Ủ', 'Ũ', 'Ụ'}},
		{'Ư', 'U', '\u031B', [5]rune{'Ứ', 'Ừ', 'Ử', 'Ữ', 'Ự'}},
		{'Y', 'Y', 0, [5]rune{'Ý', 'Ỳ', 'Ỷ', 'Ỹ', 'Ỵ'}},
	}

	for _, d := range defs {
		infoBase := vowelInfo{nfc: d.base, ascii: d.ascii, shape: d.shape, tone: 0}
		nfcToInfo[d.base] = infoBase
		keyToNFC[[3]rune{d.ascii, d.shape, 0}] = d.base
		if d.base != d.ascii {
			stripMap[d.base] = d.ascii
		}
		for i, tr := range d.tones {
			tm := toneMarks[i]
			info := vowelInfo{nfc: tr, ascii: d.ascii, shape: d.shape, tone: tm}
			nfcToInfo[tr] = info
			keyToNFC[[3]rune{d.ascii, d.shape, tm}] = tr
			stripMap[tr] = d.ascii
		}
	}
	stripMap['đ'] = 'd'
	stripMap['Đ'] = 'D'

	// TCVN3 (ABC - TCVN 5712:1993) tables
	tcvn3Pairs := []struct {
		code rune
		uni  rune
	}{
		// Uppercase untoned bases
		{0xA1, 'Ă'}, {0xA2, 'Â'}, {0xA3, 'Ê'}, {0xA4, 'Ô'}, {0xA5, 'Ơ'}, {0xA6, 'Ư'}, {0xA7, 'Đ'},
		// Lowercase untoned bases
		{0xA8, 'ă'}, {0xA9, 'â'}, {0xAA, 'ê'}, {0xAB, 'ô'}, {0xAC, 'ơ'}, {0xAD, 'ư'}, {0xAE, 'đ'},
		// a
		{0xB5, 'à'}, {0xB6, 'ả'}, {0xB7, 'ã'}, {0xB8, 'á'}, {0xB9, 'ạ'},
		// ă
		{0xBB, 'ằ'}, {0xBC, 'ẳ'}, {0xBD, 'ẵ'}, {0xBE, 'ắ'}, {0xC6, 'ặ'},
		// â
		{0xC7, 'ầ'}, {0xC8, 'ẩ'}, {0xC9, 'ẫ'}, {0xCA, 'ấ'}, {0xCB, 'ậ'},
		// e
		{0xCC, 'è'}, {0xCE, 'ẻ'}, {0xCF, 'ẽ'}, {0xD0, 'é'}, {0xD1, 'ẹ'},
		// ê
		{0xD2, 'ề'}, {0xD3, 'ể'}, {0xD4, 'ễ'}, {0xD5, 'ế'}, {0xD6, 'ệ'},
		// i
		{0xD7, 'ì'}, {0xD8, 'ỉ'}, {0xDC, 'ĩ'}, {0xDD, 'í'}, {0xDE, 'ị'},
		// o
		{0xDF, 'ò'}, {0xE1, 'ỏ'}, {0xE2, 'õ'}, {0xE3, 'ó'}, {0xE4, 'ọ'},
		// ô
		{0xE5, 'ồ'}, {0xE6, 'ổ'}, {0xE7, 'ỗ'}, {0xE8, 'ố'}, {0xE9, 'ộ'},
		// ơ
		{0xEA, 'ờ'}, {0xEB, 'ở'}, {0xEC, 'ỡ'}, {0xED, 'ớ'}, {0xEE, 'ợ'},
		// u
		{0xEF, 'ù'}, {0xF1, 'ủ'}, {0xF2, 'ũ'}, {0xF3, 'ú'}, {0xF4, 'ụ'},
		// ư
		{0xF5, 'ừ'}, {0xF6, 'ử'}, {0xF7, 'ữ'}, {0xF8, 'ứ'}, {0xF9, 'ự'},
		// y
		{0xFA, 'ỳ'}, {0xFB, 'ỷ'}, {0xFC, 'ỹ'}, {0xFD, 'ý'}, {0xFE, 'ỵ'},
	}
	for _, p := range tcvn3Pairs {
		tcvn3ToUnicode[p.code] = p.uni
		unicodeToTCVN3[p.uni] = p.code
	}
	// Standard .VnTime convention maps uppercase accented vowels to lowercase TCVN3 codepoints
	for uni, info := range nfcToInfo {
		if unicode.IsUpper(uni) && info.tone != 0 {
			if code, ok := unicodeToTCVN3[unicode.ToLower(uni)]; ok {
				unicodeToTCVN3[uni] = code
			}
		}
	}

	// VNI Windows tables
	vniToneLower := [5]rune{'\u00F9', '\u00F8', '\u00FB', '\u00F5', '\u00EF'} // sac, huyen, hoi, nga, nang
	vniToneUpper := [5]rune{'\u00D9', '\u00D8', '\u00DB', '\u00D5', '\u00CF'}
	vniBreveLower := [6]rune{'\u00EA', '\u00E9', '\u00E8', '\u00FA', '\u00FC', '\u00EB'} // none, sac, huyen, hoi, nga, nang
	vniBreveUpper := [6]rune{'\u00CA', '\u00C9', '\u00C8', '\u00DA', '\u00DC', '\u00CB'}
	vniCircLower := [6]rune{'\u00E2', '\u00E1', '\u00E0', '\u00E5', '\u00E3', '\u00E4'} // none, sac, huyen, hoi, nga, nang
	vniCircUpper := [6]rune{'\u00C2', '\u00C1', '\u00C0', '\u00C5', '\u00C3', '\u00C4'}

	addVNI2 := func(b, suf, uni rune) {
		vni2ToUnicode[[2]rune{b, suf}] = uni
		unicodeToVNI[uni] = string([]rune{b, suf})
	}
	addVNI1 := func(code, uni rune) {
		vni1ToUnicode[code] = uni
		unicodeToVNI[uni] = string(code)
	}

	// a, e, o, u + tones
	for i, u := range []rune{'á', 'à', 'ả', 'ã', 'ạ'} {
		addVNI2('a', vniToneLower[i], u)
	}
	for i, u := range []rune{'Á', 'À', 'Ả', 'Ã', 'Ạ'} {
		addVNI2('A', vniToneUpper[i], u)
	}
	for i, u := range []rune{'é', 'è', 'ẻ', 'ẽ', 'ẹ'} {
		addVNI2('e', vniToneLower[i], u)
	}
	for i, u := range []rune{'É', 'È', 'Ẻ', 'Ẽ', 'Ẹ'} {
		addVNI2('E', vniToneUpper[i], u)
	}
	for i, u := range []rune{'ó', 'ò', 'ỏ', 'õ', 'ọ'} {
		addVNI2('o', vniToneLower[i], u)
	}
	for i, u := range []rune{'Ó', 'Ò', 'Ỏ', 'Õ', 'Ọ'} {
		addVNI2('O', vniToneUpper[i], u)
	}
	for i, u := range []rune{'ú', 'ù', 'ủ', 'ũ', 'ụ'} {
		addVNI2('u', vniToneLower[i], u)
	}
	for i, u := range []rune{'Ú', 'Ù', 'Ủ', 'Ũ', 'Ụ'} {
		addVNI2('U', vniToneUpper[i], u)
	}

	// ă / Ă
	for i, u := range []rune{'ă', 'ắ', 'ằ', 'ẳ', 'ẵ', 'ặ'} {
		addVNI2('a', vniBreveLower[i], u)
	}
	for i, u := range []rune{'Ă', 'Ắ', 'Ằ', 'Ẳ', 'Ẵ', 'Ặ'} {
		addVNI2('A', vniBreveUpper[i], u)
	}

	// â, ê, ô & uppercase
	for i, u := range []rune{'â', 'ấ', 'ầ', 'ẩ', 'ẫ', 'ậ'} {
		addVNI2('a', vniCircLower[i], u)
	}
	for i, u := range []rune{'Â', 'Ấ', 'Ầ', 'Ẩ', 'Ẫ', 'Ậ'} {
		addVNI2('A', vniCircUpper[i], u)
	}
	for i, u := range []rune{'ê', 'ế', 'ề', 'ể', 'ễ', 'ệ'} {
		addVNI2('e', vniCircLower[i], u)
	}
	for i, u := range []rune{'Ê', 'Ế', 'Ề', 'Ể', 'Ễ', 'Ệ'} {
		addVNI2('E', vniCircUpper[i], u)
	}
	for i, u := range []rune{'ô', 'ố', 'ồ', 'ổ', 'ỗ', 'ộ'} {
		addVNI2('o', vniCircLower[i], u)
	}
	for i, u := range []rune{'Ô', 'Ố', 'Ồ', 'Ổ', 'Ỗ', 'Ộ'} {
		addVNI2('O', vniCircUpper[i], u)
	}

	// ơ / Ơ + tones
	addVNI1('\u00F4', 'ơ')
	addVNI1('\u00D4', 'Ơ')
	for i, u := range []rune{'ớ', 'ờ', 'ở', 'ỡ', 'ợ'} {
		addVNI2('\u00F4', vniToneLower[i], u)
	}
	for i, u := range []rune{'Ớ', 'Ờ', 'Ở', 'Ỡ', 'Ợ'} {
		addVNI2('\u00D4', vniToneUpper[i], u)
	}

	// ư / Ư + tones
	addVNI1('\u00F6', 'ư')
	addVNI1('\u00D6', 'Ư')
	for i, u := range []rune{'ứ', 'ừ', 'ử', 'ữ', 'ự'} {
		addVNI2('\u00F6', vniToneLower[i], u)
	}
	for i, u := range []rune{'Ứ', 'Ừ', 'Ử', 'Ữ', 'Ự'} {
		addVNI2('\u00D6', vniToneUpper[i], u)
	}

	// y / Y + tones (ỵ/Ỵ are single-rune in VNI Windows)
	for i, u := range []rune{'ý', 'ỳ', 'ỷ', 'ỹ'} {
		addVNI2('y', vniToneLower[i], u)
	}
	for i, u := range []rune{'Ý', 'Ỳ', 'Ỷ', 'Ỹ'} {
		addVNI2('Y', vniToneUpper[i], u)
	}
	vni2ToUnicode[[2]rune{'y', '\u00EF'}] = 'ỵ'
	vni2ToUnicode[[2]rune{'Y', '\u00CF'}] = 'Ỵ'
	addVNI1('\u00EE', 'ỵ')
	addVNI1('\u00CE', 'Ỵ')

	// i / I + tones
	addVNI1('\u00ED', 'í')
	addVNI1('\u00EC', 'ì')
	addVNI1('\u00E6', 'ỉ')
	addVNI1('\u00F3', 'ĩ')
	addVNI1('\u00F2', 'ị')
	addVNI1('\u00CD', 'Í')
	addVNI1('\u00CC', 'Ì')
	addVNI1('\u00C6', 'Ỉ')
	addVNI1('\u00D3', 'Ĩ')
	addVNI1('\u00D2', 'Ị')

	// đ / Đ
	addVNI1('\u00F1', 'đ')
	addVNI1('\u00D1', 'Đ')
}

func isShapeMark(r rune) bool {
	return r == '\u0302' || r == '\u0306' || r == '\u031B'
}

func isToneMark(r rune) bool {
	return r == '\u0301' || r == '\u0300' || r == '\u0309' || r == '\u0303' || r == '\u0323'
}

func isCombiningMark(r rune) bool {
	return r >= 0x0300 && r <= 0x036F
}

// NormalizeNFC composes Vietnamese NFD sequences (in any combining mark order) into precomposed NFC runes.
func NormalizeNFC(s string) string {
	runes := []rune(s)
	out := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		info, ok := nfcToInfo[r]
		if !ok {
			out = append(out, r)
			continue
		}
		shape := info.shape
		tone := info.tone
		j := i + 1
		consumed := false
		for j < len(runes) {
			m := runes[j]
			if isShapeMark(m) && shape == 0 {
				if _, exists := keyToNFC[[3]rune{info.ascii, m, tone}]; exists {
					shape = m
					consumed = true
					j++
					continue
				}
			}
			if isToneMark(m) && tone == 0 {
				if _, exists := keyToNFC[[3]rune{info.ascii, shape, m}]; exists {
					tone = m
					consumed = true
					j++
					continue
				}
			}
			break
		}
		if consumed {
			if composed, exists := keyToNFC[[3]rune{info.ascii, shape, tone}]; exists {
				out = append(out, composed)
				i = j - 1
				continue
			}
		}
		out = append(out, r)
	}
	return string(out)
}

// ToNFD decomposes precomposed Vietnamese NFC vowels into base ASCII letter + combining marks.
func ToNFD(s string) string {
	nfc := NormalizeNFC(s)
	var b strings.Builder
	b.Grow(len(nfc) * 2)
	for _, r := range nfc {
		if info, ok := nfcToInfo[r]; ok && (info.shape != 0 || info.tone != 0) {
			b.WriteRune(info.ascii)
			if info.shape != 0 {
				b.WriteRune(info.shape)
			}
			if info.tone != 0 {
				b.WriteRune(info.tone)
			}
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// RemoveDiacritics strips Vietnamese accents/diacritics and combining marks while preserving case and punctuation.
func RemoveDiacritics(s string) string {
	nfc := NormalizeNFC(s)
	var b strings.Builder
	b.Grow(len(nfc))
	for _, r := range nfc {
		if isCombiningMark(r) {
			continue
		}
		if mapped, ok := stripMap[r]; ok {
			b.WriteRune(mapped)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ToUpper converts Vietnamese text to uppercase (normalizing NFD->NFC first).
func ToUpper(s string) string {
	return strings.ToUpper(NormalizeNFC(s))
}

// ToLower converts Vietnamese text to lowercase (normalizing NFD->NFC first).
func ToLower(s string) string {
	return strings.ToLower(NormalizeNFC(s))
}

// ToTitleWords capitalizes the first letter of each word and lowercases the rest.
func ToTitleWords(s string) string {
	runes := []rune(NormalizeNFC(s))
	out := make([]rune, len(runes))
	var prev rune
	for i, r := range runes {
		isWordStart := i == 0 || (!unicode.IsLetter(prev) && !unicode.IsDigit(prev))
		if unicode.IsLetter(r) {
			if isWordStart {
				out[i] = unicode.ToUpper(r)
			} else {
				out[i] = unicode.ToLower(r)
			}
		} else {
			out[i] = r
		}
		prev = r
	}
	return string(out)
}

// ToSentenceCase capitalizes the first letter of each sentence while lowercasing other letters.
func ToSentenceCase(s string) string {
	runes := []rune(strings.ToLower(NormalizeNFC(s)))
	out := make([]rune, len(runes))
	capNext := true
	for i, r := range runes {
		if r == '\n' || r == '\r' || r == '.' || r == '!' || r == '?' || r == '…' {
			out[i] = r
			capNext = true
			continue
		}
		if capNext {
			if unicode.IsSpace(r) || r == '"' || r == '\'' || r == '“' || r == '‘' || r == '(' || r == '[' || r == '-' {
				out[i] = r
				continue
			}
			if unicode.IsLetter(r) {
				out[i] = unicode.ToUpper(r)
				capNext = false
				continue
			}
			capNext = false
		}
		out[i] = r
	}
	return string(out)
}

// ToggleCase flips uppercase letters to lowercase and vice versa (CapsLock rescue).
func ToggleCase(s string) string {
	runes := []rune(NormalizeNFC(s))
	out := make([]rune, len(runes))
	for i, r := range runes {
		if unicode.IsUpper(r) {
			out[i] = unicode.ToLower(r)
		} else if unicode.IsLower(r) {
			out[i] = unicode.ToUpper(r)
		} else {
			out[i] = r
		}
	}
	return string(out)
}

// DetectEncoding guesses whether text is Unicode NFD, Unicode NFC, VNI Windows, or TCVN3.
func DetectEncoding(s string) Encoding {
	runes := []rune(s)
	hasNFD := false
	hasUniVN := false
	for _, r := range runes {
		if isShapeMark(r) || isToneMark(r) {
			hasNFD = true
		} else if (r >= 0x0102 && r <= 0x01B0) || (r >= 0x1EA0 && r <= 0x1EF9) || r == 'đ' || r == 'Đ' {
			hasUniVN = true
		}
	}
	if hasNFD {
		return EncUnicodeNFD
	}
	if hasUniVN {
		return EncUnicodeNFC
	}

	vniScore := 0
	tcvnScore := 0
	for i := 0; i < len(runes); i++ {
		if i+1 < len(runes) {
			if _, ok := vni2ToUnicode[[2]rune{runes[i], runes[i+1]}]; ok {
				vniScore += 5
				i++
				continue
			}
		}
		r := runes[i]
		if r == '\u00F4' || r == '\u00F6' || r == '\u00F1' || r == '\u00D4' || r == '\u00D6' || r == '\u00D1' ||
			r == '\u00EE' || r == '\u00CE' || r == '\u00CD' || r == '\u00CC' || r == '\u00ED' || r == '\u00EC' {
			vniScore++
		}
		if _, ok := tcvn3ToUnicode[r]; ok {
			if (r >= 0xA1 && r <= 0xAE) || (r >= 0xB5 && r <= 0xBE) || (r >= 0xC7 && r <= 0xDE) || (r >= 0xF5 && r <= 0xFE) {
				tcvnScore += 3
			} else {
				tcvnScore++
			}
		}
	}

	if vniScore > tcvnScore && vniScore > 0 {
		return EncVNI
	}
	if tcvnScore > 0 {
		return EncTCVN3
	}
	return EncUnicodeNFC
}

func decodeTCVN3(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if u, ok := tcvn3ToUnicode[r]; ok {
			b.WriteRune(u)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func encodeTCVN3(s string) string {
	nfc := NormalizeNFC(s)
	var b strings.Builder
	b.Grow(len(nfc))
	for _, r := range nfc {
		if c, ok := unicodeToTCVN3[r]; ok {
			b.WriteRune(c)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func decodeVNI(s string) string {
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(runes); i++ {
		if i+1 < len(runes) {
			if u, ok := vni2ToUnicode[[2]rune{runes[i], runes[i+1]}]; ok {
				b.WriteRune(u)
				i++
				continue
			}
		}
		if u, ok := vni1ToUnicode[runes[i]]; ok {
			b.WriteRune(u)
		} else {
			b.WriteRune(runes[i])
		}
	}
	return b.String()
}

func encodeVNI(s string) string {
	nfc := NormalizeNFC(s)
	var b strings.Builder
	b.Grow(len(nfc) * 2)
	for _, r := range nfc {
		if v, ok := unicodeToVNI[r]; ok {
			b.WriteString(v)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ConvertEncoding converts Vietnamese text between Unicode NFC, TCVN3, VNI Windows, and Unicode NFD.
func ConvertEncoding(s string, from, to Encoding) string {
	if from == EncAuto {
		from = DetectEncoding(s)
	}
	var uni string
	switch from {
	case EncUnicodeNFC:
		uni = NormalizeNFC(s)
	case EncUnicodeNFD:
		uni = NormalizeNFC(s)
	case EncTCVN3:
		uni = decodeTCVN3(s)
	case EncVNI:
		uni = decodeVNI(s)
	default:
		uni = NormalizeNFC(s)
	}

	switch to {
	case EncUnicodeNFC:
		return uni
	case EncUnicodeNFD:
		return ToNFD(uni)
	case EncTCVN3:
		return encodeTCVN3(uni)
	case EncVNI:
		return encodeVNI(uni)
	default:
		return uni
	}
}

type toneStylePair struct {
	oldPair string
	modPair string
}

var toneStylePairs = []toneStylePair{
	{"òa", "oà"}, {"óa", "oá"}, {"ỏa", "oả"}, {"õa", "oã"}, {"ọa", "oạ"},
	{"òe", "oè"}, {"óe", "oé"}, {"ỏe", "oẻ"}, {"õe", "oẽ"}, {"ọe", "oẹ"},
	{"ùy", "uỳ"}, {"úy", "uý"}, {"ủy", "uỷ"}, {"ũy", "uỹ"}, {"ụy", "uỵ"},
}

func matchPairCase(template []rune, targetLower string) []rune {
	tr := []rune(targetLower)
	out := make([]rune, len(tr))
	for i := range tr {
		if i < len(template) && unicode.IsUpper(template[i]) {
			out[i] = unicode.ToUpper(tr[i])
		} else {
			out[i] = tr[i]
		}
	}
	return out
}

func convertWordToneStyle(word []rune, modern bool) []rune {
	n := len(word)
	if n < 2 {
		return word
	}
	// Never shift tone off 'y' in "quý", "quỷ", "quỹ", "quỵ", "quỳ" because "qu" is an onset consonant
	if n >= 3 && unicode.ToLower(word[0]) == 'q' && unicode.ToLower(word[1]) == 'u' {
		return word
	}
	tailLower := strings.ToLower(string(word[n-2:]))
	for _, p := range toneStylePairs {
		src, dst := p.oldPair, p.modPair
		if !modern {
			src, dst = p.modPair, p.oldPair
		}
		if tailLower == src {
			// Avoid 3-vowel chains like "uoa" where the preceding char is already a vowel
			if n >= 3 {
				if _, isPrevVowel := nfcToInfo[word[n-3]]; isPrevVowel {
					return word
				}
			}
			replaced := matchPairCase(word[n-2:], dst)
			out := append([]rune(nil), word[:n-2]...)
			out = append(out, replaced...)
			return out
		}
	}
	return word
}

// NormalizeToneStyle converts open oa/oe/uy tone placement between old (òa, úy) and modern (oà, uý) styles.
func NormalizeToneStyle(s string, modern bool) string {
	runes := []rune(NormalizeNFC(s))
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(runes); {
		if !unicode.IsLetter(runes[i]) {
			b.WriteRune(runes[i])
			i++
			continue
		}
		j := i
		for j < len(runes) && unicode.IsLetter(runes[j]) {
			j++
		}
		converted := convertWordToneStyle(runes[i:j], modern)
		for _, r := range converted {
			b.WriteRune(r)
		}
		i = j
	}
	return b.String()
}

// CleanWhitespace normalizes CRLF, collapses repeated spaces/tabs, removes spaces before punctuation, and limits blank lines.
func CleanWhitespace(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	rawLines := strings.Split(s, "\n")
	var outLines []string
	emptyStreak := 0

	for _, line := range rawLines {
		fields := strings.Fields(line)
		cleaned := strings.Join(fields, " ")
		if cleaned == "" {
			emptyStreak++
			if emptyStreak <= 1 && len(outLines) > 0 {
				outLines = append(outLines, "")
			}
			continue
		}
		emptyStreak = 0

		// Remove single space immediately before closing punctuation
		var b strings.Builder
		b.Grow(len(cleaned))
		runes := []rune(cleaned)
		for i := 0; i < len(runes); i++ {
			if runes[i] == ' ' && i+1 < len(runes) {
				next := runes[i+1]
				if next == ',' || next == '.' || next == ';' || next == ':' || next == '!' || next == '?' || next == ')' || next == ']' {
					continue
				}
			}
			b.WriteRune(runes[i])
		}
		outLines = append(outLines, b.String())
	}

	for len(outLines) > 0 && outLines[len(outLines)-1] == "" {
		outLines = outLines[:len(outLines)-1]
	}
	return strings.Join(outLines, "\n")
}

// ToSlug builds a URL-friendly ASCII SEO slug from Vietnamese text.
func ToSlug(s string) string {
	ascii := strings.ToLower(RemoveDiacritics(s))
	var b strings.Builder
	b.Grow(len(ascii))
	lastDash := true // avoids leading '-'
	for _, r := range ascii {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// AnalyzeStats computes character, non-space character, word, and line counts.
func AnalyzeStats(s string) TextStats {
	if s == "" {
		return TextStats{}
	}
	runes := []rune(NormalizeNFC(s))
	noSpace := 0
	for _, r := range runes {
		if !unicode.IsSpace(r) {
			noSpace++
		}
	}
	lines := strings.Count(strings.ReplaceAll(s, "\r\n", "\n"), "\n") + 1
	return TextStats{
		Chars:        len(runes),
		CharsNoSpace: noSpace,
		Words:        len(strings.Fields(s)),
		Lines:        lines,
	}
}

// ApplyAction dispatches a named transformation action and returns (result, humanLabel, error).
func ApplyAction(action, text string) (string, string, error) {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "strip", "bo-dau", "remove-diacritics":
		return RemoveDiacritics(text), "Bỏ dấu Tiếng Việt", nil
	case "upper", "uppercase", "hoa":
		return ToUpper(text), "Chuyển sang IN HOA", nil
	case "lower", "lowercase", "thuong":
		return ToLower(text), "Chuyển sang chữ thường", nil
	case "title", "titlecase", "dau-tu":
		return ToTitleWords(text), "Viết Hoa Đầu Mỗi Từ", nil
	case "sentence", "sentencecase", "dau-cau":
		return ToSentenceCase(text), "Viết hoa đầu câu", nil
	case "toggle", "invert", "dao-hoa-thuong":
		return ToggleCase(text), "Đảo chữ HOA ⇄ thường", nil
	case "slug":
		return ToSlug(text), "Tạo URL Slug SEO", nil
	case "clean", "don-khoang-trang":
		return CleanWhitespace(text), "Dọn khoảng trắng thừa", nil
	case "tone-modern", "dau-moi":
		return NormalizeToneStyle(text, true), "Chuẩn hóa dấu kiểu mới (oà, uý)", nil
	case "tone-old", "dau-cu":
		return NormalizeToneStyle(text, false), "Chuẩn hóa dấu kiểu cũ (òa, úy)", nil
	case "to-unicode", "auto-to-unicode":
		det := DetectEncoding(text)
		return ConvertEncoding(text, det, EncUnicodeNFC), fmt.Sprintf("Chuyển %s ➔ Unicode", det.String()), nil
	case "tcvn3-to-unicode":
		return ConvertEncoding(text, EncTCVN3, EncUnicodeNFC), "Chuyển TCVN3 (ABC) ➔ Unicode", nil
	case "vni-to-unicode":
		return ConvertEncoding(text, EncVNI, EncUnicodeNFC), "Chuyển VNI Windows ➔ Unicode", nil
	case "unicode-to-tcvn3":
		return ConvertEncoding(text, EncUnicodeNFC, EncTCVN3), "Chuyển Unicode ➔ TCVN3 (ABC)", nil
	case "unicode-to-vni":
		return ConvertEncoding(text, EncUnicodeNFC, EncVNI), "Chuyển Unicode ➔ VNI Windows", nil
	case "nfd-to-nfc", "nfc":
		return NormalizeNFC(text), "Chuẩn hóa Unicode dựng sẵn (NFC)", nil
	case "nfd":
		return ToNFD(text), "Chuyển sang Unicode tổ hợp (NFD)", nil
	default:
		return "", "", fmt.Errorf("unknown textutil action %q", action)
	}
}
