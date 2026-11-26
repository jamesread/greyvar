package greyvarserver

// Wire format measurements for a real frame (bead greyvar-lxm): run with
//
//	go test -run TestWireSizes -v .
//
// and GREYVAR_WIRE_FIXTURES=<dir> to write the frames for the client's
// decode test (webclient/js/wire.test.js).

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
	"google.golang.org/protobuf/proto"
)

func deflated(t *testing.T, data []byte, level int) int {
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, level)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write(data)
	_ = w.Close()
	return b.Len()
}

// timed runs fn n times and returns the mean.
func timed(n int, fn func()) time.Duration {
	start := time.Now()
	for i := 0; i < n; i++ {
		fn()
	}
	return time.Since(start) / time.Duration(n)
}

func TestWireSizes(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	s.cameraMode = cameraContinuousPan
	rp := explorer(t, s, "p-wire")
	join := &pb.ServerUpdate{Grid: generateGridUpdate(s, rp)}
	drainEndless(t, s)
	walkOff(t, s, rp, 1, 0)
	seam := rp.currentFrame

	dir := os.Getenv("GREYVAR_WIRE_FIXTURES")
	for _, f := range []struct {
		name  string
		frame *pb.ServerUpdate
	}{{"join", join}, {"seam", seam}} {
		js, err := json.Marshal(f.frame)
		if err != nil {
			t.Fatal(err)
		}
		bin, err := proto.Marshal(f.frame)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s frame: json %d B (deflate fast %d, default %d) | protobuf %d B (deflate fast %d, default %d)",
			f.name, len(js), deflated(t, js, flate.BestSpeed), deflated(t, js, flate.DefaultCompression),
			len(bin), deflated(t, bin, flate.BestSpeed), deflated(t, bin, flate.DefaultCompression))
		t.Logf("%s encode: json %v, protobuf %v, json+deflate %v, protobuf+deflate %v", f.name,
			timed(20, func() { _, _ = json.Marshal(f.frame) }),
			timed(20, func() { _, _ = proto.Marshal(f.frame) }),
			timed(20, func() { b, _ := json.Marshal(f.frame); deflated(t, b, flate.BestSpeed) }),
			timed(20, func() { b, _ := proto.Marshal(f.frame); deflated(t, b, flate.BestSpeed) }))
		if dir != "" {
			_ = os.WriteFile(filepath.Join(dir, f.name+".json"), js, 0o644)
			_ = os.WriteFile(filepath.Join(dir, f.name+".pb"), bin, 0o644)
		}
	}
}

// A seam crossing's frame as it goes over a real compressed websocket (the
// mode the server offers, wsCompression): what a browser downloads.
func TestSeamFrameOnTheWire(t *testing.T) {
	s := exampleModeServer(t, "exploration")
	s.cameraMode = cameraContinuousPan
	rp := explorer(t, s, "p-wire2")
	drainEndless(t, s)
	walkOff(t, s, rp, 1, 0)
	seam := rp.currentFrame
	raw, _ := json.Marshal(seam)

	conn, client, read := wsPairWith(t, wsCompression())
	sender := &RemotePlayer{Username: "wire", Connection: conn}
	before := atomic.LoadInt64(read)
	s.sendServerFrame(seam, sender)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, data, err := client.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(bytes.TrimSpace(data), raw) {
		t.Fatal("the frame arrives intact")
	}
	wire := atomic.LoadInt64(read) - before
	t.Logf("seam frame: %d B of JSON, %d B on the wire (%.1fx)", len(raw), wire, float64(len(raw))/float64(wire))
	if wire > int64(len(raw))/5 {
		t.Fatalf("compression should cut the frame at least 5x: %d B for %d B", wire, len(raw))
	}
}
