# 音频接收器对照实验

本目录用于复现[源码评估](../docs/source-review.md)中的观察。固定版本、原版与补丁分开跑。脚本仅从本地 Git 标签导出临时树，不改输入仓库。默认 FPK 构建不引用本目录。

## 准备

从 HeyPlay 仓库根目录操作。需要 Bash、Git、tar、Python 3、Rust 和 Cargo、启用竞态检测的 Go 工具链、FFmpeg 与同目录的 ffprobe。首次执行会下载并校验模块。已验证 macOS arm64、Go 1.27.5、Rust 1.101.0 和 FFmpeg 8.1.2。Linux 上还需能使用本机 C 编译器运行 Go 竞态检测。建议在隔离的普通用户环境运行。

```sh
work=$(mktemp -d)
git clone --depth=1 --branch v2.2.0 https://github.com/BearHero520/miair-plus.git "$work/miair"
git clone --depth=1 --branch v1.7.18 https://github.com/youyoudezhuzhu/FusionPlay.git "$work/fusion"
```

已有本地克隆时直接传目录即可，须包含相应标签和对象。上游仓库含协议兼容材料，勿将整树、生成文件或个人配置提交到 HeyPlay。

## MiAir Plus 2.2.0

```sh
./lab/miair/run.sh "$work/miair" baseline
./lab/miair/run.sh "$work/miair" reproduce
```

`reproduce` 只在原版加新测试，**预期以失败状态退出**。核对具体失败名与报告，不把环境错误计作复现。单独运行下面的命令验证补丁。

```sh
./lab/miair/run.sh "$work/miair" patched
./lab/miair/run.sh "$work/miair" build
./lab/miair/run.sh "$work/miair" prototype
```

- `baseline` 跑七个 Go 包。`patched` 叠加 [output.patch](miair/output.patch)、[bridge.patch](miair/bridge.patch) 与 [seek.patch](miair/seek.patch)，另跑原管理层的三项定向 Seek 测试和 go vet。`TestNativeReceiver` 需要真实原生进程，脚本显式跳过。
- [设备与会话](miair/local_test.go.txt)、[静音](miair/mute_test.go.txt)、[桥接](miair/bridge_test.go.txt)、[连续拖动](miair/seek_test.go.txt) 与 [SOAP 到 PCM](miair/pipeline_test.go.txt) 在临时树内作为 Go 测试文件编译。测试使用回环 HTTP、UDP、RTSP、合成样本及内存写入端。拖动进度用短脚本模拟转码进程，其余解码联测调用本机 FFmpeg。
- `build` 在空目录中仅保留七个 Go 包和模块文件，以 `CGO_ENABLED=0` 编译 Linux amd64 与 arm64 库。这个步骤不产生可安装的接收服务。
- `prototype` 在精简目录临时加入 [HeyPlay Port](../internal/output/port.go)，用独立控制器共享一个模拟写入端。重复 5 轮[换源](miair/shared_test.go.txt)和 SOAP 测试。此模式仅测模拟输出。接收器面板另有按需打开的 ALSA 后端。

### Intel 回环与接收实验

```sh
./lab/miair/run.sh "$work/miair" receiver-x86
```

[实验入口](miair/receiver.go.txt)在临时精简树中编译，默认仅在本机检查 AirPlay 1 RTSP 和 DLNA，禁止解码。开发机构建时先以竞态检测运行该模式，再生成 `dist/heyplay-lab-linux-amd64`。独立的命令行模式允许在专用 Linux 环境列出端点或指定单个局域网地址和声卡。该路径使用带补丁的本地输出控制器，尚未切换为共享物理写入端。真实接收需外部 FFmpeg、ALSA 后端，AirPlay 2 还需独立的原生运行库与时钟权限。局域网监听、音量上限和热插拔未做硬件验收，禁止对公网开放。自测包的桌面入口仅运行回环。

### 外部接收端与蓝牙实验

使用上面的 MiAir Plus 克隆和本机 FFmpeg。在仓库根目录运行以下命令。预览只写到指定的本地文件，可以用浏览器直接打开。

```sh
go test -race -count=1 ./internal/pairing
./lab/miair/run.sh "$work/miair" pcm-input
go run scripts/preview-pairing.go > "$work/HeyPlay.html"
```

