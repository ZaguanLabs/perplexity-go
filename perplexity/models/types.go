// Code generated from Perplexity Python SDK 0.52.0 models. DO NOT EDIT.
package models

type Model struct {
	Created int           `json:"created"`
	ID      string        `json:"id"`
	Object  string        `json:"object"`
	OwnedBy string        `json:"owned_by"`
	Pricing *ModelPricing `json:"pricing,omitempty"`
}

const PricingUnitUSDPerMillionTokens = "usd_per_1m_tokens"

type ModelPricing struct {
	Input      float64  `json:"input"`
	Output     float64  `json:"output"`
	CacheRead  *float64 `json:"cache_read,omitempty"`
	CacheWrite *float64 `json:"cache_write,omitempty"`
	Unit       string   `json:"unit"`
}

type ModelList struct {
	Data   []Model `json:"data"`
	Object string  `json:"object"`
}
