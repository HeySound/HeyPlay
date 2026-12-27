# 构建 HeyPlay

## 安装 1.0.1 社区版

在[发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.0.1)下载 x86_64 打包工程及同名校验文件，按[本地打包指南](docs/local-build.md)生成 FPK。工程含预编译的接收器和运行库。另有 [English instructions](docs/listening.md#local-packaging)。

## 从源码编译 1.0.1

需要复现正式版时，在新目录检出固定标签，按[该版本的构建说明](https://github.com/HeySound/HeyPlay/blob/v1.0.1/BUILD.md)操作。

```sh
git clone --branch v1.0.1 --single-branch https://github.com/HeySound/HeyPlay.git HeyPlay-1.0.1
cd HeyPlay-1.0.1
```

也可下载[含 Go 依赖的接收器源码](https://github.com/HeySound/HeyPlay/releases/download/v1.0.1/HeyPlay-1.0.1-source.tar.gz)及[音频运行库源码](https://github.com/HeySound/HeyPlay/releases/download/v1.0.1/HeyPlay-1.0.1-runtime-sources.tar.gz)。发布页的 SHA256SUMS 可用于核对附件。

## 从 main 构建 1.1.0 测试版

当前分支包含 HeyPlay 源码和上游补丁。先按[准备步骤](lab/README.md#准备)获取固定版本的上游代码，再执行[Intel 接收器构建和验证](lab/README.md#intel-接收器-110-测试版)。该分支的 `scripts/build.sh` 用于独立检查工具，接收器打包使用 `packaging/receiver/build.sh`。

## 来源与许可

接收器使用 [GNU GPL v3](COPYING)。[MiAir Plus 原项目说明](UPSTREAM-MIAIR.md)覆盖上游组件，HeyPlay 的实际集成范围见[来源及修改记录](lab/README.md#来源及修改记录)。[社区版 Go 依赖](docs/go-modules.txt)及[许可](THIRD-PARTY-GO.txt)对应 1.0.1。另见[面板图形](packaging/receiver/LICENSE.material)和[界面样式](packaging/receiver/LICENSE.ios27)。
