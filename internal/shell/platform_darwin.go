//go:build darwin

package shell

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices -framework CoreServices -framework UniformTypeIdentifiers
#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>
#include <stdlib.h>

static void m82_cursor(double *x, double *y) {
	CGEventRef e = CGEventCreate(NULL);
	CGPoint p = CGEventGetLocation(e);
	CFRelease(e);
	*x = p.x;
	*y = p.y;
}

static int m82_key_child(int width, int height) {
	for (NSWindow *w in NSApp.windows) {
		for (NSWindow *c in w.childWindows) {
			if (c.isVisible && c.canBecomeKeyWindow && (int)c.frame.size.width == width && (int)c.frame.size.height == height) {
				[c makeKeyWindow];
				return c.isKeyWindow;
			}
		}
	}
	return 0;
}

static void m82_click_through(void) {
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		[NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown | NSEventMaskOtherMouseDown handler:^NSEvent *(NSEvent *e) {
			NSWindow *w = e.window;
			if (w && w.parentWindow && !w.isKeyWindow && w.canBecomeKeyWindow) {
				[w makeKeyWindow];
			}
			return e;
		}];
	});
}

static void m82_key_main(void) {
	for (NSWindow *w in NSApp.windows) {
		if (w.childWindows.count > 0 && w.isVisible) {
			[w makeKeyWindow];
			return;
		}
	}
}

static void m82_clipboard(const char *s) {
	NSPasteboard *p = NSPasteboard.generalPasteboard;
	[p clearContents];
	[p setString:[NSString stringWithUTF8String:s] forType:NSPasteboardTypeString];
}

@interface M82Links : NSObject {
	NSMutableArray *pending;
}
@end

@implementation M82Links
- (instancetype)init {
	if ((self = [super init])) {
		pending = [[NSMutableArray alloc] init];
		NSNotificationCenter *c = NSNotificationCenter.defaultCenter;
		[c addObserver:self selector:@selector(install) name:NSApplicationWillFinishLaunchingNotification object:nil];
		[self install];
	}
	return self;
}

- (void)install {
	NSAppleEventManager *m = NSAppleEventManager.sharedAppleEventManager;
	[m setEventHandler:self andSelector:@selector(url:reply:) forEventClass:kInternetEventClass andEventID:kAEGetURL];
	[m setEventHandler:self andSelector:@selector(files:reply:) forEventClass:kCoreEventClass andEventID:kAEOpenDocuments];
}

- (void)add:(NSString *)u {
	if (u.length == 0) return;
	@synchronized (self) {
		[pending addObject:u];
	}
}

- (void)url:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply {
	[self add:[event paramDescriptorForKeyword:keyDirectObject].stringValue];
}

- (void)files:(NSAppleEventDescriptor *)event reply:(NSAppleEventDescriptor *)reply {
	NSAppleEventDescriptor *list = [event paramDescriptorForKeyword:keyDirectObject];
	for (NSInteger i = 1; i <= list.numberOfItems; i++) {
		[self add:[list descriptorAtIndex:i].fileURLValue.absoluteString];
	}
}

- (char *)take {
	@autoreleasepool {
		NSString *joined;
		@synchronized (self) {
			if (pending.count == 0) return NULL;
			joined = [pending componentsJoinedByString:@"\n"];
			[pending removeAllObjects];
		}
		return strdup(joined.UTF8String);
	}
}
@end

static M82Links *links;

static void m82_listen(void) {
	if (!links) links = [[M82Links alloc] init];
}

static char *m82_take_links(void) {
	return links ? [links take] : NULL;
}

static void m82_activate(void) {
	[NSApp activateIgnoringOtherApps:YES];
}

static int m82_is_default(void) {
	NSURL *app = [NSWorkspace.sharedWorkspace URLForApplicationToOpenURL:[NSURL URLWithString:@"https://example.com"]];
	NSString *mine = NSBundle.mainBundle.bundleIdentifier;
	return app && mine && [[NSBundle bundleWithURL:app].bundleIdentifier isEqualToString:mine];
}

static void m82_make_default(void) {
	if (@available(macOS 12.0, *)) {
		NSURL *me = NSBundle.mainBundle.bundleURL;
		NSWorkspace *ws = NSWorkspace.sharedWorkspace;
		[ws setDefaultApplicationAtURL:me toOpenURLsWithScheme:@"http" completionHandler:^(NSError *error) {
			if (!error) [ws setDefaultApplicationAtURL:me toOpenURLsWithScheme:@"https" completionHandler:^(NSError *e) {}];
		}];
	}
}

