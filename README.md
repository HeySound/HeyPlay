<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>音箱接飞牛，手机点歌。</strong></p>
<p align="center">把 USB 音箱、USB DAC 或 3.5 mm 有源音箱接到飞牛 NAS，手机就能无线投送。原生运行，无需 Docker。</p>
<p align="center"><a href="https://github.com/HeySound/HeyPlay/releases/tag/v1.2.0-beta.1">发布说明</a> · <a href="docs/interface.md">使用指南</a> · <a href="BUILD.md">源码构建</a> · <a href="README_EN.md">English</a></p>

## 下载 1.2.0-beta.1 预发布版

- [HeyPlay-1.2.0-beta.1-x86_64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.2.0-beta.1/HeyPlay-1.2.0-beta.1-x86_64-fnpack-project.tar.gz) · Intel / AMD
- [HeyPlay-1.2.0-beta.1-arm64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.2.0-beta.1/HeyPlay-1.2.0-beta.1-arm64-fnpack-project.tar.gz) · ARM64 (实验版)

按 NAS 处理器选择一个工程，[用 fnpack 生成 FPK](docs/local-build.md) 后安装。ARM64 尚未在飞牛真机上验证。

**新增 AirPlay 2 测试支持。** 开启 AirPlay 后看开关下方的模式。时钟端口被占用或组件启动失败时会回到经典模式。想手动切换，打开「按协议分配」→「经典兼容模式」。

本版启动脚本需要 root 准备时钟权限，网络服务以应用用户运行。[权限与测试步骤](docs/airplay2.md) · [稳定版 1.1.2](https://github.com/HeySound/HeyPlay/releases/tag/v1.1.2)

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/mobile-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay 飞牛无线音频接收器控制面板，三种协议同时待机，音频输出选中 USB 音箱" width="100%">
</picture>

## 开始投送

1. 让手机和 NAS 接入同一可信局域网。用管理员账号打开 HeyPlay，选择音箱和网卡。
2. 点击「开启服务」让三种协议同时待机，也可以单独开启一项。
3. [调低音箱音量](docs/interface.md#调节音箱音量)，在手机或电脑的投送列表选择 **HeyPlay**。

| 协议 | 投送入口 |
| --- | --- |
| AirPlay 2（Beta）或经典 AirPlay | iPhone、iPad 或 Mac 的控制中心 → 隔空播放 |
| DLNA / UPnP | 网易云音乐、QQ 音乐等的播放页 → 设备投放。需应用和曲目支持 DLNA |
| 小米妙播（实验性） | 支持妙播的小米手机或平板 → 控制中心 → 小米妙播 |

[播放诊断](docs/interface.md#播放诊断) · [常见问题](docs/listening.md#常见问题) · [音乐应用兼容性](docs/music-apps.md) · [提交问题](https://github.com/HeySound/HeyPlay/issues/new)（请隐去账号、地址和设备标识）

## 开发计划 · TODO

- [x] AirPlay 2 接收 Beta，保留经典兼容模式
- [ ] 验证 iPhone 与 Mac 连续切歌、锁屏和跨协议接管
- [x] 内置测试音和飞牛麦克风检测
- [x] [按协议分配音箱](docs/interface.md#按协议分配音箱)，独立调节各路音量与静音
- [ ] 实机试听多只 USB 音箱、USB 与 3.5 mm 组合、多个独立模拟输出
- [ ] 多部手机通过同一协议分别投到不同音箱
- [ ] 多只音箱同步播放同一首歌
- [ ] 在 ARM64 飞牛上验证安装与播放

## 开发与许可

[源码与构建](BUILD.md) · [开发记录](docs/development.md) · [协议支持](docs/protocols.md) · [上游评估](docs/source-review.md) · [界面与图标](docs/icons.md)

接收器基于 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 修改，采用 [GNU GPL v3](COPYING)。HeyPlay 由 HeySound 独立维护。
