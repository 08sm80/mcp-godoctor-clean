package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/exec"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	listToolsFlag := flag.Bool("list-tools", false, "List available tools")
	callToolFlag := flag.String("call-tool", "", "Call a specific tool")
	pkgFlag := flag.String("package", "", "Package argument for read_docs tool")
	symbolFlag := flag.String("symbol", "", "Symbol argument for read_docs tool (optional)")
	flag.Parse()

	client := mcp.NewClient(&mcp.Implementation{Name: "mcp-client", Version: "v1.0.0"}, nil)
	transport := &mcp.CommandTransport{Command: exec.Command("./bin/server")}
	
	ctx := context.Background()
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		log.Fatalf("Client connection failed: %v", err)
	}
	defer session.Close()

	if *listToolsFlag {
		tools, err := session.ListTools(ctx, &mcp.ListToolsParams{})
		if err != nil {
			log.Fatalf("Failed to list tools: %v", err)
		}
		for _, tool := range tools.Tools {
			log.Printf("Tool: %s - %s", tool.Name, tool.Description)
		}
	} else if *callToolFlag != "" {
		params := &mcp.CallToolParams{
			Name: *callToolFlag,
		}
		if *callToolFlag == "read_docs" {
			if *pkgFlag == "" {
				log.Fatal("Error: --package is required for read_docs tool.")
			}
			args := map[string]any{
				"package": *pkgFlag,
			}
			if *symbolFlag != "" {
				args["symbol"] = *symbolFlag
			}
			params.Arguments = args
		}
		res, err := session.CallTool(ctx, params)
		if err != nil {
			log.Fatalf("CallTool failed: %v", err)
		}
		for _, content := range res.Content {
			if textContent, ok := content.(*mcp.TextContent); ok {
				log.Println(textContent.Text)
			}
		}
	} else {
		flag.Usage()
		os.Exit(1)
	}
}