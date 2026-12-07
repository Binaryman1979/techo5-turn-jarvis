# Answers for the TECHO5 "Submit an add-on" form

Form: https://github.com/HuskerMinion/techo5-addons/issues/new?template=submit-addon.yml
Replace YOUR-GITHUB-NAME and fill in "How it was tested" after the fake-daemon test.

- Add-on name: Jarvis
- Add-on id: techo5-turn-jarvis
- Repository URL: https://github.com/YOUR-GITHUB-NAME/techo5-turn-jarvis
- Author(s): YOUR-GITHUB-NAME
- One-line summary: A light ring look for voice turns on the Dots: an ice-cyan scanner while listening, gold orbits while thinking, an ice-cyan standing wave while replying.
- What it does on the device: Sends one ring-only turn.pack (turn.style, 40 ring frames) after hello, then waits. It doesn't use the microphones, speaker, files or Home Assistant, and it never sees what is said.
- Devices it runs on: Echo Dot builds (Dot 2, Echo 2, Dot 3, Echo Input)
- Ports: none
- Does it need root? No
- What it downloads or sends over the network: Nothing. It only talks to the device's add-on socket.
- What it stores: Nothing.
- What does it write to storage, and how often? Nothing; the pack is kept in RAM by the daemon.
- License: MIT
- Release URL: https://github.com/YOUR-GITHUB-NAME/techo5-turn-jarvis/releases/tag/v0.1.0
- How it was tested: go test (ValidTurnPack) and TECHO5's techo5-addon-fake with this addon.json; four Echo Dot 2nd gen units on dot-v1.0.93 are waiting to install it.
- Anything else: Ring-only pack (no screen phases); requires api1 and turn1, like techo5-turn-pulse.
