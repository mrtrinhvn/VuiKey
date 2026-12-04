package com.echipco.vuikey.engine

import org.junit.Assert.assertEquals
import org.junit.Test

class VuiKeyEngineTest {

    private fun simulateEditor(eng: VuiKeyEngine, keystrokes: String): String {
        val screen = StringBuilder()
        for (ch in keystrokes) {
            when (ch) {
                '\b' -> {
                    if (screen.isNotEmpty()) {
                        screen.deleteCharAt(screen.length - 1)
                    }
                    eng.handleBackspace()
                }
                '\u007F' -> {
                    eng.handleDelete()
                }
                ' ' -> {
                    val act = eng.checkMacroOnSpace()
                    if (act != null) {
                        if (act.backspaces <= screen.length) {
                            screen.delete(screen.length - act.backspaces, screen.length)
                        }
                        screen.append(act.commitText)
                    }
                    screen.append(' ')
                }
                else -> {
                    val act = eng.processKey(ch)
                    if (act.swallow) {
                        if (act.backspaces <= screen.length) {
                            screen.delete(screen.length - act.backspaces, screen.length)
                        }
                        screen.append(act.commitText)
                    } else {
                        screen.append(ch)
                    }
                }
            }
        }
        return screen.toString()
    }

    @Test
    fun testNhacDiDangZeroDuplicateOnDelete() {
        val eng = VuiKeyEngine()
        val input = "nhacdidangnhactiengdidangtiengchoitai\u007F"
        val got = simulateEditor(eng, input)
        assertEquals("nhacdidangnhactiengdidangtiengchoitai", got)
        assertEquals("", eng.currentSyllable)
    }

    @Test
    fun testSlidingSyllableWindowConcatenatedWithTones() {
        val eng = VuiKeyEngine(VuiKeyConfig(syllableSplit = true))
        val input = "nhacjdiujdangfnhacjtieengschoitai"
        val got = simulateEditor(eng, input)
        assertEquals("nhạcdịudàngnhạctiếngchoitai", got)
    }

    @Test
    fun testComprehensiveVietnameseTypingOrders() {
        val eng = VuiKeyEngine()
        val cases = listOf(
            "Tooi e rawngf conf nhieeuf looix vowis cacs chuwx khacs nuwax, maf thanhf khacs nuwax" to
                "Tôi e rằng còn nhiều lỗi với các chữ khác nữa, mà thành khác nữa",
            "maf thanhf khasc nuawx" to "mà thành khác nữa",
            "maf thanhf khacs nuwxa" to "mà thành khác nữa",
            "maf thanhf khacs nuwax" to "mà thành khác nữa",
            "phieenf phuwcs" to "phiền phức",
            "phieenf phucws" to "phiền phức",
            "phieenf phucsw" to "phiền phức",
            "phieenf phwcs" to "phiền phức",
            "phieenf phwucs" to "phiền phức",
            "pl\bhuwcs" to "phức",
            "phuwcf\bcs" to "phức",
            "dodongj" to "động",
            "doongdj" to "động",
            "doongjd" to "động",
            "dongodj" to "động",
            "dongojd" to "động",
            "duocwjd" to "được",
            "duowcjd" to "được",
            "dduowcj" to "được",
            "dduocwj" to "được",
            "dduwowcj" to "được",
            "dduwocwj" to "được",
            "dduwocj" to "được",
            "truwowngf" to "trường",
            "truowngf" to "trường",
            "truongwf" to "trường",
            "truwongf" to "trường",
            "truwongwf" to "trường",
            "nguwowif" to "người",
            "nguowif" to "người",
            "nguoiwf" to "người",
            "nguwoif" to "người",
            "nuwowcs" to "nước",
            "nuowcs" to "nước",
            "nuocws" to "nước",
            "nuwocs" to "nước",
            "Vieetj Nam" to "Việt Nam",
            "VIEETJ NAM" to "VIỆT NAM",
            "DDuwowngf" to "Đường",
            "DDUWOWNGF" to "ĐƯỜNG",
            "gias" to "giá",
            "gisa" to "giá",
            "giaf" to "già",
            "gifa" to "già",
            "Thuowr xuwa" to "Thuở xưa",
            "thuorw" to "thuở",
            "thuwor" to "thuở",
            "thuwowr" to "thuở",
            "huow tay" to "huơ tay",
            "ngoeoj" to "ngoẹo",
            "ngoejo" to "ngoẹo",
            "ngoeof" to "ngoèo",
            "khoeof" to "khoèo",
            "oeof" to "oèo",
            "xoeof" to "xoèo",
            "ngoaof" to "ngoào",
            "ngoafo" to "ngoào",
            "ngoaos" to "ngoáo",
            "ngoaoj" to "ngoạo",
            "loaof" to "loào"
        )

        for ((input, want) in cases) {
            eng.reset()
            val got = simulateEditor(eng, input)
            assertEquals("Failed for input: $input", want, got)
        }
    }

