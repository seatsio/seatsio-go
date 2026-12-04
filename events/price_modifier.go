package events

// NoPriceModifier, assigned to an object of an event in a season, takes away the season's price modifier for that object in this event only.
const NoPriceModifier = "NO_PRICE_MODIFIER"

type PriceModifier struct {
	Key   string `json:"key"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
}
