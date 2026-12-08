package ui

/*
#cgo pkg-config: gtk+-3.0 ayatana-appindicator3-0.1
#include <gtk/gtk.h>
#include <libayatana-appindicator/app-indicator.h>
#include <stdlib.h>
#include <string.h>

extern void goOnToggleClicked();
extern void goOnModeChanged(int mode);
extern void goOnFeatureToggled(int feature, int active);
extern void goOnNextSampleClicked();
extern void goOnOpenURLClicked(int target);
extern void goOnQuitClicked();

extern char* goOnToolkitTransform(int actionID, char *inputText, char **outStatus);
extern char* goOnToolkitConvert(int srcIdx, int dstIdx, char *inputText, char **outStatus);
extern char* goOnToolkitStats(char *inputText);
extern void goOnTrayClipboardAction(int actionID);

extern void goOnMacroSave(char *key, char *val);
extern void goOnMacroDelete(char *key);
extern void goOnMacroLoadPresets();
extern void goOnMacroSyncRequest();

static AppIndicator *indicator = NULL;
static GtkWidget *win = NULL;
static GtkWidget *notebook = NULL;
static GtkWidget *status_btn = NULL;
static GtkWidget *mode_combo = NULL;
static GtkWidget *chk_macros_tab1 = NULL;
static GtkWidget *chk_macros_tab3 = NULL;
static GtkWidget *sample_cat_lbl = NULL;
static GtkWidget *sample_quote_lbl = NULL;
static GtkWidget *sample_hint_lbl = NULL;
static GtkWidget *sample_link_btn = NULL;
static GtkWidget *test_entry = NULL;
static GtkWidget *stats_lbl = NULL;

// Tab 2: Text Toolkit widgets
static GtkWidget *toolkit_text_view = NULL;
static GtkTextBuffer *toolkit_buf = NULL;
static GtkWidget *toolkit_stats_lbl = NULL;
static GtkWidget *toolkit_status_lbl = NULL;
static GtkWidget *enc_src_combo = NULL;
static GtkWidget *enc_dst_combo = NULL;

// Tab 3: Macro manager widgets
static GtkListStore *macro_store = NULL;
static GtkWidget *macro_tree = NULL;
static GtkWidget *macro_key_entry = NULL;
static GtkWidget *macro_val_entry = NULL;
static GtkWidget *macro_status_lbl = NULL;

static int syncing_ui = 0;

static void on_toggle_btn(GtkWidget *w, gpointer data) {
    goOnToggleClicked();
}

static void on_mode_combo_changed(GtkComboBox *cb, gpointer data) {
    int idx = gtk_combo_box_get_active(cb);
    goOnModeChanged(idx);
}

static void on_split_toggled(GtkToggleButton *tb, gpointer data) {
    if (!syncing_ui) goOnFeatureToggled(1, gtk_toggle_button_get_active(tb));
}

static void on_eng_toggled(GtkToggleButton *tb, gpointer data) {
    if (!syncing_ui) goOnFeatureToggled(2, gtk_toggle_button_get_active(tb));
}

static void on_modern_tone_toggled(GtkToggleButton *tb, gpointer data) {
    if (!syncing_ui) goOnFeatureToggled(3, gtk_toggle_button_get_active(tb));
}

static void on_macros_toggled(GtkToggleButton *tb, gpointer data) {
    if (syncing_ui) return;
    int active = gtk_toggle_button_get_active(tb);
    syncing_ui = 1;
    if (chk_macros_tab1 && GTK_WIDGET(tb) != chk_macros_tab1) {
        gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_macros_tab1), active);
    }
    if (chk_macros_tab3 && GTK_WIDGET(tb) != chk_macros_tab3) {
        gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_macros_tab3), active);
    }
    syncing_ui = 0;
    goOnFeatureToggled(4, active);
}

static void on_quick_telex_toggled(GtkToggleButton *tb, gpointer data) {
    if (!syncing_ui) goOnFeatureToggled(5, gtk_toggle_button_get_active(tb));
}

static void on_autocap_toggled(GtkToggleButton *tb, gpointer data) {
    if (!syncing_ui) goOnFeatureToggled(6, gtk_toggle_button_get_active(tb));
}

static void on_next_sample_btn(GtkWidget *w, gpointer data) {
    goOnNextSampleClicked();
}

static void on_clear_test_btn(GtkWidget *w, gpointer data) {
    if (test_entry) {
        gtk_entry_set_text(GTK_ENTRY(test_entry), "");
        gtk_widget_grab_focus(test_entry);
    }
}

static void on_open_url_0(GtkWidget *w, gpointer data) { goOnOpenURLClicked(0); }
static void on_open_url_1(GtkWidget *w, gpointer data) { goOnOpenURLClicked(1); }
static void on_open_url_2(GtkWidget *w, gpointer data) { goOnOpenURLClicked(2); }

static void on_show_window(GtkMenuItem *item, gpointer data) {
    if (win) {
        gtk_widget_show_all(win);
        gtk_window_present(GTK_WINDOW(win));
    }
}

static void open_toolkit_tab() {
    if (win) {
        gtk_widget_show_all(win);
        if (notebook) gtk_notebook_set_current_page(GTK_NOTEBOOK(notebook), 1);
        gtk_window_present(GTK_WINDOW(win));
        if (toolkit_text_view) gtk_widget_grab_focus(toolkit_text_view);
    }
}

static void on_open_toolkit_menu(GtkMenuItem *item, gpointer data) {
    open_toolkit_tab();
}

static void on_tray_vn_telex(GtkMenuItem *item, gpointer data) {
    goOnModeChanged(0);
}

static void on_tray_vn_vni(GtkMenuItem *item, gpointer data) {
    goOnModeChanged(1);
}

static void on_tray_en(GtkMenuItem *item, gpointer data) {
    goOnModeChanged(99);
}

static void on_tray_clip_action(GtkMenuItem *item, gpointer data) {
    int actionID = GPOINTER_TO_INT(data);
    goOnTrayClipboardAction(actionID);
}

static void on_quit_menu(GtkMenuItem *item, gpointer data) {
    goOnQuitClicked();
    gtk_main_quit();
}

static gboolean on_win_delete(GtkWidget *w, GdkEvent *e, gpointer data) {
    gtk_widget_hide(w);
    return TRUE;
}

// --- Tab 2 Helpers ---
static gchar* get_toolkit_text() {
    if (!toolkit_buf) return g_strdup("");
    GtkTextIter start, end;
    gtk_text_buffer_get_start_iter(toolkit_buf, &start);
    gtk_text_buffer_get_end_iter(toolkit_buf, &end);
    return gtk_text_buffer_get_text(toolkit_buf, &start, &end, FALSE);
}

static void set_toolkit_text(const char *txt) {
    if (!toolkit_buf) return;
    gtk_text_buffer_set_text(toolkit_buf, txt ? txt : "", -1);
}

static void refresh_toolkit_stats() {
    if (!toolkit_stats_lbl) return;
    gchar *txt = get_toolkit_text();
    char *stats = goOnToolkitStats(txt);
    if (stats) {
        gtk_label_set_text(GTK_LABEL(toolkit_stats_lbl), stats);
        free(stats);
    }
    g_free(txt);
}

static void on_toolkit_buf_changed(GtkTextBuffer *buf, gpointer data) {
    refresh_toolkit_stats();
}

static void on_toolkit_paste_btn(GtkWidget *w, gpointer data) {
    GtkClipboard *cb = gtk_clipboard_get(GDK_SELECTION_CLIPBOARD);
    gchar *txt = gtk_clipboard_wait_for_text(cb);
    if (txt) {
        set_toolkit_text(txt);
        g_free(txt);
        if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), "📋 Đã dán văn bản từ Clipboard.");
    } else {
        if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), "⚠️ Clipboard hiện đang trống hoặc không phải văn bản.");
    }
}

static void on_toolkit_copy_btn(GtkWidget *w, gpointer data) {
    gchar *txt = get_toolkit_text();
    GtkClipboard *cb = gtk_clipboard_get(GDK_SELECTION_CLIPBOARD);
    gtk_clipboard_set_text(cb, txt, -1);
    gtk_clipboard_store(cb);
    g_free(txt);
    if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), "📄 Đã sao chép kết quả vào Clipboard.");
}

static void on_toolkit_clear_btn(GtkWidget *w, gpointer data) {
    set_toolkit_text("");
    if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), "🧹 Đã xóa nội dung ô công cụ.");
    if (toolkit_text_view) gtk_widget_grab_focus(toolkit_text_view);
}

static void on_toolkit_undo_btn(GtkWidget *w, gpointer data) {
    char *status = NULL;
    char *res = goOnToolkitTransform(0, "", &status);
    if (res) {
        set_toolkit_text(res);
        free(res);
    }
    if (status) {
        if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), status);
        free(status);
    }
}

static void on_toolkit_action_btn(GtkWidget *w, gpointer data) {
    int actionID = GPOINTER_TO_INT(data);
    gchar *txt = get_toolkit_text();
    char *status = NULL;
    char *res = goOnToolkitTransform(actionID, txt, &status);
    g_free(txt);
    if (res) {
        set_toolkit_text(res);
        free(res);
    }
    if (status) {
        if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), status);
        free(status);
    }
}

static void on_toolkit_convert_btn(GtkWidget *w, gpointer data) {
    int toClipboard = GPOINTER_TO_INT(data);
    int srcIdx = enc_src_combo ? gtk_combo_box_get_active(GTK_COMBO_BOX(enc_src_combo)) : 0;
    int dstIdx = enc_dst_combo ? gtk_combo_box_get_active(GTK_COMBO_BOX(enc_dst_combo)) : 0;

    if (toClipboard) {
        GtkClipboard *cb = gtk_clipboard_get(GDK_SELECTION_CLIPBOARD);
        gchar *txt = gtk_clipboard_wait_for_text(cb);
        if (!txt || txt[0] == '\0') {
            if (txt) g_free(txt);
            if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), "⚠️ Clipboard trống, chưa thể chuyển mã.");
            return;
        }
        char *status = NULL;
        char *res = goOnToolkitConvert(srcIdx, dstIdx, txt, &status);
        g_free(txt);
        if (res) {
            gtk_clipboard_set_text(cb, res, -1);
            gtk_clipboard_store(cb);
            free(res);
        }
        if (status) {
            if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), status);
            free(status);
        }
        return;
    }

    gchar *txt = get_toolkit_text();
    char *status = NULL;
    char *res = goOnToolkitConvert(srcIdx, dstIdx, txt, &status);
    g_free(txt);
    if (res) {
        set_toolkit_text(res);
        free(res);
    }
    if (status) {
        if (toolkit_status_lbl) gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), status);
        free(status);
    }
}

static char* gtk_read_clipboard_utf8() {
    GtkClipboard *cb = gtk_clipboard_get(GDK_SELECTION_CLIPBOARD);
    gchar *txt = gtk_clipboard_wait_for_text(cb);
    if (!txt) return NULL;
    char *dup = strdup(txt);
    g_free(txt);
    return dup;
}

static void gtk_write_clipboard_utf8(const char *txt) {
    if (!txt) return;
    GtkClipboard *cb = gtk_clipboard_get(GDK_SELECTION_CLIPBOARD);
    gtk_clipboard_set_text(cb, txt, -1);
    gtk_clipboard_store(cb);
}

// --- Tab 3 Helpers (Macros) ---
static void on_macro_selection_changed(GtkTreeSelection *sel, gpointer data) {
    GtkTreeModel *model = NULL;
    GtkTreeIter iter;
    if (gtk_tree_selection_get_selected(sel, &model, &iter)) {
        gchar *k = NULL;
        gchar *v = NULL;
        gtk_tree_model_get(model, &iter, 0, &k, 1, &v, -1);
        if (macro_key_entry && k) gtk_entry_set_text(GTK_ENTRY(macro_key_entry), k);
        if (macro_val_entry && v) gtk_entry_set_text(GTK_ENTRY(macro_val_entry), v);
        if (k) g_free(k);
        if (v) g_free(v);
    }
}

static void on_macro_save_btn(GtkWidget *w, gpointer data) {
    if (!macro_key_entry || !macro_val_entry) return;
    const char *k = gtk_entry_get_text(GTK_ENTRY(macro_key_entry));
    const char *v = gtk_entry_get_text(GTK_ENTRY(macro_val_entry));
    goOnMacroSave((char *)k, (char *)v);
}

static void on_macro_delete_btn(GtkWidget *w, gpointer data) {
    if (!macro_key_entry) return;
    const char *k = gtk_entry_get_text(GTK_ENTRY(macro_key_entry));
    goOnMacroDelete((char *)k);
}

static void on_macro_preset_btn(GtkWidget *w, gpointer data) {
    goOnMacroLoadPresets();
}

static void clear_macro_list() {
    if (macro_store) gtk_list_store_clear(macro_store);
}

static void append_macro_row(const char *k, const char *v) {
    if (!macro_store) return;
    GtkTreeIter iter;
    gtk_list_store_append(macro_store, &iter);
    gtk_list_store_set(macro_store, &iter, 0, k, 1, v, -1);
}

static void set_macro_status(const char *msg) {
    if (macro_status_lbl && msg) gtk_label_set_text(GTK_LABEL(macro_status_lbl), msg);
}

static void apply_dark_css() {
    GtkCssProvider *provider = gtk_css_provider_new();
    const char *css =
        "window { background-color: #0f172a; color: #f8fafc; font-family: 'Inter', 'Ubuntu', sans-serif; }"
        "notebook { background-color: #0f172a; }"
        "notebook > header { background-color: #1e293b; border-bottom: 1px solid #334155; }"
        "notebook > header tab { background-color: #1e293b; color: #cbd5e1; padding: 8px 14px; font-weight: bold; }"
        "notebook > header tab:checked { background-color: #0f172a; color: #38bdf8; border-bottom: 2px solid #38bdf8; }"
        ".card { background-color: #1e293b; border-radius: 12px; padding: 14px; border: 1px solid #334155; }"
        ".sandbox-card { background-color: #172554; border-radius: 12px; padding: 14px; border: 1px solid #1d4ed8; }"
        ".eco-card { background-color: #1e1b4b; border-radius: 10px; padding: 12px; border: 1px solid #4338ca; }"
        ".title-lbl { font-size: 18px; font-weight: bold; color: #38bdf8; }"
        ".subtitle-lbl { font-size: 12px; color: #94a3b8; }"
        ".quote-lbl { font-size: 14px; font-weight: bold; color: #fde047; }"
        ".hint-lbl { font-size: 12px; color: #cbd5e1; }"
        ".status-ok { font-size: 12px; font-weight: bold; color: #34d399; }"
        ".btn-eco { background: #2563eb; color: #ffffff; font-weight: bold; border-radius: 8px; padding: 6px 12px; }"
        ".btn-tool { background: #1e293b; color: #e2e8f0; border: 1px solid #3b82f6; border-radius: 7px; padding: 5px 8px; font-weight: 600; }"
        "entry { background-color: #090d16; color: #38bdf8; font-size: 14px; padding: 7px; border-radius: 8px; border: 1px solid #3b82f6; }"
        "textview, textview text { background-color: #090d16; color: #f8fafc; font-size: 14px; }"
        "treeview { background-color: #090d16; color: #f8fafc; font-size: 13px; }";
    gtk_css_provider_load_from_data(provider, css, -1, NULL);
    gtk_style_context_add_provider_for_screen(
        gdk_screen_get_default(),
        GTK_STYLE_PROVIDER(provider),
        GTK_STYLE_PROVIDER_PRIORITY_APPLICATION
    );
    g_object_unref(provider);
}

static GtkWidget* make_tool_btn(const char *label, int actionID) {
    GtkWidget *btn = gtk_button_new_with_label(label);
    gtk_style_context_add_class(gtk_widget_get_style_context(btn), "btn-tool");
    g_signal_connect(btn, "clicked", G_CALLBACK(on_toolkit_action_btn), GINT_TO_POINTER(actionID));
    return btn;
}

static void add_tray_clip_item(GtkWidget *menu, const char *label, int actionID) {
    GtkWidget *item = gtk_menu_item_new_with_label(label);
    g_signal_connect(item, "activate", G_CALLBACK(on_tray_clip_action), GINT_TO_POINTER(actionID));
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item);
}

static void init_ui(const char *icon_dir, int show_window_initially, int enabled, int mode, int split_on, int eng_on, int modern_tone, int macros_on, int quick_telex, int auto_cap) {
    gtk_init(0, NULL);
    apply_dark_css();

    // 1. System Tray AppIndicator with custom high-contrast [VN] / [EN] badge icons
    indicator = app_indicator_new_with_path(
        "vuikey-indicator",
        enabled ? "vuikey-vn" : "vuikey-en",
        APP_INDICATOR_CATEGORY_APPLICATION_STATUS,
        icon_dir
    );
    app_indicator_set_status(indicator, APP_INDICATOR_STATUS_ACTIVE);
    app_indicator_set_title(indicator, "VuiKey Vietnamese Input");
    app_indicator_set_label(indicator, "", "");

    GtkWidget *menu = gtk_menu_new();
    GtkWidget *item_show = gtk_menu_item_new_with_label("⚙️ Mở Bảng Điều Khiển VuiKey Studio...");
    GtkWidget *item_vn_telex = gtk_menu_item_new_with_label("🇻🇳 Bật Tiếng Việt — Kiểu gõ Telex (Zero-Preedit)");
    GtkWidget *item_vn_vni = gtk_menu_item_new_with_label("🇻🇳 Bật Tiếng Việt — Kiểu gõ VNI (Zero-Preedit)");
    GtkWidget *item_en = gtk_menu_item_new_with_label("🇺🇸 Tạm Tắt Tiếng Việt — Chế độ Tiếng Anh (Ctrl+Space)");

    // Clipboard Toolkit Submenu
    GtkWidget *item_clip_root = gtk_menu_item_new_with_label("🧰 Công cụ Clipboard nhanh");
    GtkWidget *clip_menu = gtk_menu_new();
    GtkWidget *item_open_toolkit = gtk_menu_item_new_with_label("✨ Mở Công cụ Văn bản (Ctrl+Shift+F6)");
    g_signal_connect(item_open_toolkit, "activate", G_CALLBACK(on_open_toolkit_menu), NULL);
    gtk_menu_shell_append(GTK_MENU_SHELL(clip_menu), item_open_toolkit);
    gtk_menu_shell_append(GTK_MENU_SHELL(clip_menu), gtk_separator_menu_item_new());
    add_tray_clip_item(clip_menu, "🔤 Bỏ dấu Tiếng Việt", 1);
    add_tray_clip_item(clip_menu, "🔠 Chuyển sang IN HOA", 2);
    add_tray_clip_item(clip_menu, "🔡 Chuyển sang chữ thường", 3);
    add_tray_clip_item(clip_menu, "📝 Viết Hoa Đầu Mỗi Từ", 4);
    add_tray_clip_item(clip_menu, "📄 Viết hoa đầu câu", 5);
    add_tray_clip_item(clip_menu, "🔀 Đảo ngược HOA ⇄ thường", 6);
    add_tray_clip_item(clip_menu, "🔗 Tạo URL Slug SEO", 7);
    add_tray_clip_item(clip_menu, "🧹 Dọn khoảng trắng thừa", 8);
    gtk_menu_shell_append(GTK_MENU_SHELL(clip_menu), gtk_separator_menu_item_new());
    add_tray_clip_item(clip_menu, "🔄 Tự động nhận diện ➔ Unicode", 11);
    add_tray_clip_item(clip_menu, "🔄 TCVN3 (ABC) ➔ Unicode", 12);
    add_tray_clip_item(clip_menu, "🔄 VNI Windows ➔ Unicode", 13);
    gtk_menu_item_set_submenu(GTK_MENU_ITEM(item_clip_root), clip_menu);

    GtkWidget *sep1 = gtk_separator_menu_item_new();
    GtkWidget *item_vch = gtk_menu_item_new_with_label("🎤 Phòng hát & Thu âm trực tuyến — VuiCaHat.com");
    GtkWidget *item_echip = gtk_menu_item_new_with_label("🏢 Công ty TNHH eChip — echipco.com");
    GtkWidget *sep2 = gtk_separator_menu_item_new();
    GtkWidget *item_quit = gtk_menu_item_new_with_label("❌ Thoát VuiKey");

    g_signal_connect(item_show, "activate", G_CALLBACK(on_show_window), NULL);
    g_signal_connect(item_vn_telex, "activate", G_CALLBACK(on_tray_vn_telex), NULL);
    g_signal_connect(item_vn_vni, "activate", G_CALLBACK(on_tray_vn_vni), NULL);
    g_signal_connect(item_en, "activate", G_CALLBACK(on_tray_en), NULL);
    g_signal_connect(item_vch, "activate", G_CALLBACK(on_open_url_1), NULL);
    g_signal_connect(item_echip, "activate", G_CALLBACK(on_open_url_2), NULL);
    g_signal_connect(item_quit, "activate", G_CALLBACK(on_quit_menu), NULL);

    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_show);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_vn_telex);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_vn_vni);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_en);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), gtk_separator_menu_item_new());
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_clip_root);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), sep1);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_vch);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_echip);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), sep2);
    gtk_menu_shell_append(GTK_MENU_SHELL(menu), item_quit);
    gtk_widget_show_all(menu);
    app_indicator_set_menu(indicator, GTK_MENU(menu));

    // 2. Main Control Studio Window with 3 Tabs
    win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(win), "VuiKey Studio — Bộ Gõ & Công Cụ Tiếng Việt (Zero-Preedit)");
    gtk_window_set_default_size(GTK_WINDOW(win), 720, 610);
    gtk_window_set_position(GTK_WINDOW(win), GTK_WIN_POS_CENTER);
    g_signal_connect(win, "delete-event", G_CALLBACK(on_win_delete), NULL);

    GtkWidget *outer_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_container_set_border_width(GTK_CONTAINER(outer_box), 14);
    gtk_container_add(GTK_CONTAINER(win), outer_box);

    // Header
    GtkWidget *hdr_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 3);
    GtkWidget *title = gtk_label_new("⚡ VuiKey Studio — Bộ Gõ Tiếng Việt 0.0ms & Tiện Ích Văn Bản");
    gtk_style_context_add_class(gtk_widget_get_style_context(title), "title-lbl");
    gtk_widget_set_halign(title, GTK_ALIGN_START);
    GtkWidget *subtitle = gtk_label_new("Ctrl+Space: Bật/Tắt Tiếng Việt • Ctrl+Shift+F6: Mở Công cụ Văn bản (Bỏ dấu, Đổi chữ HOA/thường, Chuyển mã)");
    gtk_style_context_add_class(gtk_widget_get_style_context(subtitle), "subtitle-lbl");
    gtk_widget_set_halign(subtitle, GTK_ALIGN_START);
    gtk_box_pack_start(GTK_BOX(hdr_box), title, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(hdr_box), subtitle, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(outer_box), hdr_box, FALSE, FALSE, 0);

    notebook = gtk_notebook_new();
    gtk_box_pack_start(GTK_BOX(outer_box), notebook, TRUE, TRUE, 0);

    // ================= TAB 1: INPUT METHOD & SANDBOX =================
    GtkWidget *tab1_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_container_set_border_width(GTK_CONTAINER(tab1_box), 10);

    GtkWidget *card1 = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    gtk_style_context_add_class(gtk_widget_get_style_context(card1), "card");

    GtkWidget *row1 = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    status_btn = gtk_button_new_with_label(enabled ? "🟢 ĐANG BẬT TIẾNG VIỆT [VN] (Ctrl+Space)" : "⚪ ĐANG Ở CHẾ ĐỘ TIẾNG ANH [EN] (Bấm để bật)");
    g_signal_connect(status_btn, "clicked", G_CALLBACK(on_toggle_btn), NULL);

    mode_combo = gtk_combo_box_text_new();
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(mode_combo), "Kiểu gõ: Telex (Chuẩn)");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(mode_combo), "Kiểu gõ: VNI (Số 1-9)");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(mode_combo), "Kiểu gõ: Telex + VNI kết hợp");
    gtk_combo_box_set_active(GTK_COMBO_BOX(mode_combo), mode);
    g_signal_connect(mode_combo, "changed", G_CALLBACK(on_mode_combo_changed), NULL);

    gtk_box_pack_start(GTK_BOX(row1), status_btn, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(row1), mode_combo, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), row1, FALSE, FALSE, 0);

    GtkWidget *chk_split = gtk_check_button_new_with_label("✔ Cửa sổ âm tiết trượt (Sliding Syllable Window: tách nhac|di|dang, chống nhân đôi chữ)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_split), split_on);
    g_signal_connect(chk_split, "toggled", G_CALLBACK(on_split_toggled), NULL);

    GtkWidget *chk_eng = gtk_check_button_new_with_label("✔ Bảo vệ từ tiếng Anh & lập trình (Smart English Guard: window, view, function...)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_eng), eng_on);
    g_signal_connect(chk_eng, "toggled", G_CALLBACK(on_eng_toggled), NULL);

    GtkWidget *chk_modern = gtk_check_button_new_with_label("✔ Đặt dấu kiểu mới (oà, uý thay vì òa, úy)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_modern), modern_tone);
    g_signal_connect(chk_modern, "toggled", G_CALLBACK(on_modern_tone_toggled), NULL);

    chk_macros_tab1 = gtk_check_button_new_with_label("✔ Bật Gõ tắt / Macro thông minh (vd: vn ➔ Việt Nam, /date ➔ ngày hiện tại)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_macros_tab1), macros_on);
    g_signal_connect(chk_macros_tab1, "toggled", G_CALLBACK(on_macros_toggled), NULL);

    GtkWidget *chk_qt = gtk_check_button_new_with_label("✔ Gõ nhanh phụ âm đầu (QuickTelex: cc→ch, tt→th, nn→ng, pp→ph, kk→kh, gg→gi, qq→qu)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_qt), quick_telex);
    g_signal_connect(chk_qt, "toggled", G_CALLBACK(on_quick_telex_toggled), NULL);

    GtkWidget *chk_autocap = gtk_check_button_new_with_label("✔ Tự động viết hoa chữ cái đầu câu (sau dấu . ! ? và khoảng trắng)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_autocap), auto_cap);
    g_signal_connect(chk_autocap, "toggled", G_CALLBACK(on_autocap_toggled), NULL);

    stats_lbl = gtk_label_new("📊 Phiên hiện tại: Sẵn sàng gõ Tiếng Việt mượt mà (Zero-Preedit)");
    gtk_style_context_add_class(gtk_widget_get_style_context(stats_lbl), "subtitle-lbl");
    gtk_widget_set_halign(stats_lbl, GTK_ALIGN_START);

    gtk_box_pack_start(GTK_BOX(card1), chk_split, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), chk_eng, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), chk_modern, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), chk_macros_tab1, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), chk_qt, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), chk_autocap, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card1), stats_lbl, FALSE, FALSE, 2);
    gtk_box_pack_start(GTK_BOX(tab1_box), card1, FALSE, FALSE, 0);

    // Sandbox card
    GtkWidget *card2 = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    gtk_style_context_add_class(gtk_widget_get_style_context(card2), "sandbox-card");

    GtkWidget *sb_top = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    sample_cat_lbl = gtk_label_new("🎯 Khu Vực Thử Phím Trực Tiếp");
    gtk_widget_set_halign(sample_cat_lbl, GTK_ALIGN_START);
    GtkWidget *next_btn = gtk_button_new_with_label("🎲 Đổi câu mẫu");
    g_signal_connect(next_btn, "clicked", G_CALLBACK(on_next_sample_btn), NULL);
    GtkWidget *clear_btn = gtk_button_new_with_label("🧹 Xóa ô thử");
    g_signal_connect(clear_btn, "clicked", G_CALLBACK(on_clear_test_btn), NULL);
    gtk_box_pack_start(GTK_BOX(sb_top), sample_cat_lbl, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(sb_top), clear_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(sb_top), next_btn, FALSE, FALSE, 0);

    sample_quote_lbl = gtk_label_new("");
    gtk_style_context_add_class(gtk_widget_get_style_context(sample_quote_lbl), "quote-lbl");
    gtk_widget_set_halign(sample_quote_lbl, GTK_ALIGN_START);
    gtk_label_set_line_wrap(GTK_LABEL(sample_quote_lbl), TRUE);

    sample_hint_lbl = gtk_label_new("");
    gtk_style_context_add_class(gtk_widget_get_style_context(sample_hint_lbl), "hint-lbl");
    gtk_widget_set_halign(sample_hint_lbl, GTK_ALIGN_START);

    test_entry = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(test_entry), "Click vào đây và gõ thử Tiếng Việt, QuickTelex, Macro (/date)...");

    sample_link_btn = gtk_button_new_with_label("🎶 Trải nghiệm Phòng hát & Thu âm DSP tại VuiCaHat.com ➔");
    gtk_style_context_add_class(gtk_widget_get_style_context(sample_link_btn), "btn-eco");
    g_signal_connect(sample_link_btn, "clicked", G_CALLBACK(on_open_url_0), NULL);

    gtk_box_pack_start(GTK_BOX(card2), sb_top, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card2), sample_quote_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card2), sample_hint_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card2), test_entry, FALSE, FALSE, 2);
    gtk_box_pack_start(GTK_BOX(card2), sample_link_btn, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tab1_box), card2, FALSE, FALSE, 0);

    gtk_notebook_append_page(GTK_NOTEBOOK(notebook), tab1_box, gtk_label_new("⌨️ Bộ Gõ & Thử Phím"));

    // ================= TAB 2: TEXT TOOLKIT =================
    GtkWidget *tab2_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_container_set_border_width(GTK_CONTAINER(tab2_box), 10);

    GtkWidget *tk_bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    toolkit_stats_lbl = gtk_label_new("📊 0 từ • 0 ký tự • 0 dòng");
    gtk_style_context_add_class(gtk_widget_get_style_context(toolkit_stats_lbl), "subtitle-lbl");
    gtk_widget_set_halign(toolkit_stats_lbl, GTK_ALIGN_START);

    GtkWidget *btn_paste = gtk_button_new_with_label("📋 Dán Clipboard");
    GtkWidget *btn_copy = gtk_button_new_with_label("📄 Chép Kết Quả");
    GtkWidget *btn_undo = gtk_button_new_with_label("↩️ Hoàn tác");
    GtkWidget *btn_tk_clear = gtk_button_new_with_label("🧹 Xóa");
    g_signal_connect(btn_paste, "clicked", G_CALLBACK(on_toolkit_paste_btn), NULL);
    g_signal_connect(btn_copy, "clicked", G_CALLBACK(on_toolkit_copy_btn), NULL);
    g_signal_connect(btn_undo, "clicked", G_CALLBACK(on_toolkit_undo_btn), NULL);
    g_signal_connect(btn_tk_clear, "clicked", G_CALLBACK(on_toolkit_clear_btn), NULL);

    gtk_box_pack_start(GTK_BOX(tk_bar), toolkit_stats_lbl, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_bar), btn_paste, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tk_bar), btn_copy, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tk_bar), btn_undo, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tk_bar), btn_tk_clear, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tab2_box), tk_bar, FALSE, FALSE, 0);

    GtkWidget *tk_scroll = gtk_scrolled_window_new(NULL, NULL);
    gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(tk_scroll), GTK_POLICY_AUTOMATIC, GTK_POLICY_AUTOMATIC);
    gtk_scrolled_window_set_min_content_height(GTK_SCROLLED_WINDOW(tk_scroll), 175);
    toolkit_text_view = gtk_text_view_new();
    gtk_text_view_set_wrap_mode(GTK_TEXT_VIEW(toolkit_text_view), GTK_WRAP_WORD_CHAR);
    toolkit_buf = gtk_text_view_get_buffer(GTK_TEXT_VIEW(toolkit_text_view));
    g_signal_connect(toolkit_buf, "changed", G_CALLBACK(on_toolkit_buf_changed), NULL);
    gtk_container_add(GTK_CONTAINER(tk_scroll), toolkit_text_view);
    gtk_box_pack_start(GTK_BOX(tab2_box), tk_scroll, TRUE, TRUE, 0);

    // Transform buttons row 1
    GtkWidget *tk_row1 = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    gtk_box_set_homogeneous(GTK_BOX(tk_row1), TRUE);
    gtk_box_pack_start(GTK_BOX(tk_row1), make_tool_btn("🔤 Bỏ dấu TV", 1), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row1), make_tool_btn("🔠 IN HOA", 2), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row1), make_tool_btn("🔡 chữ thường", 3), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row1), make_tool_btn("📝 Đầu Mỗi Từ", 4), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row1), make_tool_btn("📄 Đầu Câu", 5), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row1), make_tool_btn("🔀 Đảo HOA/th", 6), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tab2_box), tk_row1, FALSE, FALSE, 0);

    // Transform buttons row 2
    GtkWidget *tk_row2 = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    gtk_box_set_homogeneous(GTK_BOX(tk_row2), TRUE);
    gtk_box_pack_start(GTK_BOX(tk_row2), make_tool_btn("🔗 URL Slug", 7), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row2), make_tool_btn("🧹 Dọn khoảng trắng", 8), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row2), make_tool_btn("✨ Dấu mới (oà, uý)", 9), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tk_row2), make_tool_btn("📜 Dấu cũ (òa, úy)", 10), TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tab2_box), tk_row2, FALSE, FALSE, 0);

    // Encoding conversion card
    GtkWidget *enc_card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    gtk_style_context_add_class(gtk_widget_get_style_context(enc_card), "card");
    GtkWidget *enc_hdr = gtk_label_new("🔄 Chuyển Đổi Bảng Mã Tiếng Việt (Unicode NFC / TCVN3 ABC / VNI Windows / NFD):");
    gtk_style_context_add_class(gtk_widget_get_style_context(enc_hdr), "hint-lbl");
    gtk_widget_set_halign(enc_hdr, GTK_ALIGN_START);

    GtkWidget *enc_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    enc_src_combo = gtk_combo_box_text_new();
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_src_combo), "Tự động nhận diện");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_src_combo), "Unicode (Dựng sẵn)");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_src_combo), "TCVN3 (ABC)");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_src_combo), "VNI Windows");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_src_combo), "Unicode tổ hợp (NFD)");
    gtk_combo_box_set_active(GTK_COMBO_BOX(enc_src_combo), 0);

    GtkWidget *arrow_lbl = gtk_label_new("➔");
    enc_dst_combo = gtk_combo_box_text_new();
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_dst_combo), "Unicode (Dựng sẵn)");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_dst_combo), "TCVN3 (ABC)");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_dst_combo), "VNI Windows");
    gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(enc_dst_combo), "Unicode tổ hợp (NFD)");
    gtk_combo_box_set_active(GTK_COMBO_BOX(enc_dst_combo), 0);

    GtkWidget *btn_conv = gtk_button_new_with_label("🔄 Chuyển mã");
    gtk_style_context_add_class(gtk_widget_get_style_context(btn_conv), "btn-eco");
    g_signal_connect(btn_conv, "clicked", G_CALLBACK(on_toolkit_convert_btn), GINT_TO_POINTER(0));

    GtkWidget *btn_conv_clip = gtk_button_new_with_label("⚡ Chuyển Clipboard");
    g_signal_connect(btn_conv_clip, "clicked", G_CALLBACK(on_toolkit_convert_btn), GINT_TO_POINTER(1));

    gtk_box_pack_start(GTK_BOX(enc_row), enc_src_combo, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(enc_row), arrow_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(enc_row), enc_dst_combo, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(enc_row), btn_conv, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(enc_row), btn_conv_clip, FALSE, FALSE, 0);

    gtk_box_pack_start(GTK_BOX(enc_card), enc_hdr, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(enc_card), enc_row, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tab2_box), enc_card, FALSE, FALSE, 0);

    toolkit_status_lbl = gtk_label_new("💡 Dán văn bản hoặc dùng menu Khay hệ thống / Ctrl+Shift+F6 để thao tác nhanh.");
    gtk_style_context_add_class(gtk_widget_get_style_context(toolkit_status_lbl), "status-ok");
    gtk_widget_set_halign(toolkit_status_lbl, GTK_ALIGN_START);
    gtk_box_pack_start(GTK_BOX(tab2_box), toolkit_status_lbl, FALSE, FALSE, 0);

    gtk_notebook_append_page(GTK_NOTEBOOK(notebook), tab2_box, gtk_label_new("🧰 Công Cụ Văn Bản"));

    // ================= TAB 3: MACROS MANAGER =================
    GtkWidget *tab3_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_container_set_border_width(GTK_CONTAINER(tab3_box), 10);

    chk_macros_tab3 = gtk_check_button_new_with_label("✔ Kích hoạt Gõ tắt (Macros) khi nhấn phím Cách (Space)");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(chk_macros_tab3), macros_on);
    g_signal_connect(chk_macros_tab3, "toggled", G_CALLBACK(on_macros_toggled), NULL);

    GtkWidget *macro_hint = gtk_label_new("💡 Hỗ trợ thẻ động: {date} (ngày), {time} (giờ), {datetime} (ngày giờ), {iso_date}. Gõ IN HOA (vd: VN) sẽ tự viết HOA toàn bộ!");
    gtk_style_context_add_class(gtk_widget_get_style_context(macro_hint), "subtitle-lbl");
    gtk_widget_set_halign(macro_hint, GTK_ALIGN_START);
    gtk_label_set_line_wrap(GTK_LABEL(macro_hint), TRUE);

    macro_store = gtk_list_store_new(2, G_TYPE_STRING, G_TYPE_STRING);
    macro_tree = gtk_tree_view_new_with_model(GTK_TREE_MODEL(macro_store));
    GtkCellRenderer *r1 = gtk_cell_renderer_text_new();
    GtkCellRenderer *r2 = gtk_cell_renderer_text_new();
    GtkTreeViewColumn *col1 = gtk_tree_view_column_new_with_attributes("Từ viết tắt", r1, "text", 0, NULL);
    GtkTreeViewColumn *col2 = gtk_tree_view_column_new_with_attributes("Nội dung thay thế", r2, "text", 1, NULL);
    gtk_tree_view_column_set_min_width(col1, 150);
    gtk_tree_view_append_column(GTK_TREE_VIEW(macro_tree), col1);
    gtk_tree_view_append_column(GTK_TREE_VIEW(macro_tree), col2);

    GtkTreeSelection *sel = gtk_tree_view_get_selection(GTK_TREE_VIEW(macro_tree));
    g_signal_connect(sel, "changed", G_CALLBACK(on_macro_selection_changed), NULL);

    GtkWidget *m_scroll = gtk_scrolled_window_new(NULL, NULL);
    gtk_scrolled_window_set_policy(GTK_SCROLLED_WINDOW(m_scroll), GTK_POLICY_AUTOMATIC, GTK_POLICY_AUTOMATIC);
    gtk_scrolled_window_set_min_content_height(GTK_SCROLLED_WINDOW(m_scroll), 180);
    gtk_container_add(GTK_CONTAINER(m_scroll), macro_tree);

    GtkWidget *m_form = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    macro_key_entry = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(macro_key_entry), "Từ tắt (vd: dc, /date)");
    gtk_widget_set_size_request(macro_key_entry, 160, -1);

    macro_val_entry = gtk_entry_new();
    gtk_entry_set_placeholder_text(GTK_ENTRY(macro_val_entry), "Nội dung mở rộng (vd: được, {date})");

    GtkWidget *btn_m_save = gtk_button_new_with_label("➕ Lưu / Thêm");
    gtk_style_context_add_class(gtk_widget_get_style_context(btn_m_save), "btn-eco");
    GtkWidget *btn_m_del = gtk_button_new_with_label("🗑️ Xóa chọn");
    GtkWidget *btn_m_preset = gtk_button_new_with_label("📦 Nạp mẫu mặc định");
    g_signal_connect(btn_m_save, "clicked", G_CALLBACK(on_macro_save_btn), NULL);
    g_signal_connect(btn_m_del, "clicked", G_CALLBACK(on_macro_delete_btn), NULL);
    g_signal_connect(btn_m_preset, "clicked", G_CALLBACK(on_macro_preset_btn), NULL);

    gtk_box_pack_start(GTK_BOX(m_form), macro_key_entry, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(m_form), macro_val_entry, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(m_form), btn_m_save, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(m_form), btn_m_del, FALSE, FALSE, 0);

    GtkWidget *m_bottom = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    macro_status_lbl = gtk_label_new("📋 Chọn một dòng để sửa hoặc nhập từ viết tắt mới bên trên.");
    gtk_style_context_add_class(gtk_widget_get_style_context(macro_status_lbl), "status-ok");
    gtk_widget_set_halign(macro_status_lbl, GTK_ALIGN_START);
    gtk_box_pack_start(GTK_BOX(m_bottom), macro_status_lbl, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(m_bottom), btn_m_preset, FALSE, FALSE, 0);

    gtk_box_pack_start(GTK_BOX(tab3_box), chk_macros_tab3, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tab3_box), macro_hint, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tab3_box), m_scroll, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(tab3_box), m_form, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(tab3_box), m_bottom, FALSE, FALSE, 0);

    gtk_notebook_append_page(GTK_NOTEBOOK(notebook), tab3_box, gtk_label_new("⚡ Gõ Tắt (Macros)"));

    // Footer: Official eChip Co., Ltd. & VuiCaHat.com Attribution
    GtkWidget *card3 = gtk_box_new(GTK_ORIENTATION_VERTICAL, 6);
    gtk_style_context_add_class(gtk_widget_get_style_context(card3), "eco-card");
    GtkWidget *eco_lbl = gtk_label_new("💡 Sản phẩm mã nguồn mở phát triển bởi Công ty TNHH eChip (echipco.com) & dự án VuiCaHat.com:");
    gtk_style_context_add_class(gtk_widget_get_style_context(eco_lbl), "subtitle-lbl");
    gtk_widget_set_halign(eco_lbl, GTK_ALIGN_START);

    GtkWidget *eco_btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    GtkWidget *b_vch = gtk_button_new_with_label("🎤 VuiCaHat.com — Phòng Hát & Vocal DSP Studio");
    GtkWidget *b_echip = gtk_button_new_with_label("🏢 Công ty TNHH eChip — echipco.com");
    g_signal_connect(b_vch, "clicked", G_CALLBACK(on_open_url_1), NULL);
    g_signal_connect(b_echip, "clicked", G_CALLBACK(on_open_url_2), NULL);
    gtk_box_pack_start(GTK_BOX(eco_btns), b_vch, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(eco_btns), b_echip, TRUE, TRUE, 0);

    gtk_box_pack_start(GTK_BOX(card3), eco_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card3), eco_btns, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(outer_box), card3, FALSE, FALSE, 0);

    goOnMacroSyncRequest();

    if (show_window_initially) {
        gtk_widget_show_all(win);
        gtk_widget_grab_focus(test_entry);
    }
}

static void update_sample_ui(const char *cat, const char *quote, const char *hint, const char *btn_text) {
    if (sample_cat_lbl) gtk_label_set_text(GTK_LABEL(sample_cat_lbl), cat);
    if (sample_quote_lbl) gtk_label_set_text(GTK_LABEL(sample_quote_lbl), quote);
    if (sample_hint_lbl) gtk_label_set_text(GTK_LABEL(sample_hint_lbl), hint);
    if (sample_link_btn) gtk_button_set_label(GTK_BUTTON(sample_link_btn), btn_text);
}

typedef struct {
    int enabled;
    int mode;
} StateUpdate;

static gboolean idle_update_state(gpointer data) {
    StateUpdate *st = (StateUpdate *)data;
    if (indicator) {
        app_indicator_set_icon_full(indicator, st->enabled ? "vuikey-vn" : "vuikey-en", "VuiKey");
        app_indicator_set_label(indicator, "", "");
    }
    if (status_btn) {
        gtk_button_set_label(GTK_BUTTON(status_btn),
            st->enabled ? "🟢 ĐANG BẬT TIẾNG VIỆT [VN] (Ctrl+Space)"
                        : "⚪ ĐANG Ở CHẾ ĐỘ TIẾNG ANH [EN] (Bấm để bật)");
    }
    free(st);
    return FALSE;
}

static void schedule_state_update(int enabled, int mode) {
    StateUpdate *st = (StateUpdate *)malloc(sizeof(StateUpdate));
    st->enabled = enabled;
    st->mode = mode;
    g_idle_add(idle_update_state, st);
}

static gboolean idle_update_stats(gpointer data) {
    char *txt = (char *)data;
    if (stats_lbl) {
        gtk_label_set_text(GTK_LABEL(stats_lbl), txt);
    }
    free(txt);
    return FALSE;
}

static void schedule_stats_update(const char *txt) {
    g_idle_add(idle_update_stats, strdup(txt));
}

static gboolean idle_open_toolkit(gpointer data) {
    open_toolkit_tab();
    return FALSE;
}

static void schedule_open_toolkit() {
    g_idle_add(idle_open_toolkit, NULL);
}

static gboolean idle_update_toolkit_status(gpointer data) {
    char *txt = (char *)data;
    if (toolkit_status_lbl) {
        gtk_label_set_text(GTK_LABEL(toolkit_status_lbl), txt);
    }
    free(txt);
    return FALSE;
}

static void schedule_toolkit_status(const char *txt) {
    g_idle_add(idle_update_toolkit_status, strdup(txt));
}
*/
import "C"

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"unsafe"

	"github.com/mrtrinhvn/VuiKey/internal/config"
	"github.com/mrtrinhvn/VuiKey/internal/engine"
	"github.com/mrtrinhvn/VuiKey/internal/textutil"
	"github.com/mrtrinhvn/VuiKey/internal/x11hook"
)

