package vault

/*
#cgo LDFLAGS: -framework Security -framework CoreFoundation
#include <Security/Security.h>
#include <CoreFoundation/CoreFoundation.h>

static CFMutableDictionaryRef m82_query(void) {
	CFMutableDictionaryRef q = CFDictionaryCreateMutable(NULL, 0, &kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	CFDictionarySetValue(q, kSecClass, kSecClassGenericPassword);
	CFDictionarySetValue(q, kSecAttrService, CFSTR("m82 Passwords"));
	CFDictionarySetValue(q, kSecAttrAccount, CFSTR("m82"));
	return q;
}

static int m82_vault_key(unsigned char *out, int n) {
	CFMutableDictionaryRef q = m82_query();
	CFDictionarySetValue(q, kSecReturnData, kCFBooleanTrue);
	CFDictionarySetValue(q, kSecMatchLimit, kSecMatchLimitOne);
	CFTypeRef found = NULL;
	OSStatus st = SecItemCopyMatching(q, &found);
	CFRelease(q);
	if (st == errSecSuccess) {
		CFDataRef d = (CFDataRef)found;
		int ok = CFDataGetLength(d) == n;
		if (ok) CFDataGetBytes(d, CFRangeMake(0, n), out);
		CFRelease(found);
		return ok ? 0 : -1;
	}
	if (st != errSecItemNotFound) return (int)st;
	if (SecRandomCopyBytes(kSecRandomDefault, n, out) != errSecSuccess) return -2;
	CFMutableDictionaryRef add = m82_query();
	CFDataRef value = CFDataCreate(NULL, out, n);
	CFDictionarySetValue(add, kSecValueData, value);
	CFDictionarySetValue(add, kSecAttrLabel, CFSTR("m82 Passwords"));
	st = SecItemAdd(add, NULL);
	CFRelease(value);
	CFRelease(add);
	return st == errSecSuccess ? 0 : (int)st;
}
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"
)

func SystemKey(dir string, mock bool) func() ([]byte, error) {
	if mock {
		return FileKey(dir, Plain, Plain)
	}
	var once sync.Once
	var key []byte
	var err error
	return func() ([]byte, error) {
		once.Do(func() {
			buf := make([]byte, 32)
			if st := C.m82_vault_key((*C.uchar)(unsafe.Pointer(&buf[0])), C.int(len(buf))); st != 0 {
				err = fmt.Errorf("vault: keychain error %d", int(st))
				return
			}
			key = buf
		})
		return key, err
	}
}
