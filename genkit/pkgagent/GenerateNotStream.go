package pkgagent

import (
	"context"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

func ResponseNotStream(g *genkit.Genkit) *core.Flow[*Input, *OutPut, struct{}] {
	return genkit.DefineFlow(g, "jokeFlow",
		func(ctx context.Context, in *Input) (*OutPut, error) {
			opts := append([]ai.GenerateOption{
				ai.WithPrompt(in.Question),
				ai.WithMessages(in.History...),
			}, optionsCommon...)

			resp, err := genkit.Generate(ctx, g, opts...)
			if err != nil {
				return nil, err
			}
			outPut := &OutPut{
				Response: resp.Text(),
				History:  resp.History(),
			}

			return outPut, nil
		})
}
