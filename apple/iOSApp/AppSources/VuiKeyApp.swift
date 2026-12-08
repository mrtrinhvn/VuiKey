import SwiftUI
import UIKit

@main
struct VuiKeyApp: App {
    var body: some Scene {
        WindowGroup {
            MainTabView()
        }
    }
}

struct MainTabView: View {
    var body: some View {
        TabView {
            PlaygroundView()
                .tabItem {
                    Label("Gõ Thử", systemImage: "keyboard.fill")
                }

            TextToolsView()
                .tabItem {
                    Label("Công Cụ", systemImage: "wrench.and.screwdriver.fill")
                }

            SetupGuideView()
                .tabItem {
                    Label("Kích Hoạt", systemImage: "gearshape.2.fill")
                }

            PrivacyAboutView()
                .tabItem {
                    Label("Riêng Tư", systemImage: "lock.shield.fill")
                }
        }
        .tint(Color(red: 37/255, green: 99/255, blue: 235/255))
    }
}

struct PlaygroundView: View {
    @State private var editorText = ""
    @State private var simMode: InputMode = .telex
    @State private var simRaw = "xinchao vieetj nam"
    @State private var simResult = ""
    @State private var simMicros: Double = 0.0
    @State private var isVuiKeyEnabled = false

    private let quickSamples: [(String, String, InputMode)] = [
        ("Tiếng Việt chuẩn", "tieengs vieetj 0.0ms sieeu muwowtj", .telex),
        ("Smart English", "review code tren iphone va macbook", .telex),
        ("Kiểu gõ VNI", "Vie6t5 Nam que6 huo7ng to6i", .vni),
        ("Gõ dấu tự do", "dduwowngf bay deeps truowngf", .telex)
    ]

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(spacing: 16) {
                    // Keyboard status card
                    HStack(spacing: 14) {
                        Image(systemName: isVuiKeyEnabled ? "checkmark.seal.fill" : "keyboard.badge.ellipsis")
                            .font(.system(size: 30))
                            .foregroundStyle(isVuiKeyEnabled ? .green : .blue)
                        VStack(alignment: .leading, spacing: 4) {
                            Text(isVuiKeyEnabled ? "Bàn phím VuiKey đã sẵn sàng" : "Chưa bật bàn phím VuiKey")
                                .font(.headline)
                            Text(isVuiKeyEnabled
                                 ? "Nhấn nút quả địa cầu 🌐 trên bàn phím để chuyển sang VuiKey."
                                 : "Bật trong Cài đặt → Bàn phím để gõ tiếng Việt 0.0ms trên mọi ứng dụng.")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                        }
                        Spacer()
                    }
                    .padding()
                    .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 16))

                    if !isVuiKeyEnabled {
                        Button {
                            if let url = URL(string: UIApplication.openSettingsURLString) {
                                UIApplication.shared.open(url)
                            }
                        } label: {
                            Label("Mở Cài đặt để bật VuiKey", systemImage: "arrow.up.forward.app.fill")
                                .font(.subheadline.weight(.semibold))
                                .frame(maxWidth: .infinity)
                                .padding(.vertical, 12)
                        }
                        .buttonStyle(.borderedProminent)
                    }

                    // Live System Keyboard Test Area
                    VStack(alignment: .leading, spacing: 8) {
                        HStack {
                            Label("Khung Gõ Thử Bàn Phím", systemImage: "square.and.pencil")
                                .font(.subheadline.weight(.semibold))
                            Spacer()
                            if !editorText.isEmpty {
                                Button("Xóa") { editorText = "" }
                                    .font(.caption)
                            }
                        }
                        ZStack(alignment: .topLeading) {
                            TextEditor(text: $editorText)
                                .frame(minHeight: 110)
                                .padding(8)
                                .scrollContentBackground(.hidden)
                                .background(Color(.tertiarySystemBackground), in: RoundedRectangle(cornerRadius: 12))
                            if editorText.isEmpty {
                                Text("Chạm vào đây và chọn bàn phím VuiKey (🌐) để gõ thử ngay...")
                                    .font(.subheadline)
                                    .foregroundStyle(.tertiary)
                                    .padding(16)
                                    .allowsHitTesting(false)
                            }
                        }
                    }
                    .padding()
                    .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 16))

                    // Live Built-in VuiKeyEngine 0.0ms Benchmark
                    VStack(alignment: .leading, spacing: 12) {
                        HStack {
                            Label("Trình Mô Phỏng Lõi VuiKeyEngine", systemImage: "bolt.fill")
                                .font(.subheadline.weight(.semibold))
                            Spacer()
                            Text(String(format: "%.2f ms", simMicros / 1000.0))
                                .font(.caption.monospacedDigit().bold())
                                .padding(.horizontal, 8)
                                .padding(.vertical, 4)
                                .background(Color.green.opacity(0.16), in: Capsule())
                                .foregroundStyle(.green)
                        }

                        Picker("Kiểu gõ", selection: $simMode) {
                            ForEach(InputMode.allCases, id: \.rawValue) { m in
                                Text(m.displayName).tag(m)
                            }
                        }
                        .pickerStyle(.segmented)
                        .onChange(of: simMode) { _ in runSimulation() }

                        TextField("Nhập chuỗi phím thô (vd: tieengs vieetj)", text: $simRaw)
                            .textInputAutocapitalization(.never)
                            .autocorrectionDisabled(true)
                            .padding(10)
                            .background(Color(.tertiarySystemBackground), in: RoundedRectangle(cornerRadius: 10))
                            .onChange(of: simRaw) { _ in runSimulation() }

                        VStack(alignment: .leading, spacing: 4) {
                            Text("Kết quả bộ gõ:")
                                .font(.caption)
                                .foregroundStyle(.secondary)
                            Text(simResult.isEmpty ? "—" : simResult)
                                .font(.title3.weight(.semibold))
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(12)
                                .background(Color.blue.opacity(0.08), in: RoundedRectangle(cornerRadius: 10))
                        }

                        ScrollView(.horizontal, showsIndicators: false) {
                            HStack(spacing: 8) {
                                ForEach(quickSamples, id: \.0) { sample in
                                    Button(sample.0) {
                                        simMode = sample.2
                                        simRaw = sample.1
                                        runSimulation()
                                    }
                                    .font(.caption.weight(.medium))
                                    .buttonStyle(.bordered)
                                }
                            }
                        }
                    }
                    .padding()
                    .background(Color(.secondarySystemBackground), in: RoundedRectangle(cornerRadius: 16))
                }
                .padding()
            }
            .navigationTitle("VuiKey 0.0ms")
            .onAppear {
                refreshKeyboardStatus()
                runSimulation()
            }
            .onReceive(NotificationCenter.default.publisher(for: UIApplication.didBecomeActiveNotification)) { _ in
                refreshKeyboardStatus()
            }
        }
    }

    private func refreshKeyboardStatus() {
        let modes = UserDefaults.standard.stringArray(forKey: "AppleKeyboards") ?? []
        isVuiKeyEnabled = modes.contains { $0.contains("com.echipco.vuikey") }
    }

    private func runSimulation() {
        let engine = VuiKeyEngine(config: VuiKeyConfig(
            enabled: true,
            mode: simMode,
            smartEnglish: true,
            syllableSplit: true,
            modernToneStyle: true
        ))
        let start = CFAbsoluteTimeGetCurrent()
        var out: [Character] = []
        for ch in simRaw {
            if ch == " " {
                engine.reset()
                out.append(" ")
                continue
            }
            let act = engine.processKey(ch)
            if act.swallow {
                let drop = min(act.backspaces, out.count)
                if drop > 0 { out.removeLast(drop) }
                out.append(contentsOf: act.commitText)
            } else {
                out.append(ch)
            }
        }
        let elapsedUs = (CFAbsoluteTimeGetCurrent() - start) * 1_000_000.0
        simMicros = elapsedUs
        simResult = String(out)
    }
}

