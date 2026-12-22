package mcp

import (
	"encoding/json"
	"testing"
)

func TestToolResultJSONKeepsStructuredContentAndIsError(t *testing.T) {
	result := ToolResult{
		Content:           []interface{}{map[string]interface{}{"type": "text", "text": "hello"}},
		StructuredContent: map[string]interface{}{"count": 2},
		IsError:           true,
	}

	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded["isError"] != true {
		t.Fatalf("isError = %v, want true", decoded["isError"])
	}
	structured, ok := decoded["structuredContent"].(map[string]interface{})
	if !ok || structured["count"] != float64(2) {
		t.Fatalf("structuredContent = %#v, want count 2", decoded["structuredContent"])
	}
}

func TestToolResultJSONIncludesFalseIsError(t *testing.T) {
	data, err := json.Marshal(ToolResult{Content: []interface{}{}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if v, ok := decoded["isError"]; !ok || v != false {
		t.Fatalf("isError present = %v value = %v, want present false", ok, v)
	}
}
