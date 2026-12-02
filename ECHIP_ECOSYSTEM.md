# Hệ Sinh Thái Công Nghệ eChip (`ECHIP COMPANY LIMITED`) — Kiến Trúc Phễu, Remote Config & Kiếm Tiền

> **Bắt buộc cho mọi AI Agent & Kỹ sư phần mềm:** Trước khi thiết kế giao diện, thêm tính năng mới, gắn quảng cáo, đặt link chéo hay đóng gói bản phát hành cho bất kỳ dự án nào của **Công ty TNHH eChip (`echipco.com`)**, hãy tuân thủ chuẩn kiến trúc hệ sinh thái thống nhất trong tài liệu này.

---

## 1. Bản Đồ 6 Ứng Dụng & Vai Trò Trong Hệ Sinh Thái

- **Tổ chức pháp lý:** `ECHIP COMPANY LIMITED` • Apple Team ID: `4Z5QMNAN23` • Google Play Account: `6459330376218429355`
- **Quy chuẩn Bundle ID mới (Apple / Cross-platform):** `com.echipco.<appname>`

| # | Ứng dụng | Bundle ID (iOS / Android) | Vai trò chiến lược | Mô hình doanh thu chính |
|---|---|---|---|---|
| 1 | **Đường Bay** (`duongbay.com` / `tongdailyve.com`) | `com.echipco.duongbay` / `com.tongdailyve.app` | **Đích chuyển đổi doanh thu cao (Cash Cow)** | Hoa hồng vé máy bay cá nhân & **vé đoàn**, hành lý, eSIM du lịch *(0% phí IAP theo Apple 3.1.3(e))* |
| 2 | **VuiCaHat Studio** (`vuicahat.com` + `dancaquanho.com`) | `com.echipco.vuicahat` / `com.vuicahat.mobile` | **Cộng đồng giữ chân & Doanh thu âm thanh** *(1 app hợp nhất 2 không gian VuiCaHat ⇄ Quan Họ)* | Gói phòng thu, dịch vụ âm thanh & cộng đồng trên web (`vuicahat.com`) |
| 3 | **VivuZa** (`vivuza.com`) | `com.echipco.vivuza` / `com.tinohub.vivu` | **Cộng đồng Du lịch/Phượt → Phễu vé đoàn** | Đổ khách tổ chức tour/nhóm phượt sang **Đường Bay** (`utm_source=vivuza`) |
| 4 | **Lịch Vạn Niên eChip** | `com.echipco.lichvannien` | **Nam châm DAU (mở mỗi ngày) + Freemium** | Gói **Pro 19k/năm • 49k trọn đời** + AdMob lịch sự + Phễu ngày Xuất Hành/Tết sang **Đường Bay** & lễ hội sang **VuiCaHat/Quan Họ** |
| 5 | **La Bàn Phong Thủy eChip** | `com.echipco.labanphongthuy` | **Nam châm tệp khách giàu (mua đất/xây nhà) + Freemium** | Gói **Pro 49k/năm • 99k trọn đời** + AdMob lịch sự + Phễu chéo sang **Lịch Vạn Niên** (chọn ngày động thổ/nhập trạch) & đối tác nội thất/BĐS |
| 6 | **VuiKey 0.0ms** | `com.echipco.vuikey` (+ `.keyboard`) | **Uy tín thương hiệu (Brand Trust — 100% offline)** | Hoàn toàn miễn phí, không quảng cáo, tạo niềm tin "app eChip sạch & mượt" + mục giới thiệu nhẹ hệ sinh thái |

---

## 2. Sơ Đồ Phễu Dẫn Khách Chéo (Contextual Cross-Pollination)

Mọi điểm chạm phễu phải **đúng ngữ cảnh nhu cầu** (không pop-up làm phiền) và **bắt buộc gắn UTM + tham số ngữ cảnh**:

1. **`VivuZa` → `Đường Bay` (`duongbay.com`):**
   - Vị trí: Thẻ gọn ở màn hình Tạo chuyến đi / Lịch trình nhóm (`slot: vivuza.trip_banner`).
   - Mục tiêu: Kéo trưởng đoàn/nhóm phượt đặt vé máy bay đoàn & eSIM.
   - Link mẫu: `https://duongbay.com/?utm_source=vivuza&utm_medium=sdui&utm_slot=trip_banner`
2. **`Lịch Vạn Niên` → `Đường Bay` (`duongbay.com`):**
   - Vị trí: Ngay dưới mục **Hướng Xuất Hành**, **Xem Ngày Tốt Xuất Hành**, và **Đếm Ngược Tết** (`slot: lich.xuat_hanh`).
   - Kỹ thuật nâng cao: **Truyền thẳng ngày đẹp người dùng vừa chọn** (`?date=YYYY-MM-DD&utm_source=lichvannien&utm_slot=xuat_hanh`) để Đường Bay mở sẵn đúng ngày bay đó!
