package events

const NoPriceModifier = "NO_PRICE_MODIFIER"

type PriceModifier struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}
