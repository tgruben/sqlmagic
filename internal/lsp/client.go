package lsp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"

	"github.com/sourcegraph/jsonrpc2"
)

type Config struct {
	Driver         string
	DataSourceName string
	Command        string
	ConnectionName string
}

type Client struct {
	conn        *jsonrpc2.Conn
	cmd         *exec.Cmd
	stdin       io.WriteCloser
	uri         string
	version     int
	mu          sync.Mutex
	diagnostics chan []Diagnostic
}

type rwc struct {
	reader io.ReadCloser
	writer io.WriteCloser
}

func (r rwc) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func (r rwc) Write(p []byte) (int, error) {
	return r.writer.Write(p)
}

func (r rwc) Close() error {
	_ = r.writer.Close()
	return r.reader.Close()
}

func Start(ctx context.Context, cfg Config, initialText string) (*Client, error) {
	if cfg.Command == "" {
		cfg.Command = "sqls"
	}

	cmd := exec.CommandContext(ctx, cfg.Command)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	stream := jsonrpc2.NewBufferedStream(rwc{reader: stdout, writer: stdin}, jsonrpc2.VSCodeObjectCodec{})

	client := &Client{
		cmd:         cmd,
		stdin:       stdin,
		uri:         "file:///sqlmagic.sql",
		diagnostics: make(chan []Diagnostic, 4),
	}

	h := jsonrpc2.HandlerWithError(func(ctx context.Context, conn *jsonrpc2.Conn, req *jsonrpc2.Request) (interface{}, error) {
		if req.Method == "textDocument/publishDiagnostics" {
			var payload struct {
				Diagnostics []Diagnostic `json:"diagnostics"`
			}
			if err := json.Unmarshal(*req.Params, &payload); err != nil {
				return nil, err
			}
			select {
			case client.diagnostics <- payload.Diagnostics:
			default:
			}
			return nil, nil
		}
		return nil, nil
	})

	client.conn = jsonrpc2.NewConn(ctx, stream, h)

	if err := client.initialize(ctx, cfg); err != nil {
		client.Shutdown()
		return nil, err
	}
	if err := client.didOpen(ctx, initialText); err != nil {
		client.Shutdown()
		return nil, err
	}

	return client, nil
}

func (c *Client) initialize(ctx context.Context, cfg Config) error {
	params := map[string]any{
		"processId":    nil,
		"rootUri":      nil,
		"capabilities": map[string]any{},
		"settings": map[string]any{
			"sqls": map[string]any{
				"connections": []map[string]any{
					{
						"driver":         cfg.Driver,
						"dataSourceName": cfg.DataSourceName,
						"name":           cfg.ConnectionName,
					},
				},
			},
		},
	}

	var result map[string]any
	if err := c.conn.Call(ctx, "initialize", params, &result); err != nil {
		return err
	}

	return c.conn.Notify(ctx, "initialized", map[string]any{})
}

func (c *Client) didOpen(ctx context.Context, text string) error {
	params := map[string]any{
		"textDocument": map[string]any{
			"uri":        c.uri,
			"languageId": "sql",
			"version":    c.version,
			"text":       text,
		},
	}
	return c.conn.Notify(ctx, "textDocument/didOpen", params)
}

func (c *Client) DidChange(ctx context.Context, text string) error {
	c.mu.Lock()
	c.version++
	version := c.version
	c.mu.Unlock()

	params := map[string]any{
		"textDocument": map[string]any{
			"uri":     c.uri,
			"version": version,
		},
		"contentChanges": []map[string]any{
			{"text": text},
		},
	}
	return c.conn.Notify(ctx, "textDocument/didChange", params)
}

func (c *Client) Completions(ctx context.Context, text string, line, character int) ([]CompletionItem, error) {
	if err := c.DidChange(ctx, text); err != nil {
		return nil, err
	}

	params := map[string]any{
		"textDocument": map[string]any{"uri": c.uri},
		"position":     map[string]any{"line": line, "character": character},
	}

	var raw json.RawMessage
	if err := c.conn.Call(ctx, "textDocument/completion", params, &raw); err != nil {
		return nil, err
	}

	var list CompletionList
	if err := json.Unmarshal(raw, &list); err == nil && len(list.Items) > 0 {
		return list.Items, nil
	}

	var items []CompletionItem
	if err := json.Unmarshal(raw, &items); err == nil {
		return items, nil
	}

	return nil, errors.New("unexpected completion response")
}

func (c *Client) Diagnostics() <-chan []Diagnostic {
	return c.diagnostics
}

func (c *Client) Shutdown() error {
	if c == nil {
		return nil
	}
	if c.conn != nil {
		_ = c.conn.Notify(context.Background(), "shutdown", nil)
		_ = c.conn.Notify(context.Background(), "exit", nil)
		c.conn.Close()
	}
	if c.cmd != nil && c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
	return nil
}

func (c *Client) Wait() error {
	if c == nil || c.cmd == nil {
		return nil
	}
	return c.cmd.Wait()
}

func (c *Client) EnsureHealthy() error {
	if c == nil || c.cmd == nil {
		return errors.New("sqls not running")
	}
	if c.cmd.ProcessState != nil && c.cmd.ProcessState.Exited() {
		return fmt.Errorf("sqls exited")
	}
	return nil
}
