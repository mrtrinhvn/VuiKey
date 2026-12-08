package engine

import (
	"strings"
	"testing"
	"time"
)

// simulateEditor simulates a real application text box receiving Zero-Preedit events.
func simulateEditor(eng *Engine, keystrokes string) string {
	var screen []rune
	for _, ch := range keystrokes {
		switch ch {
		case '\b': // Hardware Backspace
			if len(screen) > 0 {
				screen = screen[:len(screen)-1]
			}
			eng.HandleBackspace()
		case '\x7f': // Hardware Delete
			eng.HandleDelete()
		case ' ':
			if act, ok := eng.CheckMacroOnSpace(); ok {
				if act.Backspaces <= len(screen) {
					screen = screen[:len(screen)-act.Backspaces]
				}
				screen = append(screen, []rune(act.CommitText)...)
			}
			screen = append(screen, ' ')
		default:
			act := eng.ProcessKey(ch)
			if act.Swallow {
				if act.Backspaces <= len(screen) {
					screen = screen[:len(screen)-act.Backspaces]
				}
				screen = append(screen, []rune(act.CommitText)...)
			} else {
				screen = append(screen, ch)
			}
		}
	}
	return string(screen)
}

func TestBugReproduction_NhacDiDang_ZeroDuplicateOnDelete(t *testing.T) {
	eng := NewEngine(DefaultConfig())
	input := "nhacdidangnhactiengdidangtiengchoitai\x7f"
	got := simulateEditor(eng, input)
	want := "nhacdidangnhactiengdidangtiengchoitai"
	if got != want {
		t.Fatalf("Expected %q, got %q (MUST NEVER DUPLICATE!)", want, got)
	}
	if eng.CurrentSyllable() != "" {
		t.Fatalf("Expected empty syllable after Delete, got %q", eng.CurrentSyllable())
	}
}

func TestSlidingSyllableWindow_ConcatenatedWithTones(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SyllableSplit = true
	eng := NewEngine(cfg)
	input := "nhacjdiujdangfnhacjtieengschoitai"
	got := simulateEditor(eng, input)
	want := "nhạcdịudàngnhạctiếngchoitai"
	if got != want {
		t.Fatalf("Concatenated syllables with tones: got %q, want %q", got, want)
	}
}

