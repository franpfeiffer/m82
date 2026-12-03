package importer

import (
	"strings"
	"testing"
)

func TestChromiumBookmarks(t *testing.T) {
	data := `{"roots":{"bookmark_bar":{"type":"folder","children":[
		{"type":"url","name":"Go","url":"https://go.dev/"},
		{"type":"folder","name":"dev","children":[{"type":"url","name":"MDN","url":"https://developer.mozilla.org/"}]},
		{"type":"url","name":"js","url":"javascript:alert(1)"}]},
		"other":{"type":"folder","children":[{"type":"url","name":"News","url":"https://news.ycombinator.com/"}]}}}`
	got, err := ParseChromiumBookmarks([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[1].Title != "MDN" || got[2].URL != "https://news.ycombinator.com/" {
		t.Fatalf("got %+v", got)
	}
}

func TestSafariBookmarks(t *testing.T) {
	data := `{"Children":[
		{"Title":"BookmarksBar","WebBookmarkType":"WebBookmarkTypeList","Children":[
			{"WebBookmarkType":"WebBookmarkTypeLeaf","URLString":"https://apple.com/","URIDictionary":{"title":"Apple"}}]},
		{"Title":"com.apple.ReadingList","WebBookmarkType":"WebBookmarkTypeList","Children":[
			{"WebBookmarkType":"WebBookmarkTypeLeaf","URLString":"https://later.example/","URIDictionary":{"title":"Later"}}]}]}`
	got, err := ParseSafariBookmarks([]byte(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Title != "Apple" {
		t.Fatalf("got %+v", got)
	}
}

func TestHistoryRows(t *testing.T) {
	rows := `[{"url":"https://go.dev/","title":"Go","count":4,"last":13380000000000000},{"url":"chrome://settings","title":"","count":1,"last":0}]`
	got, err := ParseHistoryRows([]byte(rows), -11644473600, 1_000_000)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Count != 4 || got[0].Last != 13380000000-11644473600 {
		t.Fatalf("got %+v", got)
	}
}

func TestPasswords(t *testing.T) {
	csv := "\ufeffname,url,username,password,note\n" +
		"site,https://example.com/login,ana,s3cret,\n" +
		"app,android://abc@com.app,bo,pw,\n" +
		"empty,https://x.example/,cy,,\n"
	got, err := ParsePasswords(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Username != "ana" || got[0].URL != "https://example.com/login" {
		t.Fatalf("got %+v", got)
	}
	if _, err := ParsePasswords(strings.NewReader("a,b\n1,2\n")); err == nil {
		t.Fatal("expected error for unrelated CSV")
	}
}
