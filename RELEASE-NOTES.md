New
- Settings > Second radio shortcut: run a second copy of SliceTCI for another radio, with its own settings, TCI ports from 50011 and its own WSJT-X shortcuts (#5).
- The mouse wheel moves the TX Gain and RX Gain sliders, 1 dB per notch (#6).
- A Format box under TX Audio: Int16 mono (normal) or Float stereo.

Changed
- TX audio is now sent as Int16 mono, which gives the same RF output as DAX. In K0VM's test: DAX 56 W, Int16 mono 59 W, the old Float stereo 28 W (#4). **Your transmit output will be about 3 dB higher at the same TX gain, so check your power and ALC before operating.**

Fixed
- Possibly fixed: the WSJT-X frequency reverting after a change, reported by N8HRZ (#7). Not yet confirmed on a real radio.

Notes
- Updating from 0.6.x: use Settings > Check for updates.
- SmartLink is not yet supported.
