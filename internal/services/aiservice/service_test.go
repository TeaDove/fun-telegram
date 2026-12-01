package aiservice

import (
	"testing"

	"github.com/TeaDove/fun-telegram/internal/dtos/llmdtos"
	"github.com/stretchr/testify/require"
)

func TestUsagePricing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		model   string
		usage   llmdtos.Usage
		cost    *float64
		invalid bool
	}{
		{
			name:  "short",
			model: pricedModel,
			usage: llmdtos.Usage{InputTokens: 272000, OutputTokens: 1000},
			cost:  new(0.554),
		},
		{
			name:  "long",
			model: pricedModel,
			usage: llmdtos.Usage{InputTokens: 272001, OutputTokens: 1000},
			cost:  new(1.103004),
		},
		{name: "without known price", model: "local-model", usage: llmdtos.Usage{InputTokens: 200}},
		{name: "invalid", usage: llmdtos.Usage{InputTokens: 1, CachedInputTokens: 2}, invalid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			result := Result{Model: test.model}

			err := result.setUsage(test.usage)
			if test.invalid {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			require.Equal(t, test.usage, result.Usage)

			if test.cost == nil {
				require.Nil(t, result.CostUSD)

				return
			}

			require.NotNil(t, result.CostUSD)
			require.InDelta(t, *test.cost, *result.CostUSD, 1e-12)
		})
	}
}