func TestComprehensiveVietnameseTypingOrders(t *testing.T) {
	eng := NewEngine(DefaultConfig())
	cases := []struct {
		in   string
		want string
	}{
		// User reported sentence & variations
		{"Tooi e rawngf conf nhieeuf looix vowis cacs chuwx khacs nuwax, maf thanhf khacs nuwax", "Tôi e rằng còn nhiều lỗi với các chữ khác nữa, mà thành khác nữa"},
		{"maf thanhf khasc nuawx", "mà thành khác nữa"},
		{"maf thanhf khacs nuwxa", "mà thành khác nữa"},
		{"maf thanhf khacs nuwax", "mà thành khác nữa"},
		{"phieenf phuwcs", "phiền phức"},
		{"phieenf phucws", "phiền phức"},
		{"phieenf phucsw", "phiền phức"},
		{"phieenf phwcs", "phiền phức"},
		{"phieenf phwucs", "phiền phức"},
		{"pl\bhuwcs", "phức"},
		{"phuwcf\bcs", "phức"},

		// All 5 ways of typing "được", "trường", "người", "nước", "mượn", "thương", and free-style delayed 'd' ("dodongj" -> "động")
		{"dodongj", "động"},
		{"doongdj", "động"},
		{"doongjd", "động"},
		{"dongodj", "động"},
		{"dongojd", "động"},
		{"duocwjd", "được"},
		{"duowcjd", "được"},
		{"dduowcj", "được"},
		{"dduocwj", "được"},
		{"dduwowcj", "được"},
		{"dduwocwj", "được"},
		{"dduwocj", "được"},
		{"truwowngf", "trường"},
		{"truowngf", "trường"},
		{"truongwf", "trường"},
		{"truwongf", "trường"},
		{"truwongwf", "trường"},
		{"nguwowif", "người"},
		{"nguowif", "người"},
		{"nguoiwf", "người"},
		{"nguwoif", "người"},
		{"nuwowcs", "nước"},
		{"nuowcs", "nước"},
		{"nuocws", "nước"},
		{"nuwocs", "nước"},

		// Tricky "gi" and "qu" combinations
		{"gias", "giá"},
		{"gisa", "giá"},
		{"giaf", "già"},
		{"gifa", "già"},
		{"gif", "gì"},
		{"ginf", "gìn"},
		{"gieengs", "giếng"},
		{"giuwax", "giữa"},
		{"giuawx", "giữa"},
		{"giuwowngf", "giường"},
		{"quaas", "quấ"},
		{"quaan", "quân"},
		{"quaans", "quấn"},
		{"quoocs", "quốc"},
		{"quocs", "quóc"},
		{"quys", "quý"},
		{"quyf", "quỳ"},
		{"quynhf", "quỳnh"},
		{"quyens", "quyén"},
		{"quyeens", "quyến"},

		// Tricky triphthongs & diphthongs
		{"nghiengs", "nghiéng"},
		{"nghieengs", "nghiêngs"}, // wait: nghiêng has tone ngang, nghiếng has sắc!
		{"nghieeng", "nghiêng"},
		{"khuyur", "khuỷu"},
		{"khuysu", "khuýu"},
		{"ngoafn", "ngoàn"},
		{"ngoawfn", "ngoằn"},
		{"ngoawnf", "ngoằn"},
		{"ngoanwf", "ngoằn"},
		{"hoawcj", "hoặc"},
		{"hoacwj", "hoặc"},
		{"xoawns", "xoắn"},
		{"xoanws", "xoắn"},
		{"chuaanr", "chuẩn"},
		{"chuanar", "chuẩn"},
		{"luajat", "luật"},
		{"luaatj", "luật"},
		{"luataj", "luật"},
		{"chuyeenj", "chuyện"},
		{"chuyenje", "chuyện"},
		{"tuyeets", "tuyết"},
		{"huynhf", "huỳnh"},
		{"huyfnh", "huỳnh"},
		{"tuooir", "tuổi"},
		{"tuoir", "tuỏi"},
		{"tuoior", "tuổi"},
		{"huwowu", "hươu"},
		{"huouw", "hươu"},
		{"thuowr", "thuở"},
		{"thuorw", "thuở"},
		{"thuwor", "thuở"},
		{"thuwowr", "thuở"},
		{"Thuowr xuwa", "Thuở xưa"},
		{"huow tay", "huơ tay"},
		// Triphthongs with repeated outer vowels (oeo, oao): ngoẹo, ngoèo, ngoéo, khoèo, oèo, xoèo, ngoào, ngoáo, ngoạo, loào
		{"ngoeoj", "ngoẹo"},
		{"ngoejo", "ngoẹo"},
		{"ngoeof", "ngoèo"},
		{"ngoeos", "ngoéo"},
		{"khoeof", "khoèo"},
		{"oeof", "oèo"},
		{"xoeof", "xoèo"},
		{"ngoaof", "ngoào"},
		{"ngoafo", "ngoào"},
		{"ngoaos", "ngoáo"},
		{"ngoaoj", "ngoạo"},
		{"ngoajo", "ngoạo"},
		{"loaof", "loào"},

		// Capitalized & ALL CAPS Vietnamese
		{"Vieetj Nam", "Việt Nam"},
		{"VIEETJ NAM", "VIỆT NAM"},
		{"DDuwowngf", "Đường"},
		{"DDUWOWNGF", "ĐƯỜNG"},
		{"OWr ddaay", "Ở đây"},
		{"Aans tuwowngj", "Ấn tượng"},
	}

	for _, tc := range cases {
		if tc.in == "nghieengs" {
			tc.want = "nghiếng"
		}
		eng.Reset()
		got := simulateEditor(eng, tc.in)
		if got != tc.want {
			t.Errorf("Input %q:\n  got:  %q\n  want: %q", tc.in, got, tc.want)
		}
	}
}

