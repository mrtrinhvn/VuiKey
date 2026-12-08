import SwiftUI
import UIKit

/// Pure-Swift, 100% offline Vietnamese text processing toolkit for the VuiKey iOS container app.
/// Zero network calls, zero third-party dependencies.
enum VuiKeyTextTools {
    struct Stats {
        let words: Int
        let chars: Int
        let charsNoSpace: Int
        let lines: Int
    }

    private static let stripMap: [Character: Character] = [
        "á": "a", "à": "a", "ả": "a", "ã": "a", "ạ": "a",
        "ă": "a", "ắ": "a", "ằ": "a", "ẳ": "a", "ẵ": "a", "ặ": "a",
        "â": "a", "ấ": "a", "ầ": "a", "ẩ": "a", "ẫ": "a", "ậ": "a",
        "é": "e", "è": "e", "ẻ": "e", "ẽ": "e", "ẹ": "e",
        "ê": "e", "ế": "e", "ề": "e", "ể": "e", "ễ": "e", "ệ": "e",
        "í": "i", "ì": "i", "ỉ": "i", "ĩ": "i", "ị": "i",
        "ó": "o", "ò": "o", "ỏ": "o", "õ": "o", "ọ": "o",
        "ô": "o", "ố": "o", "ồ": "o", "ổ": "o", "ỗ": "o", "ộ": "o",
        "ơ": "o", "ớ": "o", "ờ": "o", "ở": "o", "ỡ": "o", "ợ": "o",
        "ú": "u", "ù": "u", "ủ": "u", "ũ": "u", "ụ": "u",
        "ư": "u", "ứ": "u", "ừ": "u", "ử": "u", "ữ": "u", "ự": "u",
        "ý": "y", "ỳ": "y", "ỷ": "y", "ỹ": "y", "ỵ": "y",
        "đ": "d",
        "Á": "A", "À": "A", "Ả": "A", "Ã": "A", "Ạ": "A",
        "Ă": "A", "Ắ": "A", "Ằ": "A", "Ẳ": "A", "Ẵ": "A", "Ặ": "A",
        "Â": "A", "Ấ": "A", "Ầ": "A", "Ẩ": "A", "Ẫ": "A", "Ậ": "A",
        "É": "E", "È": "E", "Ẻ": "E", "Ẽ": "E", "Ẹ": "E",
        "Ê": "E", "Ế": "E", "Ề": "E", "Ể": "E", "Ễ": "E", "Ệ": "E",
        "Í": "I", "Ì": "I", "Ỉ": "I", "Ĩ": "I", "Ị": "I",
        "Ó": "O", "Ò": "O", "Ỏ": "O", "Õ": "O", "Ọ": "O",
        "Ô": "O", "Ố": "O", "Ồ": "O", "Ổ": "O", "Ỗ": "O", "Ộ": "O",
        "Ơ": "O", "Ớ": "O", "Ờ": "O", "Ở": "O", "Ỡ": "O", "Ợ": "O",
        "Ú": "U", "Ù": "U", "Ủ": "U", "Ũ": "U", "Ụ": "U",
        "Ư": "U", "Ứ": "U", "Ừ": "U", "Ử": "U", "Ữ": "U", "Ự": "U",
        "Ý": "Y", "Ỳ": "Y", "Ỷ": "Y", "Ỹ": "Y", "Ỵ": "Y",
        "Đ": "D"
    ]

    private static let tcvn3Map: [UInt32: Character] = [
        0xA1: "Ă", 0xA2: "Â", 0xA3: "Ê", 0xA4: "Ô", 0xA5: "Ơ", 0xA6: "Ư", 0xA7: "Đ",
        0xA8: "ă", 0xA9: "â", 0xAA: "ê", 0xAB: "ô", 0xAC: "ơ", 0xAD: "ư", 0xAE: "đ",
        0xB5: "à", 0xB6: "ả", 0xB7: "ã", 0xB8: "á", 0xB9: "ạ",
        0xBB: "ằ", 0xBC: "ẳ", 0xBD: "ẵ", 0xBE: "ắ", 0xC6: "ặ",
        0xC7: "ầ", 0xC8: "ẩ", 0xC9: "ẫ", 0xCA: "ấ", 0xCB: "ậ",
        0xCC: "è", 0xCE: "ẻ", 0xCF: "ẽ", 0xD0: "é", 0xD1: "ẹ",
        0xD2: "ề", 0xD3: "ể", 0xD4: "ễ", 0xD5: "ế", 0xD6: "ệ",
        0xD7: "ì", 0xD8: "ỉ", 0xDC: "ĩ", 0xDD: "í", 0xDE: "ị",
        0xDF: "ò", 0xE1: "ỏ", 0xE2: "õ", 0xE3: "ó", 0xE4: "ọ",
        0xE5: "ồ", 0xE6: "ổ", 0xE7: "ỗ", 0xE8: "ố", 0xE9: "ộ",
        0xEA: "ờ", 0xEB: "ở", 0xEC: "ỡ", 0xED: "ớ", 0xEE: "ợ",
        0xEF: "ù", 0xF1: "ủ", 0xF2: "ũ", 0xF3: "ú", 0xF4: "ụ",
        0xF5: "ừ", 0xF6: "ử", 0xF7: "ữ", 0xF8: "ứ", 0xF9: "ự",
        0xFA: "ỳ", 0xFB: "ỷ", 0xFC: "ỹ", 0xFD: "ý", 0xFE: "ỵ"
    ]

