//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Cocoa -framework ApplicationServices -framework Carbon

#include <ApplicationServices/ApplicationServices.h>
#include <Carbon/Carbon.h>
#import <Cocoa/Cocoa.h>
#include <objc/runtime.h>
#include <stdlib.h>

extern int goHandleMacKey(int keyCode, unsigned int flags, unsigned int uniChar);
extern void goHandleMacMouseReset(void);
extern void goMenuAction(int actionID);

static const int64_t kVuiKeyEventMarker = 0x5655494B; // "VUIK"
static CFMachPortRef globalEventTap = NULL;
static NSStatusItem *statusItem = nil;
static NSMenuItem *menuToggleItem = nil;
static NSMenuItem *menuModeTelex = nil;
static NSMenuItem *menuModeVNI = nil;
static NSMenuItem *menuModeBoth = nil;
static NSMenuItem *menuSmartEng = nil;
static NSMenuItem *menuSylSplit = nil;
static NSMenuItem *menuModernTone = nil;
static NSMenuItem *menuMacros = nil;
static NSMenuItem *menuQuickTelex = nil;
static NSMenuItem *menuAutoCap = nil;

static char* macGetClipboardText(void) {
	@autoreleasepool {
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		NSString *str = [pb stringForType:NSPasteboardTypeString];
		if (!str) return NULL;
		const char *utf8 = [str UTF8String];
		return utf8 ? strdup(utf8) : NULL;
	}
}

static void macSetClipboardText(const char *utf8) {
	if (!utf8) return;
	@autoreleasepool {
		NSString *str = [NSString stringWithUTF8String:utf8];
		if (!str) return;
		NSPasteboard *pb = [NSPasteboard generalPasteboard];
		[pb clearContents];
		[pb setString:str forType:NSPasteboardTypeString];
	}
}

// Check if frontmost app is a browser or Spotlight that suffers from Autocomplete Backspace swallowing
static int isFrontmostAutocompleteApp(void) {
	@autoreleasepool {
		NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
		if (!app || !app.bundleIdentifier) return 0;
		NSString *bid = app.bundleIdentifier;
		if ([bid isEqualToString:@"com.apple.Safari"] ||
		    [bid isEqualToString:@"com.google.Chrome"] ||
		    [bid isEqualToString:@"company.thebrowser.Browser"] || // Arc
		    [bid isEqualToString:@"com.brave.Browser"] ||
		    [bid isEqualToString:@"com.microsoft.edgemac"] ||
		    [bid isEqualToString:@"org.mozilla.firefox"] ||
		    [bid isEqualToString:@"com.apple.Spotlight"]) {
			return 1;
		}
		return 0;
	}
}

// Queries macOS Accessibility API for up to 12 characters right before the cursor in the focused UI element
// ONLY when there is no active selection (selRange.length == 0). Caller must free() the returned char* if non-NULL.
static char* macGetTextBeforeCursor(void) {
	@autoreleasepool {
		AXUIElementRef sysWide = AXUIElementCreateSystemWide();
		AXUIElementRef focused = NULL;
		if (AXUIElementCopyAttributeValue(sysWide, kAXFocusedUIElementAttribute, (CFTypeRef *)&focused) != kAXErrorSuccess || !focused) {
			CFRelease(sysWide);
			return NULL;
		}
		CFTypeRef rangeRef = NULL;
		if (AXUIElementCopyAttributeValue(focused, kAXSelectedTextRangeAttribute, &rangeRef) != kAXErrorSuccess || !rangeRef) {
			CFRelease(focused);
			CFRelease(sysWide);
			return NULL;
		}
		CFRange selRange = {0, 0};
		if (!AXValueGetValue((AXValueRef)rangeRef, kAXValueCFRangeType, &selRange) || selRange.location <= 0 || selRange.length > 0) {
			CFRelease(rangeRef);
			CFRelease(focused);
			CFRelease(sysWide);
			return NULL;
		}
		CFRelease(rangeRef);

		CFIndex startLoc = selRange.location > 12 ? (selRange.location - 12) : 0;
		CFRange queryRange = CFRangeMake(startLoc, selRange.location - startLoc);
		AXValueRef queryRangeVal = AXValueCreate(kAXValueCFRangeType, &queryRange);
		CFTypeRef subStrRef = NULL;
		char *result = NULL;
		if (AXUIElementCopyParameterizedAttributeValue(focused, kAXStringForRangeParameterizedAttribute, queryRangeVal, &subStrRef) == kAXErrorSuccess && subStrRef) {
			if (CFGetTypeID(subStrRef) == CFStringGetTypeID()) {
				NSString *ns = (__bridge NSString *)subStrRef;
				const char *utf8 = [ns UTF8String];
				if (utf8) result = strdup(utf8);
			}
			CFRelease(subStrRef);
		}
		CFRelease(queryRangeVal);
		CFRelease(focused);
		CFRelease(sysWide);
		return result;
	}
}

