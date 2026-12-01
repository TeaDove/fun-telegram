package aiservice

import (
	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/cockroachdb/errors"
)

func (s *Service) addUsage(result *Result, usage llmdtos.Usage) error {
	if usage.InputTokens < 0 || usage.OutputTokens < 0 ||
		usage.CachedInputTokens < 0 || usage.CachedInputTokens > usage.InputTokens {
		return errors.New("invalid LLM token usage")
	}

	inputPrice, cachedPrice, outputPrice := s.config.InputPrice, s.config.CachedInputPrice, s.config.OutputPrice
	if s.config.LongContextThreshold > 0 && usage.InputTokens > s.config.LongContextThreshold {
		inputPrice *= 2
		cachedPrice *= 2
		outputPrice *= 1.5
	}

	const tokensPerMillion = 1_000_000

	result.CostUSD += (float64(usage.InputTokens-usage.CachedInputTokens)*inputPrice +
		float64(usage.CachedInputTokens)*cachedPrice + float64(usage.OutputTokens)*outputPrice) / tokensPerMillion
	result.Usage.InputTokens += usage.InputTokens
	result.Usage.OutputTokens += usage.OutputTokens
	result.Usage.CachedInputTokens += usage.CachedInputTokens

	return nil
}
