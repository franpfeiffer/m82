package vault

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestVault(t *testing.T) {
	dir := t.TempDir()
	key := FileKey(dir, Plain, Plain)
	v := Open(dir, key)
	if err := v.Save(Credential{Origin: "https://a.com", Username: "fran", Password: "hunter2"}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "passwords.bin"))
	if bytes.Contains(raw, []byte("hunter2")) || bytes.Contains(raw, []byte("fran")) {
		t.Fatal("vault file must not contain plaintext")
	}
	w := Open(dir, FileKey(dir, Plain, Plain))
	got, err := w.Lookup("https://a.com")
	if err != nil || len(got) != 1 || got[0].Password != "hunter2" {
		t.Fatalf("Lookup = %+v, %v", got, err)
	}
	if same, _, _ := w.Known("https://a.com", "fran", "hunter2"); !same {
		t.Fatal("identical credential should be known")
	}
	if same, _, _ := w.Known("https://a.com", "fran", "new"); same {
		t.Fatal("changed password should not be known")
	}
	if got, _ := w.Lookup("https://b.com"); len(got) != 0 {
		t.Fatal("other origins must not match")
	}
	_ = w.Never("https://c.com")
	if _, never, _ := w.Known("https://c.com", "x", "y"); !never {
		t.Fatal("never list should persist")
	}
	_ = w.Forget("https://a.com")
	if got, _ := Open(dir, FileKey(dir, Plain, Plain)).Lookup("https://a.com"); len(got) != 0 {
		t.Fatal("forget should remove credentials")
	}
	bad := Open(dir, func() ([]byte, error) { return bytes.Repeat([]byte{1}, 32), nil })
	if _, err := bad.Lookup("https://a.com"); err == nil {
		t.Fatal("wrong key must fail to decrypt")
	}
}

func TestImport(t *testing.T) {
	v := Open(t.TempDir(), func() ([]byte, error) { return make([]byte, 32), nil })
	if err := v.Save(Credential{Origin: "https://a.example", Username: "u", Password: "old"}); err != nil {
		t.Fatal(err)
	}
	n, err := v.Import([]Credential{
		{Origin: "https://a.example", Username: "u", Password: "new"},
		{Origin: "https://b.example", Username: "w", Password: "pw"},
	})
	if err != nil || n != 1 {
		t.Fatalf("Import = %d, %v", n, err)
	}
	got, _ := v.Lookup("https://a.example")
	if len(got) != 1 || got[0].Password != "new" {
		t.Fatalf("Lookup = %+v", got)
	}
}

func TestReplaceAndSecrets(t *testing.T) {
	v := Open(t.TempDir(), func() ([]byte, error) { return make([]byte, 32), nil })
	_ = v.Save(Credential{Origin: "https://a.com", Username: "u", Password: "p1"})
	v.Touch("https://a.com", "u")
	if changed, err := v.Replace([]Credential{{Origin: "https://a.com", Username: "u", Password: "p1"}}); changed || err != nil {
		t.Fatalf("identical set: %v %v", changed, err)
	}
	if changed, _ := v.Replace([]Credential{{Origin: "https://b.com", Username: "x", Password: "p2"}}); !changed {
		t.Fatal("change not reported")
	}
	all, _ := v.All()
	if len(all) != 1 || all[0].Origin != "https://b.com" {
		t.Fatalf("All = %+v", all)
	}
	if err := v.SetSecret("sync", []byte("k")); err != nil {
		t.Fatal(err)
	}
	if got, _ := v.Secret("sync"); string(got) != "k" {
		t.Fatalf("secret = %q", got)
	}
	_ = v.SetSecret("sync", nil)
	if got, _ := v.Secret("sync"); got != nil {
		t.Fatal("secret not removed")
	}
}
