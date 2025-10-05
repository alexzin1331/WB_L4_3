package service

import (
	"log"
)

// AsyncLogger is a simple asynchronous logger using channel and goroutine
type AsyncLogger struct {
	logs chan string
}

func NewAsyncLogger(buffer int) *AsyncLogger {
	return &AsyncLogger{logs: make(chan string, buffer)}
}

func (l *AsyncLogger) Start(stop <-chan struct{}) {
	go func() {
		for {
			select {
			case msg := <-l.logs:
				log.Println(msg)
			case <-stop:
				return
			}
		}
	}()
}

func (l *AsyncLogger) Log(msg string) {
	select {
	case l.logs <- msg:
	default:
		// drop if full
	}
}
