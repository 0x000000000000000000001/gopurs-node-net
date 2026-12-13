package server

// Uses gopurs_runtime for boxed options/address records, EventEmitter callbacks, and event-loop Retain/Release.
import (
	"errors"
	"gopurs/output/gopurs_runtime"
	"io"
	"net"
	"strconv"
	"sync"
)

type netServerState struct {
	mu             sync.Mutex
	listener       net.Listener
	listening      bool
	closed         bool
	retained       bool
	maxConnections int64
	activeConns    int64
}

func netServerIPFamily(ip net.IP) string {
	if ip != nil && ip.To4() == nil {
		return "IPv6"
	}
	return "IPv4"
}

func netServerGetState(server any) *netServerState {
	s := gopurs_runtime.Unbox[*EventEmitter](server)
	if st, ok := s.Any.(*netServerState); ok {
		return st
	}
	return nil
}

func NewServerImpl() any {
	s := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
	s.Any = &netServerState{}
	return s
}

func NewServerOptionsImpl(_ any) any {
	return NewServerImpl()
}

func ListenImpl(server any, opts any) {
	s := gopurs_runtime.Unbox[*EventEmitter](server)
	st, ok := s.Any.(*netServerState)
	if !ok {
		st = &netServerState{}
		s.Any = st
	}

	options := gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value))
	network := "tcp"
	var address string
	if pathVal, hasPath := options["path"]; hasPath {
		network = "unix"
		address = gopurs_runtime.Unbox[string](pathVal)
	} else {
		var port int64
		if portVal, hasPort := options["port"]; hasPort {
			port = gopurs_runtime.Unbox[int64](portVal)
		}
		host := "localhost"
		if hostVal, hasHost := options["host"]; hasHost {
			host = gopurs_runtime.Unbox[string](hostVal)
		}
		address = net.JoinHostPort(host, strconv.FormatInt(port, 10))
	}

	st.mu.Lock()
	st.closed = false
	if !st.retained {
		st.retained = true
		gopurs_runtime.Retain()
	}
	st.mu.Unlock()

	go func() {
		defer func() {
			st.mu.Lock()
			release := st.retained
			st.retained = false
			st.listening = false
			st.listener = nil
			st.mu.Unlock()
			if release {
				gopurs_runtime.Release()
			}
		}()

		listener, err := net.Listen(network, address)
		if err != nil {
			s.Emit("error", gopurs_runtime.Box(err))
			return
		}

		st.mu.Lock()
		if st.closed {
			st.mu.Unlock()
			_ = listener.Close()
			s.Emit("close")
			return
		}
		st.listener = listener
		st.listening = true
		st.mu.Unlock()

		s.Emit("listening")

		for {
			conn, err := listener.Accept()
			if err != nil {
				st.mu.Lock()
				st.listening = false
				st.listener = nil
				st.mu.Unlock()
				s.Emit("close")
				break
			}

			socketObj := Node_EventEmitter_NewImpl(nil).(*EventEmitter)
			socketObj.Any = conn

			s.Emit("connection", gopurs_runtime.Box(socketObj))

			// HTTP/HTTPS servers clear socketObj.Any in their connection listener
			// to take ownership of the underlying net.Conn.
			if socketObj.Any == nil {
				continue
			}

			st.mu.Lock()
			st.activeConns++
			st.mu.Unlock()

			go func(c net.Conn, sock *EventEmitter) {
				defer func() {
					st.mu.Lock()
					st.activeConns--
					st.mu.Unlock()
				}()
				buf := make([]byte, 8192)
				for {
					n, err := c.Read(buf)
					if n > 0 {
						data := make([]byte, n)
						copy(data, buf[:n])
						sock.Emit("data", gopurs_runtime.Box(data))
					}
					if err != nil {
						if err != io.EOF && !errors.Is(err, net.ErrClosed) {
							sock.Emit("error", gopurs_runtime.Box(err))
							sock.Emit("close", gopurs_runtime.Box(true))
						} else {
							sock.Emit("end")
							sock.Emit("close", gopurs_runtime.Box(false))
						}
						break
					}
				}
			}(conn, socketObj)
		}
	}()
}

func CloseImpl(server any) {
	st := netServerGetState(server)
	if st == nil {
		return
	}
	st.mu.Lock()
	st.closed = true
	st.listening = false
	listener := st.listener
	st.listener = nil
	st.mu.Unlock()
	if listener != nil {
		_ = listener.Close()
	}
}

func AddressTcpImpl(server any) any {
	st := netServerGetState(server)
	if st == nil {
		return nil
	}
	st.mu.Lock()
	listener := st.listener
	st.mu.Unlock()
	if listener == nil {
		return nil
	}
	if addr, ok := listener.Addr().(*net.TCPAddr); ok {
		return gopurs_runtime.Record(map[string]gopurs_runtime.Value{
			"port":    gopurs_runtime.Int(int64(addr.Port)),
			"family":  gopurs_runtime.Str(netServerIPFamily(addr.IP)),
			"address": gopurs_runtime.Str(addr.IP.String()),
		})
	}
	return nil
}

func AddressIpcImpl(server any) any {
	st := netServerGetState(server)
	if st == nil {
		return nil
	}
	st.mu.Lock()
	listener := st.listener
	st.mu.Unlock()
	if listener == nil {
		return nil
	}
	if addr, ok := listener.Addr().(*net.UnixAddr); ok {
		return addr.Name
	}
	return nil
}

func GetConnectionsImpl(server any, cb any) {
	var count int64
	if st := netServerGetState(server); st != nil {
		st.mu.Lock()
		count = st.activeConns
		st.mu.Unlock()
	}
	gopurs_runtime.UncurriedApp2(cb.(gopurs_runtime.Value), gopurs_runtime.Box[any](nil), gopurs_runtime.Int(count))
}

func ListeningImpl(server any) bool {
	st := netServerGetState(server)
	if st == nil {
		return false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.listening
}

func MaxConnectionsImpl(server any) int64 {
	st := netServerGetState(server)
	if st == nil {
		return 0
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.maxConnections
}

func RefImpl(server any) {
	st := netServerGetState(server)
	if st == nil {
		return
	}
	st.mu.Lock()
	retain := st.listening && !st.retained
	if retain {
		st.retained = true
	}
	st.mu.Unlock()
	if retain {
		gopurs_runtime.Retain()
	}
}

func UnrefImpl(server any) {
	st := netServerGetState(server)
	if st == nil {
		return
	}
	st.mu.Lock()
	release := st.retained
	st.retained = false
	st.mu.Unlock()
	if release {
		gopurs_runtime.Release()
	}
}
