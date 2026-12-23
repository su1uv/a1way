package provider

import (
	"net"
	"net/http"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Response struct {
	Text         string  `json:"text"`
	InputTokens  int     `json:"input_tokens"`
	OutputTokens int     `json:"output_tokens"`
	Cost         float64 `json:"cost"`
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	FinishReason string  `json:"finish_reason"`
}

type ChatRequest struct {
	Model     string    `json:"model,omitempty"`
	Messages  []Message `json:"messages,omitempty"`
	Prompt    string    `json:"prompt,omitempty"`
	MaxTokens *int      `json:"max_tokens,omitempty"`
}

func (r *ChatRequest) LastUserPrompt() string {
	msgs := r.NormalizeMessages()
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i].Role == "user" && strings.TrimSpace(msgs[i].Content) != "" {
			return msgs[i].Content
		}
	}
	if len(msgs) > 0 {
		return msgs[len(msgs)-1].Content
	}
	return r.Prompt
}

func (r *ChatRequest) NormalizeMessages() []Message {
	if len(r.Messages) > 0 {
		out := make([]Message, 0, len(r.Messages))
		for _, msg := range r.Messages {
			role := strings.ToLower(strings.TrimSpace(msg.Role))
			if role == "" {
				role = "user"
			}
			out = append(out,
				Message{
					Role:    role,
					Content: msg.Content,
				},
			)
		}
		return out
	}

	if strings.TrimSpace(r.Prompt) != "" {
		return []Message{{Role: "user", Content: r.Prompt}}
	}
	return nil
}

const (
	defaultHeaderTimeout = 45 * time.Second

	dialTimeout     = 10 * time.Second
	tcpKeepAlive    = 30 * time.Second
	tlsTimeout      = 10 * time.Second
	expectContinue  = 1 * time.Second
	idleConnTimeout = 90 * time.Second
	maxIdleConns    = 128
	maxIdlePerHost  = 32
)

func NewPooledHTTPClient(timeoutSeconds int) *http.Client {
	dialer := &net.Dialer{
		Timeout:   dialTimeout,
		KeepAlive: tcpKeepAlive,
	}

	transport := &http.Transport{
		Proxy:             http.ProxyFromEnvironment,
		DialContext:       dialer.DialContext,
		ForceAttemptHTTP2: true,

		MaxIdleConns:        maxIdleConns,
		MaxIdleConnsPerHost: maxIdlePerHost,
		IdleConnTimeout:     idleConnTimeout,

		TLSHandshakeTimeout:   tlsTimeout,
		ExpectContinueTimeout: expectContinue,
		ResponseHeaderTimeout: headerTimeout(timeoutSeconds),
	}

	return &http.Client{
		Transport: transport,
	}
}

func headerTimeout(seconds int) time.Duration {
	if seconds <= 0 {
		return defaultHeaderTimeout
	}
	return time.Duration(seconds) * time.Second
}

func EstimateTokens(prompt string) int {
	n := len(strings.TrimSpace(prompt))
	if n == 0 {
		return 0
	}
	est := (n + 3) / 4
	if est < 1 {
		return 1
	}
	return est
}
