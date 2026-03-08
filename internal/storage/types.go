package storage

import "time"

type Collection struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Requests []Request `json:"requests"`
}

type Request struct {
	ID      string            `json:"id"`
	Name    string            `json:"name"`
	Method  string            `json:"method"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
	Body    string            `json:"body'`
}

type Response struct {
	StatusCode int
	Headers    map[string]string
	Body       string
	Duration   time.Duration
	Error      error
}
