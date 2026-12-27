<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>Wired speakers. Wireless music.</strong></p>
<p align="center">Stream music to speakers on your fnOS NAS with classic AirPlay, DLNA or Xiaomi MiPlay (experimental).</p>
<p align="center"><a href="https://heysound.github.io/">HeySound</a> · <a href="README.md">简体中文</a> · <a href="https://www.bilibili.com/video/BV1CW2jz9EDE/">Demo</a> · <a href="https://github.com/HeySound/HeyPlay-Releases/releases">Releases</a></p>

## Downloads

**HeyPlay 1.0.1 Community Edition** targets x86_64 fnOS systems (Intel / AMD). Use fnpack on macOS or Linux to build the package locally. Ready-to-install FPKs and ARM builds are unavailable.

<table width="100%">
  <tr><th width="235">Download</th><th width="845">Contents and guides</th></tr>
  <tr><td><strong><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz">fnpack project</a></strong></td><td>Prebuilt receiver and audio libraries · <a href="#local-packaging">Build</a> · <a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256">SHA-256</a></td></tr>
  <tr><td><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-source.tar.gz">Receiver source</a></td><td>Receiver, panel and Go dependencies · <a href="BUILD.md">Compile (中文)</a></td></tr>
  <tr><td><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz">Library sources</a></td><td>FFmpeg, ALSA, <a href="https://lame.sourceforge.io/">LAME</a> and OpenSSL · <a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/SHA256SUMS">Hashes</a></td></tr>
</table>

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/phone-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/phone-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay on fnOS with all three receivers listening and USB speakers selected" width="100%">
</picture>

<details>
<summary>Mobile controls, playback diagnostics and output selection (sample devices)</summary>

<table width="100%">
  <tr><th width="360">Light mode</th><th width="360">Playback diagnostics</th><th width="360">Audio output</th></tr>
  <tr>
    <td><img src="docs/images/phone-light.png" alt="AirPlay, DLNA and MiPlay switches" width="100%"></td>
    <td><img src="docs/images/diagnostic-dark.png" alt="Playback diagnostics in dark mode with audio signal, player and output details" width="100%"></td>
    <td><img src="docs/images/choice-light.png" alt="Choosing USB speakers, a USB DAC or the 3.5 mm jack" width="100%"></td>
  </tr>
</table>
</details>

## Compatibility

HeyPlay is a native wireless audio receiver for fnOS. It runs without Docker and plays through USB speakers, a USB DAC or powered speakers connected to the 3.5 mm jack. All three protocols can listen at once. One stream plays at a time through the selected output.

<table width="100%">
  <tr><th width="235">Protocol</th><th width="845">Where to connect</th></tr>
  <tr><td>AirPlay</td><td>iPhone, iPad or Mac → Control Center → AirPlay. Classic AirPlay (RAOP) only. No AirPlay 2 or multiroom sync.</td></tr>
  <tr><td>DLNA</td><td>NetEase Cloud Music, QQ Music or another DLNA app → Cast. The UPnP AV MediaRenderer requires a supported track, app version and local network access.</td></tr>
  <tr><td>MiPlay</td><td>Xiaomi phone or tablet → Control Center → MiPlay. Experimental support on select models and OS versions.</td></tr>
</table>

The Bluetooth panel checks hardware and system services only. Pairing and A2DP playback are unavailable.

## Roadmap · TODO

- [ ] **Multiple outputs** — Use several USB speakers, a mix of USB and 3.5 mm, or several independent 3.5 mm outputs.
- [ ] **Independent zones** — Cast different tracks to different rooms over the same or different protocols, with separate volume controls.
- [ ] **Synchronized playback** — Cast once to multiple speakers with latency compensation and continuous clock correction.
- [ ] **ARM64 support** — Verify installation, casting and physical playback on an ARM NAS running fnOS.

These features are under evaluation. Separate analog zones require independent outputs. A passive splitter duplicates a single signal.

## Local packaging

Download the **fnpack project** and its **SHA-256** file into the same directory. Use Python 3.8+ and the official [fnpack tool](https://developer.fnnas.com/docs/cli/fnpack/). Verify the archive before extracting it. On Linux, replace `shasum -a 256` with `sha256sum`.

```sh
shasum -a 256 -c HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256 &&
tar -xzf HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz &&
cd HeyPlay-1.0.1-x86_64-fnpack-project &&
./build.py --check
```

For a signed build, configure your own [developer certificate](https://developer.fnnas.com/docs/quick-started/app-signing/), run `fnpack cert status`, then run `./build.py`. The package is written to `out/`. Use `./build.py --debug` only for local development on your own test device. Never distribute a debug build or submit it to the store. See the [full packaging guide (中文)](docs/local-build.md).

## Start listening

1. **Select an output.** After installation, open HeyPlay as an administrator on the fnOS desktop or mobile app. Choose your speakers and the network interface on the same LAN as your phone.
2. **Start the receiver.** Tap 开启服务 to start all three protocols, or enable one individually. Anyone on the LAN can send audio, so use a trusted network.
3. **Choose HeyPlay.** Turn the speakers down before selecting **HeyPlay** on your phone or computer. Start a track.

Enable 自动恢复 to restore the previous settings when the app restarts. A manual stop keeps the receiver off. Changing protocols, output or network interface may interrupt playback briefly.

## Troubleshooting

**HeyPlay is missing from the device list.** Check local network permissions, the NAS interface, guest network isolation and multicast settings. If one protocol is missing, check its switch and look for port conflicts.

**Connected but silent.** Open 播放诊断 while casting. If no audio arrives, check the selected receiver and try another track. For silent samples, check mute and volume on the sender. For a signal, check the output, speaker input and physical volume. Power-only USB ports require an audio cable. Software volume is capped at 30%.

Wait a few seconds after stopping playback and tap 静音检查输出 to write 150 ms of silence. Retry after a short pause if the first check fails. For repeated failures, check the cable, device permissions and whether another player has exclusive access.

**A track will not cast.** Check that the app offers DLNA for that track. QPlay-only options and protected content may not work. To protect local services, HeyPlay refuses DLNA media URLs that point back to the NAS. Try a file served by your phone or another device on the LAN.

## Development and feedback

[Release notes](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.1) · [Build guide (中文)](BUILD.md) · [Report an issue](https://github.com/HeySound/HeyPlay-Releases/issues/new)

Version 1.0.1 passed local race detection, protocol loopback tests and desktop and simulated mobile UI checks. An in-place upgrade on an Intel NAS preserved the three receivers, network interface and USB output. The first silent write failed and repeat checks passed. Audible playback still needs a listening test. Screenshots use sample devices.

Please include your NAS architecture, fnOS version, audio connection, phone model, app version, protocol and steps to reproduce. Redact addresses, account names and device IDs. Never share credentials or media URLs containing access tokens.

## License and credits

The receiver is based on [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) and licensed under [GNU GPL v3](COPYING). Thanks to the upstream contributors. HeySound maintains HeyPlay as a standalone app. Install it separately from any other AirPlay receiver on fnOS.

[Upstream changes](UPSTREAM-MIAIR.md) · [Go licenses](THIRD-PARTY-GO.txt) · [UI license](packaging/receiver/LICENSE.ios27) · [Icon license](packaging/receiver/LICENSE.material) · [Audio library sources and licenses](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz)
