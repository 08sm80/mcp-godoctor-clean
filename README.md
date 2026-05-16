# GoDoctor MCP Server

This project implements a Model Context Protocol (MCP) server in Go, exposing a set of tools that can be interacted with via an MCP client. It currently features a simple "hello_world" tool and a "read_docs" tool for Go package documentation.

## Project Structure

- `cmd/server/main.go`: The main entry point for the MCP server application.
- `cmd/client/main.go`: The main entry point for the MCP client application.
- `internal/tools/docs/docs.go`: Implements the `read_docs` MCP tool.
- `bin/`: This directory will contain the compiled `server` and `client` executables after building.
- `go.mod`: Go module definition file.

## Features

### `hello_world` Tool
A simple tool that returns the message "Hello, MCP world!".

### `read_docs` Tool
A tool that invokes the `go doc` shell command to retrieve documentation for Go packages and symbols. It takes a mandatory `package` argument and an optional `symbol` argument.

## Getting Started

### Prerequisites

- Go (version 1.22 or higher recommended)
- Git (for cloning the repository)

### Building the Project (Developer Perspective)

To build the server and client executables, follow these steps:

1.  **Clone the repository:**
    ```bash
    git clone <repository_url>
    cd <repository_name>
    ```

2.  **Download Go dependencies:**
    ```bash
    go mod tidy
    ```

3.  **Build the server executable:**
    ```bash
    go build -o ./bin/server ./cmd/server
    ```

4.  **Build the client executable:**
    ```bash
    go build -o ./bin/client ./cmd/client
    ```

After these steps, you will find the `server` and `client` executables in the `./bin/` directory.

### Running the Client and Using the Tools (User/Developer Perspective)

The client interacts with the server via the `CommandTransport`, effectively running the server as a child process.

1.  **List available tools:**
    To see a list of all tools exposed by the MCP server:
    ```bash
    ./bin/client --list-tools
    ```
    Expected output will include `hello_world` and `read_docs`.

2.  **Call the `hello_world` tool:**
    ```bash
    ./bin/client --call-tool "hello_world"
    ```
    Expected output: `Hello, MCP world!`

3.  **Call the `read_docs` tool:**

    *   **Retrieve documentation for a package:**
        ```bash
        ./bin/client --call-tool "read_docs" --package "fmt"
        ```
        This will display the documentation for Go's standard `fmt` package.

    *   **Retrieve documentation for a specific symbol within a package:**
        ```bash
        ./bin/client --call-tool "read_docs" --package "fmt" --symbol "Println"
        ```
        This will display the documentation specifically for the `fmt.Println` function.

    *   **Retrieve documentation for an external module:**
        ```bash
        ./bin/client --call-tool "read_docs" --package "github.com/modelcontextprotocol/go-sdk/mcp"
        ```
        This will display the documentation for the `mcp` package from the Go SDK.

### Verbose Logging and Error Handling (Developer Information)

The server is configured with verbose logging for startup and shutdown events, and the `hello_world` tool logs when it's called. The `read_docs` tool provides enhanced error messages that include the full command executed and the original error from the `go doc` process, aiding in debugging. These logs are printed to `os.Stderr`.

### Adding New Tools (Developer Information)

To add a new tool:
1.  Create a new Go package under `./internal/tools/` for your tool's logic.
2.  Implement a handler function and a `Tool()` function that returns an `mcp.Tool` definition (similar to `internal/tools/docs/docs.go`).
3.  Register your new tool with the server in `cmd/server/main.go` using `mcp.AddTool(server, yourtool.Tool(), yourtool.YourToolHandler)`.
4.  Rebuild both the server and client executables.
5.  Update the client if necessary to provide specific arguments for your new tool.
