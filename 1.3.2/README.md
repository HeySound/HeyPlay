# HeyPlay 1.3.2 · 社区版源码

这份资料对应 [HeyPlay 1.3.2 社区版](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.2)。以下命令在 `1.3.2/` 下执行。ARM64 仍待飞牛真机验证。

## 校验与编译

使用 Go 1.27.5、Python 3 和 curl。首次编译会按固定提交恢复一个上游协议文件并校验 SHA-256。离线编译及两个接收器的校验值见 [receiver](receiver/README.md)。Linux 可用 `sha256sum -c SHA256SUMS`。

~~~sh
shasum -a 256 -c SHA256SUMS
./receiver/build.sh
HEYPLAY_ARCH=arm64 ./receiver/build.sh
~~~

## 还原运行库并打包

[音频运行库](runtime/README.md)列出从源码构建的方法。要复用准确的发行构建，可以从已下载的工程提取运行库。下面任选一组，把 `/path/to` 换成文件所在目录。需要 fnpack。输出为 `1.3.2` 本机调试包，不能分发或提交上架。

~~~sh
python3 runtime/restore.py x86_64 /path/to/HeyPlay-1.3.2-x86_64-fnpack-project.tar.gz lib-x86
HEYPLAY_BUILD=debug bash receiver/packaging/receiver/build.sh receiver/heyplay-receiver-linux-amd64 lib-x86
python3 runtime/x86_64/check-fpk.py receiver/dist/heyplay-1.3.2-x86-debug.fpk
~~~

~~~sh
python3 runtime/restore.py arm64 /path/to/HeyPlay-1.3.2-arm64-fnpack-project.tar.gz lib-arm
HEYPLAY_ARCH=arm64 HEYPLAY_BUILD=debug bash receiver/packaging/receiver/build.sh receiver/heyplay-receiver-linux-arm64 lib-arm
python3 runtime/arm64/check-fpk.py receiver/dist/heyplay-1.3.2-arm-debug.fpk
~~~

社区版启动脚本以 root 准备应用目录与时钟权限，随后以包用户运行网络服务。仅用于可信局域网。接收器使用 [GPL v3](COPYING)，独立的 HeyPlay Group 使用 [AGPL-3.0-only](runtime/Group-AGPL.txt)。另见 [Go 依赖](receiver/THIRD-PARTY-GO.txt)与各运行库原许可证。


## 对照两个渠道

两个架构共用版本、最低系统版本和更新说明。可用 `HEYPLAY_PROJECT_OUT` 导出社区工程到新目录，再用 [store-project.py](receiver/scripts/store-project.py) 生成普通应用用户运行的商店工程。商店工程不会改系统时钟权限，受限时默认回退到 AirPlay 1。已有一对签名包时，可离线检查两个渠道的接收器、文件、权限及说明差异。

~~~sh
python3 receiver/scripts/check-channels.py --arch amd64 /path/to/community/HeyPlay-1.3.2-x86_64.fpk /path/to/store/HeyPlay-1.3.2-x86_64.fpk
python3 receiver/scripts/check-channels.py --arch arm64 /path/to/community/HeyPlay-1.3.2-arm64.fpk /path/to/store/HeyPlay-1.3.2-arm64.fpk
~~~

包内容一致性检查无法替代飞牛的证书信任验证、商店审核或真机验收。不要把个人签名材料加入源码。
