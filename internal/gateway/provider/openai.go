package provider

import "net/http"

// using responses API

type OpenAIProvider struct {
	// todo: cfg to be added
	client *http.Client
	name   string
}

func NewOpenAIProvider(name string) *OpenAIProvider {
	return &OpenAIProvider{
		client: &http.Client{},
		name:   name,
	}
}

func (p *OpenAIProvider) Name() string { return p.name }
