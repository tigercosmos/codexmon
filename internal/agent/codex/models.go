package codex

import "github.com/tigercosmos/codexmon/internal/agent"

// Models lists current Codex choices, with the highest-capability model first.
func (Provider) Models() []agent.Model {
	return []agent.Model{
		{ID: defaultModel, Name: "GPT-6.2 Astra", Description: "Most capable for complex coding and professional work", Default: true},
		{ID: "gpt-6.2-sol", Name: "GPT-6.2 Sol", Description: "Fast, go-to model for coding and everyday work"},
		{ID: "gpt-6.1-terra", Name: "GPT-6.1 Terra", Description: "Efficient model for visual understanding and computer use"},
		{ID: "gpt-6-luna", Name: "GPT-6 Luna", Description: "Fast, affordable model for easier tasks"},
		{ID: "gpt-6.1-sol", Name: "GPT-6.1 Sol", Description: "Previous-generation model for coding and everyday work"},
		{ID: "gpt-6-astra", Name: "GPT-6 Astra", Description: "Previous-generation model for complex coding and professional work"},
	}
}
