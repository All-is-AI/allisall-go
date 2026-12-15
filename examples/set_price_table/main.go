// Command set_price_table replaces the price table.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	allisall "github.com/All-is-AI/allisall-go"
)

func main() {
	// Reads the API key from AIA_API_KEY.
	client, err := allisall.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	if err := run(context.Background(), client); err != nil {
		// The API refused the request, for example a key without the write scope.
		var apiErr *allisall.APIError
		if errors.As(err, &apiErr) {
			log.Fatalf("the API refused the request: %d %s (request %s)", apiErr.Status, apiErr.Code, apiErr.RequestID)
		}
		log.Fatal(err)
	}
}

func run(ctx context.Context, client *allisall.Client) error {
	// The models replace the whole price table. Rates are per million tokens,
	// and a cache rate left nil is unset.
	table, err := client.Cost.SetPriceTable(ctx, allisall.PriceTableSet{
		Models: []allisall.ModelRateInput{
			{
				Model:                    "claude-haiku-5-5",
				InputPerMillion:          allisall.MustParseDecimal("0.1"),
				OutputPerMillion:         allisall.MustParseDecimal("0.5"),
				CacheReadPerMillion:      new(allisall.MustParseDecimal("0.01")),
				CacheWritePerMillion:     new(allisall.MustParseDecimal("0.125")),
				CacheWriteLongPerMillion: new(allisall.MustParseDecimal("0.2")),
				// An event over 100,000 input tokens is priced at the tier's rates.
				Tiers: &[]allisall.PriceTierInput{
					{
						PromptTokensOver:         100000,
						InputPerMillion:          allisall.MustParseDecimal("0.5"),
						OutputPerMillion:         allisall.MustParseDecimal("2.5"),
						CacheReadPerMillion:      new(allisall.MustParseDecimal("0.05")),
						CacheWritePerMillion:     new(allisall.MustParseDecimal("0.625")),
						CacheWriteLongPerMillion: new(allisall.MustParseDecimal("1")),
					},
				},
			},
			{
				// A model without cache rates or tiers leaves them out.
				Model:            "gpt-4o",
				InputPerMillion:  allisall.MustParseDecimal("2.5"),
				OutputPerMillion: allisall.MustParseDecimal("10"),
			},
		},
	})
	if err != nil {
		return err
	}
	fmt.Printf("the price table holds %d models\n", len(table.Models))
	return nil
}
