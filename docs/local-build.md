# HeyPlay 1.0.1 · 飞牛 x86_64 本地打包

这份开发者工程适合在 macOS 或 Linux 上给 **Intel / AMD x86_64 飞牛 NAS** 打包。它包含预编译的接收器和音频运行库，不含可直接安装的 FPK、fnpack 或开发者证书。使用 Apple 芯片的 Mac 也能打包，生成的应用只适用于 x86_64 NAS。

## 1. 下载和校验

在 [HeyPlay 1.0.1 发布页](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.1) 下载 `HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz` 和同名的 `.sha256` 校验文件，放进同一个空目录。在该目录打开终端，执行以下命令。校验失败时停止，不要解压。

```sh
# macOS
shasum -a 256 -c HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256
# Linux 可改用
# sha256sum -c HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz.sha256
```

确认输出 `OK` 后解压。需要 Python 3.8 或更新版本，只用标准库。

```sh
tar -xzf HeyPlay-1.0.1-x86_64-fnpack-project.tar.gz
cd HeyPlay-1.0.1-x86_64-fnpack-project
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

成功后，`out/` 下会有 `HeyPlay-1.0.1-x86_64-signed.fpk` 和同名的 `.sha256` 文件。脚本使用官方 `fnpack build`，并在导出前检查签名材料是否齐全。签名失败时不会退回无签名模式。实际签名有效性、账号权限和应用归属仍须通过平台校验。

**仅限本地开发调试。** 如需在自己的测试设备上验证，可按官方指南明确选择调试模式。

```sh
./build.py --debug
```

此命令使用 `fnpack build --nosign`，在本机生成 `out/HeyPlay-1.0.1-x86_64-local-debug.fpk` 和校验文件。调试包不得分发或提交上架。仅在确认来源、权限和风险后，按飞牛应用中心的系统提示手动安装到测试设备。校验失败时先检查来源和签名配置。

## 3. 验证和排错

- 以管理员身份打开 HeyPlay，选中已连接的 USB 音箱或 3.5 mm 模拟输出，以及和手机同网的网卡。仅在可信局域网开启服务。应用用独立包用户运行，加入 `audio` 组以访问声卡。
- 在「播放诊断」中确认输出和网卡。服务开启且空闲时可点「静音检查输出」。这会写入 150 毫秒全零数据，只检查播放组件能否完成写入并正常退出。首次失败可稍等再试，反复失败请检查连接、权限和设备占用。
- 手机可用经典 AirPlay、DLNA 或实验性小米妙播测试。先调低实体音箱音量，再确认发现、播放、暂停、切换和停止。此版没有 AirPlay 2 和蓝牙音频接收。
- 验证升级前先记录已有网卡、音箱和自动恢复设置。升级会短暂中断接收。若网卡或设备发生变化，请重新选择。
- 找不到 fnpack 时检查工具路径和可执行权限。文件校验失败时，解压到新的空目录。重复构建时先移走 `out/` 里的同名文件，脚本不会覆盖旧包。

## 工程与源码

`heyplay/` 是待打包工程，包含 `manifest`、`cmd/`、`config/`、`wizard/`、图标和 `app/`。打包脚本只将校验通过的清单文件复制到临时目录，不修改源工程。工程有改动时应自行复核，使用官方工具重新打包。

接收器基于 MiAir Plus v2.2.0，适用 GNU GPL v3。许可见 `heyplay/app/COPYING`、`THIRD-PARTY-GO.txt`、`heyplay/app/LICENSE.*` 和 `heyplay/app/runtime/licenses/`。如需从源码重新编译，请在[同版发布页](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.1)获取 `HeyPlay-1.0.1-source.tar.gz` 和 `HeyPlay-1.0.1-runtime-sources.tar.gz`。
