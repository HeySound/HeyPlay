<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>音箱接飞牛，手机点歌。</strong></p>
<p align="center">把 USB 音箱、USB DAC 或 3.5 mm 有源音箱接到飞牛 NAS，手机就能无线投送。原生运行，无需 Docker。</p>
<p align="center"><a href="https://github.com/HeySound/HeyPlay/releases/tag/v1.0.1">发布说明</a> · <a href="docs/interface.md">使用指南</a> · <a href="BUILD.md">源码构建</a> · <a href="README_EN.md">English</a></p>

## 下载 1.0.1 社区版

**[x86 下载包](https://github.com/HeySound/HeyPlay/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz)**　·　**[ARM64 下载包（实验版）](https://github.com/HeySound/HeyPlay/releases/download/v1.0.1/HeyPlay-1.0.1-arm64-fnpack-project.tar.gz)**　·　**[源码包](https://github.com/HeySound/HeyPlay/releases/download/v1.0.1/HeyPlay-1.0.1-sources.tar.gz)**

Intel / AMD 选 x86，64 位 ARM 选 ARM64。两个包都需要[用 fnpack 生成 FPK](docs/local-build.md) 后安装。ARM64 尚未在飞牛真机上验证。1.0.1 的三种协议共用一个输出，每次播放一路。

**1.1.0 测试版** 是当前源码，可[按协议分配音箱](docs/interface.md#按协议分配音箱)。例如 AirPlay 在 USB 音箱播放，DLNA 同时走 3.5 mm 模拟口。已通过[双路静音写入检查](docs/development.md#intel-飞牛双路实测)，实际出声仍待验证。

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/mobile-light.png">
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

[播放诊断](docs/interface.md#播放诊断) · [常见问题](docs/listening.md#常见问题) · [音乐应用兼容性](docs/music-apps.md) · [提交问题](https://github.com/HeySound/HeyPlay/issues/new)（请隐去账号、地址和设备标识）

## 开发计划 · TODO

- [x] 按协议分配音箱（1.1.0 测试版）
- [ ] 实机试听多只 USB 音箱、USB 与 3.5 mm 组合、多个独立模拟输出
- [ ] 多部手机通过同一协议分别投到不同音箱
- [ ] 多只音箱同步播放同一首歌
- [ ] 在 ARM64 飞牛上验证安装与播放

## 开发与许可

[源码与构建](BUILD.md) · [开发记录](docs/development.md) · [协议支持](docs/protocols.md) · [上游评估](docs/source-review.md) · [界面与图标](docs/icons.md)

接收器基于 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 修改，采用 [GNU GPL v3](COPYING)。HeyPlay 由 HeySound 独立维护。
