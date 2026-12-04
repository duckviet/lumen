// Package providers lists the image providers and models the server can call.
// API keys come from the environment only and never reach the frontend.
package providers

import "os"

type Model struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type Provider struct {
	Name   string  `json:"name"`
	Label  string  `json:"label"`
	Models []Model `json:"models"`
	keyEnv string
}

// Catalog: gpt-image-1 was shut down on 2026-10-23; gpt-image-2.x accepts arbitrary sizes.
var Catalog = []Provider{{
	Name: "openai", Label: "OpenAI", keyEnv: "OPENAI_API_KEY",
	Models: []Model{
		{ID: "gpt-image-2.5-sunburst", Label: "GPT Image 2.5 Sunburst (chỉnh ảnh chính xác)"},
		{ID: "gpt-image-2.6-sunburst", Label: "GPT Image 2.6 Sunburst"},
		{ID: "gpt-image-2.6-flare", Label: "GPT Image 2.6 Flare (nhanh)"},
		{ID: "gpt-image-2", Label: "GPT Image 2"},
	},
}}

const (
	DefaultProvider    = "openai"
	DefaultModel       = "gpt-image-2.5-sunburst"
	DefaultBudgetUSD   = 25
	DefaultConcurrency = 5
)

func (p Provider) Configured() bool { return os.Getenv(p.keyEnv) != "" }

// Valid reports whether provider/model exist in the catalog and the provider has a key.
func Valid(provider, model string) bool {
	for _, p := range Catalog {
		if p.Name == provider && p.Configured() {
			for _, m := range p.Models {
				if m.ID == model {
					return true
				}
			}
		}
	}
	return false
}