struct SetupGuideView: View {
    private let steps: [(String, String, String)] = [
        ("1", "Mở Cài đặt iPhone", "Nhấn nút bên dưới hoặc mở ứng dụng Cài đặt → Cài đặt chung → Bàn phím."),
        ("2", "Thêm bàn phím VuiKey", "Chọn Bàn phím → Thêm bàn phím mới... → chọn VuiKey."),
        ("3", "Không cần Toàn quyền Truy cập", "VuiKey hoạt động 100% ngoại tuyến — bạn KHÔNG cần bật 'Cho phép truy cập đầy đủ'."),
        ("4", "Chuyển sang VuiKey", "Trong bất kỳ ứng dụng nào, nhấn giữ biểu tượng quả địa cầu 🌐 để chọn VuiKey.")
    ]

    var body: some View {
        NavigationStack {
            List {
                Section("4 Bước Kích Hoạt Nhanh") {
                    ForEach(steps, id: \.0) { num, title, desc in
                        HStack(alignment: .top, spacing: 12) {
                            Text(num)
                                .font(.headline.bold())
                                .foregroundStyle(.white)
                                .frame(width: 28, height: 28)
                                .background(Color.blue, in: Circle())
                            VStack(alignment: .leading, spacing: 4) {
                                Text(title).font(.subheadline.weight(.semibold))
                                Text(desc).font(.caption).foregroundStyle(.secondary)
                            }
                        }
                        .padding(.vertical, 4)
                    }
                    Button {
                        if let url = URL(string: UIApplication.openSettingsURLString) {
                            UIApplication.shared.open(url)
                        }
                    } label: {
                        Label("Mở Cài đặt ngay", systemImage: "gear")
                            .frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.borderedProminent)
                    .padding(.vertical, 4)
                }

                Section("Quy Tắc Gõ Nhanh (Telex / VNI)") {
                    RuleRow(title: "Dấu thanh Telex", detail: "s (sắc) • f (huyền) • r (hỏi) • x (ngã) • j (nặng) • z (xóa dấu)")
                    RuleRow(title: "Chữ ghép Telex", detail: "aa→â • aw→ă • ee→ê • oo→ô • ow→ơ • uw→ư • dd→đ")
                    RuleRow(title: "Dấu thanh VNI", detail: "1 (sắc) • 2 (huyền) • 3 (hỏi) • 4 (ngã) • 5 (nặng) • 0 (xóa)")
                    RuleRow(title: "Chữ ghép VNI", detail: "a6→â • a8→ă • e6→ê • o6→ô • o7→ơ • u7→ư • d9→đ")
                    RuleRow(title: "Di chuyển con trỏ", detail: "Vuốt ngang trên phím Dấu cách (Spacebar) để rê con trỏ chính xác")
                }
            }
            .navigationTitle("Hướng Dẫn Kích Hoạt")
        }
    }
}

