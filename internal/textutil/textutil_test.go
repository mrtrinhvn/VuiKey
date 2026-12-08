package textutil

import (
	"strings"
	"testing"
)

func TestNormalizeNFCAndToNFD(t *testing.T) {
	// Standard Vietnamese NFD (shape then tone)
	nfd1 := "Tie\u0302\u0301ng Vie\u0323\u0302t O\u031B\u0309 \u0111e\u0323p"
	// Alternate combining order (tone then shape)
	nfd2 := "Tie\u0301\u0302ng Vie\u0323\u0302t O\u0309\u031B \u0111e\u0323p"
	// Pre-shaped + combining tone
	mixed := "Tiê\u0301ng Viê\u0323t Ở đẹp"
	want := "Tiếng Việt Ở đẹp"

	if got := NormalizeNFC(nfd1); got != want {
		t.Fatalf("NormalizeNFC(nfd1) = %q, want %q", got, want)
	}
	if got := NormalizeNFC(nfd2); got != want {
		t.Fatalf("NormalizeNFC(nfd2) = %q, want %q", got, want)
	}
	if got := NormalizeNFC(mixed); got != want {
		t.Fatalf("NormalizeNFC(mixed) = %q, want %q", got, want)
	}

	// Round-trip all 132+ Vietnamese vowels through ToNFD -> NormalizeNFC
	pangram := "Ăă Ââ Êê Ôô Ơơ Ưư Đđ áàảãạ ắằẳẵặ ấầẩẫậ éèẻẽẹ ếềểễệ íìỉĩị óòỏõọ ốồổỗộ ớờởỡợ úùủũụ ứừửữự ýỳỷỹỵ ÁÀẢÃẠ ẮẰẲẴẶ ẤẦẨẪẬ ÉÈẺẼẸ ẾỀỂỄỆ ÍÌỈĨỊ ÓÒỎÕỌ ỐỒỔỖỘ ỚỜỞỠỢ ÚÙỦŨỤ ỨỪỬỮỰ ÝỲỶỸỴ"
	nfd := ToNFD(pangram)
	if nfd == pangram {
		t.Fatalf("expected ToNFD to decompose Vietnamese vowels")
	}
	if roundtrip := NormalizeNFC(nfd); roundtrip != pangram {
		t.Fatalf("NFD->NFC roundtrip mismatch:\ngot:  %q\nwant: %q", roundtrip, pangram)
	}
}

func TestRemoveDiacritics(t *testing.T) {
	in := "Bộ Gõ Tiếng Việt VuiKey — ĐẬM ĐÀ BẢN SẮC 2026! 🚀 (e\u0302\u0301p)"
	want := "Bo Go Tieng Viet VuiKey — DAM DA BAN SAC 2026! 🚀 (ep)"
	if got := RemoveDiacritics(in); got != want {
		t.Fatalf("RemoveDiacritics = %q, want %q", got, want)
	}
}

func TestCaseConversions(t *testing.T) {
	if got := ToUpper("Tiếng Việt đẹp"); got != "TIẾNG VIỆT ĐẸP" {
		t.Fatalf("ToUpper = %q", got)
	}
	if got := ToLower("TIẾNG VIỆT ĐẸP"); got != "tiếng việt đẹp" {
		t.Fatalf("ToLower = %q", got)
	}
	if got := ToTitleWords("công ty TNHH eChip — đường Độc Lập 2026"); got != "Công Ty Tnhh Echip — Đường Độc Lập 2026" {
		t.Fatalf("ToTitleWords = %q", got)
	}
	if got := ToSentenceCase("XIN CHÀO VIỆT NAM. hôm nay trời ĐẸP!\n(bạn khỏe không?)"); got != "Xin chào việt nam. Hôm nay trời đẹp!\n(Bạn khỏe không?)" {
		t.Fatalf("ToSentenceCase = %q", got)
	}
	if got := ToggleCase("xIN cHÀO vIỆT nAM 123!"); got != "Xin Chào Việt Nam 123!" {
		t.Fatalf("ToggleCase = %q", got)
	}
}