static void macSendBackspacesAndText(int backspaces, const char *utf8Text) {
	@autoreleasepool {
		CGEventSourceRef src = CGEventSourceCreate(kCGEventSourceStatePrivate);
		int autocompleteFix = isFrontmostAutocompleteApp();

		if (backspaces > 0 && autocompleteFix) {
			// Inject a Narrow No-Break Space (0x202F) + 1 extra Backspace to dismiss browser URL bar autocomplete highlight
			// without deleting the actual character the user just typed!
			UniChar fixChar = 0x202F;
			CGEventRef fixDown = CGEventCreateKeyboardEvent(src, 0, true);
			CGEventRef fixUp   = CGEventCreateKeyboardEvent(src, 0, false);
			CGEventKeyboardSetUnicodeString(fixDown, 1, &fixChar);
			CGEventKeyboardSetUnicodeString(fixUp, 1, &fixChar);
			CGEventSetIntegerValueField(fixDown, kCGEventSourceUserData, kVuiKeyEventMarker);
			CGEventSetIntegerValueField(fixUp, kCGEventSourceUserData, kVuiKeyEventMarker);
			CGEventPost(kCGSessionEventTap, fixDown);
			CGEventPost(kCGSessionEventTap, fixUp);
			CFRelease(fixDown);
			CFRelease(fixUp);
			backspaces += 1;
		}

		for (int i = 0; i < backspaces; i++) {
			CGEventRef bsDown = CGEventCreateKeyboardEvent(src, (CGKeyCode)kVK_Delete, true);
			CGEventRef bsUp   = CGEventCreateKeyboardEvent(src, (CGKeyCode)kVK_Delete, false);
			CGEventSetIntegerValueField(bsDown, kCGEventSourceUserData, kVuiKeyEventMarker);
			CGEventSetIntegerValueField(bsUp, kCGEventSourceUserData, kVuiKeyEventMarker);
			CGEventPost(kCGSessionEventTap, bsDown);
			CGEventPost(kCGSessionEventTap, bsUp);
			CFRelease(bsDown);
			CFRelease(bsUp);
		}

		if (utf8Text != NULL && utf8Text[0] != '\0') {
			NSString *str = [NSString stringWithUTF8String:utf8Text];
			NSUInteger len = [str length];
			if (len > 0) {
				UniChar *buf = (UniChar *)malloc(sizeof(UniChar) * len);
				[str getCharacters:buf range:NSMakeRange(0, len)];
				CGEventRef txtDown = CGEventCreateKeyboardEvent(src, 0, true);
				CGEventRef txtUp   = CGEventCreateKeyboardEvent(src, 0, false);
				CGEventKeyboardSetUnicodeString(txtDown, len, buf);
				CGEventKeyboardSetUnicodeString(txtUp, len, buf);
				CGEventSetIntegerValueField(txtDown, kCGEventSourceUserData, kVuiKeyEventMarker);
				CGEventSetIntegerValueField(txtUp, kCGEventSourceUserData, kVuiKeyEventMarker);
				CGEventPost(kCGSessionEventTap, txtDown);
				CGEventPost(kCGSessionEventTap, txtUp);
				CFRelease(txtDown);
				CFRelease(txtUp);
				free(buf);
			}
		}

		if (src) CFRelease(src);
	}
}

