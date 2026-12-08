Test build. Not a normal release, so the in-app updater will not offer it.

Quit your normal SliceTCI first (they share settings), then run the downloaded exe directly. Do not use **Install to Program Files**. The window title should read SliceTCI 0.6.9.1. Windows may warn about an unknown publisher.

**New in this build: WSJT-X frequency reverting.** Change frequency in WSJT-X, especially on slices that are not the TX slice, including band changes. WSJT-X should stay on the new frequency. If it still reverts, tick **Capture TCI/API traffic**, repeat it, and send the log (Log window, **Folder** button).

**#4 TX level.** The **Format** box under TX Audio picks how audio is sent to the radio. Into a dummy load, send the same steady tone at the same SmartSDR level meter reading three ways and note the watts:

1. DAX
2. SliceTCI, Format = Float stereo (normal)
3. SliceTCI, Format = Int16 mono (test)

**#5 Two radios.** Open Settings and click **Second radio shortcut**. The second copy has its own settings, TCI ports from 50011, and its own WSJT-X shortcuts. Connect each copy to a different radio.

**#6 Mouse wheel.** Roll the wheel over the TX Gain or RX Gain slider: 1 dB per notch.
