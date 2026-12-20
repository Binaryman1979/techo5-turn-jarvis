# Jarvis, a light ring look for TECHO5 Dots

A TECHO5 add-on based on TECHO5's sample add-on techo5-turn-pulse.

## What it does

It's a ring-only `turn.style` add-on for the Dots. It hands the Dot one ring look for voice turns.
The Dot then draws the look by itself, with no Home Assistant round trip, so it starts with no lag
(a ring look driven from a Home Assistant automation landed about 1.7 s late here).

| Phase | Look | Frames |
| --- | --- | --- |
| listening | ice-cyan scanner (3fd0ff): two heads sweep from the top down both sides and back | 12 @ 15 fps |
| thinking | two gold comets (ffb000) orbit opposite each other, 1 turn a second | 12 @ 12 fps |
| replying | gold orbits until Jarvis is actually heard, then the ice-cyan standing wave: 3 bright lobes swap with the 3 between them | 12 @ 12 fps, then 16 @ 16 fps |

It asks for two capabilities: `turn.style` (the look) and, since v0.2.0, `voice.events` (when a turn is
listening, thinking or replying, never what is said). The replying event comes again with
`"audio": true` when the answer reaches the speaker (TECHO5 v1.6.73 / dot-v1.0.100, #962); the add-on
then sends the pack again with the wave as the replying look. The Dot reads a look's frames afresh every
frame, so the wave starts at once. A reply with no sound keeps the orbits; on older firmware, which
never says `audio`, the wave starts 3 s into the reply. It writes nothing to storage.

### Limits

- A ring look has only listening, thinking and replying. When the turn ends, the ring goes back to
  its resting look, so a "done" flash or a "nothing heard" signal isn't part of it. A Home
  Assistant automation can still paint those when the `assist_satellite` state goes back to idle.
- Each phase loops a single animation, so thinking can't switch from Orbits to Helix after 3 s.
- The Dot's own signals (mute, timer ringing, failure, volume) still draw over the look.

## Install

Jarvis is in TECHO5's add-on catalog. On each Dot's setup page, open **System → Add-ons**, install
**Jarvis** and press the Dot's action button to allow it. Then choose **Jarvis** in the Dot's Wake word
effect, Thinking effect or Replying effect list. Chosen as the Wake word effect with the other two on
Default, it plays all three phases. Chosen in one list, it plays only that phase.

## Build and test (needs Go; the fake daemon needs the TECHO5 repo next to this folder)

```
cd techo5-turn-jarvis
go mod tidy                      # fetches github.com/HuskerMinion/techo5/echod
go test ./...                    # checks the pack the way a Dot does (ValidTurnPack)
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags "-s -w" -o techo5-turn-jarvis-arm .
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "-s -w" -o techo5-turn-jarvis-arm64 .
```

The Dot 2nd gen uses the `arm` build. To try it without a device, run TECHO5's fake daemon:

```
cd techo5/echod
go run ./cmd/techo5-addon-fake -manifest ../../techo5-turn-jarvis/addon.json -- ../../techo5-turn-jarvis/techo5-turn-jarvis
```

Releases are built by GitHub Actions (`.github/workflows/release.yml`) when a tag like `v0.1.0` is pushed.

## License

MIT

## Release v0.2.0 (wave starts when Jarvis is heard)

On the Mac, in this folder:

1. `go get github.com/HuskerMinion/techo5/echod@main && go mod tidy` (needs the API from 12/11 or later:
   `VoiceEvent.Audio`).
2. `go test ./...` (TestThePackFits, TestReplyingSwapsOnAudio).
3. Build for the Dot (ARMv7) as for v0.1.0, commit, tag `v0.2.0` and make the GitHub release in
   Binaryman1979/techo5-turn-jarvis with the binary attached.
4. Catalog: update the entry in HuskerMinion/techo5-addons: version 0.2.0, the new release URL,
   capabilities `turn.style` + `voice.events`, requires `api1`, `turn1`, `voice1` (see SUBMISSION.md).
   The new capability will be shown to the owner on update.
5. When the catalog has it, each Dot's update entity (`update.*_dot_add_on_jarvis`) offers 0.2.0.
   Install on one Dot first and ask Jarvis something slow ("what's the weather this week"): the ring should
   stay gold until the voice starts, then turn to the cyan wave.
