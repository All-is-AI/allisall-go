package allisall

import (
	"encoding/json"
	"testing"
)

// TestModelRateInputCopiesEveryMember holds Input to the request form of
// every member of a ModelRate, digits kept, and leaves out a nil cache
// rate. A member added to ModelRate that Input does not copy fails the
// second half.
func TestModelRateInputCopiesEveryMember(t *testing.T) {
	rate := ModelRate{
		Model:                    "m",
		InputPerMillion:          MustParseDecimal("1.5"),
		OutputPerMillion:         MustParseDecimal("2.50"),
		CacheReadPerMillion:      new(MustParseDecimal("0.15")),
		CacheWritePerMillion:     new(MustParseDecimal("1.875")),
		CacheWriteLongPerMillion: new(MustParseDecimal("3")),
		Tiers: []PriceTier{{
			PromptTokensOver:     200000,
			InputPerMillion:      MustParseDecimal("3"),
			OutputPerMillion:     MustParseDecimal("5"),
			CacheReadPerMillion:  new(MustParseDecimal("0.3")),
			CacheWritePerMillion: new(MustParseDecimal("3.75")),
			// The tier's long-cache write rate is nil, so it is left out.
		}},
	}
	got, err := json.Marshal(rate.Input())
	if err != nil {
		t.Fatal(err)
	}
	want := `{"cache_read_per_million":0.15,"cache_write_long_per_million":3,"cache_write_per_million":1.875,` +
		`"input_per_million":1.5,"model":"m","output_per_million":2.50,` +
		`"tiers":[{"cache_read_per_million":0.3,"cache_write_per_million":3.75,"input_per_million":3,"output_per_million":5,"prompt_tokens_over":200000}]}`
	if string(got) != want {
		t.Errorf("Input() = %s\nwant      %s", got, want)
	}

	// The wire form of the read and of its input name the same members:
	// a member added to ModelRate that Input does not copy would differ.
	read, err := json.Marshal(rate)
	if err != nil {
		t.Fatal(err)
	}
	var readMembers, inputMembers map[string]json.RawMessage
	if err := json.Unmarshal(read, &readMembers); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(got, &inputMembers); err != nil {
		t.Fatal(err)
	}
	for name := range readMembers {
		if _, ok := inputMembers[name]; !ok {
			t.Errorf("Input() leaves out %s, which ModelRate holds", name)
		}
	}
}

// TestPriceTableInputOfAnEmptyTable sends an empty table as [], which
// empties it, never as null, which the API refuses.
func TestPriceTableInputOfAnEmptyTable(t *testing.T) {
	got, err := json.Marshal(PriceTable{Currency: "JPY"}.Input())
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"currency":"JPY","models":[]}`; string(got) != want {
		t.Errorf("Input() = %s, want %s", got, want)
	}
}
