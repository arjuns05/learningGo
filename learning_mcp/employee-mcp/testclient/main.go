package main

import (
	"context"
	"fmt"
	"log"
	"os/exec"

	"employee-mcp/ai"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	ctx := context.Background()

	geminiClient, err := ai.NewGeminiClient(ctx)
	if err != nil {
		log.Fatal(err)
	}

	client := mcp.NewClient(&mcp.Implementation{
		Name:    "employee-ai-test-client",
		Version: "v1.0.0",
	}, nil)

	transport := &mcp.CommandTransport{
		Command: exec.Command("../employee-mcp-server"),
	}

	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	toolResult, err := session.CallTool(ctx, &mcp.CallToolParams{
		Name: "get_employee",
		Arguments: map[string]any{
			"id": "e1",
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	prompt := fmt.Sprintf(`
You are an assistant helping summarize internal employee directory results.

The MCP tool get_employee returned this result:

%+v

Write a short, clear answer for the user.
`, toolResult)

	answer, err := geminiClient.GenerateText(ctx, prompt)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Gemini answer:")
	fmt.Println(answer)
}
