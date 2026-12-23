package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/su1uv/a1way/internal/gateway/config"
)

// using responses API

type OpenAIProvider struct {
	cfg    *config.ProviderConfig
	client *http.Client
	name   string
}

func NewOpenAIProvider(cfg *config.ProviderConfig, name string) *OpenAIProvider {
	return &OpenAIProvider{
		cfg:    cfg,
		client: &http.Client{},
		name:   name,
	}
}

func (p *OpenAIProvider) Name() string                   { return p.name }
func (p *OpenAIProvider) Model() string                  { return p.cfg.Model }
func (p *OpenAIProvider) Config() *config.ProviderConfig { return p.cfg }

func (p *OpenAIProvider) endpointURL() string {
	base := strings.TrimRight(p.cfg.BaseURL, "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "chat/completions"
}

func (p *OpenAIProvider) buildPayload(req *ChatRequest) ([]byte, error) {
	msgs := req.NormalizeMessages()
	wireMsgs := make([]map[string]string, 0, len(msgs))
	for _, msg := range msgs {
		wireMsgs = append(wireMsgs, map[string]string{
			"role":    msg.Role,
			"content": msg.Content,
		})
	}

	reqBody := map[string]any{
		"model":    p.cfg.Model,
		"messages": wireMsgs,
	}

	if req.MaxTokens != nil && *req.MaxTokens > 0 {
		reqBody["max_tokens"] = *req.MaxTokens
	}
	if p.cfg.ReasoningEffort != "" {
		reqBody["reasoning_effort"] = p.cfg.ReasoningEffort
	}

	return json.Marshal(reqBody)
}

func (p *OpenAIProvider) Complete(ctx context.Context, req *ChatRequest) (*Response, error) {
	if p.cfg.InitialResponseTimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(p.cfg.InitialResponseTimeoutMs)*time.Millisecond)
		defer cancel()
	}

	bodyData, err := p.buildPayload(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build payload: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", p.endpointURL(), bytes.NewReader(bodyData))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	p.applyHeaders(httpReq)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send HTTP request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// todo: upstream errors
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var result struct {
		Model   string `json:"model"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
			FinishReason string `json:"finish_reason"`
		} `json:"choices"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("no choices in response")
	}

	inTok := result.Usage.PromptTokens
	outTok := result.Usage.CompletionTokens
	text := result.Choices[0].Message.Content
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("%s returned empty content in response", p.name)
	}
	if inTok == 0 {
		inTok = EstimateTokens(req.LastUserPrompt())
	}
	if outTok == 0 {
		outTok = EstimateTokens(text)
	}
	modelName := result.Model
	if modelName == "" {
		modelName = p.cfg.Model
	}
	finish := result.Choices[0].FinishReason
	if finish == "" {
		finish = "stop"
	}

	return &Response{
		Text:         text,
		InputTokens:  inTok,
		OutputTokens: outTok,
		Provider:     p.name,
		Model:        modelName,
		FinishReason: finish,
	}, nil
}

func (p *OpenAIProvider) applyHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "a1way/1.0")
	if p.cfg.APIKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", p.cfg.APIKey))
	}
}
