<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>音箱接飞牛，手机点歌。</strong></p>
<p align="center">把 USB 音箱、USB DAC 或 3.5 mm 有源音箱接到飞牛 NAS，手机就能无线投送。原生运行，无需 Docker。</p>
<p align="center"><a href="README_EN.md">English</a> · <a href="docs/local-build.md">打包指南</a> · <a href="docs/listening.md">使用与排查</a> · <a href="https://github.com/HeySound/HeyPlay">开发仓库</a></p>

## 下载 1.0.1 社区版

**[下载 x86_64 打包工程](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz)** · [SHA-256](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256) · [发布说明与全部附件](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.1)

适用于 Intel / AMD 飞牛。工程含接收器和音频库，需在 macOS 或 Linux 上用 [fnpack 打包](docs/local-build.md) 后安装。暂不提供现成 FPK 或 ARM 包。

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/phone-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/phone-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay 飞牛无线音频接收器控制面板，三种协议同时待机，音频输出选中 USB 音箱" width="100%">
</picture>

## 开始投送

1. 让手机和 NAS 接入同一可信局域网。用管理员账号打开 HeyPlay，选择音箱和网卡。
2. 点击「开启服务」让三种协议同时待机，也可以单独开启一项。
3. 调低音箱音量，在手机或电脑的投送列表选择 **HeyPlay**。

| 协议 | 投送入口 |
| --- | --- |
| 经典 AirPlay（RAOP） | iPhone、iPad 或 Mac 的控制中心 → 隔空播放。暂不支持 AirPlay 2 |
| DLNA / UPnP | 网易云音乐、QQ 音乐等的播放页 → 设备投放。需应用和曲目支持 DLNA |
| 小米妙播（实验性） | 支持妙播的小米手机或平板 → 控制中心 → 小米妙播 |

1.0.1 共用一个输出，每次播放一路。蓝牙仅支持检测。已连接却没声音时，打开[播放诊断](docs/listening.md#常见问题)查看音频信号。

## 开发计划 · TODO

- [x] 按协议分配音箱（1.1.0 测试版）
- [ ] 实机试听多只 USB 音箱、USB 与 3.5 mm 组合、多个独立模拟输出
- [ ] 多部手机通过同一协议分别投到不同音箱
- [ ] 多只音箱同步播放同一首歌
- [ ] 在 ARM64 飞牛上验证安装与播放

## 反馈与许可

[反馈问题](https://github.com/HeySound/HeyPlay-Releases/issues/new)时，请说明版本、协议和复现步骤，隐去账号、地址、设备标识和媒体链接。

接收器基于 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 修改，采用 [GNU GPL v3](COPYING)。感谢上游贡献者。HeyPlay 由 HeySound 独立维护，与其他飞牛隔空播放应用无升级关联。

[应用源码](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-source.tar.gz) · [编译说明](BUILD.md) · [上游变更说明](UPSTREAM-MIAIR.md) · [Go 依赖许可](THIRD-PARTY-GO.txt) · [界面许可](packaging/receiver/LICENSE.ios27) · [图标许可](packaging/receiver/LICENSE.material) · [音频库源码与许可](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz)
