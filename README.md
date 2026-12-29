<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>音箱接飞牛，手机点歌。</strong></p>
<p align="center">把 USB 音箱、USB DAC 或 3.5 mm 有源音箱接到飞牛 NAS，手机就能无线投送。原生适配飞牛 fnOS，无需 Docker。</p>
<p align="center"><a href="https://github.com/HeySound/HeyPlay/releases/tag/v1.3.1">发布说明</a> · <a href="https://fnnas.com/">飞牛 fnOS 官网</a> · <a href="docs/interface.md">使用指南</a> · <a href="BUILD.md">源码构建</a> · <a href="README_EN.md">English</a></p>

<p align="center"><a href="#视频演示"><img src="docs/media/HeyPlay-poster.jpg" width="560" alt="观看 HeyPlay 短片，了解手机投送和音箱音量控制"></a></p>

本分支为 **1.3.2 维护候选**。[预览手机面板](docs/interface.md#132-维护预览) · [查看验证范围](docs/development.md#heyplay-132)。下方下载仍为 1.3.1。

## 安装 HeyPlay 1.3.1

**飞牛应用中心**　1.3.1 已提交审核，暂未公开上架。请使用 fnOS 1.1.3100 或更高版本。[飞牛 App 连接指南](https://help.fnnas.com/articles/v1/start/install-app)

**GitHub 社区版**　按 NAS 的处理器选择一个工程，[用 fnpack 生成 FPK](https://github.com/HeySound/HeyPlay/blob/v1.3.1/docs/local-build.md) 后手动安装。

- [HeyPlay-1.3.1-x86_64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.3.1/HeyPlay-1.3.1-x86_64-fnpack-project.tar.gz) · Intel / AMD
- [HeyPlay-1.3.1-arm64-fnpack-project.tar.gz](https://github.com/HeySound/HeyPlay/releases/download/v1.3.1/HeyPlay-1.3.1-arm64-fnpack-project.tar.gz) · ARM64（实验版，待飞牛真机验证）

社区版启动脚本以 root 准备时钟权限，接收服务以应用用户运行。商店版使用普通应用权限，时钟端口受限时默认回退到 AirPlay 1。[两个版本的区别](BUILD.md#飞牛开发者中心预览包)

**[小爱音箱组合](docs/airplay2-group.md)（实验性）**　在 HeyPlay 选好最多 6 台支持妙播的小爱音箱，再从 iPhone 用 AirPlay 2 投到 HeyPlay。想让 HomePod 一起播放，在苹果设备上同时勾选它。组合默认关闭，跨品牌同步效果待实测。

## 视频演示

https://github.com/user-attachments/assets/5877c18a-007a-456b-98a6-0c84c3825a86

[下载 MP4](https://raw.githubusercontent.com/HeySound/HeyPlay/main/docs/media/HeyPlay.mp4) · 24.5 秒 · 1080p · 画面使用模拟数据。

## 应用截图

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/mobile-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay 飞牛无线音频接收器控制面板，三种协议同时待机，音频输出选中 USB 音箱" width="100%">
</picture>

<table>
  <tr><th width="33%">手机控制</th><th width="33%">按协议分配音箱</th><th width="33%">小爱音箱组合</th></tr>
  <tr>
    <td><img src="docs/images/phone-dark.png" alt="手机控制" width="100%"></td>
    <td><img src="docs/images/assign-phone.png" alt="按协议分配音箱" width="100%"></td>
    <td><img src="docs/images/group-phone.png" alt="小爱音箱组合" width="100%"></td>
  </tr>
</table>

截图来自 HeyPlay 1.3.1，设备名称与地址为演示数据。

## 开始投送

1. 让手机和 NAS 接入同一可信局域网。用管理员账号打开 HeyPlay，选择音箱和网卡。
2. 点击「开启服务」让三种协议同时待机，也可以单独开启一项。
3. [调低音箱音量](docs/interface.md#调节音箱音量)，在手机或电脑的投送列表选择 **HeyPlay**。

| 协议 | 投送入口 |
| --- | --- |
| AirPlay 2 或 AirPlay 1 | iPhone、iPad 或 Mac 的控制中心 → 隔空播放 |
| DLNA / UPnP | 网易云音乐、QQ 音乐等的播放页 → 设备投放。需应用和曲目支持 DLNA |
| 小米妙播（实验性） | 支持妙播的小米手机或平板 → 控制中心 → 小米妙播 |

[播放诊断](docs/interface.md#播放诊断) · [常见问题](docs/listening.md#常见问题) · [音乐应用兼容性](docs/music-apps.md) · [提交问题](https://github.com/HeySound/HeyPlay/issues/new)（请隐去账号、地址和设备标识）

## 开发计划 · TODO

- [x] AirPlay 2 接收，保留 AirPlay 1 兼容模式
- [ ] 验证 iPhone 与 Mac 连续切歌、锁屏和跨协议接管
- [x] 内置测试音和飞牛麦克风检测
- [x] [按协议分配音箱](docs/interface.md#按协议分配音箱)，独立调节各路音量与静音
- [ ] 实机试听多只 USB 音箱、USB 与 3.5 mm 组合、多个独立模拟输出
- [ ] 多部手机通过同一协议分别投到不同音箱
- [x] 把一路 AirPlay 2 转发到一组小爱音箱，可选 NAS 本地跟播
- [ ] 测量多台小爱与 HomePod 的实际出声偏差和长时间漂移
- [ ] 在 ARM64 飞牛上验证安装与播放

## 开发与许可

[源码与构建](BUILD.md) · [开发记录](docs/development.md) · [协议支持](docs/protocols.md) · [上游评估](docs/source-review.md) · [界面与图标](docs/icons.md)

接收器基于 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 修改，采用 [GNU GPL v3](COPYING)。[小爱组合发送组件](bridge/README.md)采用 [AGPL-3.0-only](bridge/COPYING)。HeyPlay 由 HeySound 独立维护。
