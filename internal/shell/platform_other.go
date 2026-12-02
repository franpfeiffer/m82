//go:build !darwin

package shell

func cursor() (int32, int32, bool) {
	return 0, 0, false
}

func systemDark() bool {
	return true
}

func keyChild(width, height int32) bool {
	return false
}

func keyMain() {}

func setClipboard(text string) {}