static CGEventRef vuiKeyEventTapCallback(CGEventTapProxy proxy, CGEventType type, CGEventRef event, void *refcon) {
	if (type == kCGEventTapDisabledByTimeout || type == kCGEventTapDisabledByUserInput) {
		if (globalEventTap) {
			CGEventTapEnable(globalEventTap, true);
		}
		return event;
	}

	// Ignore synthetic events generated by VuiKey itself
	if (CGEventGetIntegerValueField(event, kCGEventSourceUserData) == kVuiKeyEventMarker) {
		return event;
	}

	if (type == kCGEventLeftMouseDown || type == kCGEventRightMouseDown || type == kCGEventOtherMouseDown) {
		goHandleMacMouseReset();
		return event;
	}

	if (type != kCGEventKeyDown) {
		return event;
	}

	// Automatically bypass VuiKey in macOS password / Secure Input fields
	if (IsSecureEventInputEnabled()) {
		goHandleMacMouseReset();
		return event;
	}

	CGKeyCode keyCode = (CGKeyCode)CGEventGetIntegerValueField(event, kCGKeyboardEventKeycode);
	CGEventFlags flags = CGEventGetFlags(event);

	UniCharCount actualLen = 0;
	UniChar chars[4] = {0};
	CGEventKeyboardGetUnicodeString(event, 4, &actualLen, chars);
	unsigned int firstChar = (actualLen > 0) ? (unsigned int)chars[0] : 0;

	int swallow = goHandleMacKey((int)keyCode, (unsigned int)flags, firstChar);
	if (swallow) {
		return NULL; // Swallow raw keystroke
	}
	return event;
}

static void vuiKeyMenuClickIMP(id self, SEL _cmd, id sender) {
	NSMenuItem *item = (NSMenuItem *)sender;
	goMenuAction((int)[item tag]);
}

static id menuDelegate = nil;

static id createMenuDelegate(void) {
	Class cls = objc_getClass("VuiKeyMenuDelegate");
	if (cls == nil) {
		cls = objc_allocateClassPair([NSObject class], "VuiKeyMenuDelegate", 0);
		class_addMethod(cls, @selector(onMenuClick:), (IMP)vuiKeyMenuClickIMP, "v@:@");
		objc_registerClassPair(cls);
	}
	return [[cls alloc] init];
}

static void macUpdateMenuState(int enabled, int mode, int smartEng, int sylSplit, int modernTone, int macrosOn, int quickTelex, int autoCap) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (statusItem != nil && statusItem.button != nil) {
			statusItem.button.title = enabled ? @"🇻🇳 V" : @"🇬🇧 E";
		}
		if (menuToggleItem) [menuToggleItem setState:enabled ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuModeTelex)  [menuModeTelex setState:(mode == 0) ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuModeVNI)    [menuModeVNI setState:(mode == 1) ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuModeBoth)   [menuModeBoth setState:(mode == 2) ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuSmartEng)   [menuSmartEng setState:smartEng ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuSylSplit)   [menuSylSplit setState:sylSplit ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuModernTone) [menuModernTone setState:modernTone ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuMacros)     [menuMacros setState:macrosOn ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuQuickTelex) [menuQuickTelex setState:quickTelex ? NSControlStateValueOn : NSControlStateValueOff];
		if (menuAutoCap)    [menuAutoCap setState:autoCap ? NSControlStateValueOn : NSControlStateValueOff];
	});
}

static int macPromptAccessibility(void) {
	NSDictionary *options = @{(__bridge id)kAXTrustedCheckOptionPrompt: @YES};
	return AXIsProcessTrustedWithOptions((__bridge CFDictionaryRef)options) ? 1 : 0;
}

static NSMenuItem* makeMacItem(NSString *title, NSInteger tag) {
	NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:title action:@selector(onMenuClick:) keyEquivalent:@""];
	[item setTarget:menuDelegate];
	[item setTag:tag];
	return item;
}