    private static let vni2Map: [String: Character] = [
        "a\u{00F9}": "á", "a\u{00F8}": "à", "a\u{00FB}": "ả", "a\u{00F5}": "ã", "a\u{00EF}": "ạ",
        "A\u{00D9}": "Á", "A\u{00D8}": "À", "A\u{00DB}": "Ả", "A\u{00D5}": "Ã", "A\u{00CF}": "Ạ",
        "a\u{00EA}": "ă", "a\u{00E9}": "ắ", "a\u{00E8}": "ằ", "a\u{00FA}": "ẳ", "a\u{00FC}": "ẵ", "a\u{00EB}": "ặ",
        "A\u{00CA}": "Ă", "A\u{00C9}": "Ắ", "A\u{00C8}": "Ằ", "A\u{00DA}": "Ẳ", "A\u{00DC}": "Ẵ", "A\u{00CB}": "Ặ",
        "a\u{00E2}": "â", "a\u{00E1}": "ấ", "a\u{00E0}": "ầ", "a\u{00E5}": "ẩ", "a\u{00E3}": "ẫ", "a\u{00E4}": "ậ",
        "A\u{00C2}": "Â", "A\u{00C1}": "Ấ", "A\u{00C0}": "Ầ", "A\u{00C5}": "Ẩ", "A\u{00C3}": "Ẫ", "A\u{00C4}": "Ậ",
        "e\u{00F9}": "é", "e\u{00F8}": "è", "e\u{00FB}": "ẻ", "e\u{00F5}": "ẽ", "e\u{00EF}": "ẹ",
        "E\u{00D9}": "É", "E\u{00D8}": "È", "E\u{00DB}": "Ẻ", "E\u{00D5}": "Ẽ", "E\u{00CF}": "Ẹ",
        "e\u{00E2}": "ê", "e\u{00E1}": "ế", "e\u{00E0}": "ề", "e\u{00E5}": "ể", "e\u{00E3}": "ễ", "e\u{00E4}": "ệ",
        "E\u{00C2}": "Ê", "E\u{00C1}": "Ế", "E\u{00C0}": "Ề", "E\u{00C5}": "Ể", "E\u{00C3}": "Ễ", "E\u{00C4}": "Ệ",
        "o\u{00F9}": "ó", "o\u{00F8}": "ò", "o\u{00FB}": "ỏ", "o\u{00F5}": "õ", "o\u{00EF}": "ọ",
        "O\u{00D9}": "Ó", "O\u{00D8}": "Ò", "O\u{00DB}": "Ỏ", "O\u{00D5}": "Õ", "O\u{00CF}": "Ọ",
        "o\u{00E2}": "ô", "o\u{00E1}": "ố", "o\u{00E0}": "ồ", "o\u{00E5}": "ổ", "o\u{00E3}": "ỗ", "o\u{00E4}": "ộ",
        "O\u{00C2}": "Ô", "O\u{00C1}": "Ố", "O\u{00C0}": "Ồ", "O\u{00C5}": "Ổ", "O\u{00C3}": "Ỗ", "O\u{00C4}": "Ộ",
        "\u{00F4}\u{00F9}": "ớ", "\u{00F4}\u{00F8}": "ờ", "\u{00F4}\u{00FB}": "ở", "\u{00F4}\u{00F5}": "ỡ", "\u{00F4}\u{00EF}": "ợ",
        "\u{00D4}\u{00D9}": "Ớ", "\u{00D4}\u{00D8}": "Ờ", "\u{00D4}\u{00DB}": "Ở", "\u{00D4}\u{00D5}": "Ỡ", "\u{00D4}\u{00CF}": "Ợ",
        "u\u{00F9}": "ú", "u\u{00F8}": "ù", "u\u{00FB}": "ủ", "u\u{00F5}": "ũ", "u\u{00EF}": "ụ",
        "U\u{00D9}": "Ú", "U\u{00D8}": "Ù", "U\u{00DB}": "Ủ", "U\u{00D5}": "Ũ", "U\u{00CF}": "Ụ",
        "\u{00F6}\u{00F9}": "ứ", "\u{00F6}\u{00F8}": "ừ", "\u{00F6}\u{00FB}": "ử", "\u{00F6}\u{00F5}": "ữ", "\u{00F6}\u{00EF}": "ự",
        "\u{00D6}\u{00D9}": "Ứ", "\u{00D6}\u{00D8}": "Ừ", "\u{00D6}\u{00DB}": "Ử", "\u{00D6}\u{00D5}": "Ữ", "\u{00D6}\u{00CF}": "Ự",
        "y\u{00F9}": "ý", "y\u{00F8}": "ỳ", "y\u{00FB}": "ỷ", "y\u{00F5}": "ỹ", "y\u{00EF}": "ỵ",
        "Y\u{00D9}": "Ý", "Y\u{00D8}": "Ỳ", "Y\u{00DB}": "Ỷ", "Y\u{00D5}": "Ỹ", "Y\u{00CF}": "Ỵ"
    ]

