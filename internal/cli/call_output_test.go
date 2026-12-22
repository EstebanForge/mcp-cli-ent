package cli

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mcp-cli-ent/mcp-cli/internal/mcp"
)

func TestWriteToolResultJSONKeepsFullContentAndStructuredContent(t *testing.T) {
	longText := strings.Repeat("a", 500)
	result := &mcp.ToolResult{
		Content: []interface{}{
			map[string]interface{}{"type": "text", "text": longText},
		},
		StructuredContent: map[string]interface{}{"ok": true},
		IsError:           true,
	}

	var buf bytes.Buffer
	if err := writeToolResultJSON(&buf, result); err != nil {
		t.Fatalf("writeToolResultJSON: %v", err)
	}

	var decoded mcp.ToolResult
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("output is not valid JSON: %v\n%s", err, buf.String())
	}
	if !decoded.IsError {
		t.Fatal("isError = false, want true")
	}
	structured, ok := decoded.StructuredContent.(map[string]interface{})
	if !ok || structured["ok"] != true {
		t.Fatalf("structuredContent = %#v, want ok true", decoded.StructuredContent)
	}
	text := decoded.Content[0].(map[string]interface{})["text"].(string)
	if text != longText {
		t.Fatalf("text length = %d, want %d (must not truncate)", len(text), len(longText))
	}
}

func TestPrepareToolResultWithoutOutputFlagsPreservesData(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte("image-bytes"))
	result := &mcp.ToolResult{
		Content: []interface{}{
			map[string]interface{}{"type": "image", "mimeType": "image/png", "data": data},
		},
	}

	out, err := prepareToolResult(result, "", "")
	if err != nil {
		t.Fatalf("prepareToolResult: %v", err)
	}
	content := out.Content[0].(map[string]interface{})
	if content["data"] != data {
		t.Fatal("data field changed without output flags")
	}
}

func TestPrepareToolResultOutDirWritesBinaryAndReplacesData(t *testing.T) {
	raw := []byte("png-binary-payload")
	data := base64.StdEncoding.EncodeToString(raw)
	result := &mcp.ToolResult{
		Content: []interface{}{
			map[string]interface{}{"type": "image", "mimeType": "image/png", "data": data},
			map[string]interface{}{"type": "text", "text": "caption"},
		},
	}

	dir := t.TempDir()
	out, err := prepareToolResult(result, "", dir)
	if err != nil {
		t.Fatalf("prepareToolResult: %v", err)
	}

	content := out.Content[0].(map[string]interface{})
	if _, hasData := content["data"]; hasData {
		t.Fatal("data field must be removed after saving")
	}
	savedTo, ok := content["savedTo"].(string)
	if !ok || savedTo == "" {
		t.Fatalf("savedTo missing: %#v", content)
	}
	if filepath.Dir(savedTo) != dir {
		t.Fatalf("savedTo %q not in %q", savedTo, dir)
	}
	if filepath.Ext(savedTo) != ".png" {
		t.Fatalf("savedTo extension = %q, want .png", filepath.Ext(savedTo))
	}
	if got, err := os.ReadFile(savedTo); err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("saved file = %q, %v; want %q", got, err, raw)
	}
	if content["size"] != len(raw) {
		t.Fatalf("size = %v, want %d", content["size"], len(raw))
	}
	if out.Content[1].(map[string]interface{})["text"] != "caption" {
		t.Fatal("text content must be unchanged")
	}
}

func TestPrepareToolResultOutFileWritesSingleBinary(t *testing.T) {
	raw := []byte("single-payload")
	data := base64.StdEncoding.EncodeToString(raw)
	result := &mcp.ToolResult{
		Content: []interface{}{
			map[string]interface{}{"type": "audio", "mimeType": "audio/mpeg", "data": data},
		},
	}

	file := filepath.Join(t.TempDir(), "clip.mp3")
	out, err := prepareToolResult(result, file, "")
	if err != nil {
		t.Fatalf("prepareToolResult: %v", err)
	}
	content := out.Content[0].(map[string]interface{})
	if content["savedTo"] != file {
		t.Fatalf("savedTo = %v, want %s", content["savedTo"], file)
	}
	if got, err := os.ReadFile(file); err != nil || !bytes.Equal(got, raw) {
		t.Fatalf("saved file = %q, %v; want %q", got, err, raw)
	}
}

func TestPrepareToolResultOutFileRejectsMultipleBinaryBlocks(t *testing.T) {
	data := base64.StdEncoding.EncodeToString([]byte("x"))
	result := &mcp.ToolResult{
		Content: []interface{}{
			map[string]interface{}{"type": "image", "mimeType": "image/png", "data": data},
			map[string]interface{}{"type": "image", "mimeType": "image/png", "data": data},
		},
	}

	if _, err := prepareToolResult(result, filepath.Join(t.TempDir(), "one.png"), ""); err == nil {
		t.Fatal("expected error for multiple binary blocks with --out")
	}
}

func TestPrepareToolResultOutFileRejectsNoBinaryBlocks(t *testing.T) {
	result := &mcp.ToolResult{
		Content: []interface{}{map[string]interface{}{"type": "text", "text": "hello"}},
	}

	if _, err := prepareToolResult(result, filepath.Join(t.TempDir(), "one.png"), ""); err == nil {
		t.Fatal("expected error when --out has no binary content")
	}
}

func TestPrepareToolResultRejectsInvalidBase64(t *testing.T) {
	result := &mcp.ToolResult{
		Content: []interface{}{
			map[string]interface{}{"type": "image", "mimeType": "image/png", "data": "not base64!"},
		},
	}

	if _, err := prepareToolResult(result, "", t.TempDir()); err == nil {
		t.Fatal("expected error for invalid base64")
	}
}

func TestPrepareToolResultRejectsBothOutputFlags(t *testing.T) {
	result := &mcp.ToolResult{}
	if _, err := prepareToolResult(result, "a", "b"); err == nil {
		t.Fatal("expected error when both --out and --out-dir are set")
	}
}

func TestExtensionForMIME(t *testing.T) {
	cases := map[string]string{
		"image/png":                ".png",
		"image/jpeg":               ".jpg",
		"application/pdf":          ".pdf",
		"application/json":         ".json",
		"application/octet-stream": ".bin",
		"unknown/type":             ".bin",
		"":                         ".bin",
	}
	for mimeType, want := range cases {
		if got := extensionForMIME(mimeType); got != want {
			t.Errorf("extensionForMIME(%q) = %q, want %q", mimeType, got, want)
		}
	}
}
