# 从源码构建 HeyPlay 1.0.0

目标平台为飞牛 fnOS 的 Intel x86_64 设备。在 macOS 或 Linux 开发机上操作。只想用现成的接收器本地打包，可直接查看[本地构建指南](docs/local-build.md)。

## 选择源码

| 来源 | 包含内容 |
| --- | --- |
| 本仓库 | 接收器、面板、HeyPlay 测试、打包脚本和[依赖清单](docs/go-modules.txt)。首次运行 `build.sh` 时用 Go 获取依赖 |
| [接收器源码包](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.0/HeyPlay-1.0.0-source.tar.gz) | 增加 Go 依赖源码和上游测试，可配合本地 MiAir Plus 镜像离线编译 |
| [音频运行库源码包](https://github.com/HeySound/HeyPlay-Releases/releases/download/v1.0.0/HeyPlay-1.0.0-runtime-sources.tar.gz) | FFmpeg、ALSA 等运行库的源码、许可、构建和校验脚本。仅打包应用或重建运行库时需要 |

各文件见 [v1.0.0 发布页](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.0)。下载时选择发布附件里的具体文件。GitHub 自动生成的 Source code 归档和本仓库内容一致，省略了 Go 依赖源码。

## 编译接收器

建议使用构建本版的 Go 1.27.5，另需 Python 3.9 或更高版本和 curl。在本仓库根目录或接收器源码包解压目录运行以下命令。

```sh
./build.sh
shasum -a 256 heyplay-receiver-linux-amd64
```

Linux 也可用 `sha256sum`。本版接收器的 SHA-256 为 `07ac42575fa3be71ec566576d6e5f44fea9c3c014764f90887dfb0a16d042ce1`。该值只用于核对接收器程序。编译参数见 [build.sh](build.sh)。

两种来源均需取回 [MiAir Plus 的原始 AirPort 协议文件](https://raw.githubusercontent.com/BearHero520/miair-plus/78b830eb9e62003dfe1fe615a04c93cef807c2ae/internal/airplay/airport.go)。其中包含[上游说明](UPSTREAM-MIAIR.md)列出的公开互操作常量。首次构建由 [restore.py](restore.py) 自动下载，校验后保存在本机。文件已加入 Git 忽略列表。

离线编译时，请使用含有 `vendor/` 的接收器源码包，并提前准备包含[固定提交](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae)的 MiAir Plus Git 镜像或[归档](https://github.com/BearHero520/miair-plus/archive/78b830eb9e62003dfe1fe615a04c93cef807c2ae.tar.gz)解压目录。将该目录传给脚本。

```sh
./build.sh /path/to/miair-plus
```

所有恢复途径都会校验 `internal/airplay/airport.go` 的 SHA-256 `2d7910f92ef0162df921c4be11553026290be5f022ed1304a5120799f08d75d7`。文件已存在且校验失败时，脚本会停止并保留本地修改。要编译自己修改过的协议文件，可在完成首次构建后直接执行 [build.sh](build.sh) 末尾的 `go build` 命令。

## 本地测试

以下命令面向本仓库快照，需先完成一次构建。在支持 Go 竞态检测的宿主机上安装 C 编译器和 FFmpeg，后者需支持 lavfi、AAC、FLAC、libmp3lame 和 FLV。

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
go vet -mod=vendor ./...
go test -mod=vendor -race -count=1 -timeout 60s ./...
go run -mod=vendor ./receiver -mode check-all
```

最后一项只用回环地址验证经典 AirPlay、DLNA 和小米妙播能同时监听。手机发现与音箱出声需在目标设备验证。

## 从编译结果打本地调试包

先安装飞牛官方的 `fnpack` 并加入 PATH。在本仓库根目录执行下列命令。准备一个空目录，将音频运行库源码包和 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0) 的 `miair-plus-2.2.0-x86.fpk` 放入该目录。将 `work` 设为它的绝对路径。

```sh
work=/path/to/downloads
tar -xzf "$work/HeyPlay-1.0.0-runtime-sources.tar.gz" -C "$work"
audio="$work/HeyPlay-1.0.0-runtime-sources"
python3 "$audio/restore.py" "$work/miair-plus-2.2.0-x86.fpk" "$work/runtime"
HEYPLAY_BUILD=debug bash packaging/receiver/build.sh ./heyplay-receiver-linux-amd64 "$work/runtime"
python3 packaging/receiver/verify.py dist/heyplay-1.0.0-x86-debug.fpk
python3 "$audio/check-fpk.py" dist/heyplay-1.0.0-x86-debug.fpk
```

此处调用的是音频运行库归档中的 `restore.py`。它核对原始 FPK 的摘要，提取运行库并补齐许可文件，目标目录须尚不存在。要从源码编译音频库，请按该归档内的 README 操作。上述未签名 FPK 仅用于本地调试，请勿分发或上架。

## 来源与许可

HeySound contributors 于 2026-12-27 修改 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae)，增加接收器入口、权限与偏好设置、控制面板、蓝牙环境检测、音频输出切换和 FLV 音频提取，并调整投送切换、播放进度和协议集成。接收器及修改按 [GPL-3.0](COPYING) 发布。

[上游说明](UPSTREAM-MIAIR.md)描述原始的 MiAir Plus，包括 MiAir Next、MiAir 及 UPnP SCPD 文件的来源。HeyPlay 只使用其中的接收与媒体处理相关代码，提供经典 AirPlay。本版未集成原生 AirPlay 2 组件、上游管理网页或云端账号服务。

第三方项目各自保留许可，详见 [Go 依赖和运行时](THIRD-PARTY-GO.txt)、[面板图形](packaging/receiver/LICENSE.material)和[界面样式](packaging/receiver/LICENSE.ios27)。
