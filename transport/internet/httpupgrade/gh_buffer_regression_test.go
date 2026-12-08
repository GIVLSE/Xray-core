package httpupgrade

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

type bufferedTestConn struct {
	net.Conn
	reader *bytes.Reader
}

func (c *bufferedTestConn) Read(p []byte) (int, error) { return c.reader.Read(p) }

func TestGHUpgradeBufferedResponse(t *testing.T) {
	header := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n\r\n"
	for _, size := range []int{1, 4, 4096} {
		payload := bytes.Repeat([]byte("data"), 2000)
		raw := &bufferedTestConn{reader: bytes.NewReader(append([]byte(header), payload...))}
		c := &ConnRF{Conn: raw, Req: &http.Request{Method: http.MethodGet}, First: true}
		if n, err := c.Read(nil); n != 0 || err != nil {
			t.Fatalf("zero-length handshake = %d, %v", n, err)
		}
		var got bytes.Buffer
		buf := make([]byte, size)
		for {
			n, err := c.Read(buf)
			got.Write(buf[:n])
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			if n == 0 {
				t.Fatal("unexpected zero-byte read")
			}
		}
		if !bytes.Equal(got.Bytes(), payload) {
			t.Fatalf("buffer size %d: got %d of %d bytes", size, got.Len(), len(payload))
		}
	}
}

func TestGHUpgradeServerBufferedData(t *testing.T) {
	raw := &bufferedTestConn{reader: bytes.NewReader([]byte("network"))}
	c := &connection{Conn: raw, remainData: []byte("buffered-")}
	if n, err := c.Read(nil); n != 0 || err != nil {
		t.Fatalf("zero-length read = %d, %v", n, err)
	}
	var got bytes.Buffer
	buf := make([]byte, 2)
	for {
		n, err := c.Read(buf)
		got.Write(buf[:n])
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			t.Fatal("unexpected zero-byte read")
		}
	}
	if got.String() != "buffered-network" {
		t.Fatalf("got %q", got.String())
	}
}

func TestGHUpgradePassThrough(t *testing.T) {
	a, b := net.Pipe()
	defer a.Close()
	defer b.Close()
	if err := a.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = b.Write([]byte("live")) }()
	c := &connection{Conn: a, remainData: []byte("early-")}
	got := make([]byte, 10)
	if _, err := io.ReadFull(c, got); err != nil {
		t.Fatal(err)
	}
	if string(got) != "early-live" {
		t.Fatalf("got %q", got)
	}
}
