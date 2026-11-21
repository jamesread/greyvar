package greyvarserver

// Joining by QR code: the pause menu's "Join QR code" shows a code another
// device scans to open the game. The server makes it, so every client shows
// the same address, the one this server is reachable at:
//
//	GET /api/join-url  {"url": "https://192.168.1.20:8443/"}
//	GET /api/join-qr   that URL as a QR code (PNG)
//
// The URL is $GREYVAR_PUBLIC_URL when set (e.g. a hostname, a port
// forwarded through a router, or the vite dev server's address). Otherwise
// it is https on this server's port at the address of its public network
// interface: the one its default route goes out of (finding it sends no
// packets), or failing that the first non-loopback IPv4 address of an
// interface that is up.

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"

	log "github.com/sirupsen/logrus"
	"rsc.io/qr"
)

// listenAddr is where the game server listens (https, IPv4 only: server.go);
// GREYVAR_LISTEN overrides it (e.g. a second server on :8444 for testing).
var listenAddr = func() string {
	if v := os.Getenv("GREYVAR_LISTEN"); v != "" {
		return v
	}
	return "0.0.0.0:8443"
}()

// joinQRScale: image pixels per QR module (a ~300 px PNG for a short URL).
const joinQRScale = 8

// publicURL is the address other devices join at.
func publicURL() string {
	if u := strings.TrimSpace(os.Getenv("GREYVAR_PUBLIC_URL")); u != "" {
		if !strings.HasSuffix(u, "/") {
			u += "/"
		}
		return u
	}
	_, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		port = "8443"
	}
	host := publicIP()
	if host == "" {
		host = "localhost"
	}
	return "https://" + net.JoinHostPort(host, port) + "/"
}

// publicIP is the address of the interface other devices can reach.
func publicIP() string {
	// "Connecting" a UDP socket only picks the route; nothing is sent.
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil {
		defer c.Close()
		if a, ok := c.LocalAddr().(*net.UDPAddr); ok && !a.IP.IsLoopback() && !a.IP.IsUnspecified() {
			return a.IP.String()
		}
	}
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil && !ipn.IP.IsLoopback() && !ipn.IP.IsLinkLocalUnicast() {
				return ipn.IP.String()
			}
		}
	}
	return ""
}

// joinQR is url as a QR code PNG.
func joinQR(url string) ([]byte, error) {
	code, err := qr.Encode(url, qr.M)
	if err != nil {
		return nil, fmt.Errorf("encode %q: %w", url, err)
	}
	code.Scale = joinQRScale
	return code.PNG(), nil
}

func handleJoinURL(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(map[string]string{"url": publicURL()})
}

func handleJoinQR(w http.ResponseWriter, r *http.Request) {
	png, err := joinQR(publicURL())
	if err != nil {
		log.Warnf("join QR: %v", err)
		http.Error(w, "cannot make the join code", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}
