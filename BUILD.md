# 构建 HeyPlay

开发分支 1.3.0-1 新增[小爱组合](docs/airplay2-group.md)。在原有 1.2 运行库副本中加入与目标架构匹配的 [HeyPlay Group、AAC 编码器和独立源码归档](bridge/README.md)，再运行接收器打包脚本。开发包见[本地验证说明](docs/local-dev130.md)。以下是已发布的 1.2.0 流程。

## 安装 1.2.0 社区版

在[发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.2.0)按 NAS 处理器选择 x86 或 ARM64 工程，按[本地打包指南](docs/local-build.md)生成 FPK。工程已含接收器和音频库。ARM64 为实验版，未在飞牛真机上验证。[English instructions](docs/listening.md#local-packaging)

本版供社区用户本地打包。飞牛包版本为 `1.2.0-2`。请先核对[新增权限和端口](docs/airplay2.md)。商店检查会报告 `privilege.root`，当前构建不适合提交上架。

## 从源码编译 1.2.0

GitHub 在 Release 中自动提供 [v1.2.0 标签快照](https://github.com/HeySound/HeyPlay/tree/v1.2.0)。要重建两个架构的发行工程，请使用本仓库 [sources 分支的 1.2.0 目录](https://github.com/HeySound/HeyPlay/tree/sources/1.2.0)。

```sh
git clone --depth 1 --branch sources --single-branch https://github.com/HeySound/HeyPlay.git HeyPlay-sources
cd HeyPlay-sources/1.2.0
shasum -a 256 -c SHA256SUMS
```

Linux 可用 `sha256sum -c SHA256SUMS`。通过后按[构建说明](https://github.com/HeySound/HeyPlay/blob/sources/1.2.0/README.md)操作。

- [receiver/](https://github.com/HeySound/HeyPlay/tree/sources/1.2.0/receiver) 包含接收器、面板、Go 依赖以及 x86_64 和 ARM64 打包脚本。首次构建会按固定提交取回并校验一个上游协议文件。
- [runtime/](https://github.com/HeySound/HeyPlay/tree/sources/1.2.0/runtime) 包含音频库源码、Debian 补丁、许可证和两个架构的还原及重建脚本。

## 从 main 构建当前接收器

当前分支包含 HeyPlay 源码和上游补丁。先按[准备步骤](lab/README.md#准备)获取固定版本的上游代码，再执行[Intel 接收器构建和验证](lab/README.md#intel-接收器-112)。该分支的 `scripts/build.sh` 用于独立检查工具，接收器打包使用 `packaging/receiver/build.sh`。

## 来源与许可

接收器使用 [GNU GPL v3](COPYING)。[MiAir Plus 原项目说明](UPSTREAM-MIAIR.md)覆盖上游组件，HeyPlay 的实际集成范围见[来源及修改记录](lab/README.md#来源及修改记录)。[社区版 Go 依赖](docs/go-modules.txt)及[许可](THIRD-PARTY-GO.txt)对应 1.2.0。另见[面板图形](packaging/receiver/LICENSE.material)和[界面样式](packaging/receiver/LICENSE.ios27)。
