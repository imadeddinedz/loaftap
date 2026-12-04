package cdp

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func acceptUpgrade(t *testing.T, conn net.Conn) {
	t.Helper()
	br := bufio.NewReader(conn)
	req, err := http.ReadRequest(br)
	if err != nil {
		return
	}
	key := req.Header.Get("Sec-WebSocket-Key")
	h := sha1.New()
	_, _ = h.Write([]byte(key + wsGUID))
	acc := base64.StdEncoding.EncodeToString(h.Sum(nil))
	_, _ = io.WriteString(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+acc+"\r\n\r\n")

	readClientFrame := func() (byte, []byte, error) {
		var hdr [2]byte
		if _, err := io.ReadFull(br, hdr[:]); err != nil {
			return 0, nil, err
		}
		op := hdr[0] & 0x0F
		masked := (hdr[1] & 0x80) != 0
		plen := int(hdr[1] & 0x7F)
		switch plen {
		case 126:
			var b [2]byte
			_, _ = io.ReadFull(br, b[:])
			plen = int(binary.BigEndian.Uint16(b[:]))
		case 127:
			var b [8]byte
			_, _ = io.ReadFull(br, b[:])
			plen = int(binary.BigEndian.Uint64(b[:]))
		}
		var mask [4]byte
		if masked {
			_, _ = io.ReadFull(br, mask[:])
		}
		p := make([]byte, plen)
		_, _ = io.ReadFull(br, p)
		if masked {
			for i := range p {
				p[i] ^= mask[i%4]
			}
		}
		return op, p, nil
	}

	writeServerFrame := func(fin bool, op byte, p []byte) error {
		b0 := op
		if fin {
			b0 |= 0x80
		}
		var out []byte
		switch {
		case len(p) < 126:
			out = []byte{b0, byte(len(p))}
		case len(p) <= 65535:
			out = make([]byte, 4)
			out[0], out[1] = b0, 126
			binary.BigEndian.PutUint16(out[2:4], uint16(len(p)))
		default:
			out = make([]byte, 10)
			out[0], out[1] = b0, 127
			binary.BigEndian.PutUint64(out[2:10], uint64(len(p)))
		}
		out = append(out, p...)
		_, err := conn.Write(out)
		return err
	}

	for {
		op, payload, err := readClientFrame()
		if err != nil || op == 0x8 {
			return
		}
		if op == 0xA { // pong
			continue
		}
		var reqObj rpcRequest
		if err := json.Unmarshal(payload, &reqObj); err != nil {
			continue
		}
		if reqObj.Method == "Test.PingEvent" {
			// Send server ping first to test ping/pong auto-reply, then fragmented event, then reply
			_ = writeServerFrame(true, 0x9, []byte("ping!"))
			evBytes, _ := json.Marshal(map[string]any{"method": "Page.loadEventFired", "params": map[string]any{"timestamp": 42.5}})
			mid := len(evBytes) / 2
			_ = writeServerFrame(false, 0x1, evBytes[:mid])
			_ = writeServerFrame(true, 0x0, evBytes[mid:])
		}
		largePad := strings.Repeat("x", 70000)
		respObj := map[string]any{
			"id":     reqObj.ID,
			"result": map[string]any{"echo": reqObj.Method, "padLen": len(largePad), "pad": largePad},
		}
		respBytes, _ := json.Marshal(respObj)
		_ = writeServerFrame(true, 0x1, respBytes)
	}
}

func TestCDPClientFragmentationPingAndRPC(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		acceptUpgrade(t, conn)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client, err := Dial(ctx, "ws://"+ln.Addr().String()+"/devtools/page/1")
	if err != nil {
		t.Fatalf("Dial failed: %v", err)
	}
	defer client.Close()

	evCh := make(chan float64, 1)
	client.On("Page.loadEventFired", func(_ string, raw json.RawMessage) {
		var p struct {
			Timestamp float64 `json:"timestamp"`
		}
		if json.Unmarshal(raw, &p) == nil {
			evCh <- p.Timestamp
		}
	})

	var res struct {
		Echo   string `json:"echo"`
		PadLen int    `json:"padLen"`
	}
	if err := client.Call(ctx, "", "Test.PingEvent", map[string]any{"ok": true}, &res); err != nil {
		t.Fatalf("Call failed: %v", err)
	}
	if res.Echo != "Test.PingEvent" || res.PadLen != 70000 {
		t.Fatalf("unexpected RPC response: %+v", res)
	}

	select {
	case ts := <-evCh:
		if ts != 42.5 {
			t.Fatalf("unexpected event timestamp %v", ts)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for fragmented event")
	}
}

func TestDiscoverPageTarget(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/json/list" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, `[{"id":"worker1","type":"service_worker"},{"id":"page1","type":"page","webSocketDebuggerUrl":"ws://127.0.0.1:9222/devtools/page/page1"}]`)
	}))
	defer srv.Close()

	id, wsURL, err := DiscoverPageTarget(context.Background(), srv.URL)
	if err != nil {
		t.Fatalf("DiscoverPageTarget failed: %v", err)
	}
	if id != "page1" || !strings.HasSuffix(wsURL, "/page1") {
		t.Fatalf("unexpected target: id=%s ws=%s", id, wsURL)
	}
}
