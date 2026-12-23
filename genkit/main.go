package main

import (
	"bufio"
	"context"
	"fmt"
	"gekit_project/pkgagent"
	"log"
	"os"

	"github.com/firebase/genkit/go/ai"
	// "github.com/firebase/genkit/go/plugins/compat_oai/deepseek"
)

func main() {
	ctx := context.Background()
	jokeFlow := pkgagent.ResponseNotStream(pkgagent.G)

	in := &pkgagent.Input{
		History: make([]*ai.Message, 0),
	}

	for {
		reader := bufio.NewScanner(os.Stdin)
		fmt.Print("\033[94mYou:\033[0m\n")
		if reader.Scan() {
			input := reader.Text()

			if input == "exit" {
				os.Exit(0)
			}

			in.Question = input
			joke, err := jokeFlow.Run(ctx, in)
			if err != nil {
				log.Fatal(err)
			}

			in.History = joke.History
			fmt.Println(joke.Response) // comment if stream
		}
	}

}