func TestSmartEnglishAndDoubleKeyUndo(t *testing.T) {
	eng := NewEngine(DefaultConfig())
	cases := []struct {
		in   string
		want string
	}{
		{"window", "window"},
		{"view", "view"},
		{"function", "function"},
		{"stream", "stream"},
		{"class", "class"},
		{"show", "show"},
		{"know", "know"},
		{"throw", "throw"},
		{"arrow", "arrow"},
		{"follow", "follow"},
		{"global", "global"},
		{"inter", "inter"},
		{"internet", "internet"},
		{"interface", "interface"},
		{"mmopot", "mmopot"},
		{"mopot", "mopot"},
		{"robot", "robot"},
		{"robots", "robots"},
		{"doctor", "doctor"},
		{"motor", "motor"},
		{"color", "color"},
		{"editor", "editor"},
		{"monitor", "monitor"},
		{"select", "select"},
		{"selects", "selects"},
		{"reset", "reset"},
		{"level", "level"},
		{"develops", "develops"},
		{"data", "data"},
		{"photo", "photo"},
		{"year", "year"},
		{"hear", "hear"},
		{"search", "search"},
		{"learn", "learn"},
		{"heart", "heart"},
		{"house", "house"},
		{"your", "your"},
		{"source", "source"},
		{"points", "points"},
		{"mains", "mains"},
		{"trains", "trains"},
		{"center", "center"},
		{"city", "city"},
		{"general", "general"},
		{"download", "download"},
		{"downloads", "downloads"},
		{"however", "however"},
		{"coworker", "coworker"},
		{"before", "before"},
		{"cursor", "cursor"},
		{"google", "google"},
		{"server", "server"},
		{"service", "service"},
		{"border", "border"},
		{"order", "order"},
		{"target", "target"},
		{"margin", "margin"},
		{"market", "market"},
		{"hardware", "hardware"},
		{"software", "software"},
		{"markdown", "markdown"},
		{"dashboard", "dashboard"},
		{"bookmark", "bookmark"},
		{"desktop", "desktop"},
		{"bootstrap", "bootstrap"},
		{"dark", "dark"},
		{"mark", "mark"},
		{"park", "park"},
		{"card", "card"},
		{"hard", "hard"},
		{"bird", "bird"},
		{"task", "task"},
		{"mask", "mask"},
		{"desk", "desk"},
		{"disk", "disk"},
		{"risk", "risk"},
		{"push", "push"},
		{"bash", "bash"},
		{"cash", "cash"},
		{"dash", "dash"},
		{"hash", "hash"},
		{"cool", "cool"},
		{"tool", "tool"},
		{"pool", "pool"},
		{"bool", "bool"},
		{"look", "look"},
		{"book", "book"},
		{"hook", "hook"},
		{"cook", "cook"},
		{"good", "good"},
		{"mood", "mood"},
		{"need", "need"},
		{"seed", "seed"},
		{"seek", "seek"},
		{"towel", "towel"},
		{"vowel", "vowel"},
		{"howl", "howl"},
		{"thread", "thread"},
		{"default", "default"},
		{"result", "result"},
		{"request", "request"},
		{"response", "response"},
		{"restore", "restore"},
		{"support", "support"},
		// sw-/tw-/dw- English consonant clusters & shorthand-w undo (never fabricate ghost 'u' like "suwitch"!)
		{"switch", "switch"},
		{"switches", "switches"},
		{"swift", "swift"},
		{"swap", "swap"},
		{"swaps", "swaps"},
		{"sweet", "sweet"},
		{"swing", "swing"},
		{"swim", "swim"},
		{"swipe", "swipe"},
		{"sword", "sword"},
		{"swan", "swan"},
		{"swam", "swam"},
		{"swarm", "swarm"},
		{"swiss", "swiss"},
		{"two", "two"},
		{"twice", "twice"},
		{"twin", "twin"},
		{"twist", "twist"},
		{"tweet", "tweet"},
		{"twitter", "twitter"},
		{"twelve", "twelve"},
		{"twenty", "twenty"},
		{"twang", "twang"},
		{"dwell", "dwell"},
		{"dwarf", "dwarf"},
		{"phww", "phw"},
		{"mww", "mw"},
		{"muww", "muw"},
		// Double-consonant tone undo continuation (ss/ff/rr + vowel/w/l) & invalid-final restore
		{"password", "password"},
		{"message", "message"},
		{"session", "session"},
		{"buffer", "buffer"},
		{"error", "error"},
		{"errors", "errors"},
		{"offer", "offer"},
		{"office", "office"},
		{"coffee", "coffee"},
		{"borrow", "borrow"},
		{"narrow", "narrow"},
		{"mirror", "mirror"},
		{"tomorrow", "tomorrow"},
		{"correct", "correct"},
		{"current", "current"},
		{"currency", "currency"},
		{"issue", "issue"},
		{"asset", "asset"},
		{"lesson", "lesson"},
		{"sorry", "sorry"},
		{"carry", "carry"},
		{"marry", "marry"},
		{"suffix", "suffix"},
		{"offline", "offline"},
		// Untoned stop-final word-end restoration (Space/punctuation) while preserving toned Vietnamese stop-finals
		{"root ", "root "},
		{"boot ", "boot "},
		{"loop ", "loop "},
		{"deep ", "deep "},
		{"keep ", "keep "},
		{"beep ", "beep "},
		{"meet ", "meet "},
		{"buss ", "bus "},
		{"carr ", "car "},
		{"carrs ", "cars "},
		{"suwr ", "sử "},
		{"tuwf ", "từ "},
		{"duwj ", "dự "},
		{"toots ", "tốt "},
		{"loops ", "lốp "},
		{"meetj ", "mệt "},
		{"ddda", "dda"},
		{"tooi", "tôi"},
		{"toooi", "tooi"},
	}

	for _, tc := range cases {
		eng.Reset()
		got := simulateEditor(eng, tc.in)
		if got != tc.want {
			t.Errorf("Input %q:\n  got:  %q\n  want: %q", tc.in, got, tc.want)
		}

		// Also verify Fcitx5 IME code path (ProcessKeyForIME) produces the exact same output!
		eng.Reset()
		var committed string
		var preedit string
		for _, ch := range tc.in {
			c, p, handled := eng.ProcessKeyForIME(ch)
			if handled {
				committed += c
				preedit = p
			} else {
				committed += preedit + string(ch)
				preedit = ""
			}
		}
		gotIME := committed + preedit
		if gotIME != tc.want {
			t.Errorf("ProcessKeyForIME(%q):\n  got:  %q\n  want: %q", tc.in, gotIME, tc.want)
		}
	}
}

