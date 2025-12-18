package util

// Transport 传输接口 - 这就是核心！
type Transport interface {
	WriteMessage(msg []byte) error
	ReadN(n int) ([]byte, error)
	ReadFull(buf []byte) error
	Close() error
	PeekN(n int) ([]byte, error)
	Unread(b []byte) error
}