@interface M82Menu : NSObject {
	NSMutableArray *pending;
}
@end

@implementation M82Menu
- (instancetype)init {
	if ((self = [super init])) pending = [[NSMutableArray alloc] init];
	return self;
}

- (void)fire:(NSMenuItem *)item {
	@synchronized (self) {
		[pending addObject:item.representedObject];
	}
}

- (char *)take {
	@autoreleasepool {
		NSString *joined;
		@synchronized (self) {
			if (pending.count == 0) return NULL;
			joined = [pending componentsJoinedByString:@"\n"];
			[pending removeAllObjects];
		}
		return strdup(joined.UTF8String);
	}
}
@end

static M82Menu *menuTarget;

static void m82_install_menu(const char *spec) {
	if (!menuTarget) menuTarget = [[M82Menu alloc] init];
	NSMenu *bar = [[NSMenu alloc] init];
	NSMenu *current = nil;
	for (NSString *line in [[NSString stringWithUTF8String:spec] componentsSeparatedByString:@"\n"]) {
		NSArray *f = [line componentsSeparatedByString:@"\t"];
		if ([f[0] isEqualToString:@"M"]) {
			NSMenuItem *top = [[NSMenuItem alloc] init];
			current = [[NSMenu alloc] initWithTitle:f[1]];
			top.submenu = current;
			[bar addItem:top];
			if ([f[1] isEqualToString:@"Window"]) NSApp.windowsMenu = current;
			if ([f[1] isEqualToString:@"Help"]) NSApp.helpMenu = current;
		} else if ([f[0] isEqualToString:@"-"]) {
			[current addItem:NSMenuItem.separatorItem];
		} else if ([f[0] isEqualToString:@"I"] && f.count == 5) {
			NSString *action = f[2];
			NSMenuItem *item;
			if ([action hasPrefix:@":"]) {
				item = [[NSMenuItem alloc] initWithTitle:f[1] action:NSSelectorFromString([action substringFromIndex:1]) keyEquivalent:f[3]];
			} else {
				item = [[NSMenuItem alloc] initWithTitle:f[1] action:@selector(fire:) keyEquivalent:f[3]];
				item.target = menuTarget;
				item.representedObject = action;
			}
			int mods = [f[4] intValue];
			NSEventModifierFlags m = 0;
			if (mods & 1) m |= NSEventModifierFlagCommand;
			if (mods & 2) m |= NSEventModifierFlagShift;
			if (mods & 4) m |= NSEventModifierFlagOption;
			if (mods & 8) m |= NSEventModifierFlagControl;
			item.keyEquivalentModifierMask = m;
			[current addItem:item];
		}
	}
	NSApp.mainMenu = bar;
}

static char *m82_take_menu(void) {
	return menuTarget ? [menuTarget take] : NULL;
}

static void m82_check_menu(const char *action, int on) {
	NSString *a = [NSString stringWithUTF8String:action];
	for (NSMenuItem *top in NSApp.mainMenu.itemArray) {
		for (NSMenuItem *item in top.submenu.itemArray) {
			if ([item.representedObject isEqual:a]) item.state = on ? NSControlStateValueOn : NSControlStateValueOff;
		}
	}
}

static void m82_prepare_window(void) {
	for (NSWindow *w in NSApp.windows) {
		if (w.childWindows.count > 0 && w.isVisible) {
			w.styleMask |= NSWindowStyleMaskMiniaturizable | NSWindowStyleMaskResizable;
			w.collectionBehavior |= NSWindowCollectionBehaviorFullScreenPrimary;
		}
	}
}

static char *m82_pick_file(const char *title, const char *ext) {
	NSOpenPanel *p = [NSOpenPanel openPanel];
	p.message = [NSString stringWithUTF8String:title];
	p.canChooseDirectories = NO;
	p.allowsMultipleSelection = NO;
	UTType *t = [UTType typeWithFilenameExtension:[NSString stringWithUTF8String:ext]];
	if (t) p.allowedContentTypes = @[t];
	if ([p runModal] != NSModalResponseOK || !p.URL) return NULL;
	return strdup(p.URL.path.UTF8String);
}

