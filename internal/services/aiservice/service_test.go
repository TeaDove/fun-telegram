package aiservice

import (
	"testing"
	"time"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/stretchr/testify/require"
)

func testConfig() Config {
	return Config{Timeout: time.Minute,
		InputPrice: 2, CachedInputPrice: 0.1, OutputPrice: 10, LongContextThreshold: 272000}
}

func TestUsagePricing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		usage   llmdtos.Usage
		cost    float64
		invalid bool
	}{
		{name: "short", usage: llmdtos.Usage{InputTokens: 272000, OutputTokens: 1000}, cost: 0.554},
		{name: "long", usage: llmdtos.Usage{InputTokens: 272001, OutputTokens: 1000}, cost: 1.103004},
		{name: "invalid", usage: llmdtos.Usage{InputTokens: 1, CachedInputTokens: 2}, invalid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			service := Service{config: testConfig()}

			var result Result

			err := service.addUsage(&result, test.usage)
			if test.invalid {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.InDelta(t, test.cost, result.CostUSD, 1e-12)
		})
	}
}
