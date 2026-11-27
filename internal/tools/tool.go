package tools

import (
	"context"
	"encoding/json"

	openai "github.com/sashabaranov/go-openai"
)

type Tool interface {
	Definition() openai.FunctionDefinition
	Run(ctx context.Context, arguments string) (string, error)
}

func definition(name, description, schema string) openai.FunctionDefinition {
	return openai.FunctionDefinition{
		Name: name, Description: description, Parameters: json.RawMessage(schema),
	}
}
