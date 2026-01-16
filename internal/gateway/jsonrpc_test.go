package gateway

import (
	"encoding/json"
	"testing"
)

func TestParseJSONRPCRequest_Valid(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"bpconf_sendRawTransaction","params":["0x1234567890abcdef1234567890abcdef12345678"]}`

	req, err := ParseJSONRPCRequest([]byte(body))
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if req.Method != "bpconf_sendRawTransaction" {
		t.Errorf("unexpected method: %s", req.Method)
	}
	if req.ID != json.Number("1") {
		t.Errorf("unexpected id: %v", req.ID)
	}
}

func TestParseJSONRPCRequest_InvalidMethod(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"eth_sendRawTransaction","params":["0x1234"]}`

	_, err := ParseJSONRPCRequest([]byte(body))
	if err != ErrMethodNotFound {
		t.Errorf("expected ErrMethodNotFound, got %v", err)
	}
}

func TestParseJSONRPCRequest_InvalidJSON(t *testing.T) {
	body := `{invalid}`

	_, err := ParseJSONRPCRequest([]byte(body))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestParseJSONRPCRequest_MissingParams(t *testing.T) {
	body := `{"jsonrpc":"2.0","id":1,"method":"bpconf_sendRawTransaction","params":[]}`

	_, err := ParseJSONRPCRequest([]byte(body))
	if err != ErrInvalidParams {
		t.Errorf("expected ErrInvalidParams, got %v", err)
	}
}

func TestBuildJSONRPCResponse_Success(t *testing.T) {
	result := map[string]interface{}{
		"txHash": "0xabcdef",
		"status": "ACCEPTED",
	}

	resp := BuildJSONRPCResponse(json.Number("1"), result, nil)

	if resp.Error != nil {
		t.Error("expected no error")
	}
	if resp.ID != json.Number("1") {
		t.Errorf("unexpected id: %v", resp.ID)
	}
}

func TestBuildJSONRPCResponse_Error(t *testing.T) {
	rpcErr := &JSONRPCError{Code: -32602, Message: "tx too large"}

	resp := BuildJSONRPCResponse(json.Number("1"), nil, rpcErr)

	if resp.Error == nil {
		t.Error("expected error")
	}
	if resp.Error.Code != -32602 {
		t.Errorf("unexpected error code: %d", resp.Error.Code)
	}
}
