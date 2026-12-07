# Jarvis ring look (TECHO5 add-on draft)

Draft made 2026-12-07 from TECHO5's sample add-on techo5-turn-pulse. It is not built or installed yet.

## What it does

It's a ring-only `turn.style` add-on for the Dots. It hands the Dot one ring look for voice turns.
The Dot then draws the look by itself, with no Home Assistant round trip, so the ~1.7 s lag of
`automation.jarvis_custom_ring` goes away.

| Phase | Look | Frames |
| --- | --- | --- |
| listening | ice-cyan scanner (3fd0ff): two heads sweep from the top down both sides and back | 12 @ 15 fps |
| thinking | two gold comets (ffb000) orbit opposite each other, 1 turn a second | 12 @ 12 fps |
| replying | ice-cyan standing wave: 3 bright lobes swap with the 3 between them | 16 @ 16 fps |

It asks for one capability only: `turn.style`. It never sees what is said and writes nothing to
storage.

### Limits compared with the HA-driven look

- A ring look has only listening, thinking and replying. When the turn ends, the ring goes back to
  its resting look, so the HA look's "done" white flash and fade and its "nothing heard" amber
  Heartbeat aren't part of it. HA could still paint those on the `assist_satellite` state going idle.
- Each phase loops a single animation, so thinking can't switch from Orbits to Helix after 3 s.
- The Dot's own signals (mute, timer ringing, failure, volume) still draw over the look.

## Why it isn't on the Dots yet

TECHO5 installs add-ons **only from its signed catalog**
([HuskerMinion/techo5-addons](https://github.com/HuskerMinion/techo5-addons)). A private add-on can't
be installed on the setup page. To use this one you would:

1. Put this folder in a GitHub repo of your own (public), for example `techo5-turn-jarvis`.
2. Build it, test it and attach the binaries and `addon.json` to a release `v0.1.0` (see below).
3. Submit it with the catalog's
   [Submit an add-on](https://github.com/HuskerMinion/techo5-addons/issues/new?template=submit-addon.yml)
   form and wait for it to be listed.
4. On each Dot's setup page (System → Add-ons), install **Jarvis**. Installing needs the button
   press on the Dot.

## Build and test (on the Mac; needs Go and the TECHO5 repo next to this folder)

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

## Home Assistant changes once it's installed (not done)

- On each Dot, set Thinking effect and Replying effect to **Jarvis (add-on)**. Leave the Wake word
  effect on Ice Scanner, so the bedroom Candle automation keeps working, or set it to Jarvis too.
- Turn off `automation.jarvis_custom_ring` (disable, don't delete), or cut it down to the done and
  nothing-heard flashes.
- Update `scene.jarvis_ring_classic_set_ice_comet_orbits_standing_wave` and the urgent-announcement
  restore if they should bring back the add-on look.
