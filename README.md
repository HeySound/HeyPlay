# HeyPlay

让接在飞牛 NAS 上的有源音箱也能接收手机投送。目标是一个原生 fnOS 应用，支持 AirPlay 音频和 DLNA 播放器，用户可以选择主板 3.5 mm 输出、USB 音箱或 USB DAC。

**优先开发 Intel / AMD x86_64 版。** 0.2.0 自测包已在 Intel 飞牛上安装，经典 AirPlay 控制握手与 DLNA 本机回环通过。开发机另用真实 FFmpeg 和模拟声卡验证了 DLNA 拉流及换源。尚未验证手机投送、AirPlay 2 时钟和真实音箱出声。没有正式安装包。

## 为什么这样做

首选基于 MiAir Plus 的接收模块做精简实验。HeyPlay 维护[每个输出的写入控制](internal/output/port.go)、声卡选择、诊断与飞牛权限。FusionPlay 用作另一套引擎的对照。两套上游补丁均单独保存，基础检查包不含接收器，0.2.0 调试包单独构建。

- [源码评估和实测数据](docs/source-review.md) · 两个版本能做什么、复现了哪些问题、为什么这样取舍
- [实验与复现步骤](lab/README.md) · 原版、回归测试、补丁、精简构建和共用输出实验
- [同类产品和社区故障](docs/research.md) · 哪些现成包最接近，哪些故障能核实
- [音频设计与验收计划](docs/design.md) · 双协议交接、声卡权限、异常恢复和对照实验
- [飞牛开发与本地验证](docs/development.md) · 构建、测试、签名准备和实机检查

## 产品取舍

首版建议把一个物理输出显示为一个接收器。iPhone 或 Mac 在隔空播放里能找到它，支持 DLNA 的音乐 App 也能找到它。新音源准备成功后接管，失败时保留原来的播放。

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

需要 Go、Bash、curl、Python 3 和官方 fnpack。构建脚本只生成供本地调试的未签名包。使用前请阅读[测试范围和限制](docs/development.md)。HeyPlay 是 HeySound 的独立项目，未获得 Apple 或飞牛的产品认证。
