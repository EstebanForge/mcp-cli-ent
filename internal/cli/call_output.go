package cli

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/mcp-cli-ent/mcp-cli/internal/mcp"
)

var (
	callOutFile string
	callOutDir  string
)

func init() {
	callToolCmd.Flags().StringVar(&callOutFile, "out", "", "write a single binary content block to this file")
	callToolCmd.Flags().StringVar(&callOutDir, "out-dir", "", "write binary content blocks to this directory")
	callToolCmd.SilenceUsage = true
}

// prepareToolResult saves binary content blocks to disk when output flags are
// set. Saved blocks keep their MCP fields but replace data/blob with savedTo
// and size so stdout never carries base64 payloads.
func prepareToolResult(result *mcp.ToolResult, outFile, outDir string) (*mcp.ToolResult, error) {
	if outFile != "" && outDir != "" {
		return nil, errors.New("--out and --out-dir are mutually exclusive")
	}
	if result == nil || (outFile == "" && outDir == "") {
		return result, nil
	}
	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return nil, fmt.Errorf("create output directory: %w", err)
		}
	}

	prepared := *result
	prepared.Content = make([]interface{}, len(result.Content))
	savedCount := 0
	for i, item := range result.Content {
		contentMap, ok := item.(map[string]interface{})
		if !ok {
			prepared.Content[i] = item
			continue
		}
		updated, err := saveContentBlock(contentMap, i, outFile, outDir, &savedCount)
		if err != nil {
			return nil, err
		}
		prepared.Content[i] = updated
	}
	if outFile != "" && savedCount == 0 {
		return nil, errors.New("no binary content to write to --out")
	}
	return &prepared, nil
}

func saveContentBlock(content map[string]interface{}, index int, outFile, outDir string, savedCount *int) (map[string]interface{}, error) {
	target := content
	nested := false
	sourceKey := ""
	mimeType, _ := content["mimeType"].(string)

	if _, ok := content["data"].(string); ok {
		sourceKey = "data"
	} else if _, ok := content["blob"].(string); ok {
		sourceKey = "blob"
	} else if resource, ok := content["resource"].(map[string]interface{}); ok {
		if _, ok := resource["blob"].(string); ok {
			target = resource
			nested = true
			sourceKey = "blob"
			if mt, ok := resource["mimeType"].(string); ok {
				mimeType = mt
			}
		}
	}
	if sourceKey == "" {
		return content, nil
	}
	if outFile != "" && *savedCount > 0 {
		return nil, errors.New("multiple binary content blocks; use --out-dir instead of --out")
	}

	decoded, err := decodeBase64(target[sourceKey].(string))
	if err != nil {
		return nil, fmt.Errorf("content %d: %w", index+1, err)
	}

	dest := outFile
	if outDir != "" {
		dest = filepath.Join(outDir, fmt.Sprintf("content-%d%s", index+1, extensionForMIME(mimeType)))
	}
	if err := os.WriteFile(dest, decoded, 0o644); err != nil {
		return nil, fmt.Errorf("write %s: %w", dest, err)
	}
	*savedCount = *savedCount + 1

	clonedTarget := cloneMap(target)
	delete(clonedTarget, sourceKey)
	clonedTarget["savedTo"] = dest
	clonedTarget["size"] = len(decoded)
	if !nested {
		return clonedTarget, nil
	}
	clonedContent := cloneMap(content)
	clonedContent["resource"] = clonedTarget
	return clonedContent, nil
}

func cloneMap(src map[string]interface{}) map[string]interface{} {
	dst := make(map[string]interface{}, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func decodeBase64(s string) ([]byte, error) {
	if decoded, err := base64.StdEncoding.DecodeString(s); err == nil {
		return decoded, nil
	}
	if decoded, err := base64.RawStdEncoding.DecodeString(s); err == nil {
		return decoded, nil
	}
	return nil, errors.New("invalid base64 data")
}

func extensionForMIME(mimeType string) string {
	mt, _, err := mime.ParseMediaType(mimeType)
	if err != nil {
		mt = mimeType
	}
	switch strings.ToLower(strings.TrimSpace(mt)) {
	case "image/png":
		return ".png"
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	case "image/svg+xml":
		return ".svg"
	case "image/bmp":
		return ".bmp"
	case "image/tiff":
		return ".tiff"
	case "application/pdf":
		return ".pdf"
	case "application/json":
		return ".json"
	case "application/zip":
		return ".zip"
	case "text/plain":
		return ".txt"
	case "text/csv":
		return ".csv"
	case "text/html":
		return ".html"
	case "audio/mpeg":
		return ".mp3"
	case "audio/wav", "audio/x-wav":
		return ".wav"
	case "audio/ogg":
		return ".ogg"
	case "audio/webm":
		return ".webm"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/quicktime":
		return ".mov"
	default:
		return ".bin"
	}
}

func writeToolResultJSON(w io.Writer, result *mcp.ToolResult) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

// callError writes a machine-readable error envelope in JSON mode so stdout
// stays parseable, then returns the error for a non-zero exit.
func callError(code, format string, args ...interface{}) error {
	msg := fmt.Sprintf(format, args...)
	if !humanOutput {
		_ = encodeErrorJSON(code, "%s", msg)
	} else {
		fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	}
	return errors.New(msg)
}
