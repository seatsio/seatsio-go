package events

type SeasonData struct {
	ForSaleConfig        *ForSaleConfig    `json:"forSaleConfig,omitempty"`
	ObjectPriceModifiers map[string]string `json:"objectPriceModifiers,omitempty"`
}
