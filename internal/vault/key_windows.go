package vault

import (
	"errors"
	"syscall"
	"unsafe"
)

var (
	crypt32            = syscall.NewLazyDLL("crypt32.dll")
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	cryptProtectData   = crypt32.NewProc("CryptProtectData")
	cryptUnprotectData = crypt32.NewProc("CryptUnprotectData")
	localFree          = kernel32.NewProc("LocalFree")
)

type blob struct {
	size uint32
	data *byte
}

func dpapi(proc *syscall.LazyProc, in []byte) ([]byte, error) {
	if len(in) == 0 {
		return nil, errors.New("vault: empty data")
	}
	src := blob{uint32(len(in)), &in[0]}
	var dst blob
	r, _, err := proc.Call(uintptr(unsafe.Pointer(&src)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&dst)))
	if r == 0 {
		return nil, err
	}
	defer localFree.Call(uintptr(unsafe.Pointer(dst.data)))
	return append([]byte(nil), unsafe.Slice(dst.data, dst.size)...), nil
}

func Unprotect(b []byte) ([]byte, error) {
	return dpapi(cryptUnprotectData, b)
}

func SystemKey(dir string, mock bool) func() ([]byte, error) {
	protect := func(b []byte) ([]byte, error) { return dpapi(cryptProtectData, b) }
	unprotect := func(b []byte) ([]byte, error) { return dpapi(cryptUnprotectData, b) }
	return FileKey(dir, protect, unprotect)
}
