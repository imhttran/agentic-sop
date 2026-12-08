package cloudeval

import (
	"encoding/json"
	"fmt"
	"os"
)

// Price is one model's operator-supplied price per million tokens.
type Price struct {
	Input       float64 `json:"input"`
	CachedInput float64 `json:"cached_input"`
	Output      float64 `json:"output"`
}

// PriceTable is the frozen pricing file.
type PriceTable struct {
	Currency    string            `json:"currency"`
	Unit        string            `json:"unit"`
	AsOf        string            `json:"as_of"`
	Models      map[string]Price  `json:"models"`
	Assumptions map[string]string `json:"assumptions,omitempty"`
}

// LoadPrices reads and validates a pricing file.
func LoadPrices(path string) (PriceTable, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return PriceTable{}, fmt.Errorf("pricing: %w", err)
	}
	var table PriceTable
	if err := json.Unmarshal(raw, &table); err != nil {
		return PriceTable{}, fmt.Errorf("pricing: parse %s: %w", path, err)
	}
	if len(table.Models) == 0 {
		return PriceTable{}, fmt.Errorf("pricing: %s has no models", path)
	}
	for model, price := range table.Models {
		if price.Input < 0 || price.CachedInput < 0 || price.Output < 0 {
			return PriceTable{}, fmt.Errorf("pricing: %s has a negative price", model)
		}
	}
	return table, nil
}

// PriceFor returns the exact price row for model. It never guesses a model.
func (t PriceTable) PriceFor(model string) (Price, bool) {
	price, ok := t.Models[model]
	return price, ok
}

// Cost returns the list-price cost of one execution. cached may be nil, in which
// case no cache discount is applied. unavailable reports that the model has no
// price row.
func (t PriceTable) Cost(model string, input int, cached *int, output int) (cost float64, unavailable bool) {
	price, ok := t.PriceFor(model)
	if !ok {
		return 0, true
	}
	if input < 0 {
		input = 0
	}
	if output < 0 {
		output = 0
	}
	cachedTokens := 0
	if cached != nil && *cached > 0 {
		cachedTokens = *cached
		if cachedTokens > input {
			cachedTokens = input
		}
	}
	uncached := input - cachedTokens
	cost = float64(uncached)/1e6*price.Input +
		float64(cachedTokens)/1e6*price.CachedInput +
		float64(output)/1e6*price.Output
	return cost, false
}
