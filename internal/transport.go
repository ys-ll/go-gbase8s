package internal

// Transport 传输接口 - 这就是核心！
type Transport interface {
	WriteMessage(msg []byte) error
	ReadN(n uint16) ([]byte, error)
	ReadFull(buf []byte) error
	Close() error
	PeekN(n uint16) ([]byte, error)
}
