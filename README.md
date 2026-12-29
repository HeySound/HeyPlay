# HeyPlay · 构建资料

[返回 HeyPlay](https://github.com/HeySound/HeyPlay) · [发布版本](https://github.com/HeySound/HeyPlay/releases)

本分支保存已发布版本的构建资料。只安装应用时，在 Release 选择与 NAS 处理器匹配的 fnpack 工程即可。

## [1.3.2 维护候选](1.3.2/README.md)

[接收器和面板](1.3.2/receiver) · [音频运行库](1.3.2/runtime) · [构建和双渠道核对](1.3.2/README.md)

## [1.3.1](1.3.1/README.md)

[接收器与面板](1.3.1/receiver) · [小爱音箱组合与音频运行库](1.3.1/runtime) · [构建与校验](1.3.1/README.md)

## [1.2.0](1.2.0/README.md)

[AirPlay 2 与切歌仲裁](1.2.0/receiver) · [x86_64 运行库](1.2.0/runtime/x86_64) · [ARM64 运行库](1.2.0/runtime/arm64)

在 `1.2.0/` 下运行 `shasum -a 256 -c SHA256SUMS` 核对文件。两种架构均包含完整编译步骤和校验文件。ARM64 为实验版。

## [1.2.0-beta.1](1.2.0-beta.1/README.md)

[AirPlay 2 Beta 与切歌仲裁](1.2.0-beta.1/receiver) · [x86_64 运行库](1.2.0-beta.1/runtime/x86_64) · [ARM64 运行库](1.2.0-beta.1/runtime/arm64)

在 `1.2.0-beta.1/` 下运行 `shasum -a 256 -c SHA256SUMS` 核对文件。两种架构均包含完整编译步骤和校验文件。ARM64 为实验版。

## [1.1.2](1.1.2/README.md)

[接收器与音箱测试](1.1.2/receiver) · [x86_64 运行库](1.1.2/runtime/x86_64) · [ARM64 运行库](1.1.2/runtime/arm64)

在 `1.1.2/` 下运行 `shasum -a 256 -c SHA256SUMS` 核对文件。两种架构均包含完整编译步骤和校验文件。ARM64 为实验版。

## [1.1.1](1.1.1/README.md)

[接收器与音量控制](1.1.1/receiver) · [x86_64 运行库](1.1.1/runtime/x86_64) · [ARM64 运行库](1.1.1/runtime/arm64)

在 `1.1.1/` 下运行 `shasum -a 256 -c SHA256SUMS` 核对文件。两种架构均包含完整编译步骤和校验文件。ARM64 为实验版。

## [1.0.1](1.0.1/README.md)

| 目录 | 内容 |
| --- | --- |
| [receiver](1.0.1/receiver) | 接收器、面板、Go 依赖和两种架构的打包脚本 |
| [runtime/inputs](1.0.1/runtime/inputs) | FFmpeg、ALSA、LAME 和 OpenSSL 的源码、Debian 补丁及签名文件 |
| [runtime/x86_64](1.0.1/runtime/x86_64) · [runtime/arm64](1.0.1/runtime/arm64) | 各架构的许可、来源、还原脚本和校验清单 |

原 1.0.1 源码附件已按原目录结构展开到本分支，工程内旧说明提到的源码和许可可在这里找到。进入版本目录后先核对清单，再按该版本的 README 构建。ARM64 仍为实验版。

```sh
git clone --depth 1 --branch sources --single-branch https://github.com/HeySound/HeyPlay.git HeyPlay-sources
cd HeyPlay-sources/1.0.1
shasum -a 256 -c SHA256SUMS
```

Linux 可使用 `sha256sum -c SHA256SUMS`。首次构建会校验并恢复一个固定版本的上游协议文件，离线方法见[接收器说明](1.0.1/receiver/README.md)。