var (
	activeDaemon     *x11hook.Daemon
	sampleIdx        int
	toolkitUndoStack []string
)

func actionNameByID(id int) string {
	switch id {
	case 1:
		return "strip"
	case 2:
		return "upper"
	case 3:
		return "lower"
	case 4:
		return "title"
	case 5:
		return "sentence"
	case 6:
		return "toggle"
	case 7:
		return "slug"
	case 8:
		return "clean"
	case 9:
		return "tone-modern"
	case 10:
		return "tone-old"
	case 11:
		return "to-unicode"
	case 12:
		return "tcvn3-to-unicode"
	case 13:
		return "vni-to-unicode"
	default:
		return ""
	}
}

func pushToolkitUndo(text string) {
	if len(toolkitUndoStack) > 0 && toolkitUndoStack[len(toolkitUndoStack)-1] == text {
		return
	}
	toolkitUndoStack = append(toolkitUndoStack, text)
	if len(toolkitUndoStack) > 20 {
		toolkitUndoStack = toolkitUndoStack[len(toolkitUndoStack)-20:]
	}
}

func ensureTrayIcons() string {
	home, _ := os.UserHomeDir()
	iconDir := filepath.Join(home, ".config", "vuikey", "icons")
	_ = os.MkdirAll(iconDir, 0755)

	vnSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">
  <rect x="2" y="6" width="60" height="52" rx="14" fill="#10b981" stroke="#059669" stroke-width="3"/>
  <text x="32" y="42" text-anchor="middle" fill="#ffffff" font-family="Ubuntu, Inter, sans-serif" font-size="28" font-weight="900">VN</text>
</svg>`
	enSVG := `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="64" viewBox="0 0 64 64">
  <rect x="2" y="6" width="60" height="52" rx="14" fill="#475569" stroke="#334155" stroke-width="3"/>
  <text x="32" y="42" text-anchor="middle" fill="#f8fafc" font-family="Ubuntu, Inter, sans-serif" font-size="28" font-weight="900">EN</text>
</svg>`
	_ = os.WriteFile(filepath.Join(iconDir, "vuikey-vn.svg"), []byte(vnSVG), 0644)
	_ = os.WriteFile(filepath.Join(iconDir, "vuikey-en.svg"), []byte(enSVG), 0644)
	return iconDir
}

//export goOnToggleClicked
func goOnToggleClicked() {
	if activeDaemon != nil {
		next := activeDaemon.ToggleEnabled()
		_ = config.Save(activeDaemon.Eng.Cfg)
		syncFcitx5State(next)
	}
}

//export goOnModeChanged
func goOnModeChanged(mode C.int) {
	if activeDaemon == nil {
		return
	}
	if mode == 99 {
		activeDaemon.SetEnabled(false)
		_ = config.Save(activeDaemon.Eng.Cfg)
		syncFcitx5State(false)
	} else {
		activeDaemon.SetEnabled(true)
		activeDaemon.SetMode(engine.InputMode(mode))
		_ = config.Save(activeDaemon.Eng.Cfg)
		syncFcitx5State(true)
	}
}

//export goOnFeatureToggled
func goOnFeatureToggled(feature C.int, active C.int) {
	if activeDaemon == nil {
		return
	}
	on := active != 0
	switch int(feature) {
	case 1:
		activeDaemon.Eng.Cfg.SyllableSplit = on
	case 2:
		activeDaemon.Eng.Cfg.SmartEnglish = on
	case 3:
		activeDaemon.Eng.Cfg.ModernToneStyle = on
	case 4:
		activeDaemon.Eng.Cfg.EnableMacros = on
	case 5:
		activeDaemon.Eng.Cfg.QuickTelex = on
	case 6:
		activeDaemon.Eng.Cfg.AutoCapSentence = on
	}
	_ = config.Save(activeDaemon.Eng.Cfg)
	syncFcitx5State(activeDaemon.Eng.Cfg.Enabled)
}

//export goOnToolkitStats
func goOnToolkitStats(cText *C.char) *C.char {
	txt := C.GoString(cText)
	st := textutil.AnalyzeStats(txt)
	return C.CString(fmt.Sprintf("📊 %d từ • %d ký tự (%d không dấu cách) • %d dòng", st.Words, st.Chars, st.CharsNoSpace, st.Lines))
}

//export goOnToolkitTransform
func goOnToolkitTransform(actionID C.int, cText *C.char, outStatus **C.char) *C.char {
	id := int(actionID)
	if id == 0 {
		if len(toolkitUndoStack) == 0 {
			*outStatus = C.CString("⚠️ Chưa có thao tác nào để hoàn tác.")
			return nil
		}
		prev := toolkitUndoStack[len(toolkitUndoStack)-1]
		toolkitUndoStack = toolkitUndoStack[:len(toolkitUndoStack)-1]
		*outStatus = C.CString("↩️ Đã hoàn tác bước trước.")
		return C.CString(prev)
	}
	txt := C.GoString(cText)
	actName := actionNameByID(id)
	res, label, err := textutil.ApplyAction(actName, txt)
	if err != nil {
		*outStatus = C.CString("❌ Không nhận diện được thao tác.")
		return C.CString(txt)
	}
	pushToolkitUndo(txt)
	*outStatus = C.CString("✅ Đã áp dụng: " + label)
	return C.CString(res)
}

func comboSrcEncoding(idx int) textutil.Encoding {
	switch idx {
	case 0:
		return textutil.EncAuto
	case 1:
		return textutil.EncUnicodeNFC
	case 2:
		return textutil.EncTCVN3
	case 3:
		return textutil.EncVNI
	case 4:
		return textutil.EncUnicodeNFD
	default:
		return textutil.EncAuto
	}
}

func comboDstEncoding(idx int) textutil.Encoding {
	switch idx {
	case 0:
		return textutil.EncUnicodeNFC
	case 1:
		return textutil.EncTCVN3
	case 2:
		return textutil.EncVNI
	case 3:
		return textutil.EncUnicodeNFD
	default:
		return textutil.EncUnicodeNFC
	}
}

//export goOnToolkitConvert
func goOnToolkitConvert(srcIdx C.int, dstIdx C.int, cText *C.char, outStatus **C.char) *C.char {
	txt := C.GoString(cText)
	src := comboSrcEncoding(int(srcIdx))
	dst := comboDstEncoding(int(dstIdx))
	detected := src
	if src == textutil.EncAuto {
		detected = textutil.DetectEncoding(txt)
	}
	res := textutil.ConvertEncoding(txt, detected, dst)
	pushToolkitUndo(txt)
	*outStatus = C.CString(fmt.Sprintf("🔄 Đã chuyển mã: %s ➔ %s", detected.String(), dst.String()))
	return C.CString(res)
}

//export goOnTrayClipboardAction
func goOnTrayClipboardAction(actionID C.int) {
	cClip := C.gtk_read_clipboard_utf8()
	if cClip == nil {
		_ = exec.Command("notify-send", "-a", "VuiKey", "-t", "2500", "VuiKey — Công cụ Clipboard", "Clipboard hiện đang trống hoặc không chứa văn bản.").Start()
		return
	}
	txt := C.GoString(cClip)
	C.free(unsafe.Pointer(cClip))

	actName := actionNameByID(int(actionID))
	res, label, err := textutil.ApplyAction(actName, txt)
	if err != nil {
		return
	}
	cRes := C.CString(res)
	C.gtk_write_clipboard_utf8(cRes)
	C.free(unsafe.Pointer(cRes))

	msg := "✅ Đã " + label + " trên Clipboard!"
	cMsg := C.CString(msg)
	C.schedule_toolkit_status(cMsg)
	C.free(unsafe.Pointer(cMsg))
	_ = exec.Command("notify-send", "-a", "VuiKey", "-t", "2500", "VuiKey — Công cụ Clipboard", msg).Start()
}

func refreshMacroListUI() {
	if activeDaemon == nil {
		return
	}
	C.clear_macro_list()
	keys := make([]string, 0, len(activeDaemon.Eng.Cfg.Macros))
	for k := range activeDaemon.Eng.Cfg.Macros {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		ck := C.CString(k)
		cv := C.CString(activeDaemon.Eng.Cfg.Macros[k])
		C.append_macro_row(ck, cv)
		C.free(unsafe.Pointer(ck))
		C.free(unsafe.Pointer(cv))
	}
}

func setMacroStatusMsg(msg string) {
	c := C.CString(msg)
	C.set_macro_status(c)
	C.free(unsafe.Pointer(c))
}

//export goOnMacroSyncRequest
func goOnMacroSyncRequest() {
	refreshMacroListUI()
}

//export goOnMacroSave
func goOnMacroSave(cKey *C.char, cVal *C.char) {
	if activeDaemon == nil {
		return
	}
	k := strings.TrimSpace(C.GoString(cKey))
	v := C.GoString(cVal)
	if k == "" || v == "" {
		setMacroStatusMsg("⚠️ Vui lòng nhập cả từ viết tắt và nội dung thay thế.")
		return
	}
	if activeDaemon.Eng.Cfg.Macros == nil {
		activeDaemon.Eng.Cfg.Macros = make(map[string]string)
	}
	activeDaemon.Eng.Cfg.Macros[k] = v
	_ = config.Save(activeDaemon.Eng.Cfg)
	refreshMacroListUI()
	setMacroStatusMsg(fmt.Sprintf("✅ Đã lưu gõ tắt \"%s\" ➔ \"%s\"", k, v))
}

//export goOnMacroDelete
func goOnMacroDelete(cKey *C.char) {
	if activeDaemon == nil {
		return
	}
	k := strings.TrimSpace(C.GoString(cKey))
	if k == "" {
		setMacroStatusMsg("⚠️ Chọn một dòng để xóa.")
		return
	}
	delete(activeDaemon.Eng.Cfg.Macros, k)
	_ = config.Save(activeDaemon.Eng.Cfg)
	refreshMacroListUI()
	setMacroStatusMsg(fmt.Sprintf("🗑️ Đã xóa gõ tắt \"%s\"", k))
}

//export goOnMacroLoadPresets
func goOnMacroLoadPresets() {
	if activeDaemon == nil {
		return
	}
	if activeDaemon.Eng.Cfg.Macros == nil {
		activeDaemon.Eng.Cfg.Macros = make(map[string]string)
	}
	for k, v := range config.DefaultSampleMacros() {
		if _, exists := activeDaemon.Eng.Cfg.Macros[k]; !exists {
			activeDaemon.Eng.Cfg.Macros[k] = v
		}
	}
	_ = config.Save(activeDaemon.Eng.Cfg)
	refreshMacroListUI()
	setMacroStatusMsg("📦 Đã nạp các mẫu gõ tắt mặc định (vn, tphcm, hn, dc, ko, ng, /date, /time, /now).")
}

func syncFcitx5State(enabled bool) {
	if enabled {
		_ = exec.Command("fcitx5-remote", "-o").Run()
		_ = exec.Command("fcitx5-remote", "-s", "vuikey").Run()
	} else {
		_ = exec.Command("fcitx5-remote", "-s", "keyboard-us").Run()
		_ = exec.Command("fcitx5-remote", "-c").Run()
	}
}

//export goOnNextSampleClicked
func goOnNextSampleClicked() {
	sampleIdx = (sampleIdx + 1) % len(config.LyricSamples)
	applySample(sampleIdx)
}

//export goOnOpenURLClicked
func goOnOpenURLClicked(target C.int) {
	var url string
	switch int(target) {
	case 0:
		url = config.LyricSamples[sampleIdx%len(config.LyricSamples)].ActionURL
	case 1:
		url = "https://vuicahat.com"
	case 2:
		url = "https://echipco.com"
	}
	if url != "" {
		_ = exec.Command("xdg-open", url).Start()
	}
}

//export goOnQuitClicked
func goOnQuitClicked() {
	if activeDaemon != nil {
		_ = config.Save(activeDaemon.Eng.Cfg)
	}
}

func applySample(idx int) {
	s := config.LyricSamples[idx%len(config.LyricSamples)]
	cCat := C.CString(s.Category)
	cQuote := C.CString("“" + s.Quote + "”")
	cHint := C.CString(s.TelexHint)
	cBtn := C.CString(s.ActionText)
	defer C.free(unsafe.Pointer(cCat))
	defer C.free(unsafe.Pointer(cQuote))
	defer C.free(unsafe.Pointer(cHint))
	defer C.free(unsafe.Pointer(cBtn))
	C.update_sample_ui(cCat, cQuote, cHint, cBtn)
}

func RunApp(d *x11hook.Daemon, showWindow bool) {
	activeDaemon = d
	cfg := d.Eng.Cfg
	iconDir := ensureTrayIcons()
	cIconDir := C.CString(iconDir)
	defer C.free(unsafe.Pointer(cIconDir))

	d.OnStateChanged = func(enabled bool, mode engine.InputMode) {
		enInt := 0
		if enabled {
			enInt = 1
		}
		C.schedule_state_update(C.int(enInt), C.int(mode))
	}

	// Keep VuiKey tray icon [VN]/[EN] synchronized with ~/.config/vuikey/config.json (updated by Ctrl+Space)
	// and watch ~/.config/vuikey/toolkit.trigger (written by Ctrl+Shift+F6 in Fcitx5)
	go func() {
		var lastMod time.Time
		if info, err := os.Stat(config.ConfigPath()); err == nil {
			lastMod = info.ModTime()
		}
		trigPath := config.ToolkitTriggerPath()
		for {
			time.Sleep(250 * time.Millisecond)
			if _, err := os.Stat(trigPath); err == nil {
				_ = os.Remove(trigPath)
				C.schedule_open_toolkit()
			}
			info, err := os.Stat(config.ConfigPath())
			if err != nil || info.ModTime().Equal(lastMod) {
				continue
			}
			lastMod = info.ModTime()
			latest := config.Load()
			if latest.Enabled != d.Eng.Cfg.Enabled {
				d.SetEnabled(latest.Enabled)
			}
		}
	}()

	d.OnStatsUpdated = func(tk, vt int64) {
		msg := fmt.Sprintf("📊 Phiên hiện tại: %d phím đã gõ • %d dấu Tiếng Việt đã biến đổi mượt mà (Zero-Preedit)", tk, vt)
		cMsg := C.CString(msg)
		defer C.free(unsafe.Pointer(cMsg))
		C.schedule_stats_update(cMsg)
	}

	b2i := func(b bool) C.int {
		if b {
			return 1
		}
		return 0
	}

	C.init_ui(
		cIconDir,
		b2i(showWindow),
		b2i(cfg.Enabled),
		C.int(cfg.Mode),
		b2i(cfg.SyllableSplit),
		b2i(cfg.SmartEnglish),
		b2i(cfg.ModernToneStyle),
		b2i(cfg.EnableMacros),
		b2i(cfg.QuickTelex),
		b2i(cfg.AutoCapSentence),
	)
	applySample(0)
	C.gtk_main()
}
