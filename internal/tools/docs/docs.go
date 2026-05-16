package docs

import (
	"bytes"
	"context"
	"os/exec"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ReadDocsArgs defines the arguments for the read_docs tool.
type ReadDocsArgs struct {
	Package string `json:"package" jsonschema:"the Go package to read documentation for, e.g., fmt or github.com/modelcontextprotocol/go-sdk/mcp"`
	Symbol  string `json:"symbol,omitempty" jsonschema:"optional: a specific symbol within the package, e.g., Println"`
}

// ReadDocsToolHandler implements the read_docs tool.
func ReadDocsToolHandler(ctx context.Context, req *mcp.CallToolRequest, args ReadDocsArgs) (*mcp.CallToolResult, any, error) {
	var cmdArgs []string
	if args.Symbol != "" {
		cmdArgs = []string{args.Package + "." + args.Symbol}
	} else {
		cmdArgs = []string{args.Package}
	}

	cmd := exec.Command("go", append([]string{"doc"}, cmdArgs...)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		fullCmd := strings.Join(cmd.Args, " ")
		errMsg := "Error executing command '" + fullCmd + "': " + strings.TrimSpace(stderr.String()) + ". Original error: " + err.Error()
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: errMsg},
			},
		}, nil, err
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: stdout.String()},
		},
	}, nil, nil
}

// Tool returns the MCP Tool definition for read_docs.
func Tool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_docs",
		Description: "Reads Go documentation for a given package and optional symbol.",
	}
}