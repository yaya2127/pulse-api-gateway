package shadow

type ShadowJob struct {
	Method string
	Path   string
	Body   []byte
}

type AsyncDispatcher struct {
	queue   chan ShadowJob
	dropped uint64
}

func NewAsyncDispatcher(bufferSize int) *AsyncDispatcher {
	return &AsyncDispatcher{
		queue: make(chan ShadowJob, bufferSize),
	}
}

func (d *AsyncDispatcher) Enqueue(job ShadowJob) bool {
	select {
	case d.queue <- job:
		return true
	default:
		d.dropped++
		return false
	}
}
