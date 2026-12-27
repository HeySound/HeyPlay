<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" width="92" alt="HeyPlay"></p>

# HeyPlay

让接在飞牛 NAS 上的有源音箱也能接收手机投送。这是一个原生 fnOS 应用，可独立开关经典 AirPlay、DLNA 和小米妙播。三种协议共用一个选定的输出，可选主板 3.5 mm、USB 音箱或 USB DAC。

**[HeyPlay 1.0.0 社区版](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.0)** · [本地打包](docs/local-build.md) · [源码编译](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/BUILD.md)

本次发布 x86-64 接收器源码、带预编译程序的 fnpack 开发者工程和对应音频库源码。尚无商店签名安装包。0.4.4 已在 Intel 飞牛完成原位升级和三协议设置恢复。1.0.0 本地验证见[发布记录](docs/development.md#heyplay-100)。小米妙播为实验性功能。本版仅支持经典 AirPlay，不支持 AirPlay 2。网易云音乐和 QQ 音乐请按具体发送端版本与曲目验证。

用管理员账号从飞牛桌面或手机 App 打开 **HeyPlay**，选好音箱和与手机同网的网卡。点「开启服务」启动三种局域网协议，或直接打开其中一项。点整行即生效。切换协议或设备可能短暂中断接收，单独修改自动恢复保持会话。手动停止后保持关闭。只在可信局域网使用。

**[桌面与手机操作指南](docs/interface.md)** · [网易云音乐和 QQ 音乐测试](docs/music-apps.md) · [OPPO、vivo 与荣耀](docs/protocols.md#oppo-vivo-与荣耀) · [协议兼容性](docs/protocols.md) · [面板图标](docs/icons.md) · [实机验证记录](docs/development.md#intel-接收器-044)

**接收实验** · [蓝牙音箱与配对流程](docs/bluetooth.md) · [华为 HiPlay 源码调查](docs/hiplay.md) · [本地验证方法](lab/README.md#外部接收端与蓝牙实验)。当前安装包可检查蓝牙硬件和服务，尚不支持蓝牙配对、A2DP 播放或 HiPlay。

## 界面预览

以下是本地模拟面板，使用示例网卡和音箱。[查看桌面版](docs/images/desktop-light.png)

<p>
  <img src="docs/images/mobile-light.png" width="31%" alt="手机浅色主面板">
  <img src="docs/images/mobile-dark.png" width="31%" alt="手机深色主面板">
  <img src="docs/images/choice-light.png" width="31%" alt="手机音频输出选项">
</p>

## 为什么这样做

本版在 MiAir Plus v2.2.0 接收模块上开发，接收器按 [GNU GPL v3](lab/miair/COPYING) 发布。HeyPlay 维护[每个输出的写入控制](internal/output/port.go)、声卡选择、诊断与飞牛权限。FusionPlay 用作另一套引擎的对照。两套上游补丁均单独保存，基础检查包不含接收器，0.2.0 调试包单独构建。

- [源码评估和实测数据](docs/source-review.md) · 两个版本能做什么、复现了哪些问题、为什么这样取舍
- [实验与复现步骤](lab/README.md) · 原版、回归测试、补丁、精简构建和共用输出实验
- [同类产品和社区故障](docs/research.md) · 哪些现成包最接近，哪些故障能核实
- [音频设计与验收计划](docs/design.md) · 多协议交接、声卡权限、异常恢复和对照实验
- [飞牛开发与本地验证](docs/development.md) · 构建、测试、签名准备和实机检查

## 产品取舍

同一个音箱在三类设备列表中都使用 HeyPlay 名称。不同协议可同时待机，音箱每次播放一路。新音源的第一块完整音频写入成功后接管，旧会话关闭时不能切断新会话。

希望首先解决“测试有声，投送却静音”。测试音和真实音频应共用输出路径，界面要能指出问题出在发现、连接、解码还是声卡写入。多声卡独立播放、同曲双输出和同卡混音分别验证。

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
