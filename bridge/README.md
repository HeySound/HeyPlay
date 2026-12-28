# HeyPlay Group

独立的 MiPlay 发送进程，按 AGPL-3.0-only 授权。使用 [CozyTing core](https://github.com/JasirVoriya/cozyting/tree/0454066956f6e5229a92ed1670fc438e5e3ba205/core) 的原始实现和 Safety 会话接口。许可证见 COPYING。主应用通过匿名管道向它提供 AAC-LC，二者分别编译。面板「小爱音箱组合」底部可下载此组件、锁定版本的上游源码、Rust 依赖和许可证。

## 构建

在本目录操作。Git 检出后先执行一次 ./prepare.sh 或 ./prepare.sh /path/to/cozyting。脚本只导出指定提交的 core 和 LICENSE。源码归档已包含 upstream 和 vendor，解压后无需执行 prepare.sh。Rust 1.101.0，交叉编译需安装两个 musl 标准库并将 rust-lld 加入 PATH。

~~~sh
cargo fetch --locked
cargo test --offline --locked
./build-group.sh /absolute/output
./package-source.sh /path/to/runtime/licenses
~~~

将输出目录中对应架构的 heyplay-group 放入 runtime/bin。编码器是另一个独立程序，用 FFmpeg 8.1 的 AAC 编码器和 ADTS 封装器。使用 [HeyPlay sources 中的原始归档](https://github.com/HeySound/HeyPlay/blob/sources/1.2.0/runtime/inputs/ffmpeg-n8.1.tar.gz)，脚本内校验 SHA-256。在 Debian 12 ARM64 上安装 gcc、make、libc6-dev、gcc-x86-64-linux-gnu 和 libc6-dev-amd64-cross。

~~~sh
./build-aac.sh /path/to/ffmpeg-n8.1.tar.gz /absolute/output
~~~

将 x86_64 或 aarch64 目录中的 heyplay-aac 放入匹配架构的 runtime/bin。保留原有 FFmpeg 许可证及源码说明。编码器禁用网络，只使用标准输入和输出。

## 运行边界

scan 只做局域网发现。play 接收由面板根据已选标识和局域网网卡重新解析出的目标，使用同一个 CastSession。组内共享 AAC 序列和时基。标准输出仅含就绪通知、发送位图和队列溢出数。设备上报不等于声学测量。不要把该命令直接接在任意用户提交的 IP 列表后面。
