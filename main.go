// Command techo5-turn-jarvis is a TECHO5 add-on that gives the Dots' light ring Brent's "Jarvis" look
// for voice turns, drawn by the Dot itself (no Home Assistant round trip, so no ~1.7 s lag):
//
//   - listening: an ice-cyan scanner, two heads sweeping from the top down both sides and back
//   - thinking:  two gold comets orbiting opposite each other
//   - replying:  an ice-cyan standing wave (three bright lobes that swap with the three between them)
//
// It is a ring-only pack (no screen pictures), built from the techo5-turn-pulse sample. It sends the
// pack once after hello (turn.pack) and then only waits: the device plays it during turns.
//
// On the Dot, pick "Jarvis (add-on)" per phase in Wake word effect / Thinking effect / Replying effect.
// Choosing it only for Thinking and Replying keeps the Dot's own wake effect (Ice Scanner by day,
// Candle in the bedroom at night) as it is today.
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	path := os.Getenv(addonapi.EnvSocket)
	if path == "" {
		return fmt.Errorf("%s is not set: start it from the device, or from techo5-addon-fake", addonapi.EnvSocket)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	c, err := addonapi.Dial(ctx, path)
	if err != nil {
		cancel()
		return err
	}
	defer c.Close()
	if err := c.SetTurnPack(ctx, pack()); err != nil {
		cancel()
		return fmt.Errorf("pack: %w", err)
	}
	cancel()
	log.Printf("Jarvis ring look is set")
	// Nothing more to do: the device plays the look. Events are read so the connection stays healthy;
	// when it closes the add-on exits, the device starts it again, and it sends the pack again.
	for {
		select {
		case <-c.Events():
		case <-c.Done():
			return nil
		}
	}
}

// The colors of Brent's HA-driven look (automation jarvis_custom_ring), as rgb 0-255.
type rgb struct{ r, g, b float64 }

var (
	iceCyan = rgb{63, 208, 255}
	gold    = rgb{255, 176, 0}
)

const n = addonapi.RingSegments // 12, clockwise from the top

// hex is c at brightness k (0 to 1), as the ring's "rrggbb". Very dim values are left dark so the
// ring's off segments are really off.
func hex(c rgb, k float64) string {
	k = math.Max(0, math.Min(1, k))
	if k < 0.03 {
		return "000000"
	}
	return fmt.Sprintf("%02x%02x%02x", uint8(c.r*k+0.5), uint8(c.g*k+0.5), uint8(c.b*k+0.5))
}

// pack is the whole ring look.
func pack() addonapi.TurnPack {
	return addonapi.TurnPack{Ring: map[string]addonapi.TurnRing{
		addonapi.TurnListening: scanner(),
		addonapi.TurnThinking:  orbits(),
		addonapi.TurnReplying:  standingWave(),
	}}
}

// scanner: a head at segment p and its mirror at n-p sweep from the top (0) to the bottom (6) and
// back, with a short fading tail and a faint glow on the whole ring. 12 frames at 15 fps: one sweep
// down and up in 0.8 s.
func scanner() addonapi.TurnRing {
	r := addonapi.TurnRing{FPS: 15}
	half := n / 2
	for i := range n {
		p := i // 0..6 down, then 5..1 back up
		if p > half {
			p = n - p
		}
		f := make([]string, n)
		for j := range f {
			// distance along the ring from segment j to the nearer of the two heads
			d := math.Min(ringDist(j, p), ringDist(j, (n-p)%n))
			f[j] = hex(iceCyan, math.Max(0.08, math.Exp(-d*d/0.9)))
		}
		r.Frames = append(r.Frames, f)
	}
	return r
}

// orbits: two gold comets opposite each other going clockwise, tails fading over 4 segments, one
// segment a frame at 12 fps (one turn a second).
func orbits() addonapi.TurnRing {
	r := addonapi.TurnRing{FPS: 12}
	for i := range n {
		f := make([]string, n)
		for j := range f {
			k := 0.0
			for _, head := range []int{i, (i + n/2) % n} {
				behind := (head - j + n) % n // how far segment j trails this head
				k = math.Max(k, 1-float64(behind)/4)
			}
			f[j] = hex(gold, k)
		}
		r.Frames = append(r.Frames, f)
	}
	return r
}

// standingWave: brightness 0.5 + 0.5*sin(3θ)*cos(ωt) around the ring, three lobes that swell, fade
// and swap places with the nodes. 16 frames at 16 fps: one full swing a second.
func standingWave() addonapi.TurnRing {
	const frames = 16
	r := addonapi.TurnRing{FPS: 16}
	for t := range frames {
		w := math.Cos(2 * math.Pi * float64(t) / frames)
		f := make([]string, n)
		for j := range f {
			theta := 2 * math.Pi * float64(j) / n
			f[j] = hex(iceCyan, 0.15+0.85*(0.5+0.5*math.Sin(3*theta)*w))
		}
		r.Frames = append(r.Frames, f)
	}
	return r
}

// ringDist is the shorter way round the ring between segments a and b.
func ringDist(a, b int) float64 {
	d := (a - b + n) % n
	return float64(min(d, n-d))
}