3. **`Lịch Vạn Niên` ↔ `VuiCaHat / Dân Ca Quan Họ`:**
   - Dịp Mùng 1, Rằm, Hội Lim, Vu Lan, Tết → hiển thị thẻ văn hóa nhẹ (`slot: lich.seasonal_promo`) mời lên chiếu Quan Họ / phòng thu VuiCaHat.
   - Trong `VuiCaHat` (tab Cài đặt / Tiện ích — `slot: vuicahat.tools_banner`): gợi ý tải Lịch Vạn Niên & đặt vé trẩy hội/về quê qua Đường Bay. **Tuyệt đối không đặt banner quảng cáo che sân khấu ca hát.**
4. **`La Bàn Phong Thủy` → `Lịch Vạn Niên`:**
   - Tại tab **Gia Chủ** (`slot: laban.house_footer`): sau khi xem hướng nhà hợp năm sinh `{birthYear}`, gợi ý mở Lịch Vạn Niên để chọn ngày Động Thổ / Nhập Trạch hợp tuổi đó.
5. **Mọi app đều có 1 khối `"Hệ sinh thái eChip"`** trong trang Cài đặt / Mở rộng, render tự động từ `ecosystem/config.json` (tự ẩn app hiện tại).

---

## 3. Kiến Trúc Linh Hoạt Kiểu Shopee: Remote Config + Giao Diện Mùa Vụ + Hybrid Live UI

Để mọi app eChip **sinh động, đổi diện mạo theo mùa vụ (Tết, Hội Lim, Trung Thu, Vu Lan, Siêu Sale) và bật/tắt phễu hay gói Pro linh hoạt mà KHÔNG phải chờ Apple/Google duyệt lại bản build**, hệ sinh thái áp dụng mô hình **3 lớp**:

### Lớp 1 — Lõi Native / Offline-First (Nằm cứng trong app binary)
- Toàn bộ thuật toán lõi (**La Kinh 60fps, Cảm biến từ kế, Camera AR, Thước Lỗ Ban, Lịch Thiên Văn UTC+7 Hồ Ngọc Đức, VuiKeyEngine 0.0ms, Rust 48kHz Audio DSP**) phải chạy **100% offline, khởi động 0ms**, không bao giờ lỗi trắng màn hình khi mất mạng.

### Lớp 2 — Phân Tầng Quản Trị Admin (2 Tầng) + Remote Config (`https://echipco.com/ecosystem/config.json`)
- **Phân quyền quản trị rõ ràng theo quy mô sản phẩm:**
  - **Các app CÓ trang quản trị riêng chi tiết (`VuiCaHat Studio`, `Đường Bay`, `VivuZa`):** Điều chỉnh sâu về giao diện, phòng hát, tuyến bay, khuyến mãi và phân quyền nhân sự **ngay trong trang Admin của chính web đó** (`vuicahat.com/admin`, `duongbay.com/admin`, ...). Các app này có thể đọc thêm danh mục sản phẩm chung hoặc mùa vụ từ `echipco.com/ecosystem/config.json` khi cần.
  - **Các app tiện ích KHÔNG có trang web admin riêng (`Lịch Vạn Niên eChip`, `La Bàn Phong Thủy eChip`) & Danh mục Hệ sinh thái chung:** Quản trị trực tiếp tại **`https://echipco.com/admin/`** (ghi atomic ra `https://echipco.com/ecosystem/config.json`, có lịch sử rollback 20 bản).
