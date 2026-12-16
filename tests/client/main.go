package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	if len(os.Args) < 4 {
		log.Fatal("usage: client <server> <tool> <arguments-json> [server-args...]")
	}
	if err := call(os.Args[1], os.Args[2], json.RawMessage(os.Args[3]), os.Args[4:]); err != nil {
		log.Fatal(err)
	}
}

// A fresh server per call makes every subsequent read exercise on-disk persistence.
func call(server, tool string, args json.RawMessage, serverArgs []string) (err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, server, serverArgs...)
	cmd.Stderr = os.Stderr
	client := mcp.NewClient(&mcp.Implementation{Name: "qlink-e2e", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{Command: cmd}, nil)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, session.Close()) }()

	request := &mcp.CallToolParams{Name: tool, Arguments: args}
	response, err := session.CallTool(ctx, request)
	entry := map[string]any{"request": request, "response": response}
	if err != nil {
		entry["error"] = err.Error()
	}
	return errors.Join(err, json.NewEncoder(os.Stdout).Encode(entry))
}
