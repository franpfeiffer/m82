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
	NSString *joined;
	@synchronized (self) {
		if (pending.count == 0) return NULL;
		joined = [pending componentsJoinedByString:@"\n"];
		[pending removeAllObjects];
	}
	return strdup(joined.UTF8String);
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

func systemDark() bool {
	return C.m82_dark() != 0
}
