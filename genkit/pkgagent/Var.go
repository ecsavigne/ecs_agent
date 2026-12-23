package pkgagent

import "github.com/firebase/genkit/go/ai"

type Input struct {
	Question string
	History  []*ai.Message
}
type OutPut struct {
	Response string
	History  []*ai.Message
}
