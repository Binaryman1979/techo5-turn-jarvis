# Answers for the TECHO5 "Submit an add-on" form

Form: https://github.com/HuskerMinion/techo5-addons/issues/new?template=submit-addon.yml

- Add-on name: Jarvis
- Add-on id: techo5-turn-jarvis
- Repository URL: https://github.com/Binaryman1979/techo5-turn-jarvis
- Author(s): Binaryman1979
- One-line summary: A light ring look for voice turns on the Dots: an ice-cyan scanner while listening, gold orbits while thinking, an ice-cyan standing wave while replying.
- What it does on the device: Sends one ring-only turn.pack (turn.style, 40 ring frames) after hello, then waits. It doesn't use the microphones, speaker, files or Home Assistant, and it never sees what is said.
- Devices it runs on: Echo Dot builds (Dot 2, Echo 2, Dot 3, Echo Input)
- Ports: none
- Does it need root? No
- What it downloads or sends over the network: Nothing. It only talks to the device's add-on socket.
- What it stores: Nothing.
- What does it write to storage, and how often? Nothing; the pack is kept in RAM by the daemon.
- License: MIT
- Release URL: https://github.com/Binaryman1979/techo5-turn-jarvis/releases/tag/v0.1.0
- How it was tested: go test (ValidTurnPack) and TECHO5's techo5-addon-fake with this addon.json; four Echo Dot 2nd gen units on dot-v1.0.93 are waiting to install it.
- Anything else: Ring-only pack (no screen phases); requires api1 and turn1, like techo5-turn-pulse.

## v0.2.0 update (for the catalog entry)

- Version: 0.2.0. Release URL: https://github.com/Binaryman1979/techo5-turn-jarvis/releases/tag/v0.2.0
- Capabilities: turn.style, voice.events (new). Requires: api1, turn1, voice1.
- Why voice.events: the replying look waits for the replying event's "audio": true (#962) and shows the
  standing wave only once the answer is heard; until then it keeps the thinking orbits. It reads only the
  voice state, never the words (no voice.transcripts).
- Still no microphone, speaker, files, network or Home Assistant access. Nothing stored.
- Tested: go test (pack validity for both replying looks; state machine for audio/idle/fallback).
