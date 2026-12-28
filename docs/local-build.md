# HeyPlay 1.3.1 · 飞牛本地打包

飞牛应用中心显示 `1.3.1`。社区版启动脚本以 root 准备应用目录和 NQPTP 时钟权限。接收服务降权为 heyplay 用户。应用商店检查会报告 `privilege.root`。本版不提交商店。

按 **NAS 的处理器** 在 [1.3.1 发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.1) 选择一个工程。Intel 或 AMD 选 x86_64，64 位 ARM 选 arm64。ARM64 工程尚未在飞牛真机上验证，不适用于 32 位 ARM。

两个工程均含预编译的接收器和音频库。只需在 macOS 或 Linux 上用 Python 3.8+ 和 fnpack 生成 FPK，无须另下源码。开发机和 NAS 可以使用不同架构。

## 1. 下载和校验

在下载目录打开终端。下例用于 Intel 或 AMD，ARM64 用户将第一行改为 `arch=arm64`。使用 Linux 时将 `shasum -a 256` 换成 `sha256sum`。

```sh
arch=x86_64
project="HeyPlay-1.3.1-${arch}-fnpack-project"
shasum -a 256 "$project.tar.gz"
```

将结果与发布说明中展开的 **SHA-256** 对照。仅在摘要一致时继续，在同一终端执行以下命令。

```sh
tar -xzf "$project.tar.gz" &&
cd "$project" &&
./build.py --check
```

`--check` 仅校验工程和说明文件，不安装应用，也不调用 fnpack。SHA-256 可以发现文件损坏或版本混用，发布者身份和签名信任由飞牛核验。

## 2. 在开发机上打包

请按[飞牛官方 fnpack 文档](https://developer.fnnas.com/docs/cli/fnpack/)准备适配**开发机**的工具，确认授权和来源。以下示例假设 `fnpack` 已在 PATH 中。如需指定位置，可在构建命令末尾加 `--fnpack "/工具目录/fnpack"`。

**签名打包为默认方式。** 按[飞牛应用签名指南](https://developer.fnnas.com/docs/quick-started/app-signing/)申请并导入自己的有效证书，核对开发者账号和应用归属。将签名材料保存在工程以外的专用目录，切勿把私钥放入应用、压缩包或代码仓库。

```sh
fnpack cert status
./build.py
```

成功后，`out/` 下会有对应架构的 `*-signed.fpk` 和同名的 `.sha256` 文件。脚本使用官方 `fnpack build`，并在导出前检查签名材料是否齐全。签名失败时不会退回无签名模式。实际签名有效性、账号权限和应用归属仍须通过平台校验。

**仅限本地开发调试。** 如需在自己的测试设备上验证，可按官方指南明确选择调试模式。

```sh
./build.py --debug
```

此命令使用 `fnpack build --nosign`，在本机生成 `out/*-local-debug.fpk` 和校验文件。调试包不得分发或提交上架。仅在确认来源、权限和风险后，按飞牛应用中心的系统提示手动安装到测试设备。校验失败时先检查来源和签名配置。

## 3. 验证和排错

- 以管理员身份打开 HeyPlay，选中已连接的 USB 音箱或 3.5 mm 模拟输出，以及和手机同网的网卡。仅在可信局域网开启服务。应用用独立包用户运行，加入 `audio` 组以访问声卡。
- 在「播放诊断」中确认输出和网卡。服务开启且空闲时可点「静音检查输出」。这会写入 150 毫秒全零数据，只检查播放组件能否完成写入并正常退出。首次失败可稍等再试，反复失败请检查连接、权限和设备占用。
- 手机可用 AirPlay 2、AirPlay 1、DLNA 或实验性小米妙播测试。先调低实体音箱音量，再确认发现、播放、暂停、切换和停止。在状态卡下拖动音量滑杆，点喇叭图标可静音和恢复。AirPlay 2 时钟不可用时会自动切到 AirPlay 1。蓝牙接收仍处于检测阶段。
- 验证升级前先记录已有网卡、音箱和自动恢复设置。升级会短暂中断接收。若网卡或设备发生变化，请重新选择。
- 找不到 fnpack 时检查工具路径和可执行权限。文件校验失败时，解压到新的空目录。重复构建时先移走 `out/` 里的同名文件，脚本不会覆盖旧包。

## 工程与源码

`heyplay/` 是待打包工程，包含 `manifest`、`cmd/`、`config/`、`wizard/`、图标和 `app/`。打包脚本只将校验通过的清单文件复制到临时目录，不修改源工程。工程有改动时应自行复核，使用官方工具重新打包。

接收器基于 MiAir Plus v2.2.0，适用 GNU GPL v3。许可见 `heyplay/app/COPYING`、`THIRD-PARTY-GO.txt`、`heyplay/app/LICENSE.*` 和 `heyplay/app/runtime/licenses/`。对应源码及补充构建资料见 [sources 分支](https://github.com/HeySound/HeyPlay/tree/sources/1.3.1)。重新编译请看[构建说明](https://github.com/HeySound/HeyPlay/blob/v1.3.1/BUILD.md)。

## 小爱音箱组合（实验性）

升级后仍按原来的输出播放，组合默认关闭。先指定本地声卡与网卡，启用 AirPlay 2。在「小爱音箱组合」中搜索、选择并应用，再从 iPhone 投送到 HeyPlay。需要 HomePod 时也在苹果设备上勾选它。请先调低音箱音量。查看[设置和校准](https://github.com/HeySound/HeyPlay/blob/v1.3.1/docs/airplay2-group.md)。实体多音箱同步效果待实测。

工程内独立的 HeyPlay Group 采用 AGPL-3.0-only。对应源码和依赖见 `heyplay/app/runtime/licenses/HeyPlay-Group-source.tar.gz`，许可证见同目录的 `Group-AGPL.txt`。
