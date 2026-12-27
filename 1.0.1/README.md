# HeyPlay 1.0.1 · 社区版源码

这个归档合并了接收器、面板和音频库的源码、依赖与许可。x86_64 和 ARM64 共用一份音频库源码，ARM64 尚未在飞牛真机上验证。只想本地打包时，请从[发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.0.1)下载匹配 NAS 的 fnpack 工程。

在解压后的根目录执行 `shasum -a 256 -c SHA256SUMS`（Linux 用 `sha256sum -c SHA256SUMS`），校验后再构建。

## 接收器

使用 Go 1.27.5、Python 3 和 curl。首次编译会按固定提交恢复一个上游协议文件并校验 SHA-256。离线构建方法、第三方许可和修改说明见 [receiver/README.md](receiver/README.md)。

```sh
cd receiver
./build.sh
HEYPLAY_ARCH=arm64 ./build.sh
cd ..
```

## 音频库与打包

- [x86_64](runtime/x86_64/README.md) 和 [ARM64](runtime/arm64/README.md) 目录各自包含来源、许可、校验表、还原脚本和从源码编译的步骤。FFmpeg、ALSA、LAME、OpenSSL 的源码和 Debian 补丁位于 `runtime/inputs/`。
- 可按对应的 ORIGINS.tsv 下载固定版本的 MiAir Plus FPK，用 `restore.py` 还原音频库。也可用 `rebuild.sh` 在对应架构的 Debian 12 环境上自行编译。
- 以下示例从原始 FPK 还原文件。只执行目标架构对应的一组即可。签名构建需要已配置证书的官方 fnpack。个人测试时可将 `signed` 改为 `debug`，仅限本机调试。

```sh
python3 runtime/x86_64/restore.py /path/to/miair-plus-2.2.0-x86.fpk ./lib-x86
HEYPLAY_BUILD=signed bash receiver/packaging/receiver/build.sh ./receiver/heyplay-receiver-linux-amd64 ./lib-x86

python3 runtime/arm64/restore.py /path/to/miair-plus-2.2.0-arm.fpk ./lib-arm
HEYPLAY_BUILD=signed bash receiver/packaging/receiver-arm64/build.sh ./receiver/heyplay-receiver-linux-arm64 ./lib-arm
```

x86 工程内的旧说明所列接收器和运行库源码现分别位于本包的 `receiver/` 和 `runtime/`。旧版 x86 许可文件保留原文，第三方许可见 [Go 依赖](receiver/THIRD-PARTY-GO.txt) 和各架构的 `licenses/` 目录。项目采用 [GNU GPL v3](COPYING)。
