<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>音箱接飞牛，手机点歌。</strong></p>
<p align="center">飞牛 NAS 无线音频接收器，支持经典 AirPlay、DLNA 和小米妙播（实验性）。</p>
<p align="center"><a href="https://heysound.github.io/">HeySound</a> · <a href="README_EN.md">English</a> · <a href="https://www.bilibili.com/video/BV1CW2jz9EDE/">42 秒演示</a> · <a href="https://github.com/HeySound/HeyPlay-Releases/releases">版本</a></p>

## 下载

**HeyPlay 1.0.1 社区版**适用于飞牛 fnOS x86_64（Intel / AMD）。需在 macOS 或 Linux 上用 fnpack 本地打包，暂未提供可直接安装的 FPK 或 ARM 版本。

<table width="100%">
  <tr><th width="365">下载</th><th width="715">内容与指南</th></tr>
  <tr><td><strong><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz">打包工程</a></strong></td><td>预编译接收器和音频库 · <a href="docs/local-build.md">本地打包</a> · <a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256">SHA-256</a></td></tr>
  <tr><td><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-source.tar.gz">应用源码</a></td><td>接收器、控制面板和 Go 依赖 · <a href="BUILD.md">从源码编译</a></td></tr>
  <tr><td><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz">依赖源码</a></td><td>FFmpeg、ALSA、<a href="https://lame.sourceforge.io/">LAME</a> 和 OpenSSL · <a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/SHA256SUMS">全部校验值</a></td></tr>
</table>

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/phone-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/phone-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay 飞牛无线音频接收器控制面板，三种协议同时待机，音频输出选中 USB 音箱" width="100%">
</picture>

<details>
<summary>查看手机端开关、播放诊断与音箱选择（示例设备）</summary>

<table width="100%">
  <tr><th width="360">浅色模式</th><th width="360">播放诊断</th><th width="360">音频输出</th></tr>
  <tr>
    <td><img src="docs/images/phone-light.png" alt="手机端开启 AirPlay、DLNA 和小米妙播" width="100%"></td>
    <td><img src="docs/images/diagnostic-dark.png" alt="播放诊断显示音频信号、播放组件和当前设备" width="100%"></td>
    <td><img src="docs/images/choice-light.png" alt="选择 USB 音箱、USB DAC 或 3.5 mm 模拟输出" width="100%"></td>
  </tr>
</table>
</details>

## 支持范围

HeyPlay 是飞牛 fnOS 原生无线音频接收器，无需 Docker。NAS 可以连接 USB 音箱、USB DAC 或 3.5 mm 有源音箱。三种协议可同时待机，共用一个输出，每次播放一路。

<table width="100%">
  <tr><th width="365">协议</th><th width="715">投送入口与支持范围</th></tr>
  <tr><td>AirPlay</td><td>iPhone、iPad 或 Mac → 控制中心 → 隔空播放。支持经典 AirPlay（RAOP），不支持 AirPlay 2 或多房间同步。</td></tr>
  <tr><td>DLNA</td><td>网易云音乐、QQ 音乐等 → 播放页 → 设备投放。支持 UPnP AV MediaRenderer，能否投送取决于应用版本、网络权限和曲目。</td></tr>
  <tr><td>小米妙播</td><td>小米手机或平板 → 控制中心 → 小米妙播。Xiaomi MiPlay 为实验性功能，需机型和系统版本支持。</td></tr>
</table>

蓝牙入口仅检测硬件和系统服务，暂不支持配对或 A2DP 音频接收。

## 开发计划 · TODO

- [ ] **多路输出**　同时使用多只 USB 音箱、USB 与 3.5 mm，或多个独立的 3.5 mm 输出。
- [ ] **分区播放**　不同设备通过不同协议或同一协议分别投送，每个房间独立控制音乐和音量。
- [ ] **同曲同步**　一次投送，多只音箱一起播放，自动补偿延迟并持续校正时钟偏差。
- [ ] **ARM64 适配**　在 ARM 飞牛上验证安装、投送和真实音频输出。

以上为开发计划。多个 3.5 mm 接口需要声卡提供独立输出，一分二线只能复制同一路声音。

## 开始投送

1. **选音箱。** 安装后，以管理员身份从飞牛桌面或手机 App 打开 HeyPlay。选择实际接线的音频输出，以及与手机同网的网卡。
2. **开服务。** 点「开启服务」让三种协议一起待机，也可以只打开其中一项。同网设备都能发起投送，请仅在可信局域网使用。
3. **选 HeyPlay。** 先调低音箱音量，再从手机或电脑的投送列表选择 **HeyPlay**，播放一首歌。

打开「自动恢复」后，应用重启时会尝试恢复上次的接收设置。手动停止后保持关闭。切换协议、音箱或网卡可能短暂中断播放。

## 常见问题

**手机搜不到 HeyPlay？** 检查手机的本地网络权限、所选网卡和路由器的访客隔离与组播设置。若只缺一种协议，检查对应开关和端口占用提示。

**连接成功却没有声音？** 打开「播放诊断」，边播放边看「音频信号」。

- **未收到音频**　确认手机选中了 HeyPlay，换一首可投送的歌试试。
- **收到静音数据**　检查手机和播放器的静音、音量设置。
- **有音频信号**　核对声卡、音箱输入模式与实体音量。仅供电的 USB 口还需音频线。软件音量上限为 30%。

停止投送几秒后，可点「静音检查输出」。它只写入 150 毫秒的静音，不会播放提示音。首次失败可稍等再试，若持续失败，请检查连接、声卡权限及其他播放器是否独占设备。

**网易云音乐或 QQ 音乐投不了？** 先确认播放页提供 DLNA 投送入口，再用允许外部播放的普通曲目测试。仅有 QPlay 入口或受保护的曲目可能无法播放。为保护管理服务，HeyPlay 不拉取指向 NAS 本机地址的 DLNA 媒体链接，可改用手机或同网其他设备提供的媒体。

## 开发与反馈

[1.0.1 发布说明](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.1) · [本地打包](docs/local-build.md) · [编译接收器](BUILD.md) · [提交问题](https://github.com/HeySound/HeyPlay-Releases/issues/new)

1.0.1 已通过本地竞态检查、三协议回环和桌面及模拟手机测试。Intel 飞牛原位升级后保留了三协议、网卡和 USB 音箱设置。USB 静音写入首次失败，复测通过。实际出声仍需投歌确认。截图使用示例设备。

反馈时请附 NAS 架构、fnOS 版本、音频接口、手机型号、应用版本、投送协议和复现步骤。请隐去地址、账号和设备标识，勿发送登录凭据或带授权参数的媒体链接。

## 许可与致谢

接收器基于 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 修改，采用 [GNU GPL v3](COPYING)。感谢上游贡献者。HeyPlay 由 HeySound 独立维护，与其他飞牛隔空播放应用无升级关联。

[上游变更说明](UPSTREAM-MIAIR.md) · [Go 依赖许可](THIRD-PARTY-GO.txt) · [界面许可](packaging/receiver/LICENSE.ios27) · [图标许可](packaging/receiver/LICENSE.material) · [音频库源码与许可](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz)
