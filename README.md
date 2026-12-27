<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" alt="HeyPlay" width="112"></p>
<h1 align="center">HeyPlay</h1>
<p align="center"><strong>音箱接飞牛，手机点歌。</strong></p>
<p align="center">飞牛 NAS 无线音频接收器，支持经典 AirPlay、DLNA 和小米妙播（实验性）。</p>
<p align="center"><a href="https://heysound.github.io/">HeySound</a> · <a href="https://github.com/HeySound/HeyPlay-Releases">社区版主页</a> · <a href="https://github.com/HeySound/HeyPlay-Releases/blob/main/README_EN.md">English</a> · <a href="https://www.bilibili.com/video/BV1CW2jz9EDE/">42 秒演示</a> · <a href="docs/development.md">开发记录</a></p>

**当前源码为 1.1.0 测试版**，支持[按协议分配音箱](docs/interface.md#按协议分配音箱)，最多三路独立输出。[从源码构建测试版](lab/README.md#intel-接收器-110-测试版) · [Intel 飞牛双路实测](docs/development.md#intel-飞牛双路实测)

下方提供 **1.0.1 正式社区版** 下载。该版本的三种协议共用一个输出。

## 下载

**HeyPlay 1.0.1 社区版**适用于飞牛 fnOS x86_64（Intel / AMD）。在 macOS 或 Linux 上使用 fnpack 本地打包，暂未提供可直接安装的 FPK 或 ARM 版本。

<table width="100%">
  <tr><th width="365">下载</th><th width="715">内容与指南</th></tr>
  <tr><td><strong><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz">打包工程</a></strong></td><td>预编译接收器和音频库 · <a href="docs/local-build.md">本地打包</a> · <a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256">SHA-256</a></td></tr>
  <tr><td><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-source.tar.gz">应用源码</a></td><td>接收器、控制面板和 Go 依赖 · <a href="https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.1/BUILD.md">从源码编译</a></td></tr>
  <tr><td><a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz">依赖源码</a></td><td>FFmpeg、ALSA、<a href="https://lame.sourceforge.io/">LAME</a> 和 OpenSSL · <a href="https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.1/SHA256SUMS">全部校验值</a></td></tr>
</table>

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="docs/images/mobile-dark.png">
  <source media="(max-width: 600px)" srcset="docs/images/mobile-light.png">
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/desktop-dark.png">
  <img src="docs/images/desktop-light.png" alt="HeyPlay 飞牛无线音频接收器控制面板，三种协议同时待机，音频输出选中 USB 音箱" width="100%">
</picture>

<details>
<summary>查看手机端开关、播放诊断与音箱选择（示例设备）</summary>

<table width="100%">
  <tr><th width="360">浅色模式</th><th width="360">播放诊断</th><th width="360">音频输出</th></tr>
  <tr>
    <td><img src="docs/images/mobile-light.png" alt="手机端开启 AirPlay、DLNA 和小米妙播" width="100%"></td>
    <td><img src="docs/images/diagnostic-dark.png" alt="播放诊断显示音频信号、播放组件和当前设备" width="100%"></td>
    <td><img src="docs/images/choice-light.png" alt="选择 USB 音箱、USB DAC 或 3.5 mm 模拟输出" width="100%"></td>
  </tr>
</table>
</details>

## 支持范围

HeyPlay 是飞牛 fnOS 原生无线音频接收器，无需 Docker。NAS 可以连接 USB 音箱、USB DAC 或 3.5 mm 有源音箱。三种协议可同时待机。1.1.0 默认共用一个输出，也可将 AirPlay 分配到 USB 音箱、DLNA 分配到 3.5 mm 模拟口，分别播放。每个输出一次接收一路音频。

<table width="100%">
  <tr><th width="365">协议</th><th width="715">投送入口与支持范围</th></tr>
  <tr><td>AirPlay</td><td>iPhone、iPad 或 Mac → 控制中心 → 隔空播放。支持经典 AirPlay（RAOP），不支持 AirPlay 2 或多房间同步。</td></tr>
  <tr><td>DLNA</td><td>网易云音乐、QQ 音乐等 → 播放页 → 设备投放。支持 UPnP AV MediaRenderer，能否投送取决于应用版本、网络权限和曲目。</td></tr>
  <tr><td>小米妙播</td><td>小米手机或平板 → 控制中心 → 小米妙播。Xiaomi MiPlay 为实验性功能，需机型和系统版本支持。</td></tr>
</table>

## 开发计划 · TODO

- [x] **按协议分配输出**　1.1.0 测试版已在 Intel 飞牛上通过 USB 与 3.5 mm 并发静音写入检查。
- [ ] **多路实机试听**　验证多只 USB 音箱、USB 与 3.5 mm、多个独立模拟输出的同时播放。
- [ ] **同协议多设备**　多部手机通过同一协议分别投送，每个房间独立控制音乐和音量。
- [ ] **同曲同步**　一次投送，多只音箱一起播放，自动补偿延迟并持续校正时钟偏差。
- [ ] **ARM64 适配**　在 ARM 飞牛上验证安装、投送和真实音频输出。

多个 3.5 mm 接口需要声卡提供独立输出，一分二线只能复制同一路声音。

## 使用与验证

用管理员账号从飞牛桌面或手机 App 打开 **HeyPlay**，选好音箱和与手机同网的网卡。点「开启服务」启动三种局域网协议，或直接打开其中一项。点整行即生效。切换协议或设备可能短暂中断接收，单独修改自动恢复保持会话。手动停止后保持关闭。只在可信局域网使用。

**[桌面与手机操作指南](docs/interface.md)** · [网易云音乐和 QQ 音乐测试](docs/music-apps.md) · [OPPO、vivo 与荣耀](docs/protocols.md#oppo-vivo-与荣耀) · [协议兼容性](docs/protocols.md) · [面板图标](docs/icons.md) · [实机验证记录](docs/development.md#heyplay-101)

**接收实验** · [蓝牙音箱与配对流程](docs/bluetooth.md) · [华为 HiPlay 源码调查](docs/hiplay.md) · [本地验证方法](lab/README.md#外部接收端与蓝牙实验)。当前安装包可检查蓝牙硬件和服务，尚不支持蓝牙配对、A2DP 播放或 HiPlay。

1.0.1 已在 Intel 飞牛完成原位升级和三协议设置恢复。打开「播放诊断」查看收到的信号，停止投送后可静音检查当前输出。

## 为什么这样做

本版在 MiAir Plus v2.2.0 接收模块上开发，接收器按 [GNU GPL v3](lab/miair/COPYING) 发布。HeyPlay 维护[每个输出的写入控制](internal/output/port.go)、声卡选择、诊断与飞牛权限。FusionPlay 用作另一套引擎的对照。两套上游补丁均单独保存，基础检查包不含接收器，0.2.0 调试包单独构建。

- [源码评估和实测数据](docs/source-review.md) · 两个版本能做什么、复现了哪些问题、为什么这样取舍
- [实验与复现步骤](lab/README.md) · 原版、回归测试、补丁、精简构建和共用输出实验
- [同类产品和社区故障](docs/research.md) · 哪些现成包最接近，哪些故障能核实
- [音频设计与验收计划](docs/design.md) · 多协议交接、声卡权限、异常恢复和对照实验
- [飞牛开发与本地验证](docs/development.md) · 构建、测试、签名准备和实机检查

[开源实现与同步方案调研](docs/multiroom-research.md)

## 产品取舍

三类设备列表中都使用 HeyPlay 名称。1.1.0 的不同协议可分别播放到不同音箱，每个输出每次播放一路。新音源的第一块完整音频写入成功后接管，旧会话关闭时不能切断新会话。

希望首先解决“测试有声，投送却静音”。测试音和真实音频应共用输出路径，界面要能指出问题出在发现、连接、解码还是声卡写入。本阶段只验证独立播放，同曲同步和同卡混音另行评估。

## 开发检查工具

`heyplaycheck` 是独立的诊断包。它使用飞牛统一网关读取播放设备、权限和端口状态。x86 自测版在管理员首次访问时额外运行一次控制协议回环，只在本机临时监听，不向局域网广播、不播放声音。详见[构建与实机结果](docs/development.md#intel-自测包)。下面是基础版命令。

```sh
go test ./...
go vet ./...
./scripts/smoke.sh
./scripts/build.sh x86
python3 scripts/verify.py x86
```

需要 Go、Bash、curl、Python 3 和官方 fnpack。构建脚本只生成供本地调试的未签名包。使用前请阅读[测试范围和限制](docs/development.md)。HeyPlay 是 HeySound 的独立项目，未获得 Apple、小米、华为或飞牛的产品认证。
