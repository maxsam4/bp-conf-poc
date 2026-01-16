package types

import "errors"

var (
	ErrTxTooShort     = errors.New("transaction too short")
	ErrTxTooLarge     = errors.New("transaction too large")
	ErrInvalidHex     = errors.New("invalid hex encoding")
	ErrSidecarUnavail = errors.New("sidecar unavailable")
	ErrBorUnavail     = errors.New("bor unavailable")
	ErrNoSidecars     = errors.New("no sidecars configured")
)
