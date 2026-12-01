package aiservice

import (
	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

const (
	pricedModel          = "gpt-6.2-sol"
	inputPriceUSD        = 2.0
	cachedInputPriceUSD  = 0.1
	outputPriceUSD       = 10.0
	longContextThreshold = 272_000
	tokensPerMillion     = 1_000_000
)

func (r *Result) setUsage(usage llmdtos.Usage) error {
	if usage.InputTokens < 0 || usage.OutputTokens < 0 ||
		usage.CachedInputTokens < 0 || usage.CachedInputTokens > usage.InputTokens {
		return errors.New("invalid LLM token usage")
	}

	r.Usage = usage
	if r.Model != pricedModel {
		return nil
	}

	inputPrice, cachedPrice, outputPrice := inputPriceUSD, cachedInputPriceUSD, outputPriceUSD
	if usage.InputTokens > longContextThreshold {
		inputPrice *= 2
		cachedPrice *= 2
		outputPrice *= 1.5
	}

	r.CostUSD = new((float64(usage.InputTokens-usage.CachedInputTokens)*inputPrice +
		float64(usage.CachedInputTokens)*cachedPrice + float64(usage.OutputTokens)*outputPrice) / tokensPerMillion)

	return nil
}
