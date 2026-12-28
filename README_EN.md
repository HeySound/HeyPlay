<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>Wired speakers. Wireless music.</strong></p>
<p align="center">Stream music to USB speakers, a USB DAC or powered speakers connected to the 3.5 mm jack on your fnOS NAS. No Docker required.</p>
<p align="center"><a href="README.md">简体中文</a> · <a href="docs/listening.md#local-packaging">Build guide</a> · <a href="docs/listening.md#troubleshooting">Troubleshooting</a> · <a href="BUILD.md">Source builds</a></p>

## Download 1.2.0

- [HeyPlay-1.2.0-x86_64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.2.0/HeyPlay-1.2.0-x86_64-fnpack-project.tar.gz) · Intel / AMD
- [HeyPlay-1.2.0-arm64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.2.0/HeyPlay-1.2.0-arm64-fnpack-project.tar.gz) · ARM64 (experimental)

Choose the package for your NAS and [build the FPK with fnpack](docs/listening.md#local-packaging) before installation. ARM64 has yet to be tested on an fnOS NAS.

**AirPlay 2.** Check the active mode under AirPlay. If the clock or receiver cannot start, HeyPlay falls back to classic AirPlay. To use classic mode explicitly, open the output routing dialog.

The startup script uses root to prepare the clock helper. Network services run under the app account. [Technical details](docs/airplay2.md) · [Previous release 1.1.2](https://github.com/HeySound/HeyPlay/releases/tag/v1.1.2)

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/phone-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/phone-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay on fnOS with all three receivers listening and USB speakers selected" width="100%">
</picture>

## Start listening

1. Connect your phone and NAS to the same trusted LAN. Open HeyPlay as an administrator and select your speakers and network interface.
2. Tap **开启服务** to enable all three protocols, or switch one on individually.
3. Turn down the speakers and select **HeyPlay** on your phone or computer.

| Protocol | Where to connect |
| --- | --- |
| AirPlay 2 or classic AirPlay | Control Center → AirPlay on iPhone, iPad or Mac. |
| DLNA / UPnP | Cast from NetEase Cloud Music, QQ Music or another DLNA app. Availability depends on the app and track. |
| Xiaomi MiPlay (experimental) | Control Center → MiPlay on supported Xiaomi phones and tablets. |

Each output plays one stream at a time. Bluetooth support is limited to detection. [Troubleshoot silent playback](docs/listening.md#troubleshooting).

## Roadmap · TODO

- [x] AirPlay 2 and a classic compatibility mode
- [ ] Verify track changes, screen locking and handoff on iPhone and Mac
- [x] Test tones and optional NAS microphone verification
- [x] [Route protocols to separate speakers](docs/interface.md#按协议分配音箱) with independent volume and mute
- [ ] Verify playback on multiple USB speakers, combined USB and analog outputs, and separate analog outputs
- [ ] Send independent streams over the same protocol
- [ ] [1.3 in development · Xiaomi speaker groups](docs/airplay2-group.md). Verify synchronization with HomePod on physical hardware.
- [ ] Test installation and playback on ARM64 hardware

## Feedback and licensing

[Report an issue](https://github.com/HeySound/HeyPlay/issues/new) with the version, protocol and steps to reproduce. Remove addresses, account details, device IDs and media URLs.

The receiver is based on [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) and licensed under [GNU GPL v3](COPYING). Thanks to the upstream contributors. HeySound maintains HeyPlay as a standalone app. Install it separately from any other AirPlay receiver on fnOS.

[Build instructions](BUILD.md) · [Upstream changes](UPSTREAM-MIAIR.md) · [Go licenses](THIRD-PARTY-GO.txt) · [UI license](packaging/receiver/LICENSE.ios27) · [Icon license](packaging/receiver/LICENSE.material)