func TestTCVN3AndVNIRoundTrips(t *testing.T) {
	lowerPangram := "ăn âm êt ôn ơn ưn đá áàảãạ ắằẳẵặ ấầẩẫậ éèẻẽẹ ếềểễệ íìỉĩị óòỏõọ ốồổỗộ ớờởỡợ úùủũụ ứừửữự ýỳỷỹỵ"

	// TCVN3 round-trip (lowercase + untoned uppercase)
	tcvnSample := "ĂÂÊÔƠƯĐ " + lowerPangram
	tcvn := ConvertEncoding(tcvnSample, EncUnicodeNFC, EncTCVN3)
	if det := DetectEncoding(tcvn); det != EncTCVN3 {
		t.Fatalf("DetectEncoding(tcvn) = %v, want EncTCVN3", det)
	}
	if back := ConvertEncoding(tcvn, EncAuto, EncUnicodeNFC); back != tcvnSample {
		t.Fatalf("TCVN3 roundtrip mismatch:\ngot:  %q\nwant: %q", back, tcvnSample)
	}

	// VNI Windows round-trip (full upper + lower pangram)
	fullPangram := "Ăă Ââ Êê Ôô Ơơ Ưư Đđ " + lowerPangram + " " + strings.ToUpper(lowerPangram)
	vni := ConvertEncoding(fullPangram, EncUnicodeNFC, EncVNI)
	if det := DetectEncoding(vni); det != EncVNI {
		t.Fatalf("DetectEncoding(vni) = %v, want EncVNI", det)
	}
	if back := ConvertEncoding(vni, EncAuto, EncUnicodeNFC); back != fullPangram {
		t.Fatalf("VNI roundtrip mismatch:\ngot:  %q\nwant: %q", back, fullPangram)
	}
}

func TestDetectEncoding(t *testing.T) {
	if got := DetectEncoding("Tiếng Việt chuẩn NFC"); got != EncUnicodeNFC {
		t.Fatalf("got %v, want EncUnicodeNFC", got)
	}
	if got := DetectEncoding("Tie\u0302\u0301ng Vie\u0323\u0302t"); got != EncUnicodeNFD {
		t.Fatalf("got %v, want EncUnicodeNFD", got)
	}
	vniText := ConvertEncoding("Cộng hòa xã hội chủ nghĩa Việt Nam", EncUnicodeNFC, EncVNI)
	if got := DetectEncoding(vniText); got != EncVNI {
		t.Fatalf("got %v, want EncVNI", got)
	}
	tcvnText := ConvertEncoding("Cộng hòa xã hội chủ nghĩa Việt Nam", EncUnicodeNFC, EncTCVN3)
	if got := DetectEncoding(tcvnText); got != EncTCVN3 {
		t.Fatalf("got %v, want EncTCVN3", got)
	}
}

func TestNormalizeToneStyle(t *testing.T) {
	oldTxt := "Hòa bình, sức khỏe, thủy thủ, quý báu, hoàn thành, TÙY CHỌN."
	modTxt := "Hoà bình, sức khoẻ, thuỷ thủ, quý báu, hoàn thành, TUỲ CHỌN."

	if got := NormalizeToneStyle(oldTxt, true); got != modTxt {
		t.Fatalf("modern tone style:\ngot:  %q\nwant: %q", got, modTxt)
	}
	if got := NormalizeToneStyle(modTxt, false); got != oldTxt {
		t.Fatalf("old tone style:\ngot:  %q\nwant: %q", got, oldTxt)
	}
}

func TestCleanWhitespaceSlugStatsAndApplyAction(t *testing.T) {
	messy := "  Xin   chào ,  Việt   Nam ! \r\n\r\n\r\n  Dòng   2 ( OK ) .  "
	wantClean := "Xin chào, Việt Nam!\n\nDòng 2 ( OK)."
	if got := CleanWhitespace(messy); got != wantClean {
		t.Fatalf("CleanWhitespace:\ngot:  %q\nwant: %q", got, wantClean)
	}

	if got := ToSlug("Bộ Gõ Tiếng Việt VuiKey 2026 — Đậm Đà!"); got != "bo-go-tieng-viet-vuikey-2026-dam-da" {
		t.Fatalf("ToSlug = %q", got)
	}

	st := AnalyzeStats("Xin chào\nViệt Nam")
	if st.Words != 4 || st.Lines != 2 || st.Chars != 17 || st.CharsNoSpace != 14 {
		t.Fatalf("AnalyzeStats = %+v", st)
	}

	out, lbl, err := ApplyAction("strip", "Tiếng Việt")
	if err != nil || out != "Tieng Viet" || lbl == "" {
		t.Fatalf("ApplyAction(strip) = (%q, %q, %v)", out, lbl, err)
	}
	if _, _, err := ApplyAction("does-not-exist", "abc"); err == nil {
		t.Fatalf("expected error on unknown action")
	}
}
