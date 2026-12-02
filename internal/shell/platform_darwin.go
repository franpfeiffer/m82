//go:build darwin

package shell

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework ApplicationServices
#import <AppKit/AppKit.h>
#import <ApplicationServices/ApplicationServices.h>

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

static int m82_dark(void) {
	NSAppearance *a = NSApp ? NSApp.effectiveAppearance : [NSAppearance currentDrawingAppearance];
	NSAppearanceName n = [a bestMatchFromAppearancesWithNames:@[NSAppearanceNameAqua, NSAppearanceNameDarkAqua]];
	return [n isEqualToString:NSAppearanceNameDarkAqua];
}
*/
import "C"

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