func TestVNIModeAndCombinedMode(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Mode = ModeTelexVNI
	eng := NewEngine(cfg)

	cases := []struct {
		in   string
		want string
	}{
		{"Vie65t Nam", "Việt Nam"},
		{"Co65ng hoa2 xa4 ho65i chu3 nghi4a Vie65t Nam", "Cộng hòa xã hội chủ nghĩa Việt Nam"},
		{"d9u7o7ng2 tru7o7ng2", "đường trường"},
		{"a8n co7m", "ăn cơm"},
	}
	for _, tc := range cases {
		eng.Reset()
		got := simulateEditor(eng, tc.in)
		if got != tc.want {
			t.Errorf("VNI Input %q:\n  got:  %q\n  want: %q", tc.in, got, tc.want)
		}
	}
}

func TestTryModifySurroundingWordAndNoGhostText(t *testing.T) {
	eng := NewEngine(DefaultConfig())

	applyAtCursor := func(before string, keys string) string {
		eng.Reset()
		screen := []rune(before)
		for _, ch := range keys {
			if act, ok := eng.TryModifySurroundingWord(string(screen), ch); ok && act.Swallow {
				screen = screen[:len(screen)-act.Backspaces]
				screen = append(screen, []rune(act.CommitText)...)
			} else {
				screen = append(screen, ch)
			}
		}
		return string(screen)
	}

	cases := []struct {
		before string
		keys   string
		want   string
	}{
		{"Xin chào tôi", "s", "Xin chào tối"},
		{"Xin chào tối", "f", "Xin chào tồi"},
		{"Xin chào tối", "z", "Xin chào tôi"},
		{"Xin chào tối", "zz", "Xin chào toi"},
		{"công tuong", "ws", "công tướng"},
		{"làm được", "z", "làm đươc"},
		{"làm được", "zz", "làm duoc"},
		{"chủ dong", "doj", "chủ động"},
		{"gí", "a", "giá"},
		{"hò", "a", "hòa"},
		{"run test", "s", "run tests"},
		{"active user", "s", "active users"},
		{"main server", "s", "main servers"},
		{"nghe nhạc", "k", "nghe nhạck"},
	}

	for _, tc := range cases {
		got := applyAtCursor(tc.before, tc.keys)
		if got != tc.want {
			t.Errorf("Cursor after %q + keys %q: got %q, want %q", tc.before, tc.keys, got, tc.want)
		}
	}

	// Regression test: Backspacing an uncommitted preedit syllable in IME mode must NEVER eat committedLine
	eng.Reset()
	eng.ClearCommittedLine()
	for _, ch := range "Xin chao " {
		eng.ProcessKeyForIME(ch)
	}
	if got := eng.CommittedTextBeforeCursor(); got != "" {
		// reeditActive is false during normal typing after space
		t.Errorf("Expected empty CommittedTextBeforeCursor after trailing space, got %q", got)
	}
	// Type "ban" in preedit (no space), then backspace 3 times via HandleBackspace()
	for _, ch := range "ban" {
		eng.ProcessKeyForIME(ch)
	}
	eng.HandleBackspace()
	eng.HandleBackspace()
	eng.HandleBackspace()
	if eng.CurrentSyllable() != "" {
		t.Fatalf("Expected empty syllable after 3 backspaces, got %q", eng.CurrentSyllable())
	}
	// committedLine must STILL be "Xin chao " (with the trailing space intact!)
	if string(eng.committedLine) != "Xin chao " || eng.committedCursor != 9 {
		t.Fatalf("committedLine corrupted by preedit backspace: got %q (cursor=%d), want %q (cursor=9)",
			string(eng.committedLine), eng.committedCursor, "Xin chao ")
	}
	// And because the cursor is after a trailing space, reeditActive must be false!
	if eng.CommittedTextBeforeCursor() != "" {
		t.Fatalf("Expected empty CommittedTextBeforeCursor after preedit backspace, got %q", eng.CommittedTextBeforeCursor())
	}
	// Now press Left arrow once (or Backspace once) so cursor touches the end of "chao": reeditActive must become true!
	eng.HandleNavigation(1) // Left arrow across the trailing space
	if got := eng.CommittedTextBeforeCursor(); got != "Xin chao" {
		t.Fatalf("Expected CommittedTextBeforeCursor='Xin chao' after Left arrow, got %q", got)
	}

	// Test Mouse Click cursor snapping via OnClientReset + UpdateCursorRect:
	// Type "tooi ddi hocj" with simulated X coordinates (10px per character starting at x=100, y=500, h=20)
	eng.Reset()
	eng.ClearCommittedLine()
	eng.UpdateCursorRect(100, 500, 20) // x0 = 100 at index 0
	for _, ch := range "tooi " {
		eng.ProcessKeyForIME(ch)
	}
	eng.UpdateCursorRect(140, 500, 20) // x = 140 at index 4 (after "tôi ")
	for _, ch := range "ddi " {
		eng.ProcessKeyForIME(ch)
	}
	eng.UpdateCursorRect(170, 500, 20) // x = 170 at index 7 (after "tôi đi ")
	for _, ch := range "hocj" {
		eng.ProcessKeyForIME(ch)
	}
	// Simulate Mouse Click at the end of "tôi" (index 3, x ≈ 130):
	eng.OnClientReset()
	eng.UpdateCursorRect(131, 500, 20)
	if got := eng.CommittedTextBeforeCursor(); got != "tôi" {
		t.Fatalf("Expected mouse click at x=131 to snap to 'tôi', got %q", got)
	}
	// Simulate Mouse Click at the end of "học" (index 10, x ≈ 200):
	eng.OnClientReset()
	eng.UpdateCursorRect(199, 500, 20)
	if got := eng.CommittedTextBeforeCursor(); got != "tôi đi học" {
		t.Fatalf("Expected mouse click at x=199 to snap to 'tôi đi học', got %q", got)
	}
	// Simulate Mouse Click/Clear at start of input box (x = 100): must NOT return any word before cursor!
	eng.OnClientReset()
	eng.UpdateCursorRect(100, 500, 20)
	if got := eng.CommittedTextBeforeCursor(); got != "" {
		t.Fatalf("Expected mouse click at x=100 (start of line) to return empty, got %q", got)
	}
}

