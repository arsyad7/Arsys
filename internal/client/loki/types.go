package loki

import (
	"strconv"
	"time"
)

type QueryResponse struct {
	Status string     `json:"status"`
	Data   ResultData `json:"data"`
}

type ResultData struct {
	ResultType string   `json:"resultType"`
	Result     []Stream `json:"result"`
}

type Stream struct {
	Stream map[string]string `json:"stream"`
	Values [][]string        `json:"values"` // [timestamp_ns, log_line]
}

type ParsedLog struct {
	Timestamp time.Time
	Message   string
	Labels    map[string]string
}

// ParseLogs extracts structured log entries from the Loki response
func (qr *QueryResponse) ParseLogs() []ParsedLog {
	var logs []ParsedLog

	for _, stream := range qr.Data.Result {
		for _, value := range stream.Values {
			if len(value) != 2 {
				continue
			}

			ts, err := strconv.ParseInt(value[0], 10, 64)
			if err != nil {
				continue
			}

			logs = append(logs, ParsedLog{
				Timestamp: time.Unix(0, ts),
				Message:   value[1],
				Labels:    stream.Stream,
			})
		}
	}

	return logs
}
