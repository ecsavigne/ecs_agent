package pkgagent

import (
	"context"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/ollama"
)

// Init registers the plugin's models and returns the handle every other
// Genkit call takes. It returns one value, not (value, error): a plugin
// that cannot start panics here, so a missing API key fails at startup
// rather than on the first request.
// g := genkit.Init(ctx,
// 	genkit.WithPlugins(&deepseek.DeepSeek{
// 		APIKey: "sk-ec15c068b68f4bef9d9f18f476a6c492",
// 	}),
// 	genkit.WithDefaultModel("deepseek/deepseek-flash"),
// 	// genkit.WithPromptDir("./prompts"),
// )

var (
	ctx = context.Background()
	// G   = genkit.Init(ctx,
	// 	genkit.WithPlugins(&compat_oai.OpenAICompatible{
	// 		Provider: "llamacpp",
	// 		APIKey:   "local",
	// 		BaseURL:  "http://127.0.0.1:8081/v1",
	// 	}),
	// )
	G = genkit.Init(ctx,
		genkit.WithPlugins(&ollama.Ollama{
			ServerAddress: "http://177.70.2.238:11434",
			Timeout:       380,
		}),
		genkit.WithDefaultModel("ollama/gemma4:latest"),
		// genkit.WithPlugins(&compat_oai.OpenAICompatible{
		// 	Provider: "llama",
		// 	APIKey:   "local",
		// 	BaseURL:  "http://localhost:11434",
		// }),
	)
	// G = genkit.Init(ctx,
	// 	genkit.WithPlugins(&deepseek.DeepSeek{
	// 		APIKey: "sk-ec15c068b68f4bef9d9f18f476a6c492",
	// 	}),
	// 	genkit.WithDefaultModel("deepseek/deepseek-flash"),
	// )

	llama = ollama.Model(G, "gemma4:latest")

	// model = ai.NewModelRef(
	// 	"gemma4:latest",
	// 	&openai.ChatCompletionNewParams{
	// 		Temperature:         openai.Float(0.2),
	// 		MaxCompletionTokens: openai.Int(200),
	// 	},
	// )

	maxToken      = 400
	optionsCommon = []ai.GenerateOption{
		ai.WithSystem("Eres un experto en golang vas a responder solo sobre golang. Si usas una tools, responde únicamente con el valor devuelto por la tools, sin explicación."),
		ai.WithTools(tools...),
		// ai.WithModel(llama), // llama
		// ai.WithConfig(&deepseek.ChatConfig{
		// 	Temperature:     new(0.2),
		// 	ReasoningEffort: "low",
		// 	MaxOutputTokens: maxToken,
		// 	Thinking: &deepseek.ThinkingConfig{
		// 		Type: "disabled",
		// 	},
		// 	// TopK:        1,
		// }),
		ai.WithConfig(&ollama.GenerateContentConfig{
			Temperature: new(0.2),
			Think:       ollama.ThinkEnabled(false),
			// NumPredict:  &maxToken,
		}),
	}
)
