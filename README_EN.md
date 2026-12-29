<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>Wired speakers. Wireless music.</strong></p>
<p align="center">A native fnOS app for USB speakers, USB DACs and powered speakers connected to the 3.5 mm jack on your NAS. No Docker required.</p>
<p align="center"><a href="README.md">简体中文</a> · <a href="https://fnnas.com/">fnOS website</a> · <a href="docs/listening.md#local-packaging">Build guide</a> · <a href="docs/listening.md#troubleshooting">Troubleshooting</a> · <a href="BUILD.md">Source builds</a></p>

<p align="center"><a href="#video"><img src="docs/media/HeyPlay-1.3.2-poster.jpg" width="560" alt="Watch HeyPlay 1.3.2 switch volume controls between active speakers"></a></p>

**1.3.2**　When you confirm a newly detected USB speaker, its volume starts at 30%. The panel checks your current settings after reconnecting. [Release notes](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.2)

## Install HeyPlay 1.3.2

**fnOS App Center**　Version 1.3.2 is under review and is not publicly listed yet. Use fnOS 1.1.3100 or later. [Connect the fnOS mobile app](https://help.fnnas.com/articles/v1/start/install-app)

**GitHub community edition**　Choose one project for your NAS and [build the FPK with fnpack](docs/listening.md#local-packaging) for manual installation.

- [HeyPlay-1.3.2-x86_64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.3.2/HeyPlay-1.3.2-x86_64-fnpack-project.tar.gz) · Intel / AMD
- [HeyPlay-1.3.2-arm64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.3.2/HeyPlay-1.3.2-arm64-fnpack-project.tar.gz) · ARM64 (experimental, pending tests on fnOS hardware)

The community edition uses root to prepare the clock helper. Network services run under the app account. The App Center build runs with standard app permissions and normally falls back to AirPlay 1 if clock ports are unavailable. [Build differences](BUILD.md#飞牛开发者中心送审包)

**[Xiaomi speaker groups](docs/airplay2-group.md) (experimental).** Pick up to six compatible MiPlay speakers in HeyPlay, then stream to HeyPlay over AirPlay 2. To include a HomePod, select it on your Apple device as well. Groups are off by default. Acoustic sync across brands still needs hardware testing.

## Video

https://github.com/user-attachments/assets/015ca8ed-0dca-4f21-a7ed-4329a0120ae4

[Download MP4](https://raw.githubusercontent.com/HeySound/HeyPlay/main/docs/media/HeyPlay-1.3.2.mp4) · 24.5 s · 1080p · HeyPlay 1.3.2 shows per-speaker volume controls with simulated devices.

## Screenshots

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/mobile-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="AirPlay and DLNA playing through separate speakers on fnOS while Xiaomi MiPlay is on standby" width="100%">
</picture>

<table>
  <tr><th width="33%">Phone</th><th width="33%">Audio routing</th><th width="33%">Xiaomi speaker group</th></tr>
  <tr>
    <td><img src="docs/images/phone-dark.png" alt="Phone" width="100%"></td>
    <td><img src="docs/images/assign-phone.png" alt="Audio routing" width="100%"></td>
    <td><img src="docs/images/group-phone.png" alt="Xiaomi speaker group" width="100%"></td>
  </tr>
</table>

Screenshots show the 1.3.2 interface with sample devices.

## Start listening

1. Connect your phone and NAS to the same trusted LAN. Open HeyPlay as an administrator and select your speakers and network interface.
2. Tap **开启服务** to enable all three protocols, or switch one on individually.
3. Turn down the speakers and select **HeyPlay** on your phone or computer.

| Protocol | Where to connect |
| --- | --- |
| AirPlay 2 or AirPlay 1 | Control Center → AirPlay on iPhone, iPad or Mac. |
| DLNA / UPnP | Cast from NetEase Cloud Music, QQ Music or another DLNA app. Availability depends on the app and track. |
| Xiaomi MiPlay (experimental) | Control Center → MiPlay on supported Xiaomi phones and tablets. |

Each output plays one stream at a time. Bluetooth support is limited to detection. [Troubleshoot silent playback](docs/listening.md#troubleshooting).

## Roadmap · TODO

- [x] AirPlay 2 and AirPlay 1 compatibility mode
- [ ] Verify track changes, screen locking and handoff on iPhone and Mac
- [x] Test tones and optional NAS microphone verification
- [x] [Route protocols to separate speakers](docs/interface.md#按协议分配音箱) with independent volume and mute
- [ ] Verify playback on multiple USB speakers, combined USB and analog outputs, and separate analog outputs
- [ ] Send independent streams over the same protocol
- [x] Forward an AirPlay 2 stream to one Xiaomi speaker group with optional local playback
- [ ] Measure playback skew and drift with physical Xiaomi speakers and HomePod
- [ ] Test installation and playback on ARM64 hardware

## Feedback and licensing

[Report an issue](https://github.com/HeySound/HeyPlay/issues/new) with the version, protocol and steps to reproduce. Remove addresses, account details, device IDs and media URLs.

The receiver is based on [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) and licensed under [GNU GPL v3](COPYING). The standalone [group sender](bridge/README.md) is licensed under [AGPL-3.0-only](bridge/COPYING). HeySound maintains HeyPlay as a standalone app. Install it separately from any other AirPlay receiver on fnOS.

[Build instructions](BUILD.md) · [Upstream changes](UPSTREAM-MIAIR.md) · [Go licenses](THIRD-PARTY-GO.txt) · [UI license](packaging/receiver/LICENSE.ios27) · [Icon license](packaging/receiver/LICENSE.material)
