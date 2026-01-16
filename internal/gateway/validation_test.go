package gateway

import (
	"strings"
	"testing"

	"github.com/user/bp-confs/internal/types"
)

func TestValidateTx_ValidHex(t *testing.T) {
	// 20 bytes of valid tx data
	rawTx := make([]byte, 20)
	for i := range rawTx {
		rawTx[i] = byte(i)
	}

	err := ValidateTx(rawTx, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestValidateTx_TooShort(t *testing.T) {
	rawTx := make([]byte, 5)

	err := ValidateTx(rawTx, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != types.ErrTxTooShort {
		t.Errorf("expected ErrTxTooShort, got %v", err)
	}
}

func TestValidateTx_TooLarge(t *testing.T) {
	rawTx := make([]byte, 200000)

	err := ValidateTx(rawTx, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != types.ErrTxTooLarge {
		t.Errorf("expected ErrTxTooLarge, got %v", err)
	}
}

func TestValidateHexString_Valid(t *testing.T) {
	hexStr := "0x1234567890abcdef1234567890abcdef12345678"

	rawTx, err := ValidateHexString(hexStr, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if len(rawTx) != 20 {
		t.Errorf("expected 20 bytes, got %d", len(rawTx))
	}
}

func TestValidateHexString_InvalidHex(t *testing.T) {
	hexStr := "0xGGGG"

	_, err := ValidateHexString(hexStr, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != types.ErrInvalidHex {
		t.Errorf("expected ErrInvalidHex, got %v", err)
	}
}

func TestValidateHexString_NoPrefix(t *testing.T) {
	hexStr := strings.Repeat("ab", 20)

	rawTx, err := ValidateHexString(hexStr, types.ValidationConfig{MinTxSize: 10, MaxTxSize: 131072})
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if len(rawTx) != 20 {
		t.Errorf("expected 20 bytes, got %d", len(rawTx))
	}
}
