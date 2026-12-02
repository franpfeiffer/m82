package vault

func SystemKey(dir string, mock bool) func() ([]byte, error) {
	return FileKey(dir, Plain, Plain)
}
