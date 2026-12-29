# HeyPlay 1.3.2 · x86_64 与 ARM64 接收器源码

HeySound contributors 于 2026-12-30 修改 MiAir Plus v2.2.0。接收器及本次修改按
[GPL-3.0](COPYING) 发布。第三方库、图标和界面样式保留各自许可。
本包为实际参与构建的裁剪源码树，附 Go vendor 依赖、面板、安装与打包脚本。
需要单独取回的唯一 Go 源文件是 [internal/airplay/airport.go](https://raw.githubusercontent.com/BearHero520/miair-plus/78b830eb9e62003dfe1fe615a04c93cef807c2ae/internal/airplay/airport.go)。

## 编译

使用 go1.27.5、Python 3 和 curl。在解压后的根目录执行以下命令。
首次构建自动下载并校验上述文件，Go 依赖直接取自 vendor。

```sh
./build.sh
shasum -a 256 heyplay-receiver-linux-amd64
```

x86_64 接收器 SHA-256 为 `21bd78e13e3d24c250200043b4cf2dd73019c581631cbe7e0546a2fe816f5580`。ARM64 接收器 SHA-256 为 `afeae70c0427e61882faa6b85e309c80e1f64be8587c02bab3f2f1d17cff99f4`。
如需 ARM64，执行 `HEYPLAY_ARCH=arm64 ./build.sh`，再校验 `heyplay-receiver-linux-arm64`。这些值只校验接收器程序。

离线构建时，将包含固定提交的 MiAir Plus Git 镜像或 v2.2.0 归档解压目录传给构建脚本。

```sh
./build.sh /path/to/miair-plus
```

上游固定提交为 [78b830eb9e62003dfe1fe615a04c93cef807c2ae](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae)。
[未改动的协议文件](https://raw.githubusercontent.com/BearHero520/miair-plus/78b830eb9e62003dfe1fe615a04c93cef807c2ae/internal/airplay/airport.go)含上游公开的 AirPort 协议互操作常量，
见 [MiAir Plus 原始说明](UPSTREAM-MIAIR.md)。该文件未内嵌在此压缩包中。
可从[固定版本归档](https://github.com/BearHero520/miair-plus/archive/78b830eb9e62003dfe1fe615a04c93cef807c2ae.tar.gz)中取得。
无论来源，restore.py 均会核对 SHA-256 `2d7910f92ef0162df921c4be11553026290be5f022ed1304a5120799f08d75d7`，不覆盖已有改动。
若要修改此文件，先通过 restore.py 恢复原版，再自行执行 build.sh 中的 go build 命令。

在支持 race 的宿主机上完成恢复后，可运行本地检查。

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off
go test -mod=vendor -race ./receiver
go run -mod=vendor ./receiver -mode check-all
```

## 来源和改动

* [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 的 internal 包提供接收协议与媒体处理。
  MiAir Next 与 MiAir 的来源说明、UPnP SCPD 文件来历见 UPSTREAM-MIAIR.md。
  该文件描述原始上游整体发行物。HeyPlay 未打包上游服务器、云端账号、原始网页。
* HeyPlay 添加 receiver 入口、面板、权限与偏好管理、协议开关、蓝牙环境检测、
  internal/output、internal/flvaudio，并修改媒体输出、流转接、进度处理和协议集成。
* [Go 依赖与许可](THIRD-PARTY-GO.txt)、[图形许可](packaging/receiver/LICENSE.material)、
  [界面样式许可](packaging/receiver/LICENSE.ios27)。各依赖版本见 vendor/modules.txt。
* FFmpeg、ALSA 和 AirPlay 2 运行库资料见[构建目录](https://github.com/HeySound/HeyPlay/tree/sources/1.3.2/runtime)。FPK 打包需安装 fnpack，
  准备与本版匹配的 x86 运行库目录，再运行
  `bash packaging/receiver/build.sh ./heyplay-receiver-linux-amd64 /path/to/runtime`。
  ARM64 需准备对应架构的运行库，执行
  `HEYPLAY_ARCH=arm64 bash packaging/receiver/build.sh ./heyplay-receiver-linux-arm64 /path/to/runtime`。
