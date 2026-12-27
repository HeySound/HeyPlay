HeyPlay 1.0.1 · Intel x86-64 音频运行时

对应源码与构建说明（含 Debian 补丁、原始脚本、启动器和校验清单）
https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.1
在 1.0.1 发布页下载 HeyPlay-1.0.1-runtime-sources.tar.gz。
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
未包含 Shairport Sync、NQPTP、ffprobe 或宿主机的 glibc。
