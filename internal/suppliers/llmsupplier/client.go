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

const typeKey = "type"
const functionType = "function"

type Config struct {
	Temperature     *float64      `env:"TEMPERATURE"`
	BaseURL         string        `env:"BASE_URL"          envDefault:"https://api.openai.com/v1"`
	APIKey          string        `env:"API_KEY"`
	Model           string        `env:"MODEL"             envDefault:"gpt-6.2-sol"`
	Protocol        string        `env:"PROTOCOL"          envDefault:"responses"`
	ReasoningEffort string        `env:"REASONING_EFFORT"  envDefault:"low"`
	MaxOutputTokens int           `env:"MAX_OUTPUT_TOKENS" envDefault:"8192"`
	Timeout         time.Duration `env:"TIMEOUT"           envDefault:"3m"`
}

type Client struct {
	config Config
	http   *http.Client
}

func New(config Config) (*Client, error) {
	if config.ReasoningEffort == "default" {
		config.ReasoningEffort = ""
	}

	address, err := url.Parse(config.BaseURL)
	if err != nil {
		return nil, errors.Wrap(err, "parse LLM base URL")
	}

	if address.Host == "" || address.User != nil || address.RawQuery != "" ||
		(address.Scheme != "http" && address.Scheme != "https") {
		return nil, errors.New("invalid LLM base URL")
	}

	if config.Protocol != "responses" && config.Protocol != "chat_completions" {
		return nil, errors.New("unsupported LLM protocol")
	}

	if config.Temperature != nil && *config.Temperature < 0 {
		return nil, errors.New("invalid LLM temperature")
	}

	if config.Model == "" || config.MaxOutputTokens < 1 || config.Timeout <= 0 {
		return nil, errors.New("invalid LLM configuration")
	}

	return &Client{config: config, http: &http.Client{Timeout: config.Timeout}}, nil
}

func (c *Client) Complete(ctx context.Context, request llmdtos.Request) (llmdtos.Response, error) {
	if c.config.Protocol == "responses" {
		return c.responses(ctx, request)
	}

	return c.chat(ctx, request)
}

func (c *Client) post(ctx context.Context, endpoint string, input, output any) error {
	body, err := json.Marshal(input)
	if err != nil {
		return errors.Wrap(err, "encode LLM request")
	}

	address := strings.TrimRight(c.config.BaseURL, "/") + "/" + endpoint

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(body))
	if err != nil {
		return errors.Wrap(err, "create LLM request")
	}

	request.Header.Set("Content-Type", "application/json")

	if c.config.APIKey != "" {
		request.Header.Set("Authorization", "Bearer "+c.config.APIKey)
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
