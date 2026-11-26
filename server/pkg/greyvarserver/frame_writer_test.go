package greyvarserver

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	pb "github.com/jamesread/greyvar/server/gen/greyvarprotocol"
)

// wsPair is a server-side connection and the client dialled to it.
func wsPair(t *testing.T) (*websocket.Conn, *websocket.Conn) {
	t.Helper()
	server, client, _ := wsPairWith(t, websocket.CompressionDisabled)
	return server, client
}

// countingConn counts the bytes read off the network.
type countingConn struct {
	net.Conn
	read *int64
}

func (c countingConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	atomic.AddInt64(c.read, int64(n))
	return n, err
}

// wsPairWith is wsPair with compression offered by both ends (as a browser
// does), and a count of the bytes the client has read off the wire.
func wsPairWith(t *testing.T, mode websocket.CompressionMode) (*websocket.Conn, *websocket.Conn, *int64) {
	t.Helper()
	got := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: mode})
		if err != nil {
			t.Error(err)
			return
		}
		got <- c
		<-r.Context().Done()
	}))
	t.Cleanup(srv.Close)
	var read int64
	dialer := &net.Dialer{}
	httpClient := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := dialer.DialContext(ctx, network, addr)
		if err != nil {
			return nil, err
		}
		return countingConn{Conn: c, read: &read}, nil
	}}}
	client, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http"),
		&websocket.DialOptions{CompressionMode: mode, HTTPClient: httpClient})
	if err != nil {
		t.Fatal(err)
	}
	client.SetReadLimit(-1)
	t.Cleanup(func() { client.CloseNow() })
	return <-got, client, &read
}

func frameWith(text string) *pb.ServerUpdate {
	return &pb.ServerUpdate{ConsoleMessage: &pb.ConsoleMessage{Text: text}}
}

func TestFramesArriveInOrder(t *testing.T) {
	conn, client := wsPair(t)
	s := &serverInterface{}
	rp := &RemotePlayer{Username: "reader", Connection: conn}
	for i := 0; i < 5; i++ {
		s.sendServerFrame(frameWith(strings.Repeat("x", i)), rp)
	}
	for i := 0; i < 5; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_, data, err := client.Read(ctx)
		cancel()
		if err != nil {
			t.Fatal(err)
		}
		var f pb.ServerUpdate
		if err := json.Unmarshal(data, &f); err != nil || len(f.ConsoleMessage.GetText()) != i {
			t.Fatalf("frame %d: %s (%v)", i, data, err)
		}
	}
}

// A client that stops reading never holds up the frame loop: sending stays
// instant, and once it is writeQueue frames behind it is disconnected.
func TestStalledClientDoesNotStallFrames(t *testing.T) {
	conn, _ := wsPair(t) // the client never reads
	s := &serverInterface{}
	rp := &RemotePlayer{Username: "stalled", Connection: conn}
	big := frameWith(strings.Repeat("y", 256<<10))
	start := time.Now()
	for i := 0; i < 4*writeQueue && !rp.writeFailed; i++ {
		s.sendServerFrame(big, rp)
	}
	if took := time.Since(start); took > time.Second {
		t.Fatalf("sending to a stalled client took %v", took)
	}
	if !rp.writeFailed {
		t.Fatal("a client that falls behind is disconnected")
	}
}
