package syncer

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func fakeServer(t *testing.T) string {
	var mu sync.Mutex
	auth := map[string]string{}
	blobs := map[string]map[string][]byte{}
	updated := map[string]int64{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/v1/"), "/")
		space, token := parts[0], strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if a, ok := auth[space]; ok && a != token {
			http.Error(w, "wrong passphrase", http.StatusForbidden)
			return
		}
		switch {
		case r.Method == http.MethodGet && len(parts) == 1:
			var out []string
			for d := range blobs[space] {
				out = append(out, `{"d":"`+d+`","u":`+strconv.FormatInt(updated[space+d], 10)+`}`)
			}
			io.WriteString(w, "["+strings.Join(out, ",")+"]")
		case r.Method == http.MethodGet:
			w.Write(blobs[space][parts[1]])
		case r.Method == http.MethodPut:
			b, _ := io.ReadAll(r.Body)
			auth[space] = token
			if blobs[space] == nil {
				blobs[space] = map[string][]byte{}
			}
			blobs[space][parts[1]] = b
			updated[space+parts[1]]++
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestServerAddress(t *testing.T) {
	for in, want := range map[string]string{
		"sync.example.com":           "https://sync.example.com",
		" https://sync.example.com/": "https://sync.example.com",
		"http://127.0.0.1:8787":             "http://127.0.0.1:8787",
	} {
		if got, err := Server(in); err != nil || got != want {
			t.Fatalf("%q: got %q %v", in, got, err)
		}
	}
	if _, err := Server("http://example.com"); err == nil {
		t.Fatal("plain http to a remote host was accepted")
	}
}

func TestRemoteRoundTrip(t *testing.T) {
	server := os.Getenv("M82_SYNC_TEST_URL")
	if server == "" {
		server = fakeServer(t)
	}
	pass := "correct horse " + time.Now().String()
	if _, err := Unlock(server, pass); !errors.Is(err, ErrWrongPassphrase) {
		t.Fatalf("empty space unlocked: %v", err)
	}
	key, err := Create(server, pass)
	if err != nil {
		t.Fatal(err)
	}
	a := Payload{Device: "aa", Name: "A", Updated: 1, Records: Records{"b:x": {V: raw("X"), M: 1}}}
	if err := Write(server, key, a); err != nil {
		t.Fatal(err)
	}
	again, err := Unlock(server, pass)
	if err != nil || string(again) != string(key) {
		t.Fatalf("unlock: %v", err)
	}
	if err := Write(server, key, Payload{Device: "bb", Name: "B", Records: Records{}}); err != nil {
		t.Fatal(err)
	}
	var r Reader
	got, err := r.Read(server, key, "bb")
	if err != nil || len(got) != 1 || got[0].Name != "A" || string(got[0].Records["b:x"].V) != `"X"` {
		t.Fatalf("read: %v %+v", err, got)
	}
	got, err = r.Read(server, key, "bb")
	if err != nil || len(got) != 1 {
		t.Fatalf("cached read: %v %+v", err, got)
	}
	a.Name = "A2"
	if err := Write(server, key, a); err != nil {
		t.Fatal(err)
	}
	got, err = r.Read(server, key, "bb")
	if err != nil || len(got) != 1 || got[0].Name != "A2" {
		t.Fatalf("updated read: %v %+v", err, got)
	}
	req, _ := http.NewRequest(http.MethodPut, server+remoteAPI+tag(key, "space")+"/aa", strings.NewReader("x"))
	req.Header.Set("Authorization", "Bearer "+strings.Repeat("0", 64))
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusForbidden {
		t.Fatalf("wrong token wrote into a space: %v %v", err, res)
	}
	res.Body.Close()
}