- [配对窗口](../internal/pairing/window.go)与[完整面板中的蓝牙入口](bluetooth/pairing.html)分别验证策略和操作，界面无网络请求。保留原有三项开关和设备选择。从「蓝牙接收 → 配对与管理」点「连接新设备」后可点「模拟手机请求」体验确认和拒绝。演示设备、配对码和系统成功事件均为模拟。详见[操作和接入限制](../docs/bluetooth.md)。
- [面板联动回归](bluetooth/check-panel.js)需通过 Playwright CLI 运行。将生成的 HeyPlay.html 单独放入空的预览目录，使用仅监听 127.0.0.1 的静态服务器。打开该页后在临时输出目录运行 `playwright-cli run-code --filename=/绝对路径/heyplay/repo/lab/bluetooth/check-panel.js`。脚本仅接受本机预览页，验证九种视口、原三协议、总开关、投送指南、两个设备选择器、自动恢复，以及配对前后设置保持。截图输出到运行目录。
- `pcm-input` 只在临时树增加 [godbus v5.2.4](https://github.com/godbus/dbus/tree/v5.2.4)、配对策略和这两组实验代码。执行 go vet 和三轮竞态测试，再交叉编译 Linux amd64 测试程序，结束后删除临时树。不会启动蓝牙、访问系统总线、打开声卡或修改调试包。
- [BlueALSA 接收测试](miair/bluealsa_test.go.txt)模拟 D-Bus，使用操作系统管道。19 个场景覆盖新旧采样率字段、授权与配对复核、启动后序号变化、多个手机、错误方向和格式、阻塞读取、音量限制及 DLNA → 蓝牙 → AirPlay 换源。
- [PCM 实验](miair/pcm_input_test.go.txt)以合成样本和内存输出验证 44.1、48、88.2、96、176.4、192 kHz 的双声道有符号小端 PCM，每个采样率分别测试 16、紧凑 24 和 32 位。输出统一为 44.1 kHz 双声道 16 位。另测空输入、截断、分块、跨协议接管和取消。实验不包含[华为 HiPlay](../docs/hiplay.md) 的无线发现、认证和媒体会话。

### 构建接收器

见 [AirPlay 2 与切歌](../docs/airplay2.md)、[接收器选择](miair/ap2.go.txt)、[接管补丁](miair/handoff.patch)与[回归用例](miair/handoff_test.go.txt)。

在仓库根目录使用本页开头创建的 `$work` 和上游克隆。另需 GitHub CLI、fnpack 及支持 lavfi、AAC、FLAC、libmp3lame 编码和 FLV 封装的本机 FFmpeg。本分支构建 1.3.2，沿用 1.3.1 的音频运行库。用同一个版本的已发布工程和校验清单还原运行库。输出目录须为空或不存在。

```sh
gh release download v1.3.1 --repo HeySound/HeyPlay \
  --pattern 'HeyPlay-1.3.1-*-fnpack-project.tar.gz' --dir "$work"
git clone --depth 1 --branch sources --single-branch https://github.com/HeySound/HeyPlay.git "$work/sources"
./lab/miair/run.sh "$work/miair" app-both
for arch in amd64 arm64; do
  case "$arch" in
    amd64) target=x86_64 ;;
    arm64) target=arm64 ;;
  esac
  python3 "$work/sources/1.3.1/runtime/restore.py" "$target" \
    "$work/HeyPlay-1.3.1-$target-fnpack-project.tar.gz" "$work/lib-$arch"
  HEYPLAY_ARCH="$arch" HEYPLAY_BUILD=debug bash packaging/receiver/build.sh \
    "dist/heyplay-receiver-linux-$arch" "$work/lib-$arch"
  python3 packaging/receiver/verify.py --arch "$arch"
done
```

只需要 Intel 或 AMD 时，可使用 `app-x86` 并将循环限制为 `amd64`。命令只生成本地调试包。签名包和开发者中心的核验见[构建指南](../BUILD.md#飞牛开发者中心预览包)。

- [运行库准备脚本](miair/runtime.py) 固定校验[上游发行包](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0)的 SHA-256。提取 FFmpeg、Shairport Sync、NQPTP、所需动态库、ALSA 配置和许可资料，静态检查 ELF 依赖。本版还需要 [HeyPlay Group 和 AAC 编码器](../bridge/README.md)。上面的命令会一并校验并恢复。
- `app-x86` 和 `receiver-x86` 编译相同代码，分别生成接收器和检查工具所需的文件名。面板入口使用[三协议服务](miair/stack.go.txt)、[每个端点的音频处理](miair/audio.go.txt)与[协议分配](miair/routing.go.txt)及[设备适配](miair/audio_hook.go.txt)，不使用旧的命令行双协议播放模式。临时树增加上游 miplay 包。[新补丁](miair/miplay.patch)在写入端失效时取消妙播解码，并在接收器待机时刷新发现记录。
- [响应式控制面板](../docs/interface.md)可在本机模拟。总开关与单项联动、停用中修改路由、运行中只改自动恢复、切换输出失败、部分协议失效和过期提交均有独立用例。修改界面前执行 `go run scripts/preview-panel.go` 可直接预览。
- 0.3.1 起的 [DLNA 补丁](miair/music.patch)用于两个架构的接收器，配合[本机定位](miair/position.patch)、[本地状态检查](miair/dlna_hook.go.txt)和[流格式适配](miair/music.go.txt)。[应用投放测试](miair/music_test.go.txt)和[定位用例](miair/position_test.go.txt)用合成信号。另在仓库根执行 `go test -race -count=1 ./...` 与 `go vet ./...`，覆盖[纯音频 FLV 提取](../internal/flvaudio)。
- [音量测试](miair/volume_test.go.txt)验证 DLNA 的 SetVolume、GetVolume 和静音，比较三协议处理后的 PCM 采样值，并检查切换、保存和重启时的音量隔离。
- [试音测试](miair/tone_test.go.txt)检查三脉冲时序、音量上限、静音保护、投送抢占、模拟输入、错误节奏、噪声和输出失败。麦克风采集使用 [purego](https://github.com/ebitengine/purego/tree/v0.11.3) 调用随包提供的 ALSA，校验值见 [microphone.sum](miair/microphone.sum)。仅在管理员选定飞牛输入并点击试音后运行短时采集进程。
- [多路测试](miair/multistack_test.go.txt)让 AirPlay 回环、合成 FLAC 的 DLNA 播放和妙播 PCM 回调同时写入三个虚拟端点，检查每一路均到达后再放行。另有[旧版设置迁移、分配与恢复](miair/routing_test.go.txt)和[并发静音检查](miair/groupcheck_test.go.txt)，测试不需要真实声卡。
- [接收器测试](miair/receiver_test.go.txt)用竞态检测重复三轮，覆盖管理授权、表单校验、启停与端口释放、端口冲突下其他协议继续工作、模拟音量和会话交接。另测上游发现报文和[妙播解码](miair/mi_bridge_test.go.txt)，后者把合成脉冲编码成 AAC 后从解码器标准输入送入，检查非零 PCM、失去写入权后及时释放。没有模拟完整手机连接。
- `-mode check-all` 仅回环，禁用组播和声卡，检查三种监听能同时启动，以及 AirPlay 1 与 DLNA 的控制响应。部署状态见[实机记录](../docs/development.md)。不会在安装时自动执行测试。
- 本地未签名调试包仅用于内部验证。[1.3.1 发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.1)提供两个架构的预编译工程。[sources 分支](https://github.com/HeySound/HeyPlay/tree/sources/1.3.1)提供对应源码、依赖、许可和构建脚本。要复现发行运行时，请按该目录中的 `runtime/README.md` 操作。本版 root 启动脚本不符合商店上架要求。

## FusionPlay 1.7.18

```sh
./lab/fusion/run.sh "$work/fusion" baseline
./lab/fusion/run.sh "$work/fusion" reproduce
```

`reproduce` 在上游模拟设备测试末尾追加[四项回归用例](fusion/regression.rs)，**预期四项均失败**。随后单独运行修复版。

```sh
./lab/fusion/run.sh "$work/fusion" patched
```

该流程使用[独立 Cargo 清单](fusion/Cargo.toml)与锁文件，在临时树编译配置、会话、音量及音频代码，去掉 ALSA 模块和直接调用 ALSA 的构造函数。修复版另应用 [fix.patch](fusion/fix.patch)。此处测量设备线程和 PCM，不编译完整播放器、Flutter 页面或网络接收器。

## 来源及修改记录

2026-12-27，HeyPlay 为本地对照实验制作补丁与测试。两条实验路线分别保留各自来源及许可。补丁中的上下文归各上游作者，第三方文件仍按原许可处理。实验用的本地补丁与配套测试分别按下列对应条款管理。此说明只涉及对应实验目录。

| 目录 | 依据与许可 | 修改 |
| --- | --- | --- |
| `miair/` | [BearHero520 与贡献者](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) · [来源](https://github.com/BearHero520/miair-plus/blob/v2.2.0/UPSTREAM.md) · [GPLv3](miair/COPYING) | 端点检查、静音、首帧交接、接收器回调、转码槽、妙播解码退出、面板与共用输出，增加 Go 回归及集成测试 |
| `fusion/` | [youyoudezhuzhu 与贡献者](https://github.com/youyoudezhuzhu/FusionPlay/tree/0f64ffa27cb3abe6f80772eee0e8b9b19b094ef1) · [第三方声明](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/THIRD_PARTY_NOTICES.md) · [AGPL-3.0-only](fusion/COPYING) | 试音写失败处理、全局音量、丢帧计数及新增测试 |

`run.sh` 会在临时目录编译上游代码。未内置上游二进制、第三方运行库或设备凭据。未向上游提交或发布衍生安装包。
