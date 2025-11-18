package logmo

import (
	"sync/atomic"
	"time"
)

func (l *Logmo) startHttpSender() {
	if l.opts.HTTP.APIKey == "" {
		return // No API key, nothing to send
	}
	for {
		select {
		case <-l.opts.Ctx.Done():
			return
		case msg := <-l.opts.HTTP.SendQueue:
			err := l.send(msg)
			if err != nil {
				l.logmo("⚠️ Failed to send log message %+v. Error: %+v", msg, err)
			}
			if time.Since(l.opts.HTTP.LastSendTime) < l.opts.HTTP.SendWait {
				time.Sleep(l.opts.HTTP.SendWait - time.Since(l.opts.HTTP.LastSendTime))
			}
			l.opts.HTTP.LastSendTime = time.Now()

			// Decrement pending messages counter
			pending := atomic.AddInt64(&l.pendingMessages, -1)

			// Signal if queue is now empty
			if pending == 0 {
				select {
				case l.queueEmpty <- struct{}{}:
				default:
					// Channel already has a signal, don't block
				}
			}
		}
	}
}
