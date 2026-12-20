package main

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The pack is what a Dot takes: a ring-only look with valid phases, 12 colors a frame, within the
// frame limit.
func TestThePackFits(t *testing.T) {
	for _, wave := range []bool{false, true} {
		testPackFits(t, wave)
	}
}

func testPackFits(t *testing.T, wave bool) {
	p := pack(wave)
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

// The replying look follows the voice events: orbits when the answer is handed over, the wave once it
// sounds, orbits again for the next turn; a reply that never says it sounds gets the wave on the
// fallback clock.
func TestReplyingSwapsOnAudio(t *testing.T) {
	s := &swapper{}
	step := func(state string, audio, wantWave, wantChanged, wantArm bool) {
		t.Helper()
		w, c, a := s.voice(addonapi.VoiceEvent{State: state, Audio: audio})
		if w != wantWave || c != wantChanged || a != wantArm {
			t.Fatalf("%s audio=%v: got wave=%v changed=%v arm=%v", state, audio, w, c, a)
		}
	}
	step(addonapi.VoiceListening, false, false, false, false)
	step(addonapi.VoiceThinking, false, false, false, false)
	step(addonapi.VoiceReplying, false, false, false, true) // handed over: still orbits
	step(addonapi.VoiceReplying, true, true, true, false)   // heard: wave
	step(addonapi.VoiceIdle, false, false, true, false)     // back to orbits for the next turn
	step(addonapi.VoiceReplying, false, false, false, true)
	if !s.timeout() {
		t.Fatal("fallback should start the wave")
	}
	if s.timeout() {
		t.Fatal("fallback should fire once")
	}
	step(addonapi.VoiceIdle, false, false, true, false)
	step(addonapi.VoiceListening, false, false, false, false)
	if s.timeout() {
		t.Fatal("no fallback outside a replying phase")
	}
}
