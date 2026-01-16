package gateway

import "github.com/user/bp-confs/internal/types"

type BPSelector struct {
	sidecars []types.SidecarConfig
}

func NewBPSelector(sidecars []types.SidecarConfig) *BPSelector {
	return &BPSelector{sidecars: sidecars}
}

// GetActiveBP returns the active block producer's sidecar.
// Placeholder implementation: always returns the first configured sidecar.
func (s *BPSelector) GetActiveBP() *types.SidecarConfig {
	if len(s.sidecars) == 0 {
		return nil
	}
	return &s.sidecars[0]
}
