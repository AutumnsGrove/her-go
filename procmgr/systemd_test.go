package procmgr

import (
	"strings"
	"testing"
)

// House standard 2.17 (her-go#110): the 2 GB potato cannot absorb a runaway bot or its TTS sidecar,
// so the generated systemd unit must carry a soft and hard memory bound.
func TestSystemdUnitBoundsMemory(t *testing.T) {
	for _, want := range []string{"MemoryHigh=256M", "MemoryMax=384M"} {
		if !strings.Contains(unitTemplate, want) {
			t.Errorf("systemd unit template is missing %s; a leak could take the potato down", want)
		}
	}
}
