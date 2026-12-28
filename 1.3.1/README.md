# HeyPlay 1.3.1 · 社区版源码

只安装应用时，请在[发布页](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.1)选择 NAS 对应的 fnpack 工程。ARM64 为实验版。以下命令用于在 sources 分支的 `1.3.1/` 下重建接收器和打包。

## 校验与编译

使用 Go 1.27.5、Python 3 和 curl。首次编译会按固定提交恢复一个上游协议文件并校验 SHA-256。离线编译及两个接收器的校验值见 [receiver](receiver/README.md)。Linux 可用 `sha256sum -c SHA256SUMS`。

~~~sh
shasum -a 256 -c SHA256SUMS
./receiver/build.sh
HEYPLAY_ARCH=arm64 ./receiver/build.sh
~~~

## 还原运行库并打包

[音频运行库](runtime/README.md)列出从源码构建的方法。要复用准确的发行构建，可以从已下载的工程提取运行库。下面任选一组，把 `/path/to` 换成文件所在目录。需要 fnpack。输出为 `1.3.1` 本机调试包，不能分发或提交上架。

~~~sh
python3 runtime/restore.py x86_64 /path/to/HeyPlay-1.3.1-x86_64-fnpack-project.tar.gz lib-x86
HEYPLAY_BUILD=debug bash receiver/packaging/receiver/build.sh receiver/heyplay-receiver-linux-amd64 lib-x86
python3 runtime/x86_64/check-fpk.py receiver/dist/heyplay-1.3.1-x86-debug.fpk
~~~

~~~sh
python3 runtime/restore.py arm64 /path/to/HeyPlay-1.3.1-arm64-fnpack-project.tar.gz lib-arm
HEYPLAY_BUILD=debug bash receiver/packaging/receiver-arm64/build.sh receiver/heyplay-receiver-linux-arm64 lib-arm
python3 runtime/arm64/check-fpk.py receiver/dist/heyplay-1.3.1-arm-debug.fpk
~~~

启动脚本以 root 准备应用目录与时钟权限，随后以包用户运行网络服务。仅用于可信局域网。接收器使用 [GPL v3](COPYING)，独立的 HeyPlay Group 使用 [AGPL-3.0-only](runtime/Group-AGPL.txt)。另见 [Go 依赖](receiver/THIRD-PARTY-GO.txt)与各运行库原许可证。
