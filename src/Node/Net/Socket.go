package socket

// Uses gopurs_runtime for boxed connect options, address records, EventEmitter callbacks, and event-loop Retain/Release.
import (
	"errors"
	"gopurs/output/gopurs_runtime"
	"io"
	"net"
	"strconv"
	"time"
)

func netSocketConn(socket any) net.Conn {
	s := gopurs_runtime.Unbox[*EventEmitter](socket)
	if conn, ok := s.Any.(net.Conn); ok {
		return conn
	}
	return nil
}

func netSocketIPFamily(ip net.IP) string {
	if ip != nil && ip.To4() == nil {
		return "IPv6"
	}
	return "IPv4"
}

func netSocketDial(s *EventEmitter, network string, address string) {
	gopurs_runtime.Retain()
	go func() {
		defer gopurs_runtime.Release()

		conn, err := net.Dial(network, address)
		if err != nil {
			s.Emit("error", gopurs_runtime.Box(err))
			s.Emit("close", gopurs_runtime.Box(true))
			return
		}

		// Store net.Conn so Node.Stream can use it as io.Writer / io.Closer.
		s.Any = conn

		s.Emit("connect")
		s.Emit("ready")

		buf := make([]byte, 8192)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				data := make([]byte, n)
				copy(data, buf[:n])
				s.Emit("data", gopurs_runtime.Box(data))
			}
			if err != nil {
				if err != io.EOF && !errors.Is(err, net.ErrClosed) {
					s.Emit("error", gopurs_runtime.Box(err))
					s.Emit("close", gopurs_runtime.Box(true))
				} else {
					s.Emit("end")
					s.Emit("close", gopurs_runtime.Box(false))
				}
				break
			}
		}
	}()
}

func NewImpl(_ any) any {
	return Node_EventEmitter_NewImpl(nil).(*EventEmitter)
}

func ConnectTcpImpl(socket any, opts any) any {
	s := gopurs_runtime.Unbox[*EventEmitter](socket)
	options := gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value))

	var port int64
	if portVal, hasPort := options["port"]; hasPort {
		port = gopurs_runtime.Unbox[int64](portVal)
	}
	host := "localhost"
	if hostVal, hasHost := options["host"]; hasHost {
		host = gopurs_runtime.Unbox[string](hostVal)
	}
	address := net.JoinHostPort(host, strconv.FormatInt(port, 10))
	netSocketDial(s, "tcp", address)
	return socket
}

func ConnectIpcImpl(socket any, path string) any {
	s := gopurs_runtime.Unbox[*EventEmitter](socket)
	netSocketDial(s, "unix", path)
	return socket
}

func CreateConnectionImpl(opts any) any {
	s := NewImpl(opts)
	options := gopurs_runtime.RecordToMap(opts.(gopurs_runtime.Value))
	if pathVal, hasPath := options["path"]; hasPath {
		return ConnectIpcImpl(s, gopurs_runtime.Unbox[string](pathVal))
	}
	return ConnectTcpImpl(s, opts)
}

func AddressImpl(socket any) gopurs_runtime.Value {
	var port int64
	family := "IPv4"
	address := ""
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.LocalAddr().(*net.TCPAddr); ok {
			port = int64(addr.Port)
			family = netSocketIPFamily(addr.IP)
			address = addr.IP.String()
		}
	}
	return gopurs_runtime.Record(map[string]gopurs_runtime.Value{
		"port":    gopurs_runtime.Int(port),
		"family":  gopurs_runtime.Str(family),
		"address": gopurs_runtime.Str(address),
	})
}

func BytesReadImpl(_ any) int64    { return 0 }
func BytesWrittenImpl(_ any) int64 { return 0 }
func ConnectingImpl(_ any) bool    { return false }

func DestroySoonImpl(socket any) {
	if conn := netSocketConn(socket); conn != nil {
		_ = conn.Close()
	}
}

func LocalAddressImpl(socket any) string {
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.LocalAddr().(*net.TCPAddr); ok {
			return addr.IP.String()
		}
	}
	return ""
}

func LocalPortImpl(socket any) int64 {
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.LocalAddr().(*net.TCPAddr); ok {
			return int64(addr.Port)
		}
	}
	return 0
}

func LocalFamilyImpl(socket any) string {
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.LocalAddr().(*net.TCPAddr); ok {
			return netSocketIPFamily(addr.IP)
		}
	}
	return "IPv4"
}

func PendingImpl(socket any) bool {
	return netSocketConn(socket) == nil
}

func RefImpl(_ any) {}

func RemoteAddressImpl(socket any) string {
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
			return addr.IP.String()
		}
	}
	return ""
}

func RemotePortImpl(socket any) int64 {
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
			return int64(addr.Port)
		}
	}
	return 0
}

func RemoteFamilyImpl(socket any) string {
	if conn := netSocketConn(socket); conn != nil {
		if addr, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
			return netSocketIPFamily(addr.IP)
		}
	}
	return "IPv4"
}

func ResetAndDestroyImpl(socket any) {
	if conn := netSocketConn(socket); conn != nil {
		if tcpConn, ok := conn.(*net.TCPConn); ok {
			_ = tcpConn.SetLinger(0)
		}
		_ = conn.Close()
	}
}

func SetKeepAliveImpl(socket any) {
	SetKeepAliveBooleanImpl(socket, true)
}

func SetKeepAliveBooleanImpl(socket any, enable bool) {
	if conn := netSocketConn(socket); conn != nil {
		if tcpConn, ok := conn.(*net.TCPConn); ok {
			_ = tcpConn.SetKeepAlive(enable)
		}
	}
}

func SetKeepAliveInitialDelayImpl(socket any, delay int64) {
	SetKeepAliveAllImpl(socket, true, delay)
}

func SetKeepAliveAllImpl(socket any, enable bool, delay int64) {
	if conn := netSocketConn(socket); conn != nil {
		if tcpConn, ok := conn.(*net.TCPConn); ok {
			_ = tcpConn.SetKeepAlive(enable)
			if enable && delay > 0 {
				_ = tcpConn.SetKeepAlivePeriod(time.Duration(delay) * time.Millisecond)
			}
		}
	}
}

func SetNoDelayImpl(socket any) {
	SetNoDelayBooleanImpl(socket, true)
}

func SetNoDelayBooleanImpl(socket any, noDelay bool) {
	if conn := netSocketConn(socket); conn != nil {
		if tcpConn, ok := conn.(*net.TCPConn); ok {
			_ = tcpConn.SetNoDelay(noDelay)
		}
	}
}

func SetTimeoutImpl(socket any, msecs float64) {
	if conn := netSocketConn(socket); conn != nil {
		if msecs > 0 {
			_ = conn.SetDeadline(time.Now().Add(time.Duration(msecs * float64(time.Millisecond))))
		} else {
			_ = conn.SetDeadline(time.Time{})
		}
	}
}

func TimeoutImpl(_ any) any { return nil }
func UnrefImpl(_ any)       {}

func ReadyStateImpl(socket any) string {
	if netSocketConn(socket) == nil {
		return "opening"
	}
	return "open"
}
