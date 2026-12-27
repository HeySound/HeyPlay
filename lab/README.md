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
- `prototype` 在精简目录临时加入 [HeyPlay Port](../internal/output/port.go)，用独立控制器共享一个模拟写入端。重复 5 轮[换源](miair/shared_test.go.txt)和 SOAP 测试。生产版尚需把模拟输出替换成长期打开、可取消的声卡写入端。

### Intel 回环与接收实验

```sh
./lab/miair/run.sh "$work/miair" receiver-x86
```

[实验入口](miair/receiver.go.txt)在临时精简树中编译，默认仅在本机检查经典 AirPlay RTSP 和 DLNA，禁止解码。开发机构建时先以竞态检测运行该模式，再生成 `dist/heyplay-lab-linux-amd64`。独立的命令行模式允许在专用 Linux 环境列出端点或指定单个局域网地址和声卡。该路径使用带补丁的本地输出控制器，尚未切换为共享物理写入端。真实接收需外部 FFmpeg、ALSA 后端，AirPlay 2 还需独立的原生运行库与时钟权限。局域网监听、音量上限和热插拔未做硬件验收，禁止对公网开放。自测包的桌面入口仅运行回环。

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
| `miair/` | [BearHero520 与贡献者](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) · [来源](https://github.com/BearHero520/miair-plus/blob/v2.2.0/UPSTREAM.md) · [GPLv3](miair/COPYING) | 端点检查、静音、首帧交接、接收器回调、转码槽，增加 Go 回归及集成测试 |
| `fusion/` | [youyoudezhuzhu 与贡献者](https://github.com/youyoudezhuzhu/FusionPlay/tree/0f64ffa27cb3abe6f80772eee0e8b9b19b094ef1) · [第三方声明](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/THIRD_PARTY_NOTICES.md) · [AGPL-3.0-only](fusion/COPYING) | 试音写失败处理、全局音量、丢帧计数及新增测试 |

`run.sh` 会在临时目录编译上游代码。未内置上游二进制、第三方运行库或设备凭据。未向上游提交或发布衍生安装包。
