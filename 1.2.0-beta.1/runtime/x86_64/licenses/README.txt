HeyPlay 1.2.0-beta.1 · Intel x86-64 音频运行时

对应源码、构建说明和许可
https://github.com/HeySound/HeyPlay/tree/sources/1.2.0-beta.1/runtime
以下组件由各自作者和贡献者持有版权，使用各自许可，按原样提供，不作担保。

FFmpeg n8.1 · https://ffmpeg.org/
提交 9047fa1b084f76b1b4d065af2d743df1b40dfb56。FFmpeg 开发者和贡献者见 FFmpeg-CREDITS。
本构建启用了 --enable-gpl 和 --enable-version3，适用 GNU GPL v3 或更高版本。
包含 ffmpeg.real、libavcodec、libavdevice、libavfilter、libavformat、libavutil、
libswresample 与 libswscale。见 FFmpeg-COPYING 和 FFmpeg-LICENSE.md。

ALSA Library 1.2.8 · https://www.alsa-project.org/
Debian alsa-lib 1.2.8-1。包含 libasound.so.2 与 share/alsa 配置数据。
GNU LGPL 2.1 或更高版本。见 ALSA-COPYING、libasound2-copyright、
libasound2-data-copyright。

本构建使用 LAME 3.100 · https://lame.sourceforge.io/ · www.mp3dev.org
Debian lame 3.100-6。包含 libmp3lame.so.0。主要适用 GNU Library GPL 2
或更高版本，部分文件适用其他条款，见 LAME-COPYING、LAME-LICENSE 和
libmp3lame0-copyright。

OpenSSL 3.0.22 · https://www.openssl.org/
Debian openssl 3.0.22-1~deb12u2。包含 libssl.so.3 与 libcrypto.so.3。
Apache License 2.0。见 OpenSSL-LICENSE.txt、OpenSSL-AUTHORS.md 和 libssl3-copyright。

音频文件取自 MiAir Plus v2.2.0 的 amd64 运行时，保留原版启动器 bin/ffmpeg。
MiAir Plus 贡献者 · GNU GPL v3 · 见 MiAir-Plus-COPYING
https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0
HeyPlay 通过独立进程调用 FFmpeg。以上库为动态链接，可用接口兼容的版本替换。

AirPlay 2 · Shairport Sync 和 NQPTP 以独立进程运行。上游提交见同目录 .commit 文件。
Shairport Sync · https://github.com/mikebrady/shairport-sync · 许可见 Shairport-Sync-LICENSES 及原始源文件。
NQPTP · https://github.com/mikebrady/nqptp · 许可见 NQPTP-LICENSE。
对应 Debian 动态库见 debian-source-versions.txt 与各组件 -copyright 文件。完整补充源码链接及校验值见
https://github.com/HeySound/HeyPlay/tree/sources/1.2.0-beta.1/runtime/airplay2
