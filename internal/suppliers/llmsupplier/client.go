package llmsupplier

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

const (
	responsesPath   = "/responses"
	chatPath        = "/chat/completions"
	reasoningEffort = "low"
	maxOutputTokens = 8192
	requestTimeout  = 3 * time.Minute
)

type Config struct {
	BaseURL string `env:"BASE_URL" envDefault:"https://api.openai.com/v1"`
	APIKey  string `env:"API_KEY"`
	Model   string `env:"MODEL"    envDefault:"gpt-6.2-sol"`
}

type Client struct {
	endpoint string
	apiKey   string
	model    string
	http     *http.Client
}

func New(config Config) (*Client, error) {
	address, err := url.Parse(config.BaseURL)
	if err != nil {
		return nil, errors.Wrap(err, "parse LLM base URL")
	}

	if address.Host == "" || address.User != nil || address.RawQuery != "" || address.ForceQuery ||
		address.Fragment != "" || (address.Scheme != "http" && address.Scheme != "https") {
		return nil, errors.New("invalid LLM base URL")
	}

	if config.Model == "" {
		return nil, errors.New("missing LLM model")
	}

	endpoint := strings.TrimRight(config.BaseURL, "/")
	if !strings.HasSuffix(endpoint, responsesPath) && !strings.HasSuffix(endpoint, chatPath) {
		endpoint += responsesPath
	}

	return &Client{
		endpoint: endpoint, apiKey: config.APIKey, model: config.Model,
		http: &http.Client{Timeout: requestTimeout},
	}, nil
}

func (c *Client) Complete(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	if strings.HasSuffix(c.endpoint, chatPath) {
		return c.chat(ctx, request)
	}

	return c.responses(ctx, request)
}

func (c *Client) post(ctx context.Context, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return errors.Wrap(err, "encode LLM request")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return errors.Wrap(err, "create LLM request")
	}

	request.Header.Set("Content-Type", "application/json")

	if c.apiKey != "" {
		request.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return errors.Wrap(err, "send LLM request")
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return errors.Newf("LLM returned HTTP %d", response.StatusCode)
	}

	const maxResponseSize = 8 << 20

	err = json.NewDecoder(io.LimitReader(response.Body, maxResponseSize)).Decode(output)

	return errors.Wrap(err, "decode LLM response")
}