static void macRunApp(int enabled, int mode, int smartEng, int sylSplit, int modernTone, int macrosOn, int quickTelex, int autoCap) {
	@autoreleasepool {
		[NSApplication sharedApplication];
		[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];

		menuDelegate = createMenuDelegate();
		statusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
		statusItem.button.title = enabled ? @"🇻🇳 V" : @"🇬🇧 E";

		NSMenu *menu = [[NSMenu alloc] initWithTitle:@"VuiKey"];

		menuToggleItem = [[NSMenuItem alloc] initWithTitle:@"Bật Gõ Tiếng Việt (Ctrl+Space)" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuToggleItem setTarget:menuDelegate];
		[menuToggleItem setTag:1];
		[menu addItem:menuToggleItem];

		[menu addItem:[NSMenuItem separatorItem]];

		menuModeTelex = [[NSMenuItem alloc] initWithTitle:@"Kiểu gõ: Telex" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuModeTelex setTarget:menuDelegate];
		[menuModeTelex setTag:10];
		[menu addItem:menuModeTelex];

		menuModeVNI = [[NSMenuItem alloc] initWithTitle:@"Kiểu gõ: VNI" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuModeVNI setTarget:menuDelegate];
		[menuModeVNI setTag:11];
		[menu addItem:menuModeVNI];

		menuModeBoth = [[NSMenuItem alloc] initWithTitle:@"Kiểu gõ: Telex + VNI" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuModeBoth setTarget:menuDelegate];
		[menuModeBoth setTag:12];
		[menu addItem:menuModeBoth];

		[menu addItem:[NSMenuItem separatorItem]];

		menuSmartEng = [[NSMenuItem alloc] initWithTitle:@"Tự động nhận diện từ Tiếng Anh (Smart English)" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuSmartEng setTarget:menuDelegate];
		[menuSmartEng setTag:20];
		[menu addItem:menuSmartEng];

		menuSylSplit = [[NSMenuItem alloc] initWithTitle:@"Tự tách âm tiết viết liền (Sliding Syllable Window)" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuSylSplit setTarget:menuDelegate];
		[menuSylSplit setTag:21];
		[menu addItem:menuSylSplit];

		menuModernTone = [[NSMenuItem alloc] initWithTitle:@"Đặt dấu kiểu mới (oà, uý thay vì òa, úy)" action:@selector(onMenuClick:) keyEquivalent:@""];
		[menuModernTone setTarget:menuDelegate];
		[menuModernTone setTag:22];
		[menu addItem:menuModernTone];

		menuMacros = makeMacItem(@"Bật Gõ tắt / Macro thông minh (vn, /date...)", 23);
		[menu addItem:menuMacros];

		menuQuickTelex = makeMacItem(@"Gõ nhanh phụ âm đầu (QuickTelex: cc→ch, tt→th...)", 24);
		[menu addItem:menuQuickTelex];

		menuAutoCap = makeMacItem(@"Tự động viết hoa chữ cái đầu câu", 25);
		[menu addItem:menuAutoCap];

		[menu addItem:[NSMenuItem separatorItem]];

		NSMenuItem *clipRoot = [[NSMenuItem alloc] initWithTitle:@"🧰 Công cụ Clipboard nhanh" action:nil keyEquivalent:@""];
		NSMenu *clipMenu = [[NSMenu alloc] initWithTitle:@"Công cụ Clipboard nhanh"];
		[clipMenu addItem:makeMacItem(@"🔤 Bỏ dấu Tiếng Việt", 201)];
		[clipMenu addItem:makeMacItem(@"🔠 Chuyển sang IN HOA", 202)];
		[clipMenu addItem:makeMacItem(@"🔡 Chuyển sang chữ thường", 203)];
		[clipMenu addItem:makeMacItem(@"📝 Viết Hoa Đầu Mỗi Từ", 204)];
		[clipMenu addItem:makeMacItem(@"📄 Viết hoa đầu câu", 205)];
		[clipMenu addItem:makeMacItem(@"🔀 Đảo ngược HOA ⇄ thường", 206)];
		[clipMenu addItem:makeMacItem(@"🔗 Tạo URL Slug SEO", 207)];
		[clipMenu addItem:makeMacItem(@"🧹 Dọn khoảng trắng thừa", 208)];
		[clipMenu addItem:[NSMenuItem separatorItem]];
		[clipMenu addItem:makeMacItem(@"🔄 Tự động nhận diện ➔ Unicode", 209)];
		[clipMenu addItem:makeMacItem(@"🔄 TCVN3 (ABC) ➔ Unicode", 210)];
		[clipMenu addItem:makeMacItem(@"🔄 VNI Windows ➔ Unicode", 211)];
		[clipRoot setSubmenu:clipMenu];
		[menu addItem:clipRoot];

		[menu addItem:[NSMenuItem separatorItem]];

		NSMenuItem *quitItem = [[NSMenuItem alloc] initWithTitle:@"Thoát VuiKey" action:@selector(onMenuClick:) keyEquivalent:@"q"];
		[quitItem setTarget:menuDelegate];
		[quitItem setTag:99];
		[menu addItem:quitItem];

		statusItem.menu = menu;
		macUpdateMenuState(enabled, mode, smartEng, sylSplit, modernTone, macrosOn, quickTelex, autoCap);

		CGEventMask mask = CGEventMaskBit(kCGEventKeyDown) |
		                   CGEventMaskBit(kCGEventLeftMouseDown) |
		                   CGEventMaskBit(kCGEventRightMouseDown) |
		                   CGEventMaskBit(kCGEventOtherMouseDown);

		globalEventTap = CGEventTapCreate(
			kCGHIDEventTap,
			kCGHeadInsertEventTap,
			kCGEventTapOptionDefault,
			mask,
			vuiKeyEventTapCallback,
			NULL
		);

		if (globalEventTap != NULL) {
			CFRunLoopSourceRef runLoopSource = CFMachPortCreateRunLoopSource(kCFAllocatorDefault, globalEventTap, 0);
			CFRunLoopAddSource(CFRunLoopGetCurrent(), runLoopSource, kCFRunLoopCommonModes);
			CGEventTapEnable(globalEventTap, true);
			CFRelease(runLoopSource);
		} else {
			NSLog(@"[VuiKey] Vui lòng cấp quyền Accessibility cho VuiKey trong System Settings -> Privacy & Security -> Accessibility.");
		}

		[NSApp run];
	}
}
*/
import "C"

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"github.com/mrtrinhvn/VuiKey/internal/config"
	"github.com/mrtrinhvn/VuiKey/internal/engine"
	"github.com/mrtrinhvn/VuiKey/internal/textutil"
)

