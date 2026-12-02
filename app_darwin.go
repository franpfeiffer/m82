//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

@protocol CrAppProtocol
- (BOOL)isHandlingSendEvent;
@end

@protocol CrAppControlProtocol <CrAppProtocol>
- (void)setHandlingSendEvent:(BOOL)handlingSendEvent;
@end

@protocol CefAppProtocol <CrAppControlProtocol>
@end

@interface M82Application : NSApplication <CefAppProtocol> {
	BOOL handlingSendEvent_;
}
@end

@implementation M82Application
- (BOOL)isHandlingSendEvent {
	return handlingSendEvent_;
}

- (void)setHandlingSendEvent:(BOOL)handlingSendEvent {
	handlingSendEvent_ = handlingSendEvent;
}

- (void)sendEvent:(NSEvent *)event {
	BOOL previous = handlingSendEvent_;
	handlingSendEvent_ = YES;
	[super sendEvent:event];
	handlingSendEvent_ = previous;
}
@end

static void m82_application(void) {
	[M82Application sharedApplication];
}
*/
import "C"

func prepareApplication() {
	C.m82_application()
}
