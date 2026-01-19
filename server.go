package IMconnect

import (
	"net/http"
	"time"
)

type Upgrader struct {
	HandShakeTimeout  time.Duration
	ReadBufferSize    int
	WriteBufferSize   int
	WriterBufferPool  BufferPool
	Subprotocols      []string //协商协议的
	Error             func(w http.ResponseWriter, r *http.Request, status int, reason error)
	CheckOrigin       func(r *http.Request) bool
	EnableCompression bool
}
