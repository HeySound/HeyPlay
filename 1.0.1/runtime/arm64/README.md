# HeyPlay 1.0.1 · ARM64 音频运行时对应源码

本归档覆盖飞牛应用包内的 `runtime/`。接收器、管理面板及飞牛打包工具见 [HeyPlay 同版发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.0.1)的项目源码与构建说明。本归档中的音频源码及构建脚本可单独使用。各组件沿用各自许可证，详见 [许可与致谢](licenses/README.txt)。

## 构成与来源

| 文件 | 对应版本与输入 |
| --- | --- |
| `bin/ffmpeg` 启动器 | [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0)，原件在 `original/ffmpeg` |
| `bin/ffmpeg.real`、`libav*`、`libsw*` 共 8 个 ELF | [FFmpeg n8.1](https://github.com/FFmpeg/FFmpeg/tree/9047fa1b084f76b1b4d065af2d743df1b40dfb56)，随附指定提交的 Git 归档 |
| `libasound.so.2` 与 `share/alsa` 的 78 个文件 | Debian `alsa-lib 1.2.8-1`，其中 arm64 库二进制包为 `1.2.8-1+b1` |
| `libmp3lame.so.0` | Debian `lame 3.100-6` |
| `libssl.so.3`、`libcrypto.so.3` | Debian `openssl 3.0.22-1~deb12u2` |

所有源码输入均在 `../inputs/`，包括各 Debian 源包的 .dsc、上游源码、配套签名（如有）和 Debian 打包及补丁文件。见 [原始下载链接与 SHA-256](ORIGINS.tsv)。表末的四个 .deb 和 MiAir Plus 安装包用于核对来源，归档中没有这些二进制包。组件通过动态链接加载，宿主系统提供 glibc 与 ELF 加载器。可以修改源码、重新编译和替换运行库。

上游脚本 [build-airplay2.sh](https://github.com/BearHero520/miair-plus/blob/78b830eb9e62003dfe1fe615a04c93cef807c2ae/scripts/build-airplay2.sh) 保存在 `original/`，用于核查原始构建过程。该脚本会修改构建容器的系统软件源，并另外编译 Shairport Sync、NQPTP 和 ffprobe。HeyPlay 没有分发这三个程序。**请勿在 NAS 上执行该脚本。** 此处的 `configure-ffmpeg.sh` 提取了原 FFmpeg 配置行，`rebuild.sh` 仅组合 HeyPlay 所需文件。

FFmpeg 开启 GPL 和 version3，未启用 nonfree。FFmpeg 的 LICENSE.md 对 OpenSSL 有一条未区分版本的说明。本构建使用 OpenSSL **3.0.22**，其适用许可可查阅 [OpenSSL 官方说明](https://openssl-library.org/source/license/)。[FFmpeg n8.1 的 configure](https://github.com/FFmpeg/FFmpeg/blob/9047fa1b084f76b1b4d065af2d743df1b40dfb56/configure#L7492-L7498) 单独处理 OpenSSL 3 及以上版本。许可证组合的背景见 [Apache 基金会说明](https://www.apache.org/licenses/GPL-compatibility.html)。

## 核对发行包

在本 README 所在目录执行下列命令。Linux 使用 `sha256sum`，macOS 可换成 `shasum -a 256`。先从原发布页核实外层归档摘要，包内校验表只能检查一致性。

```sh
sha256sum -c SHA256SUMS
python3 check-fpk.py /path/to/heyplay.fpk
```

`check-fpk.py` 离线核对原版 ARM64 运行时的 110 个文件及两个程序的执行权限，不执行其中程序，不验证安装包其余内容。原始二进制文件继承自 MiAir Plus。FFmpeg 的提交号和 8 个 ELF 中的配置参数均与上游构建脚本相符。Debian 的四个动态库和 78 个 ALSA 文件与所列 .deb 的内容逐字节一致，.dsc 列出的源码文件已按大小和 SHA-256 核对。这里没有对上游二进制作可复现构建承诺，也没有将散列比对等同于签名验证。

如果要从原始 FPK 精确重建**同一套**发行文件，可按 ORIGINS.tsv 下载对应的 MiAir Plus FPK 并运行下列命令。目标目录必须尚不存在。该工具仅读取指定文件并逐项核验散列，另行加入本归档的许可资料。

```sh
python3 restore.py /path/to/miair-plus-2.2.0-arm.fpk ./arm64
(cd arm64 && sha256sum -c ../RUNTIME.sha256)
```

## 从完整源码重新编译

使用可丢弃的 Debian 12 arm64 构建环境。将归档解到无空格的可写路径中，预留编译空间。先由环境管理员安装工具与 .dsc 所列依赖。

```sh
apt-get update
apt-get install --no-install-recommends build-essential dpkg-dev debhelper fakeroot \
  bzip2 xz-utils perl git pkg-config nasm m4 bc python3-dev libpython3-dev \
  doxygen graphviz libncurses5-dev libsndfile1-dev debian-keyring devscripts gpgv
```

在有相应 Debian 维护者公钥的构建环境中，可先执行 `for d in ../inputs/*.dsc; do dscverify "$d"; done` 验证签名。用普通用户在本 README 所在目录运行下列命令。脚本会新建 `work/`，避免覆盖已有输出。需要重建时请使用另一份干净解压目录。

```sh
./rebuild.sh
./work/arm64/bin/ffmpeg -version
```

脚本使用 `dpkg-source` 应用 Debian 补丁，调用 `dpkg-buildpackage` 编译三个源包，解出开发头文件、运行库和数据到临时目录。随后将 FFmpeg 版本设为原始 Git 标签 n8.1，按原参数编译并生成 `work/arm64/`。构建过程中无需把新库装到系统目录。不同的编译器、构建路径、Debian 重编译编号和时间戳可能产生不同的文件散列；如需检查自编产物，请核对版本、功能和依赖。

如需手动修改，在干净副本中将 `rebuild.sh` 的解包和编译步骤拆开，在相应的 `dpkg-source -x` 或 FFmpeg 源码解包后编辑源码。自编版本应相应更新许可说明和来源记录。使用 HeyPlay 项目的 `packaging/receiver-arm64/build.sh` 打包时，将第二个参数指向 `work/arm64`（自行编译）或 `arm64`（原版还原）。如遇应用验证限制，使用同版项目源码中的构建与安装说明。

本目录下新增的重建和校验工具依 GNU GPL 第 3 版或更高版本提供。原始文件与所有输入保留上游许可。