static char *m82_pick_folder(const char *title) {
	NSOpenPanel *p = [NSOpenPanel openPanel];
	p.message = [NSString stringWithUTF8String:title];
	p.canChooseDirectories = YES;
	p.canChooseFiles = NO;
	p.canCreateDirectories = YES;
	p.allowsMultipleSelection = NO;
	NSURL *icloud = [NSFileManager.defaultManager.homeDirectoryForCurrentUser URLByAppendingPathComponent:@"Library/Mobile Documents/com~apple~CloudDocs"];
	if ([NSFileManager.defaultManager fileExistsAtPath:icloud.path]) p.directoryURL = icloud;
	if ([p runModal] != NSModalResponseOK || !p.URL) return NULL;
	return strdup(p.URL.path.UTF8String);
}

static char *m82_ask(const char *title, const char *message, int secure) {
	NSAlert *a = [[NSAlert alloc] init];
	a.messageText = [NSString stringWithUTF8String:title];
	a.informativeText = [NSString stringWithUTF8String:message];
	[a addButtonWithTitle:@"OK"];
	[a addButtonWithTitle:@"Cancel"];
	NSTextField *f = secure ? [[NSSecureTextField alloc] initWithFrame:NSMakeRect(0, 0, 300, 24)] : [[NSTextField alloc] initWithFrame:NSMakeRect(0, 0, 300, 24)];
	a.accessoryView = f;
	a.window.initialFirstResponder = f;
	[NSApp activateIgnoringOtherApps:YES];
	if ([a runModal] != NSAlertFirstButtonReturn) return NULL;
	return strdup(f.stringValue.UTF8String);
}

static int m82_dark(void) {
	NSAppearance *a = NSApp ? NSApp.effectiveAppearance : [NSAppearance currentDrawingAppearance];
	NSAppearanceName n = [a bestMatchFromAppearancesWithNames:@[NSAppearanceNameAqua, NSAppearanceNameDarkAqua]];
	return [n isEqualToString:NSAppearanceNameDarkAqua];
}
*/
import "C"

import (
	"strings"
	"unsafe"
)

func Listen(args []string) {
	C.m82_listen()
}

func incoming() []string {
	cs := C.m82_take_links()
	if cs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cs))
	return strings.Split(C.GoString(cs), "\n")
}

func pickFile(title, ext string, done func(string)) {
	ct, ce := C.CString(title), C.CString(ext)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(ce))
	cs := C.m82_pick_file(ct, ce)
	if cs == nil {
		return
	}
	defer C.free(unsafe.Pointer(cs))
	done(C.GoString(cs))
}

func pickFolder(title string, done func(string)) {
	ct := C.CString(title)
	defer C.free(unsafe.Pointer(ct))
	cs := C.m82_pick_folder(ct)
	if cs == nil {
		return
	}
	defer C.free(unsafe.Pointer(cs))
	done(C.GoString(cs))
}

func askSecret(title, message string, done func(string)) {
	ask(title, message, true, done)
}

func askText(title, message string, done func(string)) {
	ask(title, message, false, done)
}

func ask(title, message string, secure bool, done func(string)) {
	ct, cm := C.CString(title), C.CString(message)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cm))
	sec := C.int(0)
	if secure {
		sec = 1
	}
	cs := C.m82_ask(ct, cm, sec)
	if cs == nil {
		return
	}
	defer C.free(unsafe.Pointer(cs))
	done(C.GoString(cs))
}

func installMenu(spec string) {
	cs := C.CString(spec)
	defer C.free(unsafe.Pointer(cs))
	C.m82_install_menu(cs)
	C.m82_prepare_window()
	C.m82_click_through()
}

func menuActions() []string {
	cs := C.m82_take_menu()
	if cs == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(cs))
	return strings.Split(C.GoString(cs), "\n")
}

func checkMenu(action string, on bool) {
	cs := C.CString(action)
	defer C.free(unsafe.Pointer(cs))
	v := 0
	if on {
		v = 1
	}
	C.m82_check_menu(cs, C.int(v))
}

func woke() bool { return false }

func activateApp() {
	C.m82_activate()
}

func defaultBrowser() (supported, current bool) {
	return true, C.m82_is_default() != 0
}

func makeDefaultBrowser() {
	C.m82_make_default()
}

func setClipboard(text string) {
	cs := C.CString(text)
	defer C.free(unsafe.Pointer(cs))
	C.m82_clipboard(cs)
}

func cursor() (int32, int32, bool) {
	var x, y C.double
	C.m82_cursor(&x, &y)
	return int32(x), int32(y), true
}

func keyChild(width, height int32) bool {
	return C.m82_key_child(C.int(width), C.int(height)) != 0
}

func keyMain() {
	C.m82_key_main()
}

func dragWindow(hwnd uintptr) {}

func foreground() bool {
	return true
}

func systemDark() bool {
	return C.m82_dark() != 0
}