const (
	kVK_Return        = 0x24
	kVK_Tab           = 0x30
	kVK_Space         = 0x31
	kVK_Delete        = 0x33 // Hardware Backspace on Mac
	kVK_Escape        = 0x35
	kVK_ForwardDelete = 0x75 // Hardware Delete (Fn+Backspace)
	kVK_LeftArrow     = 0x7B
	kVK_RightArrow    = 0x7C
	kVK_DownArrow     = 0x7D
	kVK_UpArrow       = 0x7E

	kCGEventFlagMaskControl   = 0x00040000
	kCGEventFlagMaskAlternate = 0x00080000
	kCGEventFlagMaskCommand   = 0x00100000
)

var (
	mu  sync.Mutex
	eng *engine.Engine
)

func boolToInt(b bool) C.int {
	if b {
		return 1
	}
	return 0
}

func syncUI() {
	c := eng.Cfg
	C.macUpdateMenuState(
		boolToInt(c.Enabled),
		C.int(c.Mode),
		boolToInt(c.SmartEnglish),
		boolToInt(c.SyllableSplit),
		boolToInt(c.ModernToneStyle),
		boolToInt(c.EnableMacros),
		boolToInt(c.QuickTelex),
		boolToInt(c.AutoCapSentence),
	)
}

//export goHandleMacMouseReset
func goHandleMacMouseReset() {
	mu.Lock()
	defer mu.Unlock()
	if eng != nil {
		eng.OnClientReset()
	}
}

func macClipTransform(action string) {
	cTxt := C.macGetClipboardText()
	if cTxt == nil {
		return
	}
	txt := C.GoString(cTxt)
	C.free(unsafe.Pointer(cTxt))
	res, _, err := textutil.ApplyAction(action, txt)
	if err != nil {
		return
	}
	cRes := C.CString(res)
	C.macSetClipboardText(cRes)
	C.free(unsafe.Pointer(cRes))
}

//export goMenuAction
func goMenuAction(actionID C.int) {
	mu.Lock()
	defer mu.Unlock()
	if eng == nil {
		return
	}
	switch int(actionID) {
	case 1:
		eng.Cfg.Enabled = !eng.Cfg.Enabled
		eng.Reset()
	case 10:
		eng.Cfg.Mode = engine.ModeTelex
		eng.Reset()
	case 11:
		eng.Cfg.Mode = engine.ModeVNI
		eng.Reset()
	case 12:
		eng.Cfg.Mode = engine.ModeTelexVNI
		eng.Reset()
	case 20:
		eng.Cfg.SmartEnglish = !eng.Cfg.SmartEnglish
		eng.Reset()
	case 21:
		eng.Cfg.SyllableSplit = !eng.Cfg.SyllableSplit
		eng.Reset()
	case 22:
		eng.Cfg.ModernToneStyle = !eng.Cfg.ModernToneStyle
		eng.Reset()
	case 23:
		eng.Cfg.EnableMacros = !eng.Cfg.EnableMacros
		eng.Reset()
	case 24:
		eng.Cfg.QuickTelex = !eng.Cfg.QuickTelex
		eng.Reset()
	case 25:
		eng.Cfg.AutoCapSentence = !eng.Cfg.AutoCapSentence
		eng.Reset()
	case 201:
		macClipTransform("strip")
		return
	case 202:
		macClipTransform("upper")
		return
	case 203:
		macClipTransform("lower")
		return
	case 204:
		macClipTransform("title")
		return
	case 205:
		macClipTransform("sentence")
		return
	case 206:
		macClipTransform("toggle")
		return
	case 207:
		macClipTransform("slug")
		return
	case 208:
		macClipTransform("clean")
		return
	case 209:
		macClipTransform("to-unicode")
		return
	case 210:
		macClipTransform("tcvn3-to-unicode")
		return
	case 211:
		macClipTransform("vni-to-unicode")
		return
	case 99:
		_ = config.Save(eng.Cfg)
		os.Exit(0)
	}
	_ = config.Save(eng.Cfg)
	syncUI()
}