    @Test
    fun testSmartEnglishAndDoubleKeyUndo() {
        val eng = VuiKeyEngine()
        val cases = listOf(
            "window" to "window",
            "view" to "view",
            "function" to "function",
            "stream" to "stream",
            "class" to "class",
            "linux" to "linux",
            "test" to "test",
            "inter" to "inter",
            "internet" to "internet",
            "interface" to "interface",
            "mmopot" to "mmopot",
            "mopot" to "mopot",
            "download" to "download",
            "downloads" to "downloads",
            "google" to "google",
            "server" to "server",
            "service" to "service",
            "before" to "before",
            "however" to "however",
            "coworker" to "coworker",
            "cursor" to "cursor",
            "robot" to "robot",
            "select" to "select",
            "reset" to "reset",
            "data" to "data",
            "photo" to "photo",
            "year" to "year",
            "house" to "house",
            "center" to "center",
            "city" to "city",
            "general" to "general",
            "hardware" to "hardware",
            "software" to "software",
            "markdown" to "markdown",
            "dashboard" to "dashboard",
            "bookmark" to "bookmark",
            "desktop" to "desktop",
            "dark" to "dark",
            "task" to "task",
            "push" to "push",
            "cool" to "cool",
            "book" to "book",
            "good" to "good",
            "need" to "need",
            "switch" to "switch",
            "swift" to "swift",
            "swap" to "swap",
            "swan" to "swan",
            "swiss" to "swiss",
            "two" to "two",
            "twice" to "twice",
            "twang" to "twang",
            "dwell" to "dwell",
            "dwarf" to "dwarf",
            "phww" to "phw",
            "mww" to "mw",
            "muww" to "muw",
            "password" to "password",
            "message" to "message",
            "session" to "session",
            "buffer" to "buffer",
            "error" to "error",
            "offer" to "offer",
            "office" to "office",
            "coffee" to "coffee",
            "borrow" to "borrow",
            "tomorrow" to "tomorrow",
            "correct" to "correct",
            "current" to "current",
            "issue" to "issue",
            "asset" to "asset",
            "lesson" to "lesson",
            "sorry" to "sorry",
            "carry" to "carry",
            "suffix" to "suffix",
            "offline" to "offline",
            "root " to "root ",
            "boot " to "boot ",
            "loop " to "loop ",
            "deep " to "deep ",
            "keep " to "keep ",
            "meet " to "meet ",
            "buss " to "bus ",
            "carr " to "car ",
            "carrs " to "cars ",
            "suwr " to "sử ",
            "tuwf " to "từ ",
            "duwj " to "dự ",
            "toots " to "tốt ",
            "loops " to "lốp ",
            "meetj " to "mệt ",
            "ddda" to "dda",
            "tooi" to "tôi",
            "toooi" to "tooi"
        )
        for ((input, want) in cases) {
            eng.reset()
            val got = simulateEditor(eng, input)
            assertEquals("Failed for input: $input", want, got)
        }
    }

    @Test
    fun testTryModifySurroundingWord() {
        val eng = VuiKeyEngine()
        fun applyAtCursor(before: String, keys: String): String {
            eng.reset()
            val screen = StringBuilder(before)
            for (ch in keys) {
                val act = eng.tryModifySurroundingWord(screen.toString(), ch)
                if (act != null && act.swallow) {
                    screen.delete(screen.length - act.backspaces, screen.length)
                    screen.append(act.commitText)
                } else {
                    screen.append(ch)
                }
            }
            return screen.toString()
        }

        assertEquals("Xin chào tối", applyAtCursor("Xin chào tôi", "s"))
        assertEquals("Xin chào tồi", applyAtCursor("Xin chào tối", "f"))
        assertEquals("Xin chào tôi", applyAtCursor("Xin chào tối", "z"))
        assertEquals("Xin chào toi", applyAtCursor("Xin chào tối", "zz"))
        assertEquals("giá", applyAtCursor("gí", "a"))
        assertEquals("run tests", applyAtCursor("run test", "s"))
    }
}
