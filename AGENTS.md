# VuiKey — AI Agent Instructions (`AGENTS.md`)

**VuiKey** is a next-generation Vietnamese Input Method (`Telex`, `VNI`, `Telex + VNI`) for **Linux Desktop** (`X11` & `Wayland` across Ubuntu, Pop!_OS, Linux Mint, Debian, Fedora, Arch, openSUSE) and **Windows 10/11 (64-bit Portable)**, developed by [**Công ty TNHH eChip (`echipco.com`)**](https://echipco.com) and [**VuiCaHat (`vuicahat.com`)**](https://vuicahat.com).

- **Full Project History & Architecture Reference:** See [docs/PROJECT_HISTORY.md](docs/PROJECT_HISTORY.md) (originating from Antigravity conversation `b96e460b-37e5-4d60-bbd7-97fa242a1d42`).

## Key Repository Layout
- `internal/engine/engine.go` & `internal/engine/phonology.go`: Pure-Go Vietnamese linguistic engine (Sliding Syllable Window, Free-style delayed `d ➔ đ`, 5-order `ươ`, Instant Backspace Unseal, Phonotactic Smart English Guard).
- `fcitx5/vuikey_fcitx5.cpp` & `cmd/libvuikey_core/main.go`: Native C++/Go Fcitx5 plugin (`libvuikey-fcitx5.so`) using `EventWatcherPhase::PreInputMethod` for `0.00ms` latency across X11 & Wayland.
- `internal/ui/ui.go` & `cmd/vuikey/main.go`: Linux GTK3 + Ayatana AppIndicator3 GUI (`VuiKey Studio`) and CLI.
- `cmd/vuikey_windows/main_windows.go`: Native Win32 GUI + System Tray + `WH_KEYBOARD_LL` / `KEYEVENTF_UNICODE` portable executable (`VuiKey.exe`) for Windows 10/11.
- `scripts/install-linux.sh`: Universal 1-line installer for Debian/Ubuntu (`apt`), Fedora/RHEL (`dnf`), Arch (`pacman`), and openSUSE (`zypper`).
- `scripts/build-release.sh`: Builds `dist/vuikey_1.0.0_amd64.deb`, `dist/vuikey-1.0.0-linux-x86_64.tar.gz`, and `dist/VuiKey-1.0.0-windows-amd64.zip`.

## Autonomous Build & Verification Workflow
1. **Run Linguistic Engine Unit Tests:**
   ```bash
   go test -v ./internal/engine
   ```
2. **Build All Linux & Windows Release Artifacts:**
   ```bash
   ./scripts/install-linux.sh
   ./scripts/build-release.sh
   ```

<!-- ECHIP_ECOSYSTEM_GOVERNANCE -->
## Hệ Sinh Thái eChip & Remote Config (Đọc bắt buộc trước khi làm tính năng/UI)

- **Tài liệu chuẩn hệ sinh thái:** Xem đầy đủ tại [`ECHIP_ECOSYSTEM.md`](./ECHIP_ECOSYSTEM.md).
- **Vai trò của dự án này:** Ứng Dụng Xây Dựng Uy Tín Thương Hiệu (**VuiKey 0.0ms** — 100% Ngoại Tuyến).
- **Remote Config kiểu Shopee:** `https://echipco.com/ecosystem/config.json` (SDK dùng chung: `https://echipco.com/ecosystem/echip-sdk.js`).
- **Quy tắc riêng cho dự án này:**
- Bundle ID: `com.echipco.vuikey` + `com.echipco.vuikey.keyboard` (iOS) / `com.echipco.vuikey` (Android).
- **Nguyên tắc bất di bất dịch:** Giữ `RequestsOpenAccess = false`, 100% ngoại tuyến, **KHÔNG gắn AdMob / tracking / Remote Config mạng** trong Keyboard Extension để giữ trọn vẹn niềm tin bảo mật tuyệt đối.
- Chỉ đặt mục giới thiệu nhẹ sản phẩm khác của `ECHIP COMPANY LIMITED` trong trang Giới thiệu / Quyền riêng tư của container app.
<!-- ECHIP_ECOSYSTEM_GOVERNANCE -->
