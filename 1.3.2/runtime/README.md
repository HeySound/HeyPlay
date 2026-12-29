# HeyPlay 1.3.2 音频运行库

每个架构的 `RUNTIME.sha256` 列出 157 个文件。运行 `restore.py` 会先检查整个工程压缩包的摘要，再按清单逐一验证并写入一个新目录，不执行归档中的程序。[操作步骤](../README.md)

## 从源码构建

1. 沿用 [1.2.0 基础运行库](../../1.2.0/runtime/)的 153 个文件。可在 [x86_64](../../1.2.0/runtime/x86_64/README.md) 或 [ARM64](../../1.2.0/runtime/arm64/README.md) 目录使用原来的 `restore.py` 还原基础文件。源码、补丁、配置和许可在同一分支的 [inputs](../../1.2.0/runtime/inputs/) 和 [AirPlay 2](../../1.2.0/runtime/airplay2/)。
2. 解压 [HeyPlay-Group-source.tar.gz](HeyPlay-Group-source.tar.gz)。这与工程内的归档一致，附带固定的 CozyTing core、Rust 依赖、锁文件、构建脚本及许可。进入 `heyplay-group` 后按[组件说明](https://github.com/HeySound/HeyPlay/blob/v1.3.2/bridge/README.md)操作。已附依赖，可直接离线构建。AAC 编码器使用 [FFmpeg n8.1 原始归档](../../1.2.0/runtime/inputs/ffmpeg-n8.1.tar.gz)。

~~~sh
tar -xzf HeyPlay-Group-source.tar.gz
cd heyplay-group
cargo test --offline --locked
./build-group.sh /absolute/output
./build-aac.sh ../../../1.2.0/runtime/inputs/ffmpeg-n8.1.tar.gz /absolute/output
~~~

3. 将 `x86_64` 或 `aarch64` 输出目录下的 `heyplay-group` 和 `heyplay-aac` 放入对应运行库的 `bin/`，并保留可执行权限。把本目录的 `Group-AGPL.txt` 和 `HeyPlay-Group-source.tar.gz` 放入运行库的 `licenses/`。修改发送组件后请用其 `package-source.sh` 更新对应源码。
4. 回到[打包步骤](../README.md)，跳过提取步骤，改用准备好的运行库目录。工具链差异可能影响二进制摘要，`check-fpk.py` 仅用于逐字节核对原发行运行库。
