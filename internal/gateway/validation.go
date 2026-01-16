package gateway

import (
	"encoding/hex"
	"strings"

	"github.com/user/bp-confs/internal/types"
)

func ValidateTx(rawTx []byte, cfg types.ValidationConfig) error {
	if len(rawTx) < cfg.MinTxSize {
		return types.ErrTxTooShort
	}
	if len(rawTx) > cfg.MaxTxSize {
		return types.ErrTxTooLarge
	}
	return nil
}

func ValidateHexString(hexStr string, cfg types.ValidationConfig) ([]byte, error) {
	// Remove 0x prefix if present
	hexStr = strings.TrimPrefix(hexStr, "0x")

	rawTx, err := hex.DecodeString(hexStr)
	if err != nil {
		return nil, types.ErrInvalidHex
	}

	if err := ValidateTx(rawTx, cfg); err != nil {
		return nil, err
	}

	return rawTx, nil
}