func simulateIME(eng *Engine, keystrokes string) string {
	var committed strings.Builder
	var preedit string
	for _, ch := range keystrokes {
		cp, pre, handled := eng.ProcessKeyForIME(ch)
		if handled {
			if cp != "" {
				committed.WriteString(cp)
			}
			preedit = pre
		} else {
			if preedit != "" {
				committed.WriteString(preedit)
				preedit = ""
			}
			committed.WriteRune(ch)
		}
	}
	return committed.String() + preedit
}

func TestExtendedMacrosAndDynamicTokens(t *testing.T) {
	cfg := DefaultConfig()
	cfg.EnableMacros = true
	eng := NewEngine(cfg)

	today := time.Now().Format("02/01/2006")
	hm := time.Now().Format("15:04")

	// Zero-Preedit path (Windows/macOS)
	if got := simulateEditor(eng, "vn "); got != "Việt Nam " {
		t.Fatalf("Zero-Preedit macro 'vn ': got %q", got)
	}
	eng.Reset()
	eng.ClearCommittedLine()
	if got := simulateEditor(eng, "DC "); got != "ĐƯỢC " {
		t.Fatalf("Zero-Preedit uppercase macro 'DC ': got %q", got)
	}
	eng.Reset()
	eng.ClearCommittedLine()
	if got := simulateEditor(eng, "Ko "); got != "Không " {
		t.Fatalf("Zero-Preedit title macro 'Ko ': got %q", got)
	}
	eng.Reset()
	eng.ClearCommittedLine()
	if got := simulateEditor(eng, "/date "); got != today+" " {
		t.Fatalf("Zero-Preedit /date: got %q, want %q", got, today+" ")
	}

	// Native Fcitx5 IME path
	eng2 := NewEngine(cfg)
	if got := simulateIME(eng2, "vn laf tphcm /time "); got != "Việt Nam là TP. Hồ Chí Minh "+hm+" " {
		t.Fatalf("IME macros: got %q", got)
	}
}

