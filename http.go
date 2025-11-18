package logmo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type HttpMessage struct {
	APIKey            string    `json:"api_key"`
	Name              string    `json:"name"`
	GroupID           int       `json:"group_id"`
	Text              string    `json:"text"`
	AlertAfterMinutes int       `json:"alert_after_minutes"`
	TimeStamp         time.Time `json:"time_stamp"`
}

func (l *Logmo) send(message HttpMessage) error {
	jsonBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("error marshaling JSON %s. Error: %+v", string(jsonBytes), err)
	}
	err = l.post(l.opts.HTTP.URL, jsonBytes)
	if err != nil {
		return fmt.Errorf("error posting log message %s. Error: %+v", string(jsonBytes), err)
	}
	if message.Text != "" {
		l.logmo("✅ Message sent: %s", message.Text)
	}
	if message.AlertAfterMinutes > 0 {
		l.logmo("💚 HeartBeat %dm sent", message.AlertAfterMinutes)
	}
	return nil
}

func (l *Logmo) post(url string, data []byte) error {
	for i := range l.opts.HTTP.SendRetries {
		if l.opts.Ctx.Err() != nil {
			return l.opts.Ctx.Err()
		}
		statusCode, responseBody, err := l.postAttempt(url, data, l.opts.HTTP)
		if err == nil && statusCode >= 200 && statusCode < 300 {
			return nil
		}
		errorMessage := fmt.Sprintf("failed to send log message %+v. Got status code: %d. Response body: %s", string(data), statusCode, string(responseBody))
		if statusCode == 429 {
			if i > l.opts.HTTP.SendRetries/2 {
				errorMessage += fmt.Sprintf(". Status code: 429 (too many requests). Retrying %d more times", l.opts.HTTP.SendRetries-i)
				fmt.Println(errorMessage)
			}
		}
		time.Sleep(l.opts.HTTP.SendRetryDelay)
	}
	return fmt.Errorf("failed to send log message %+v", string(data))
}

func (l *Logmo) postAttempt(url string, data []byte, httpOpts HTTPOpts) (int, []byte, error) {
	client := &http.Client{
		Timeout: httpOpts.SendTimeout,
	}
	request, err := http.NewRequestWithContext(l.opts.Ctx, "POST", url, bytes.NewBuffer(data))
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(request)
	if err != nil {
		return 0, nil, err
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, body, nil
}