//export goHandleMacKey
func goHandleMacKey(keyCode C.int, flags C.uint, uniChar C.uint) C.int {
	mu.Lock()
	defer mu.Unlock()
	if eng == nil {
		return 0
	}

	kc := int(keyCode)
	fl := uint(flags)

	// Hotkey: Ctrl + Space toggles Vietnamese/English
	if kc == kVK_Space && (fl&kCGEventFlagMaskControl) != 0 && (fl&kCGEventFlagMaskCommand) == 0 {
		eng.Cfg.Enabled = !eng.Cfg.Enabled
		eng.Reset()
		_ = config.Save(eng.Cfg)
		syncUI()
		return 1
	}

	// Pass through Command / Control / Option shortcuts while resetting syllable and committedLine
	if (fl & (kCGEventFlagMaskCommand | kCGEventFlagMaskControl | kCGEventFlagMaskAlternate)) != 0 {
		eng.HandleNavigation(0)
		return 0
	}

	switch kc {
	case kVK_Delete: // Backspace
		eng.HandleBackspace()
		return 0
	case kVK_ForwardDelete: // Delete
		eng.HandleNavigation(5)
		return 0
	case kVK_LeftArrow:
		eng.HandleNavigation(1)
		return 0
	case kVK_RightArrow:
		eng.HandleNavigation(2)
		return 0
	case kVK_Space:
		if act, ok := eng.CheckMacroOnSpace(); ok {
			cstr := C.CString(act.CommitText + " ")
			C.macSendBackspacesAndText(C.int(act.Backspaces), cstr)
			C.free(unsafe.Pointer(cstr))
			return 1
		}
		return 0
	case kVK_Return, kVK_Tab, kVK_Escape, kVK_UpArrow, kVK_DownArrow:
		eng.HandleNavigation(0)
		return 0
	}

	if uniChar == 0 {
		return 0
	}

	// If active syllable is empty (user moved cursor or clicked at the end of an existing word),
	// check if `uniChar` is a tone/diacritic key that validly modifies the word right before the cursor!
	if len(eng.CurrentSyllable()) == 0 {
		if cBefore := C.macGetTextBeforeCursor(); cBefore != nil {
			beforeStr := C.GoString(cBefore)
			C.free(unsafe.Pointer(cBefore))
			if surAct, ok := eng.TryModifySurroundingWord(beforeStr, rune(uniChar)); ok && surAct.Swallow {
				eng.RecordCommittedBackspace(surAct.Backspaces)
				eng.RecordCommittedText(surAct.CommitText)
				cstr := C.CString(surAct.CommitText)
				C.macSendBackspacesAndText(C.int(surAct.Backspaces), cstr)
				C.free(unsafe.Pointer(cstr))
				return 1
			}
		}
	}

	act := eng.ProcessKey(rune(uniChar))
	if !act.Swallow {
		return 0
	}

	cstr := C.CString(act.CommitText)
	C.macSendBackspacesAndText(C.int(act.Backspaces), cstr)
	C.free(unsafe.Pointer(cstr))
	return 1
}

func main() {
	cfg := config.Load()
	eng = engine.NewEngine(cfg)

	if C.macPromptAccessibility() == 0 {
		fmt.Println("[VuiKey macOS] Đang chờ cấp quyền Accessibility (System Settings -> Privacy & Security -> Accessibility)...")
	}

	C.macRunApp(
		boolToInt(cfg.Enabled),
		C.int(cfg.Mode),
		boolToInt(cfg.SmartEnglish),
		boolToInt(cfg.SyllableSplit),
		boolToInt(cfg.ModernToneStyle),
		boolToInt(cfg.EnableMacros),
		boolToInt(cfg.QuickTelex),
		boolToInt(cfg.AutoCapSentence),
	)
}
