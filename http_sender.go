package logmo

import "time"

func (l *Logmo) startHttpSender() {
	if l.opts.HTTP.APIKey == "" {
		return
	}
	for {
		select {
		case <-l.opts.Ctx.Done():
			return
		case msg := <-l.opts.HTTP.SendQueue:
			err := l.send(msg)
			if err != nil {
				l.Print("⚠️ Failed to send log message %+v. Error: %+v", msg, err)
			}
			if time.Since(l.opts.HTTP.LastSendTime) < l.opts.HTTP.SendWait {
				time.Sleep(l.opts.HTTP.SendWait - time.Since(l.opts.HTTP.LastSendTime))
			}
			l.opts.HTTP.LastSendTime = time.Now()
		}
	}
}
