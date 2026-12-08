Test build for issues #4, #5 and #6. Not a normal release.

Run the downloaded exe directly. Quit your normal SliceTCI first (they share settings).

**#4 TX level.** A new **Format** box under TX Audio picks how audio is sent to the radio. Into a dummy load, send the same steady tone at the same SmartSDR level meter reading three ways and note the watts:

1. DAX
2. SliceTCI, Format = Float stereo (normal)
3. SliceTCI, Format = Int16 mono (test)

**#5 Two radios.** Open Settings and click **Second radio shortcut**. The second copy has its own settings, TCI ports from 50011, and its own WSJT-X shortcuts. Connect each copy to a different radio.

**#6 Mouse wheel.** Roll the wheel over the TX Gain or RX Gain slider: 1 dB per notch.
