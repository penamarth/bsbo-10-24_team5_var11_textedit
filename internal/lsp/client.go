// Package lsp connects the editor's in-memory Typst document to Tinymist.
package lsp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/penamarth/bsbo-10-24_team5_var11_textedit/internal/calllog"
)

type object = map[string]any

type stdio struct {
	io.Reader
	io.WriteCloser
}

type client struct {
	cmd     *exec.Cmd
	rpc     *jsonrpc2.Conn
	uri     string
	version int
	text    string
}

func fileURI(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}

func startClient(path string) (*client, error) {
	cmd := exec.Command("tinymist")
	cmd.Dir = filepath.Dir(path)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	stream := jsonrpc2.NewBufferedStream(stdio{out, in}, jsonrpc2.VSCodeObjectCodec{})
	handler := jsonrpc2.HandlerWithError(func(_ context.Context, _ *jsonrpc2.Conn, r *jsonrpc2.Request) (any, error) {
		if r.Notif {
			return nil, nil
		}
		return nil, &jsonrpc2.Error{Code: jsonrpc2.CodeMethodNotFound, Message: r.Method}
	})
	rpc := jsonrpc2.NewConn(context.Background(), stream, handler, jsonrpc2.SetLogger(log.New(io.Discard, "", 0)))
	return &client{cmd: cmd, rpc: rpc, uri: fileURI(path)}, nil
}

func (c *client) sync(ctx context.Context, text string) error {
	if c.version == 0 {
		params := object{
			"processId": os.Getpid(), "rootUri": fileURI(c.cmd.Dir),
			"capabilities": object{
				"general":      object{"positionEncodings": []string{"utf-16"}},
				"textDocument": object{"hover": object{"contentFormat": []string{"plaintext", "markdown"}}},
			},
			"initializationOptions": object{"exportPdf": "never"},
		}
		var init struct {
			Capabilities struct{ PositionEncoding string }
		}
		if err := c.rpc.Call(ctx, "initialize", params, &init); err != nil {
			return err
		}
		if enc := init.Capabilities.PositionEncoding; enc != "" && enc != "utf-16" {
			return fmt.Errorf("неподдерживаемая кодировка позиций %q", enc)
		}
		if err := c.rpc.Notify(ctx, "initialized", object{}); err != nil {
			return err
		}
		doc := object{"uri": c.uri, "languageId": "typst", "version": 1, "text": text}
		if err := c.rpc.Notify(ctx, "textDocument/didOpen", object{"textDocument": doc}); err != nil {
			return err
		}
		c.version, c.text = 1, text
		return nil
	}
	if text == c.text {
		return nil
	}
	// Tinymist requests incremental synchronization. Replace the previous
	// document range in one change, including any coalesced editor updates.
	change := object{"range": Range{End: positionAt(c.text, len(c.text))}, "text": text}
	params := object{"textDocument": object{"uri": c.uri, "version": c.version + 1}, "contentChanges": []object{change}}
	if err := c.rpc.Notify(ctx, "textDocument/didChange", params); err != nil {
		return err
	}
	c.version++
	c.text = text
	return nil
}

func (c *client) query(ctx context.Context, q work) (Result, error) {
	if q.reply != nil {
		calllog.Call("client.query(ctx context.Context, q work)")
	}

	source := q.doc.Text()
	if err := c.sync(ctx, source); err != nil {
		return Result{}, err
	}
	if q.reply == nil {
		return Result{}, nil
	}
	if q.offset < 0 || q.offset > len(source) || (q.offset < len(source) && !utf8.RuneStart(source[q.offset])) {
		return Result{}, fmt.Errorf("курсор за границей символа или документа")
	}
	params := object{"textDocument": object{"uri": c.uri}, "position": positionAt(source, q.offset)}
	var raw json.RawMessage
	if err := c.rpc.Call(ctx, string(q.method), params, &raw); err != nil {
		return Result{}, err
	}
	if q.method == Hover {
		var h struct{ Contents json.RawMessage }
		if err := json.Unmarshal(raw, &h); err != nil {
			return Result{}, err
		}
		return Result{Hint: hoverText(h.Contents)}, nil
	}
	items, err := completions(raw, source, q.offset)
	return Result{Items: items}, err
}

func (c *client) kill() { _ = c.cmd.Process.Kill() }

func (c *client) close() {
	calllog.Call("client.close()")

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	stop := context.AfterFunc(ctx, c.kill)
	defer stop()
	if c.version > 0 {
		_ = c.rpc.Notify(ctx, "textDocument/didClose", object{"textDocument": object{"uri": c.uri}})
		if c.rpc.Call(ctx, "shutdown", nil, nil) == nil {
			_ = c.rpc.Notify(ctx, "exit", nil)
		}
	}
	_ = c.rpc.Close()
	_ = c.cmd.Wait()
}