    private static let vni1Map: [UInt32: Character] = [
        0x00F4: "ơ", 0x00D4: "Ơ", 0x00F6: "ư", 0x00D6: "Ư",
        0x00ED: "í", 0x00EC: "ì", 0x00E6: "ỉ", 0x00F3: "ĩ", 0x00F2: "ị",
        0x00CD: "Í", 0x00CC: "Ì", 0x00C6: "Ỉ", 0x00D3: "Ĩ", 0x00D2: "Ị",
        0x00EE: "ỵ", 0x00CE: "Ỵ", 0x00F1: "đ", 0x00D1: "Đ"
    ]

    private static let toneStylePairs: [(String, String)] = [
        ("òa", "oà"), ("óa", "oá"), ("ỏa", "oả"), ("õa", "oã"), ("ọa", "oạ"),
        ("òe", "oè"), ("óe", "oé"), ("ỏe", "oẻ"), ("õe", "oẽ"), ("ọe", "oẹ"),
        ("ùy", "uỳ"), ("úy", "uý"), ("ủy", "uỷ"), ("ũy", "uỹ"), ("ụy", "uỵ")
    ]

    static func removeDiacritics(_ text: String) -> String {
        let nfc = text.precomposedStringWithCanonicalMapping
        var out = ""
        out.reserveCapacity(nfc.count)
        for ch in nfc {
            let scalars = ch.unicodeScalars
            if scalars.count == 1, let mapped = stripMap[ch] {
                out.append(mapped)
            } else {
                // Fallback for any combining characters
                let decomp = String(ch).decomposedStringWithCanonicalMapping
                for sc in decomp.unicodeScalars {
                    if sc.value >= 0x0300 && sc.value <= 0x036F { continue }
                    let c = Character(sc)
                    out.append(stripMap[c] ?? c)
                }
            }
        }
        return out
    }

    static func toUpper(_ text: String) -> String {
        text.precomposedStringWithCanonicalMapping.uppercased(with: Locale(identifier: "vi_VN"))
    }

    static func toLower(_ text: String) -> String {
        text.precomposedStringWithCanonicalMapping.lowercased(with: Locale(identifier: "vi_VN"))
    }

    static func toTitleWords(_ text: String) -> String {
        let chars = Array(text.precomposedStringWithCanonicalMapping)
        var out = String()
        out.reserveCapacity(chars.count)
        var prev: Character? = nil
        let vi = Locale(identifier: "vi_VN")
        for ch in chars {
            let isWordStart = prev == nil || (!prev!.isLetter && !prev!.isNumber)
            if ch.isLetter {
                let s = String(ch)
                out.append(isWordStart ? s.uppercased(with: vi) : s.lowercased(with: vi))
            } else {
                out.append(ch)
            }
            prev = ch
        }
        return out
    }

