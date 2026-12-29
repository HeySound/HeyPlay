# 构建 HeyPlay

## 安装 1.3.1 社区版

在[发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.1)按 NAS 处理器选择 x86 或 ARM64 工程，按[本地打包指南](https://github.com/HeySound/HeyPlay/blob/v1.3.1/docs/local-build.md)生成 FPK。工程已含接收器和音频库。ARM64 为实验版，未在飞牛真机上验证。[English instructions](docs/listening.md#local-packaging)

本版供社区用户本地打包。飞牛包版本为 `1.3.1`。请先核对[新增权限和端口](docs/airplay2.md)。商店检查会报告 `privilege.root`，当前构建不适合提交上架。

## 从源码编译 1.3.1

GitHub 在 Release 中自动提供 [v1.3.1 标签快照](https://github.com/HeySound/HeyPlay/tree/v1.3.1)。要重建两个架构的发行工程，请使用本仓库 [sources 分支的 1.3.1 目录](https://github.com/HeySound/HeyPlay/tree/sources/1.3.1)。

```sh
git clone --depth 1 --branch sources --single-branch https://github.com/HeySound/HeyPlay.git HeyPlay-sources
cd HeyPlay-sources/1.3.1
shasum -a 256 -c SHA256SUMS
```

Linux 可用 `sha256sum -c SHA256SUMS`。通过后按[构建说明](https://github.com/HeySound/HeyPlay/blob/sources/1.3.1/README.md)操作。

- [receiver/](https://github.com/HeySound/HeyPlay/tree/sources/1.3.1/receiver) 包含接收器、面板、Go 依赖以及 x86_64 和 ARM64 打包脚本。首次构建会按固定提交取回并校验一个上游协议文件。
- [runtime/](https://github.com/HeySound/HeyPlay/tree/sources/1.3.1/runtime) 包含[小爱组合](docs/airplay2-group.md)发送端源码、两个架构的校验和还原脚本。与 1.2.0 共用原音频库的源码、补丁和许可。

## 从本分支构建接收器

当前分支包含 HeyPlay 源码和上游补丁。先按[准备步骤](lab/README.md#准备)获取固定版本的上游代码，再执行[双架构接收器构建和验证](lab/README.md#构建接收器)。该分支的 `scripts/build.sh` 用于独立检查工具，接收器打包使用 `packaging/receiver/build.sh`。

## 来源与许可

独立的 [HeyPlay Group](bridge/README.md) 使用 [AGPL-3.0-only](bridge/COPYING)，对应源码随工程提供。接收器使用 [GNU GPL v3](COPYING)。[MiAir Plus 原项目说明](UPSTREAM-MIAIR.md)覆盖上游组件，HeyPlay 的实际集成范围见[来源及修改记录](lab/README.md#来源及修改记录)。[社区版 Go 依赖](docs/go-modules.txt)及[许可](THIRD-PARTY-GO.txt)对应 1.3.1。另见[面板图形](packaging/receiver/LICENSE.material)和[界面样式](packaging/receiver/LICENSE.ios27)。

## 飞牛开发者中心预览包

管理面板使用飞牛统一网关。平台包按[官方原生应用示例](https://developer.fnnas.com/docs/examples/native/)声明最低系统版本为 fnOS 1.1.3100。飞牛 App 1.36.0 及以上版本支持面板的手机入口外观设置。

社区工程的时钟准备脚本需要 root。[飞牛应用中心要求](https://developer.fnnas.com/docs/faq/)应用以包用户运行。开发者预览包和社区工程共用版本、接收器、界面、图标和音频运行库。预览包只加入 audio 组，无需 root，不调整系统端口策略，也不会给时钟组件赋予额外权限。

若系统限制 UDP 319/320，默认回退到 AirPlay 1，DLNA 和小米妙播接收可继续工作。小爱音箱组合需要 AirPlay 2。组合只向网络音箱输出时，时钟不可用会停止该路接收，以免本地意外出声。

本分支准备 1.3.2，发布页和在审版本仍为 1.3.1。请用同一版本的工程和脚本。处理 1.3.1 工程时用 [main 上对应的转换脚本](https://github.com/HeySound/HeyPlay/blob/c648244c68c1f617a8d130b59da77733cf288005/scripts/store-project.py)。

在本仓库根目录，用下列命令从**已校验的对应架构工程**生成独立目录。先按[本地指南](docs/local-build.md)执行校验，再用已配置[开发者签名](https://developer.fnnas.com/docs/quick-started/app-signing/)的 fnpack 构建。两个架构分别操作，保持相同版本。

```sh
python3 scripts/store-project.py /path/to/verified-project/heyplay /path/to/new-project
cd /path/to/new-project
fnpack build
```

## 配对核验

从 1.3.2 开始，在仓库根目录用[双渠道检查](scripts/check-channels.py)核对各架构的两份签名包。Intel 和 AMD 使用 `amd64`，64 位 ARM 使用 `arm64`。检查仅读取本地文件。

```sh
python3 scripts/check-channels.py --arch amd64 /path/to/community.fpk /path/to/store.fpk
```

两个版本的接收器、运行库、面板、图标、许可证、网关入口和版本号须相同。另核对包内清单、文件权限和同一开发者证书。商店包只允许预期的权限声明、启动脚本和说明变化，以及随内容变化的校验和签名信息。证书信任和上架资格由飞牛核验。
