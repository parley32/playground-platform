package udpecho

import (
	"context"
	"errors"
	"net"
)

func serve(ctx context.Context, conn net.PacketConn) error {
	stop := context.AfterFunc(ctx, func() {
		conn.Close()
	})
	defer stop()

	p := make([]byte, 4096)
	for {
		n, addr, err := conn.ReadFrom(p)
		if errors.Is(err, net.ErrClosed) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = conn.WriteTo(p[:n], addr)
		if err != nil {
			return err
		}
	}
}
