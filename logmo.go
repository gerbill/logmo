package logmo

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync/atomic"
	"time"
)

type Logmo struct {
	opts            LogmoOpts
	queueEmpty      chan struct{}
	pendingMessages int64 // Atomic counter for pending messages
}

type LogmoOpts struct {
	Ctx        context.Context
	LogDirPath string
	Name       string
	HTTP       HTTPOpts
}

type HTTPOpts struct {
	URL            string
	APIKey         string
	Name           string
	GroupID        int
	SendTimeout    time.Duration
	SendRetries    int
	SendRetryDelay time.Duration
	SendWait       time.Duration
	SendQueueSize  int
	SendQueue      chan HttpMessage
	LastSendTime   time.Time
}

func New(opts LogmoOpts) *Logmo {
	if opts.Ctx == nil {
		opts.Ctx = context.Background()
	}
	if opts.LogDirPath == "" {
		opts.LogDirPath = DefaultLogDirPath
	}
	if err := os.MkdirAll(opts.LogDirPath, 0755); err != nil {
		panic(fmt.Sprintf("Failed to create log directory: %v", err))
	}
	if opts.Name == "" {
		opts.Name = DefaultName
	}
	if opts.HTTP.URL == "" {
		opts.HTTP.URL = DefaultHTTPURL
	}
	if opts.HTTP.SendTimeout == 0 {
		opts.HTTP.SendTimeout = DefaultSendTimeout
	}
	if opts.HTTP.SendRetries == 0 {
		opts.HTTP.SendRetries = DefaultSendRetries
	}
	if opts.HTTP.SendRetryDelay == 0 {
		opts.HTTP.SendRetryDelay = DefaultSendRetryDelay
	}
	if opts.HTTP.SendQueueSize == 0 {
		opts.HTTP.SendQueueSize = DefaultSendQueueSize
	}
	if opts.HTTP.SendWait == 0 {
		opts.HTTP.SendWait = DefaultSendWait
	}
	opts.HTTP.SendQueue = make(chan HttpMessage, opts.HTTP.SendQueueSize)
	l := &Logmo{
		opts:       opts,
		queueEmpty: make(chan struct{}, 1),
	}
	go l.startHttpSender()
	return l
}

func (l *Logmo) getLogFilePath() string {
	day := time.Now().Format("02")
	return filepath.Join(l.opts.LogDirPath, day+".log")
}

func (l *Logmo) getNextDayLogFilePath() string {
	nextDay := time.Now().AddDate(0, 0, 1).Format("02")
	return filepath.Join(l.opts.LogDirPath, nextDay+".log")
}

func (l *Logmo) writeLog(level, message string) {
	logFilePath := l.getLogFilePath()
	nextDayLogFilePath := l.getNextDayLogFilePath()

	if err := os.Remove(nextDayLogFilePath); err == nil {
		fmt.Printf("Deleted old log file: %s\n", nextDayLogFilePath)
	}

	file, err := os.OpenFile(logFilePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		panic(fmt.Sprintf("Failed to open log file: %v", err))
	}
	defer file.Close()

	logMessage := fmt.Sprintf("%s | %s [%s] %s\n", timestamp(), l.opts.Name, level, message)
	if _, err := file.WriteString(logMessage); err != nil {
		panic(fmt.Sprintf("Failed to write to log file: %v", err))
	}
}

// Debug logs a debug message without printing to console
func (l *Logmo) Debug(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	l.writeLog("DEBUG", message)
}

// Json logs a JSON object without printing to console
func (l *Logmo) Json(jsonDataObject any) {
	jsonBytes, err := json.MarshalIndent(jsonDataObject, " ", "  ")
	if err != nil {
		l.Warn("Error marshaling JSON %s. Error: %+v", string(jsonBytes), err)
		return
	}
	t := reflect.TypeOf(jsonDataObject)
	l.Debug("%s: %s", t, string(jsonBytes))
}

// Print prints a message to console without logging to file
func (l *Logmo) Print(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	print(l.opts.Name, "💬[PRINT]", message)
}

func (l *Logmo) logmo(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	print(l.opts.Name, "🐹[LOGMO]", message)
}

// Info logs an info message to console and file
func (l *Logmo) Info(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	l.writeLog("ⓘ INFO", message)
	print(l.opts.Name, "ⓘ[INFO]", message)
}

// Warn logs a warning message to console and file
func (l *Logmo) Warn(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	l.writeLog("⚠️ WARN", message)
	print(l.opts.Name, "⚠️[WARN]", message)
}

// Error logs an error message to console and file
func (l *Logmo) Error(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	l.writeLog("❌ ERROR", message)
	print(l.opts.Name, "❌[ERROR]", message)
}

// Fatal logs a fatal message to console and file and then panics
func (l *Logmo) Fatal(format string, v ...any) {
	message := fmt.Sprintf(format, v...)
	l.writeLog("❌❌❌ FATAL", message)
	print(l.opts.Name, "❌❌❌[FATAL]", message)
	panic("❌❌❌ Fatal error occurred")
}

// Send sends a message to the HTTP endpoint
func (l *Logmo) Send(format string, v ...any) {
	if l.opts.HTTP.APIKey == "" {
		l.logmo("⚠️ HTTP API Key is not set")
		return
	}

	message := fmt.Sprintf(format, v...)
	notification := HttpMessage{
		APIKey:    l.opts.HTTP.APIKey,
		Name:      l.opts.Name,
		GroupID:   l.opts.HTTP.GroupID,
		Text:      message,
		TimeStamp: time.Now(),
	}

	select {
	case l.opts.HTTP.SendQueue <- notification:
		atomic.AddInt64(&l.pendingMessages, 1)
	default:
		l.logmo("⚠️ Send queue is full, dropping message")
	}
}

// HB sends a heartbeat message to the HTTP endpoint.
func (l *Logmo) HB(minutes int) {
	notification := HttpMessage{
		APIKey:            l.opts.HTTP.APIKey,
		Name:              l.opts.Name,
		GroupID:           l.opts.HTTP.GroupID,
		AlertAfterMinutes: minutes,
		TimeStamp:         time.Now(),
	}

	select {
	case l.opts.HTTP.SendQueue <- notification:
		atomic.AddInt64(&l.pendingMessages, 1)
	default:
		l.logmo("⚠️ Send queue is full, dropping heartbeat")
	}
}

// Wait blocks until all pending notifications in the queue are sent
func (l *Logmo) Wait() {
	if atomic.LoadInt64(&l.pendingMessages) == 0 {
		select {
		case <-l.queueEmpty:
		default:
		}
		return
	}
	select {
	case <-l.queueEmpty:
	default:
	}
	for {
		if atomic.LoadInt64(&l.pendingMessages) == 0 {
			return
		}

		select {
		case <-l.queueEmpty:
			if atomic.LoadInt64(&l.pendingMessages) == 0 {
				return
			}
		case <-time.After(10 * time.Millisecond):
			if atomic.LoadInt64(&l.pendingMessages) == 0 {
				return
			}
		}
	}
}

func timestamp() string {
	return time.Now().Format("2006Jan_2|15:04:05.000Z07|")
}

func print(v ...any) {
	m := []any{timestamp()}
	m = append(m, v...)
	fmt.Println(m...)
}