struct RuleRow: View {
    let title: String
    let detail: String
    var body: some View {
        VStack(alignment: .leading, spacing: 3) {
            Text(title).font(.subheadline.weight(.semibold))
            Text(detail).font(.caption).foregroundStyle(.secondary)
        }
        .padding(.vertical, 2)
    }
}

struct PrivacyAboutView: View {
    var body: some View {
        NavigationStack {
            List {
                Section("Cam Kết Bảo Mật Tuyệt Đối") {
                    Label("100% Ngoại tuyến — Không dùng Internet", systemImage: "wifi.slash")
                    Label("Không yêu cầu 'Toàn quyền truy cập'", systemImage: "hand.raised.slash.fill")
                    Label("Không lưu lịch sử gõ, mật khẩu hay thẻ tín dụng", systemImage: "checkmark.shield.fill")
                    Label("Tiêu thụ < 5 MB RAM, độ trễ xử lý 0.0 ms", systemImage: "bolt.shield.fill")
                }

                Section("Thông Tin Ứng Dụng") {
                    LabeledContent("Phiên bản", value: "1.0.3 (Build 103)")
                    LabeledContent("Phát triển bởi", value: "ECHIP COMPANY LIMITED")
                    Link(destination: URL(string: "https://echipco.com/chinh-sach.html#bao-mat")!) {
                        Label("Chính sách bảo mật", systemImage: "doc.text.fill")
                    }
                    Link(destination: URL(string: "mailto:contact@echipco.com")!) {
                        Label("Liên hệ hỗ trợ: contact@echipco.com", systemImage: "envelope.fill")
                    }
                }
            }
            .navigationTitle("Quyền Riêng Tư")
        }
    }
}
