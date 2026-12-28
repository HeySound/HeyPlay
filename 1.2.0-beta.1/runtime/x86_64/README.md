# HeyPlay 1.2.0-beta.1 · x86_64

本版新增 [AirPlay 2 原生运行库](../airplay2/)，含 Shairport Sync、NQPTP 和配套动态库。运行 `python3 restore.py /path/to/miair-plus-2.2.0-x86.fpk /path/to/new-runtime` 可从 [上游原包](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0) 校验并恢复完整运行库。使用 `python3 check-fpk.py /path/to/heyplay.fpk` 校验重新打包的 153 个文件。程序不执行 FPK 内代码。

FFmpeg、ALSA、LAME 和 OpenSSL 沿用 1.1.2 的源码和配置。[原始输入](ORIGINS.tsv)与[补充源码](../airplay2/ORIGINS.tsv)已分别列明。随附 rebuild.sh 仅针对基础音频库。原生接收器请参阅 [上游构建脚本](licenses/build-airplay2.sh)。各组件保留[原许可](licenses/README.txt)。