- Nguồn chuẩn: [ecosystem/config.json](file:///home/tao/Projects/echipco.com/ecosystem/config.json), [ecosystem/echip-sdk.js](file:///home/tao/Projects/echipco.com/ecosystem/echip-sdk.js) & [admin/index.html](file:///home/tao/Projects/echipco.com/admin/index.html).
- Cơ chế **Stale-While-Revalidate (SWR)**: App đọc ngay bản cache trong `localStorage` ở `0ms`, sau đó âm thầm tải bản mới từ `https://echipco.com/ecosystem/config.json` khi có mạng.
- Những gì điều khiển được từ xa tức thì (không cần build lại app):
  1. **Chủ đề Mùa Vụ (`activeSeason`):** `default`, `tet` (hoa đào/mai rơi, tông đỏ vàng), `hoilim` (Quan Họ Kinh Bắc), `trungthu` (lồng đèn), `vulan` (hoa sen).
  2. **Server-Driven UI Slots (`placements`):** Đổi tiêu đề, nội dung, ảnh/icon, link đích, UTM, bật/tắt từng thẻ phễu theo từng mùa vụ.
  3. **Feature Flags & Monetization (`apps.<id>.flags`):** Bật/tắt từ xa `adsEnabled`, `proPaywallEnabled`, `rewardedTrialEnabled` theo từng giai đoạn (vd: `v1.0` tắt quảng cáo để gom 5★, `v1.1` bật từ xa!).
  4. **Nội dung động theo mùa (`dynamicContent`):** Câu chúc Tết/danh ngôn ngày, gói Văn Khấn lễ hội mới, thông báo bảo trì/nâng cấp.

### Lớp 3 — Web-Hybrid Live Stage (Như cách VuiCaHat & Đường Bay đang dùng)
- Các ứng dụng gắn liền dịch vụ trực tuyến (`VuiCaHat Studio`, `Đường Bay`, `VivuZa`) đặt phần giao diện nghiệp vụ trên web production (`vuicahat.com`, `tongdailyve.com`, `vivuza.com`) kết hợp **Native Shell** (Tab Bar, Safe Area, 48kHz Audio Engine, GPS/PTT, Offline Guide) để cập nhật UI/tính năng gần như tức thời mỗi ngày.

---

## 4. Chiến Lược Quảng Cáo & Giá Gói Pro (Rẻ Hơn Đối Thủ 50–70%)

1. **Nguyên tắc Quảng Cáo "Lịch Sự — Không Tẩy Chay":**
   - **CẤM** quảng cáo che toàn màn hình (Interstitial / App Open) lúc vừa mở app.
   - Chỉ dùng tối đa **1 Banner gọn** ở bản Miễn phí + **Rewarded Video tự nguyện** (khách chủ động xem 1 video ngắn để dùng thử tính năng Pro 24h).
   - Dành **20–30% slot** cho **House Ads nội bộ eChip** (kéo khách miễn phí sang `duongbay.com` / `vuicahat.com`).
2. **Định giá phá đảo (cùng Apple Small Business Program & Google Play 15% fee):**
   - **Lịch Vạn Niên eChip Pro:** `19.000đ / năm` hoặc **`49.000đ / TRỌN ĐỜI`** (mua 1 lần, không gia hạn ngầm).
   - **La Bàn Phong Thủy eChip Pro:** `49.000đ / năm` hoặc **`99.000đ / TRỌN ĐỜI`** (mở khóa Vệ Tinh, Camera AR, Phi Tinh Vận 9, Tam Hợp Tam Châm, 64 Quẻ, Full 3 Thước Lỗ Ban, lưu hồ sơ nhiều công trình).
3. **Lộ trình 2 nhịp:**
   - **Nhịp 1 (`v1.0`):** `adsEnabled: false`, `proPaywallEnabled: false` — ra mắt sạch tuyệt đối (chỉ bật phễu ngữ cảnh sang `duongbay.com` & hệ sinh thái) để gom đánh giá 5★ và leo TOP từ khóa.
   - **Nhịp 2 (`v1.1`):** Khi hoàn tất Paid Apps Agreement + Small Business 15%, bật IAP Pro + Banner lịch sự cho bản Free.

---

## 5. ⚠️ 4 Luật Sống Còn Của Apple App Store & Google Play (Không Được Vi Phạm)

1. **Apple Guideline 3.1.1 (IAP):** Mọi gói mở khóa tính năng số bên trong app iOS/Android (tắt quảng cáo, mở khóa tầng La Kinh/Vệ Tinh) **BẮT BUỘC** đi qua **Apple In-App Purchase / Google Play Billing**. Tuyệt đối không gắn QR chuyển khoản ngân hàng để mua gói Pro bên trong app iOS.
2. **Apple Guideline 3.1.3(e) (Dịch vụ thực tế):** Dẫn khách sang **`duongbay.com`** đặt vé máy bay, eSIM, du lịch là dịch vụ ngoài đời thực — **hợp lệ 100% và miễn phí sàn 0%**.
3. **Apple Guideline 2.5.2 (OTA Compliance):** Remote Config (`config.json`) chỉ được phép cập nhật **dữ liệu JSON, màu sắc/CSS mùa vụ, văn bản, danh mục, banner SDUI, câu chúc, văn khấn** — tuyệt đối **KHÔNG** tải và thực thi mã nhị phân native từ xa.
4. **Quyền riêng tư (Privacy First):** `VuiKey` giữ `RequestsOpenAccess = false` (100% offline, không tích hợp AdMob/tracking). Các app còn lại khai báo trung thực App Privacy & không gắn SDK theo dõi (ATT) khi chưa thực sự cần.
