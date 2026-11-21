package greyvarserver

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestPublicURLOverride(t *testing.T) {
	t.Setenv("GREYVAR_PUBLIC_URL", " https://greyvar.example:9000 ")
	if got := publicURL(); got != "https://greyvar.example:9000/" {
		t.Fatalf("override: got %q", got)
	}
}

func TestPublicURLDefaultsToThisMachine(t *testing.T) {
	t.Setenv("GREYVAR_PUBLIC_URL", "")
	u, err := url.Parse(publicURL())
	if err != nil || u.Scheme != "https" || u.Port() != "8443" || u.Path != "/" {
		t.Fatalf("want https://<public ip>:8443/, got %v (%v)", u, err)
	}
	if ip := net.ParseIP(u.Hostname()); u.Hostname() != "localhost" && (ip == nil || ip.IsLoopback()) {
		t.Fatalf("host should be this machine's public address, got %q", u.Hostname())
	}
}

func TestJoinEndpoints(t *testing.T) {
	t.Setenv("GREYVAR_PUBLIC_URL", "https://10.0.0.5:8443/")

	rec := httptest.NewRecorder()
	handleJoinURL(rec, httptest.NewRequest("GET", "/api/join-url", nil))
	var body struct{ URL string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body.URL != "https://10.0.0.5:8443/" {
		t.Fatalf("join-url: %q (%v)", rec.Body.String(), err)
	}

	rec = httptest.NewRecorder()
	handleJoinQR(rec, httptest.NewRequest("GET", "/api/join-qr", nil))
	if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("join-qr content type %q", ct)
	}
	img, err := png.Decode(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("join-qr is not a PNG: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != b.Dy() || b.Dx() < 200 {
		t.Fatalf("want a square code of a readable size, got %v", b)
	}
	dark := func(x, y int) bool { r, _, _, _ := img.At(x, y).RGBA(); return r < 0x8000 }
	// A quiet zone (white border) of at least 2 modules, then the top-left
	// finder pattern's dark corner.
	q := 2 * joinQRScale
	for i := 0; i < q; i++ {
		if dark(i, i) || dark(b.Dx()-1-i, i) {
			t.Fatalf("no quiet zone around the code at %d", i)
		}
	}
	first := -1
	for i := 0; i < b.Dx()/2 && first < 0; i++ {
		if dark(i, i) {
			first = i
		}
	}
	if first < q || first%joinQRScale != 0 || !dark(first+joinQRScale*6, first) {
		t.Fatalf("finder pattern not where expected (first dark at %d)", first)
	}
	if strings.Contains(rec.Header().Get("Cache-Control"), "no-store") == false {
		t.Fatal("the code follows the server's address: not cached")
	}
}
