package util

import "bytes"

func NewLimitedBuffer(size int) *LimitedBuffer {
	return &LimitedBuffer{
		Buffer: bytes.NewBuffer(make([]byte, 0, size)),
	}
}

type LimitedBuffer struct {
	*bytes.Buffer
}

func (b *LimitedBuffer) Write(p []byte) (n int, err error) {
	if free := b.Available(); free <= 0 {
		return 0, nil
	} else if len(p) > free {
		p = p[:free]
	}
	return b.Buffer.Write(p)
}
