package pkgagent

import (
	"context"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core"
	"github.com/firebase/genkit/go/genkit"
)

func ResponseStream(g *genkit.Genkit) *core.Flow[*Input, *OutPut, string] {
	var pending []rune
	return genkit.DefineStreamingFlow(g, "jokeFlow",
		func(ctx context.Context, in *Input, sendChunk core.StreamCallback[string]) (*OutPut, error) {
			opts := append([]ai.GenerateOption{
				ai.WithMessages(in.History...),
				ai.WithPrompt(in.Question),
				ai.WithStreaming(func(
					ctx context.Context,
					chunk *ai.ModelResponseChunk,
				) error {
					pending = append(pending, []rune(chunk.Text())...)

					for len(pending) >= 200 {
						part := string(pending[:200])
						pending = pending[200:]

						processContentStream(part)

						if err := sendChunk(ctx, part); err != nil {
							return err
						}
					}

					return nil
				}),
			}, optionsCommon...)

			resp, err := genkit.Generate(ctx, g, opts...)
			if err != nil {
				return nil, err
			}

			outPut := &OutPut{
				Response: resp.Text(),
				History:  resp.History(),
			}

			if len(pending) > 0 {
				part := string(pending)
				processContentStream(part)

				if err := sendChunk(ctx, part); err != nil {
					return nil, err
				}
			}

			return outPut, nil
		})
}
