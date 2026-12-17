package websocket

type BackpressureBuffer struct {
	maxPendingBytes int
	currentBytes    int
}

func NewBackpressureBuffer(maxBytes int) *BackpressureBuffer {
	return &BackpressureBuffer{maxPendingBytes: maxBytes}
}

func (b *BackpressureBuffer) TryReserve(frameSize int) bool {
	if b.currentBytes+frameSize > b.maxPendingBytes {
		return false
	}
	b.currentBytes += frameSize
	return true
}

func (b *BackpressureBuffer) Release(frameSize int) {
	b.currentBytes -= frameSize
	if b.currentBytes < 0 {
		b.currentBytes = 0
	}
}
