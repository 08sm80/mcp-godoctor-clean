package main

import (
	"context"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"godoctor/internal/tools/docs"
)

func main() {
	log.Println("MCP Server starting...")
	server := mcp.NewServer(&mcp.Implementation{Name: "hello-mcp-server"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "hello_world",
		Description: "Returns the message 'Hello, MCP world!'",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args any) (*mcp.CallToolResult, any, error) {
		log.Println("hello_world tool called")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: "Hello, MCP world!"},
			},
		}, nil, nil
	})

	mcp.AddTool(server, docs.Tool(), docs.ReadDocsToolHandler)

	log.Println("MCP Server running with stdio transport...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("MCP Server failed: %v", err)
	}
	log.Println("MCP Server stopped.")
}