func TestQuickTelexAndUndo(t *testing.T) {
	// Off by default
	engOff := NewEngine(DefaultConfig())
	if got := simulateEditor(engOff, "cc tt"); got != "cc tt" {
		t.Fatalf("QuickTelex should be off by default, got %q", got)
	}

	cfg := DefaultConfig()
	cfg.QuickTelex = true
	eng := NewEngine(cfg)

	cases := []struct {
		in   string
		want string
	}{
		{"ccaoj ", "chạo "},
		{"ttawngs ", "thắng "},
		{"nnuwowif ", "người "},
		{"ppowr ", "phở "},
		{"kkoong ", "không "},
		{"ggaf ", "già "},
		{"qqaan ", "quân "},
		{"CC", "CH"},
		{"Cc", "Ch"},
		{"ccc", "cc"},
		{"Ccc", "Cc"},
	}
	for _, tc := range cases {
		eng.Reset()
		eng.ClearCommittedLine()
		if got := simulateEditor(eng, tc.in); got != tc.want {
			t.Fatalf("QuickTelex Zero-Preedit %q: got %q, want %q", tc.in, got, tc.want)
		}
		eng.Reset()
		eng.ClearCommittedLine()
		if got := simulateIME(eng, tc.in); got != tc.want {
			t.Fatalf("QuickTelex IME %q: got %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestAutoCapSentence(t *testing.T) {
	// Off by default
	engOff := NewEngine(DefaultConfig())
	if got := simulateEditor(engOff, "xin. chao"); got != "xin. chao" {
		t.Fatalf("AutoCapSentence should be off by default, got %q", got)
	}

	cfg := DefaultConfig()
	cfg.AutoCapSentence = true
	eng := NewEngine(cfg)

	if got := simulateEditor(eng, "xin. chao! ban? ddi ekipco.com"); got != "xin. Chao! Ban? Đi ekipco.com" {
		t.Fatalf("AutoCapSentence Zero-Preedit: got %q", got)
	}

	eng2 := NewEngine(cfg)
	if got := simulateIME(eng2, "xin. chao! ban? ddi ekipco.com"); got != "xin. Chao! Ban? Đi ekipco.com" {
		t.Fatalf("AutoCapSentence IME: got %q", got)
	}
}


