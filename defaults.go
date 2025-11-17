package logmo

import "time"

const (
	DefaultLogDirPath     = "_logs"
	DefaultName           = "logmo"
	DefaultHTTPURL        = "https://urgent.oxton.ru/api/notification"
	DefaultSendTimeout    = 10 * time.Second
	DefaultSendRetries    = 10
	DefaultSendRetryDelay = 1 * time.Second
	DefaultSendQueueSize  = 1000
	DefaultSendWait       = 1 * time.Second
)
