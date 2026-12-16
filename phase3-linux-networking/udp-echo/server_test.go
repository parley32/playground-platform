package udpecho

import (
	"context"
	"errors"
	"net"
	"slices"
	"testing"
	"time"
)

func startServer(t *testing.T, ctx context.Context) (net.Conn, <-chan error) {
	t.Helper()
	packetConn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listenPacket failed, got: %v", err)
	}
	t.Cleanup(func() {
		if err := packetConn.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			t.Errorf("packetConn failed to close, got: %v", err)
		}
	})
	errCh := make(chan error, 1)
	go func() {
		errCh <- serve(ctx, packetConn)
	}()
	clientConn, err := net.Dial("udp", packetConn.LocalAddr().String())
	if err != nil {
		t.Fatalf("dial failed, got: %v", err)
	}
	t.Cleanup(func() {
		if err := clientConn.Close(); err != nil {
			t.Errorf("packetConn failed to close, got: %v", err)
		}
	})
	if err := clientConn.SetReadDeadline(time.Now().Add(1 * time.Second)); err != nil {
		t.Fatalf("setReadDeadline failed, got: %v", err)
	}
	return clientConn, errCh
}

func TestEcho(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	clientConn, errCh := startServer(t, ctx)

	_, err := clientConn.Write([]byte("Hello"))
	if err != nil {
		t.Fatalf("write failed, got: %v", err)
	}
	b := make([]byte, 4096)
	n, err := clientConn.Read(b)
	if err != nil {
		t.Fatalf("read failed, got: %v", err)
	}
	if !slices.Equal(b[:n], []byte("Hello")) {
		t.Fatalf("want %s, got: %s", []byte("Hello"), b[:n])
	}
	cancel()
	err = <-errCh
	if err != nil {
		t.Fatalf("serve failed, got: %v", err)
	}
}

func TestShutdown(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	_, errCh := startServer(t, ctx)

	cancel()
	err := <-errCh
	if err != nil {
		t.Fatalf("serve failed, got: %v", err)
	}
}
func TestBoundaries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	clientConn, errCh := startServer(t, ctx)

	_, err := clientConn.Write([]byte("packet 1"))
	if err != nil {
		t.Fatalf("write failed, got: %v", err)
	}
	_, err = clientConn.Write([]byte("packet 2"))
	if err != nil {
		t.Fatalf("write failed, got: %v", err)
	}
	b1 := make([]byte, 4096)
	b2 := make([]byte, 4096)
	n1, err := clientConn.Read(b1)
	if err != nil {
		t.Fatalf("read failed, got: %v", err)
	}
	n2, err := clientConn.Read(b2)
	if err != nil {
		t.Fatalf("read failed, got: %v", err)
	}
	if !slices.Equal(b1[:n1], []byte("packet 1")) {
		t.Fatalf("want %s, got: %s", []byte("packet 1 "), b1[:n1])
	}
	if !slices.Equal(b2[:n2], []byte("packet 2")) {
		t.Fatalf("want %s, got: %s", []byte("packet  2"), b2[:n2])
	}
	cancel()
	err = <-errCh
	if err != nil {
		t.Fatalf("serve failed, got: %v", err)
	}
}

func TestBufferOverflow(t *testing.T) {
	packetConn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listenPacket got err: %v", err)
	}
	t.Cleanup(func() {
		if err := packetConn.Close(); err != nil {
			t.Errorf("closing packetConn got err: %v", err)
		}
	})
	if err := packetConn.SetReadDeadline(time.Now().Add(1 * time.Second)); err != nil {
		t.Fatalf("setReadDeadline failed, got: %v", err)
	}
	clientConn, err := net.Dial("udp", packetConn.LocalAddr().String())
	if err != nil {
		t.Fatalf("dial got err: %v", err)
	}
	t.Cleanup(func() {
		if err := clientConn.Close(); err != nil {
			t.Errorf("closing clientConn got err: %v", err)
		}
	})
	if _, err = clientConn.Write([]byte("123456789")); err != nil {
		t.Fatalf("first write failed, got: %v", err)
	}
	if _, err = clientConn.Write([]byte("abcdefghi")); err != nil {
		t.Fatalf("second write failed, got: %v", err)
	}
	bufSize := 4
	p := make([]byte, bufSize)
	n, _, err := packetConn.ReadFrom(p)
	if err != nil {
		t.Fatalf("first read got err: %v", err)
	}
	if n != bufSize {
		t.Fatalf("number of bytes copied got: %d, wanted: %d", n, bufSize)
	}
	if !slices.Equal(p[:n], []byte("1234")) {
		t.Fatalf("wanted '1234', got: %s", p)
	}
	n, _, err = packetConn.ReadFrom(p)
	if err != nil {
		t.Fatalf("second read got err: %v", err)
	}
	if n != bufSize {
		t.Fatalf("number of bytes copied got: %d, wanted: %d", n, bufSize)
	}
	if !slices.Equal(p[:n], []byte("abcd")) {
		t.Fatalf("wanted 'abcd', got: %s", p)
	}
}