    static func toSentenceCase(_ text: String) -> String {
        let vi = Locale(identifier: "vi_VN")
        let lowered = text.precomposedStringWithCanonicalMapping.lowercased(with: vi)
        var out = String()
        out.reserveCapacity(lowered.count)
        var capNext = true
        let skipChars: Set<Character> = ["\"", "'", "“", "‘", "(", "[", "-"]
        for ch in lowered {
            if ch == "\n" || ch == "\r" || ch == "." || ch == "!" || ch == "?" || ch == "…" {
                out.append(ch)
                capNext = true
                continue
            }
            if capNext {
                if ch.isWhitespace || skipChars.contains(ch) {
                    out.append(ch)
                    continue
                }
                if ch.isLetter {
                    out.append(String(ch).uppercased(with: vi))
                    capNext = false
                    continue
                }
                capNext = false
            }
            out.append(ch)
        }
        return out
    }

    static func toggleCase(_ text: String) -> String {
        let vi = Locale(identifier: "vi_VN")
        let nfc = text.precomposedStringWithCanonicalMapping
        var out = String()
        out.reserveCapacity(nfc.count)
        for ch in nfc {
            let s = String(ch)
            if ch.isUppercase {
                out.append(s.lowercased(with: vi))
            } else if ch.isLowercase {
                out.append(s.uppercased(with: vi))
            } else {
                out.append(ch)
            }
        }
        return out
    }

    static func toSlug(_ text: String) -> String {
        let ascii = removeDiacritics(text).lowercased()
        var out = String()
        var lastDash = true
        for scalar in ascii.unicodeScalars {
            let v = scalar.value
            if (v >= 97 && v <= 122) || (v >= 48 && v <= 57) {
                out.unicodeScalars.append(scalar)
                lastDash = false
            } else if !lastDash {
                out.append("-")
                lastDash = true
            }
        }
        if out.hasSuffix("-") {
            out.removeLast()
        }
        return out
    }

    static func cleanWhitespace(_ text: String) -> String {
        let norm = text.replacingOccurrences(of: "\r\n", with: "\n").replacingOccurrences(of: "\r", with: "\n")
        let rawLines = norm.components(separatedBy: "\n")
        var outLines: [String] = []
        var emptyStreak = 0
        let closePunct: Set<Character> = [",", ".", ";", ":", "!", "?", ")", "]"]

        for line in rawLines {
            let tokens = line.split(whereSeparator: { $0.isWhitespace })
            let joined = tokens.joined(separator: " ")
            if joined.isEmpty {
                emptyStreak += 1
                if emptyStreak <= 1 && !outLines.isEmpty {
                    outLines.append("")
                }
                continue
            }
            emptyStreak = 0
            let chars = Array(joined)
            var cleaned = String()
            for i in 0..<chars.count {
                if chars[i] == " " && i + 1 < chars.count && closePunct.contains(chars[i + 1]) {
                    continue
                }
                cleaned.append(chars[i])
            }
            outLines.append(cleaned)
        }
        while outLines.last == "" {
            outLines.removeLast()
        }
        return outLines.joined(separator: "\n")
    }

    static func normalizeToneStyle(_ text: String, modern: Bool) -> String {
        let chars = Array(text.precomposedStringWithCanonicalMapping)
        let vi = Locale(identifier: "vi_VN")
        var out = String()
        var i = 0
        while i < chars.count {
            if !chars[i].isLetter {
                out.append(chars[i])
                i += 1
                continue
            }
            var j = i
            while j < chars.count && chars[j].isLetter {
                j += 1
            }
            let word = Array(chars[i..<j])
            var replacedWord = word
            let n = word.count
            let startsQu = n >= 3 && String(word[0]).lowercased() == "q" && String(word[1]).lowercased() == "u"
            if n >= 2 && !startsQu {
                let tailLower = String(word[(n - 2)...]).lowercased(with: vi)
                for (oldP, modP) in toneStylePairs {
                    let src = modern ? oldP : modP
                    let dst = modern ? modP : oldP
                    if tailLower == src {
                        let dstChars = Array(dst)
                        for k in 0..<2 {
                            let isUp = word[n - 2 + k].isUppercase
                            let s = String(dstChars[k])
                            replacedWord[n - 2 + k] = Character(isUp ? s.uppercased(with: vi) : s)
                        }
                        break
                    }
                }
            }
            out.append(contentsOf: replacedWord)
            i = j
        }
        return out
    }

