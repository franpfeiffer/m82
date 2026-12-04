package syncer

import (
	"encoding/json"
	"errors"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func raw(s string) json.RawMessage {
	return json.RawMessage(strconv.Quote(s))
}

type device struct {
	id      string
	records Records
	local   map[string]json.RawMessage
}

func (d *device) round(now int64, others ...*device) {
	d.records.Update(d.local, func(string) bool { return true }, now, d.id)
	for _, o := range others {
		d.records.Merge(o.records)
	}
	d.local = d.records.Live("")
}

func TestTwoDevicesConverge(t *testing.T) {
	a := &device{id: "a", records: Records{}, local: map[string]json.RawMessage{"b:x": raw("X"), "b:shared": raw("A title")}}
	b := &device{id: "b", records: Records{}, local: map[string]json.RawMessage{"b:y": raw("Y"), "b:shared": raw("B title")}}
	a.round(1)
	b.round(1, a)
	a.round(10, b)
	if !maps.EqualFunc(a.local, b.local, func(x, y json.RawMessage) bool { return string(x) == string(y) }) {
		t.Fatalf("diverged:\na %s\nb %s", a.local, b.local)
	}
	if len(a.local) != 3 {
		t.Fatalf("union lost data: %s", a.local)
	}

	delete(b.local, "b:x")
	b.local["b:z"] = raw("Z")
	b.round(20, a)
	a.local["b:y"] = raw("Y renamed")
	a.round(30, b)
	b.round(40, a)
	want := map[string]string{"b:y": `"Y renamed"`, "b:z": `"Z"`, "b:shared": string(a.local["b:shared"])}
	for _, d := range []*device{a, b} {
		if len(d.local) != len(want) {
			t.Fatalf("%s has %s", d.id, d.local)
		}
		for k, v := range want {
			if string(d.local[k]) != v {
				t.Fatalf("%s[%s] = %s, want %s", d.id, k, d.local[k], v)
			}
		}
	}
	if !a.records["b:x"].D || !b.records["b:x"].D {
		t.Fatal("deletion not propagated as a tombstone")
	}

	a.local["b:x"] = raw("X again")
	a.round(50, b)
	b.round(60, a)
	if string(b.local["b:x"]) != `"X again"` {
		t.Fatalf("re-adding after delete failed: %s", b.local)
	}
}

func TestUpdateKeepsUndeletable(t *testing.T) {
	r := Records{"h:old": {V: raw("v"), M: 5, By: "a"}, "b:gone": {V: raw("v"), M: 5, By: "a"}}
	r.Update(map[string]json.RawMessage{}, func(k string) bool { return k != "h:old" }, 3, "a")
	if r["h:old"].D {
		t.Fatal("undeletable record became a tombstone")
	}
	if !r["b:gone"].D || r["b:gone"].M != 6 {
		t.Fatalf("tombstone must be newer than the record it replaces: %+v", r["b:gone"])
	}
}

func TestMergeTieBreaks(t *testing.T) {
	r := Records{"k": {V: raw("a"), M: 7, By: "a"}}
	r.Merge(Records{"k": {V: raw("b"), M: 7, By: "b"}})
	if string(r["k"].V) != `"b"` {
		t.Fatal("equal timestamps must resolve the same way everywhere")
	}
	r.Merge(Records{"k": {V: raw("old"), M: 3, By: "z"}})
	if string(r["k"].V) != `"b"` {
		t.Fatal("older record won")
	}
}

func TestPruneAndLimit(t *testing.T) {
	now := time.UnixMilli(100 * 24 * 3600 * 1000)
	r := Records{
		"b:old": {M: 1, D: true},
		"b:new": {M: now.UnixMilli() - 1000, D: true},
		"h:1":   {V: json.RawMessage(`1`), M: 1},
		"h:2":   {V: json.RawMessage(`2`), M: 1},
		"h:3":   {V: json.RawMessage(`3`), M: 1},
		"b:x":   {V: raw("x"), M: 1},
	}
	r.Prune(now)
	if _, ok := r["b:old"]; ok {
		t.Fatal("old tombstone kept")
	}
	if _, ok := r["b:new"]; !ok {
		t.Fatal("recent tombstone dropped")
	}
	r.Limit("h:", 2, func(v json.RawMessage) int64 { n, _ := strconv.Atoi(string(v)); return int64(n) })
	if _, ok := r["h:1"]; ok || len(r.Live("h:")) != 2 {
		t.Fatalf("limit kept the wrong entries: %v", r)
	}
	if _, ok := r["b:x"]; !ok {
		t.Fatal("limit touched another prefix")
	}
}

func TestCreateUnlockWriteRead(t *testing.T) {
	dir := t.TempDir()
	if _, err := Unlock(dir, "x"); !errors.Is(err, ErrNotSetUp) {
		t.Fatalf("got %v", err)
	}
	key, err := Create(dir, "correct horse")
	if err != nil {
		t.Fatal(err)
	}
	if !Exists(dir) || !Exists(Folder(dir)) {
		t.Fatal("folder not recognised")
	}
	if _, err := Unlock(dir, "wrong horse"); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("got %v", err)
	}
	again, err := Unlock(dir, "correct horse")
	if err != nil || string(again) != string(key) {
		t.Fatal("unlock gave a different key")
	}
	if err := Write(dir, key, Payload{Device: "me", Records: Records{"b:a": {V: raw("A"), M: 1}}}); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, key, Payload{Device: "laptop", Name: "Laptop", Records: Records{"b:secret": {V: raw("S"), M: 1}}, Tabs: []Tab{{URL: "https://x/", Title: "X"}}}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(Folder(dir), "laptop"+ext))
	if json.Valid(b) || len(b) == 0 {
		t.Fatal("device file is not encrypted")
	}
	var r Reader
	got, err := r.Read(dir, key, "me")
	if err != nil || len(got) != 1 || got[0].Name != "Laptop" || len(got[0].Tabs) != 1 {
		t.Fatalf("read %+v %v", got, err)
	}
	got, err = r.Read(dir, key, "me")
	if err != nil || len(got) != 1 {
		t.Fatalf("cached read %+v %v", got, err)
	}
	other, _ := Create(t.TempDir(), "different")
	if _, err := new(Reader).Read(dir, other, "me"); err == nil {
		t.Fatal("read with the wrong key succeeded")
	}
}

func TestMergeRejectsFutureRecords(t *testing.T) {
	r := Records{"settings": {V: []byte(`1`), M: 10, By: "a"}}
	future := time.Now().Add(48 * time.Hour).UnixMilli()
	if r.Merge(Records{"settings": {V: []byte(`2`), M: future, By: "b"}, "b:x": {V: []byte(`3`), M: math.MaxInt64}}) {
		t.Fatal("merge accepted records from the future")
	}
	if string(r["settings"].V) != "1" {
		t.Fatalf("settings = %s", r["settings"].V)
	}
}
