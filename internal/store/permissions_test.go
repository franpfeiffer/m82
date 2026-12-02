package store

import "testing"

func TestPermissions(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	p := s.Permissions()
	if _, known := p.Decide("https://a.com", []string{"camera"}); known {
		t.Fatal("unknown site should not be decided")
	}
	if err := p.Set("https://a.com", []string{"camera", "microphone"}, true); err != nil {
		t.Fatal(err)
	}
	if allow, known := p.Decide("https://a.com", []string{"camera", "microphone"}); !allow || !known {
		t.Fatalf("got allow=%v known=%v", allow, known)
	}
	if _, known := p.Decide("https://a.com", []string{"camera", "location"}); known {
		t.Fatal("partially known request should ask")
	}
	_ = p.Set("https://a.com", []string{"location"}, false)
	if allow, known := p.Decide("https://a.com", []string{"camera", "location"}); allow || !known {
		t.Fatalf("a denied kind should deny the request, got allow=%v known=%v", allow, known)
	}
	if allow, _ := s.Permissions().Decide("https://a.com", []string{"camera"}); !allow {
		t.Fatal("decisions should persist")
	}
	_ = p.Reset("https://a.com")
	if _, known := s.Permissions().Decide("https://a.com", []string{"camera"}); known {
		t.Fatal("reset should forget the site")
	}
}