    static func convertToUnicode(_ text: String) -> String {
        // 1. NFD -> NFC
        var hasCombining = false
        for sc in text.unicodeScalars {
            if sc.value >= 0x0300 && sc.value <= 0x036F {
                hasCombining = true
                break
            }
        }
        if hasCombining {
            return text.precomposedStringWithCanonicalMapping
        }

        // 2. Detect VNI vs TCVN3
        let scalars = Array(text.unicodeScalars)
        var vniScore = 0
        var tcvnScore = 0
        var idx = 0
        while idx < scalars.count {
            if idx + 1 < scalars.count {
                let pair = String(scalars[idx]) + String(scalars[idx + 1])
                if vni2Map[pair] != nil {
                    vniScore += 5
                    idx += 2
                    continue
                }
            }
            let v = scalars[idx].value
            if vni1Map[v] != nil { vniScore += 1 }
            if tcvn3Map[v] != nil {
                tcvnScore += ((v >= 0xA1 && v <= 0xAE) || (v >= 0xB5 && v <= 0xBE) || (v >= 0xC7 && v <= 0xDE) || (v >= 0xF5 && v <= 0xFE)) ? 3 : 1
            }
            idx += 1
        }

        if vniScore > tcvnScore && vniScore > 0 {
            var out = ""
            var i = 0
            while i < scalars.count {
                if i + 1 < scalars.count {
                    let pair = String(scalars[i]) + String(scalars[i + 1])
                    if let u = vni2Map[pair] {
                        out.append(u)
                        i += 2
                        continue
                    }
                }
                if let u = vni1Map[scalars[i].value] {
                    out.append(u)
                } else {
                    out.unicodeScalars.append(scalars[i])
                }
                i += 1
            }
            return out
        }

        if tcvnScore > 0 {
            var out = ""
            for sc in scalars {
                if let u = tcvn3Map[sc.value] {
                    out.append(u)
                } else {
                    out.unicodeScalars.append(sc)
                }
            }
            return out
        }

        return text.precomposedStringWithCanonicalMapping
    }

    static func analyzeStats(_ text: String) -> Stats {
        if text.isEmpty { return Stats(words: 0, chars: 0, charsNoSpace: 0, lines: 0) }
        let nfc = text.precomposedStringWithCanonicalMapping
        let noSpace = nfc.filter { !$0.isWhitespace }.count
        let words = nfc.split(whereSeparator: { $0.isWhitespace }).count
        let lines = nfc.replacingOccurrences(of: "\r\n", with: "\n").components(separatedBy: "\n").count
        return Stats(words: words, chars: nfc.count, charsNoSpace: noSpace, lines: lines)
    }
}

struct TextToolsView: View {
    @State private var text = ""
    @State private var undoStack: [String] = []
    @State private var statusMessage = "100% ngoại tuyến — Bấm bất kỳ nút nào bên dưới để biến đổi văn bản ngay."

    private var stats: VuiKeyTextTools.Stats {
        VuiKeyTextTools.analyzeStats(text)
    }

    private func applyTransform(_ label: String, _ transform: (String) -> String) {
        undoStack.append(text)
        if undoStack.count > 20 { undoStack.removeFirst() }
        text = transform(text)
        statusMessage = "Đã áp dụng: \(label)"
    }

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    // Clipboard & Undo bar
                    HStack(spacing: 8) {
                        Button {
                            if let clip = UIPasteboard.general.string, !clip.isEmpty {
                                undoStack.append(text)
                                text = clip
                                statusMessage = "Đã dán từ Clipboard."
                            } else {
                                statusMessage = "Clipboard hiện đang trống."
                            }
                        } label: {
                            Label("Dán", systemImage: "doc.on.clipboard")
                        }
                        .buttonStyle(.bordered)

                        Button {
                            UIPasteboard.general.string = text
                            statusMessage = "Đã sao chép kết quả vào Clipboard."
                        } label: {
                            Label("Chép", systemImage: "doc.on.doc")
                        }
                        .buttonStyle(.borderedProminent)
                        .disabled(text.isEmpty)

                        Button {
                            if let prev = undoStack.popLast() {
                                text = prev
                                statusMessage = "Đã hoàn tác."
                            }
                        } label: {
                            Label("Hoàn tác", systemImage: "arrow.uturn.backward")
                        }
                        .buttonStyle(.bordered)
                        .disabled(undoStack.isEmpty)

                        Spacer()

                        Button(role: .destructive) {
                            if !text.isEmpty {
                                undoStack.append(text)
                                text = ""
                                statusMessage = "Đã xóa."
                            }
                        } label: {
                            Image(systemName: "trash")
                        }
                        .buttonStyle(.bordered)
                        .disabled(text.isEmpty)
                    }
                    .font(.caption.weight(.semibold))

