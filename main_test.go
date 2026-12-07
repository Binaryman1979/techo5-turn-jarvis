package main

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The pack is what a Dot takes: a ring-only look with valid phases, 12 colors a frame, within the
// frame limit.
func TestThePackFits(t *testing.T) {
	p := pack()
	if err := addonapi.ValidTurnPack(&p, func(string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	total := 0
	for name, r := range p.Ring {
		total += len(r.Frames)
		t.Logf("%s: %d frames at %d fps", name, len(r.Frames), r.FPS)
	}
	t.Logf("%d of %d ring frames", total, addonapi.MaxRingFrames)
}
