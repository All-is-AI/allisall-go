package allisall

// Input returns the body that sets the price table t holds: the same
// currency and models, each rate with the digits it was read with. Send it
// with [CostService.SetPriceTable], changed or as it is.
func (t PriceTable) Input() PriceTableSet {
	models := make([]ModelRateInput, 0, len(t.Models))
	for _, m := range t.Models {
		models = append(models, m.Input())
	}
	return PriceTableSet{Currency: &t.Currency, Models: models}
}

// Input returns the request form of the model's rates: the same model,
// rates and tiers. A cache rate that is nil, unset, is left out.
func (r ModelRate) Input() ModelRateInput {
	tiers := make([]PriceTierInput, 0, len(r.Tiers))
	for _, tier := range r.Tiers {
		tiers = append(tiers, PriceTierInput(tier))
	}
	return ModelRateInput{
		Model:                    r.Model,
		InputPerMillion:          r.InputPerMillion,
		OutputPerMillion:         r.OutputPerMillion,
		CacheReadPerMillion:      r.CacheReadPerMillion,
		CacheWritePerMillion:     r.CacheWritePerMillion,
		CacheWriteLongPerMillion: r.CacheWriteLongPerMillion,
		Tiers:                    &tiers,
	}
}