                    // Text Editor
                    ZStack(alignment: .topLeading) {
                        TextEditor(text: $text)
                            .frame(minHeight: 150)
                            .padding(8)
                            .scrollContentBackground(.hidden)
                            .background(Color(.tertiarySystemBackground), in: RoundedRectangle(cornerRadius: 12))
                        if text.isEmpty {
                            Text("Nhập hoặc dán văn bản Tiếng Việt vào đây để bỏ dấu, đổi HOA/thường, chuyển mã TCVN3/VNI...")
                                .font(.subheadline)
                                .foregroundStyle(.tertiary)
                                .padding(16)
                                .allowsHitTesting(false)
                        }
                    }

                    // Live Stats & Status
                    HStack {
                        Text("\(stats.words) từ • \(stats.chars) ký tự (\(stats.charsNoSpace) không cách) • \(stats.lines) dòng")
                            .font(.caption2)
                            .foregroundStyle(.secondary)
                        Spacer()
                    }
                    Text(statusMessage)
                        .font(.caption.weight(.medium))
                        .foregroundStyle(.blue)

                    // Action Buttons Grid
                    LazyVGrid(columns: [GridItem(.flexible()), GridItem(.flexible())], spacing: 10) {
                        ToolActionButton(title: "Bỏ dấu Tiếng Việt", icon: "character") {
                            applyTransform("Bỏ dấu Tiếng Việt") { VuiKeyTextTools.removeDiacritics($0) }
                        }
                        ToolActionButton(title: "Đảo HOA ⇄ thường", icon: "arrow.up.arrow.down") {
                            applyTransform("Đảo HOA ⇄ thường") { VuiKeyTextTools.toggleCase($0) }
                        }
                        ToolActionButton(title: "IN HOA TOÀN BỘ", icon: "textformat.size.larger") {
                            applyTransform("IN HOA") { VuiKeyTextTools.toUpper($0) }
                        }
                        ToolActionButton(title: "chữ thường hết", icon: "textformat.size.smaller") {
                            applyTransform("chữ thường") { VuiKeyTextTools.toLower($0) }
                        }
                        ToolActionButton(title: "Viết Hoa Đầu Mỗi Từ", icon: "textformat") {
                            applyTransform("Đầu Mỗi Từ") { VuiKeyTextTools.toTitleWords($0) }
                        }
                        ToolActionButton(title: "Viết hoa đầu câu", icon: "text.alignleft") {
                            applyTransform("Đầu Câu") { VuiKeyTextTools.toSentenceCase($0) }
                        }
                        ToolActionButton(title: "Tạo URL Slug SEO", icon: "link") {
                            applyTransform("URL Slug") { VuiKeyTextTools.toSlug($0) }
                        }
                        ToolActionButton(title: "Dọn khoảng trắng", icon: "sparkles") {
                            applyTransform("Dọn khoảng trắng") { VuiKeyTextTools.cleanWhitespace($0) }
                        }
                        ToolActionButton(title: "Dấu mới (oà, uý)", icon: "wand.and.stars") {
                            applyTransform("Dấu kiểu mới") { VuiKeyTextTools.normalizeToneStyle($0, modern: true) }
                        }
                        ToolActionButton(title: "Dấu cũ (òa, úy)", icon: "book") {
                            applyTransform("Dấu kiểu cũ") { VuiKeyTextTools.normalizeToneStyle($0, modern: false) }
                        }
                    }

                    Button {
                        applyTransform("Chuyển TCVN3/VNI/NFD ➔ Unicode") { VuiKeyTextTools.convertToUnicode($0) }
                    } label: {
                        Label("Tự động chuyển TCVN3 / VNI / NFD ➔ Unicode chuẩn", systemImage: "arrow.triangle.2.circlepath")
                            .font(.subheadline.weight(.semibold))
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 10)
                    }
                    .buttonStyle(.borderedProminent)
                }
                .padding()
            }
            .navigationTitle("Công Cụ Văn Bản")
        }
    }
}

private struct ToolActionButton: View {
    let title: String
    let icon: String
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            HStack(spacing: 6) {
                Image(systemName: icon)
                    .font(.caption)
                Text(title)
                    .font(.caption.weight(.semibold))
                    .lineLimit(1)
                    .minimumScaleFactor(0.85)
                Spacer(minLength: 0)
            }
            .padding(.horizontal, 10)
            .padding(.vertical, 10)
            .frame(maxWidth: .infinity)
            .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 10))
        }
        .buttonStyle(.plain)
    }
}
