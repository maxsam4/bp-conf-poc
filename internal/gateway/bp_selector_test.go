package gateway

import (
	"testing"

	"github.com/user/bp-confs/internal/types"
)

func TestBPSelector_ReturnsFirstSidecar(t *testing.T) {
	sidecars := []types.SidecarConfig{
		{Name: "bp-1", Address: "localhost:9000"},
		{Name: "bp-2", Address: "localhost:9001"},
	}

	selector := NewBPSelector(sidecars)
	selected := selector.GetActiveBP()

	if selected.Name != "bp-1" {
		t.Errorf("expected bp-1, got %s", selected.Name)
	}
}

func TestBPSelector_NoSidecars(t *testing.T) {
	selector := NewBPSelector([]types.SidecarConfig{})
	selected := selector.GetActiveBP()

	if selected != nil {
		t.Error("expected nil when no sidecars configured")
	}
}
