# 构建 HeyPlay

## 安装 1.0.1 社区版

在[发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.0.1)按 NAS 处理器选择 x86 或 ARM64 工程，按[本地打包指南](docs/local-build.md)生成 FPK。工程已含接收器和音频库。ARM64 为实验版，未在飞牛真机上验证。[English instructions](docs/listening.md#local-packaging)

## 从源码编译 1.0.1

下载[合并源码包](https://github.com/HeySound/HeyPlay/releases/download/v1.0.1/HeyPlay-1.0.1-sources.tar.gz)，在发布说明展开 SHA-256 核对文件。解压后按包内 README 操作。

- `receiver/` 包含 Go 接收器、面板、vendor 依赖和两种架构的打包脚本。首次构建会按固定提交获取并校验一个上游协议文件。
- `runtime/` 包含音频库源码、补丁、许可证、两种架构各自的重建脚本和校验清单。

GitHub 自动生成的 ZIP 和 tar.gz 是[原始标签快照](https://github.com/HeySound/HeyPlay/tree/v1.0.1)。复现两个架构请使用上面的合并源码包。

## 从 main 构建 1.1.0 测试版

当前分支包含 HeyPlay 源码和上游补丁。先按[准备步骤](lab/README.md#准备)获取固定版本的上游代码，再执行[Intel 接收器构建和验证](lab/README.md#intel-接收器-110-测试版)。该分支的 `scripts/build.sh` 用于独立检查工具，接收器打包使用 `packaging/receiver/build.sh`。

## 来源与许可

接收器使用 [GNU GPL v3](COPYING)。[MiAir Plus 原项目说明](UPSTREAM-MIAIR.md)覆盖上游组件，HeyPlay 的实际集成范围见[来源及修改记录](lab/README.md#来源及修改记录)。[社区版 Go 依赖](docs/go-modules.txt)及[许可](THIRD-PARTY-GO.txt)对应 1.0.1。另见[面板图形](packaging/receiver/LICENSE.material)和[界面样式](packaging/receiver/LICENSE.ios27)。
