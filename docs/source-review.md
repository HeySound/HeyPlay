# FusionPlay 与 MiAir Plus 源码评估

2026-12-27 · 目标为在飞牛本机使用 3.5 mm 或 USB 播放 AirPlay 音频和 DLNA 音源。以下数据来自本地可重复实验。未运行 NAS 实机、iPhone、硬件声卡或原生 AirPlay 2 时钟。

## 决策

**建议先在 MiAir Plus 基础上精简接收模块，独立开发 HeyPlay 的输出控制、诊断和飞牛界面。** 如果只是让一台 NAS 出声，值得先用现成 FPK 逐个做对照。想交付一个长期维护的原生应用，就有必要解决设备误报、失败换源、权限和恢复问题。现阶段没有理由重写 AirPlay 协议或 DLNA 渲染器。

| 选择 | 能直接获得什么 | 仍需承担的工作 | 判断 |
| --- | --- | --- | --- |
| 整体改造 FusionPlay | Rust 统一 PCM 管线、会话编号、音量曲线、重采样、设备独立缓冲、测试替身 | 维护自带的 AirPlay 实现、跨平台依赖和 Flutter 界面，重建多实例入口，核验 AGPL 及第三方条款 | 作为音频引擎对照。若后续优先多 DAC 漂移补偿，重新评估 |
| 整体改造 MiAir Plus | 两代 AirPlay、DLNA、ALSA、设备发现与原生打包脚本 | 管理层还关联小米账号、AI、闹钟与全屋播放，特权准备和源代码交付需重审 | 用作原版基准，避免整包改名发布 |
| 精简 MiAir Plus | 7 个 Go 包在移除其余应用代码后可单独跨平台编译，能接 HeyPlay 的写入控制 | 构建本机音频后端，替换服务管理、权限和诊断，完善跨协议状态机 | **首选原型**，前提是接受相应分发条款 |
| 自建管理层加独立上游服务 | Shairport Sync 与已有 DLNA 实现可独立升级 | 要协调多进程的声卡释放、音量和播放时钟，仍需处理各组件许可 | 若无法接受应用代码分发条件，或精简路线的实机稳定性不达标，再用[对照组](design.md)测试 |

首版把“同时支持”定义为两个协议均可被发现，同一输出同一时刻播放一个音源。3.5 mm 和 USB 分别播放属于两个物理端点，同曲同步还需要校准时钟和延迟。上述两种双卡情形均未在实体设备上验证。

## 版本与交付物

检查发布标签、默认分支与 x86 FPK。下载包 SHA-256 均匹配 GitHub 附件摘要，只读检查归档，没有执行其中的程序或安装脚本。

| 项目 | 采用的基准 | 版本差异及归档所见 |
| --- | --- | --- |
| [FusionPlay 1.7.18](https://github.com/youyoudezhuzhu/FusionPlay/releases/tag/v1.7.18) · 12 月 10 日 | [0f64ffa](https://github.com/youyoudezhuzhu/FusionPlay/commit/0f64ffa27cb3abe6f80772eee0e8b9b19b094ef1) | 默认分支 [b07519f 的 fnOS 清单](https://github.com/youyoudezhuzhu/FusionPlay/blob/b07519f3355f8a24bb4474a96e2cd2b4f45bd5a7/fnos/package/manifest)仍为 1.7.14。`fusionplay-fnos.fpk` 的构建信息对应 1.7.18 和 0f64ffa，包用户加入 audio，归档未见 META-INF 签名条目。 |
| [MiAir Plus 2.2.0](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0) · 12 月 23 日 | [78b830e](https://github.com/BearHero520/miair-plus/commit/78b830eb9e62003dfe1fe615a04c93cef807c2ae) | [到 38141b1 的改动](https://github.com/BearHero520/miair-plus/compare/v2.2.0...38141b191970629f943a62785bafeee2aed506df)只涉及 Docker 发行流程。x86 FPK 内见签名、清单、证书及项目源码归档。未在线验证签名信任或商店审核状态。 |

- `fusionplay-fnos.fpk` 的 SHA-256 为 `ddda641a0fd183de8f22bd8b49c55f12e60415e8c09ec6141ddbc7cf03744383`。
- `miair-plus-2.2.0-x86.fpk` 的 SHA-256 为 `a4b45ed818c8b03451a2d41df06b83d7ca8630e4ae81e9f2780c0fe14c89f9a5`。

### 更正 FusionPlay 的双输出结论

上一次依据[旧验证记录](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/VERIFICATION.md)将分房间并发列入当前能力，判断有误。1.7.18 的[配置迁移](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/config.rs#L246-L255)只保留第一个启用的设备，[保存校验](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/config.rs#L296-L302)限制最多一个，[创建实例返回 HTTP 410](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/http.rs#L317-L346)。[当前界面说明](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/UI-STRUCTURE.md#L3-L12)也明确单实例。底层还有多设备工作线程，用户只能选一只音箱。

## MiAir Plus 实测

[Go 接收器实验](../lab/README.md)使用 macOS arm64、Go 1.27.5、FFmpeg 8.1.2 和竞态检测。统计顶层测试，不重复计入子用例。

| 范围 | 通过 | 失败 | 跳过 |
| --- | ---: | ---: | ---: |
| 原版七包原有测试 | 48 | 0 | 1 |
| 在原版单独运行 13 项新增测试 | 3 | 10 | 0 |
| 三组补丁合并，七包加定向 Seek 测试 | 61 | 0 | 1 |

跳过的是 `TestNativeReceiver`，需要 Linux 原生 AirPlay 2 运行环境。AirPlay 1 跑了上游回环 RTSP 测试。AirPlay 2 只测试 Go 桥接层。10 项失败中有同一原因在不同层的复现。

| 场景及源码 | 原版观察 | 实验修复及边界 |
| --- | --- | --- |
| [声卡探测](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/discover.go#L208-L278) | 虚拟内核列有一块 DAC，播放节点缺失，或只有 control 可打开时，两种情况都显示 ready | [输出补丁](../lab/miair/output.patch)按播放端点非阻塞检查并区分缺失、忙和拒绝。仍需实际协商格式并写入 |
| [DLNA 换曲音量](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/dlna/renderer.go#L296-L308) | 静音后设置新 URI 并播放，界面仍显示静音，控制器依次收到 0、40 | 在起播前应用静音，保留记忆音量。此处验证的是音量命令 |
| [并发直出](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/controller.go#L309-L387) | 延迟先到的打开请求，让后到的先完成，同一设备的两条模拟输出都保持打开 | 按设备登记候选请求，撤销过时准备。覆盖迟到、打开失败和等待期间停止 |
| [DLNA 获取失败](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/controller.go#L166-L253) | 新 URL 返回 404，原播放已断，Play 仍成功。模拟新输出忙时也丢失旧输出 | 最长等待 8 秒，先确认解码出一帧完整 PCM 再交接。读到首帧仍可能遭遇后续硬件失败 |
| [AirPlay 2 旧回调](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/airplay2/receiver.go#L541-L552) | 正在写的旧流被接管时，关闭管道可能触发接收器退出。空闲交接后旧结束事件仍能发出 | [桥接补丁](../lab/miair/bridge.patch)仅对已撤销的本机直出会话跳过旧回调。独立后端错误仍报告。原版 [EndAirPlay](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/dlna/renderer.go#L512-L519)另有状态检查，不能推断每次旧回调都会关停新流 |
| [连续拖动](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/server/transcode.go#L12-L54) | 使用立即退出的转码替身，前四次进程已结束，第五次仍报转码任务繁忙 | [Seek 补丁](../lab/miair/seek.patch)将进程槽与尾流保留分开。最多留 4 份非空尾流、最长 1 分钟。四个仍在运行的任务继续占槽。此补丁属于原管理层 |

### 从手机命令到 PCM 的验证

[联测](../lab/miair/pipeline_test.go.txt)使用内存 SOAP 请求调用实际的 SetAVTransportURI 和 Play，经过 DLNA 渲染器、带签名的本机 HTTP 代理、真实 FFmpeg、Go 音量处理和内存写入端。用固定 WAV 或 HTTP 404 替代上游媒体站。旧输入由 AirPlay 2 直出接口模拟。

| 输入 | 原版 | 三组补丁后 |
| --- | --- | --- |
| 44.1 kHz、16 位双声道 WAV，共 4,410 帧 | SOAP 200，17,640 字节，含非零样本，旧写入方已关闭 | 同样完整，旧写入方已关闭 |
| HTTP 404 | SOAP 200，0 字节，旧写入方报管道关闭 | SOAP 故障响应 500，0 字节，旧写入方仍可写 |

这里验证了错误传播、字节数和所有权。尚未验证内容逐样本相同，也不能以模拟设备证明音箱实际出声。原版 [SetURI](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/dlna/renderer.go#L128-L150)在取流之前就清除旧曲目与 AirPlay 状态。物理写入保住后，界面仍需要引入“准备中”和“正在播放”两套状态。

## FusionPlay 实测

优点是[音源仲裁](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/session.rs#L82-L123)用递增编号标识会话，设备线程、缓冲、重采样与输入解耦。用原版配置、音量、会话、引擎及模拟设备，运行 [Rust 实验](../lab/fusion/run.sh)。只移除 ALSA 模块及依赖它的硬件构造入口。基线 29 项库测试和 7 项模拟测试通过，新增 4 项在原版全部失败，[补丁](../lab/fusion/fix.patch)后共 40 项通过。

| 场景 | 原版观察 | 补丁后 |
| --- | --- | --- |
| [测试音写失败后重插](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/engine.rs#L715-L726) | [失败分支](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/engine.rs#L974-L978)仅返回播放循环。[重扫逻辑](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/engine.rs#L1162-L1185)要求线程已结束，模拟重插后 4 秒内未恢复 | 失败线程退出，重开后写入非零 PCM |
| [全局静音](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/engine.rs#L939-L978) | 试音 PCM 峰值 0.2 | 峰值 0 |
| 全局系数 25% | 试音 PCM 峰值仍为 0.2 | 峰值约 0.05 |
| [未绑定输出](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/engine.rs#L1254-L1288) | 输入 480 帧，丢帧计数 0 | 计入 480 帧丢失。只修正诊断口径 |

静音和衰减按 HeyPlay 的试音安全要求评估，峰值来自模拟 PCM，不能换算成实际声压。上述结果均无法直接解释飞牛商店原「隔空播放」应用在某一台机器上的故障。

## 代码审查发现的实机风险

- FusionPlay 在[领取 DLNA 播放权](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/dlna_player.rs#L391-L416)后才[打开媒体源](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/dlna_player.rs#L573-L589)。坏链接可能提前中断旧播放。声卡[能力探测](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/alsa.rs#L109-L159)主要用 S16_LE，真正[打开设备](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/alsa.rs#L328-L350)还尝试 S32_LE 和浮点。需要用独占设备和只支持部分格式的 DAC 验证。
- FusionPlay 的[PTP 监听](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/vendor/shairplay/src/net/ptp.rs#L396-L461)只绑定一个端口也可能打印活跃日志。要分别检查 UDP 319、320 和有效时钟样本。
- MiAir Plus 的[试音路径](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/server/manager.go#L411-L425)单独创建输出，没有传入平时的音量与处理配置。[默认软件音量](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/sink.go#L79-L101)为 100。该数值不等于物理满音量。试音成功也无法证明媒体路径正常。
- MiAir Plus 原生 [aplay 或 FFmpeg 输出](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/sink.go#L151-L202)在进程创建后即返回。两个后端同时打开独占设备仍可能失败。实验补丁解决了几个交接顺序，产品还要统一物理写入、限制缓冲并验证拔插时能中止阻塞写。

## HeyPlay 已开发部分

1. [精简构建](../lab/miair/run.sh)仅拷贝 `airplay`、`airplay2`、`dlna`、`localaudio`、`media`、`config`、`diagnostics` 共 7 个 Go 包及模块文件到空目录。19 个生产 Go 文件与必要资源可在不引入[原管理器](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/server/manager.go#L3-L24)的情况下编译为 Linux amd64 和 arm64 包。外部时钟、接收和解码程序仍需另备。原配置结构还要裁剪。
2. [单输出控制](../internal/output/port.go)让每个物理端点只有一处写入。旧输入在新输入准备时继续播放。第一块完整 PCM 被接受后撤销旧输入，迟到的关闭只影响原会话。重置可取消等待和可中止的设备写入。独立的[并发测试](../internal/output/port_test.go)通过了 30 轮竞态检测。
3. [共享输出实验](../lab/miair/shared_test.go.txt)让两套独立的输入控制器共用 HeyPlay 模拟输出。坏链接、有效换源、拒绝旧输入和迟到关闭全部通过。与 SOAP 联测一起在七包精简目录内重复 5 轮。原型仍需把会话编号延伸到 UI、音量和协议事件。
4. 下一步先在 Linux 验证单个长期打开的可取消 ALSA 写入端、试音和真实解码共用增益、拔插恢复及 FFmpeg 错误上报。再上专用 NAS 验证普通包用户、时钟和发现服务，依次实测 3.5 mm 和 USB，执行[验收矩阵](design.md)。若 MiAir 路线在相同环境下频繁失步而 FusionPlay 表现稳定，重新比较维护成本与许可条件。

## 许可和交付

- MiAir Plus 的 [GPLv3](https://github.com/BearHero520/miair-plus/blob/v2.2.0/LICENSE) 和 FusionPlay 的 [AGPLv3](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/LICENSE) 都允许按条款改动。分发衍生二进制前需要处理版权声明、改动说明、许可及对应源码提供方式。采用改动版 FusionPlay 时，还应落实 [AGPL 第 13 条](https://opensource.org/license/agpl-3-0)对远程交互用户的源码获取要求。只在局域网中使用也要评估。参见 [GPL 第 5、6 条](https://opensource.org/license/gpl-3-0)。实验补丁分别管理，尚未决定产品整体授权。
- MiAir [运行库说明](https://github.com/BearHero520/miair-plus/blob/v2.2.0/UPSTREAM.md)锁定 Shairport Sync 5.8.3-dev、NQPTP 1.2.9、FFmpeg n8.1，并提到两个运行库源码包。核验时[发布附件](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0)只有三个 FPK 和 SHA256SUMS，x86 包含项目源码。[CI](https://github.com/BearHero520/miair-plus/blob/v2.2.0/.github/workflows/airplay2-runtime.yml#L32-L40)把运行库及源码保存为 14 天产物。需要自行锁定和归档可重建材料，不据此推断上游违规。FusionPlay 还要看 [第三方说明](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/THIRD_PARTY_NOTICES.md#L26-L32)。
- MiAir 的[权限配置](https://github.com/BearHero520/miair-plus/blob/v2.2.0/packaging/fpk/config/privilege)声明 `run-as=root`，[启动脚本](https://github.com/BearHero520/miair-plus/blob/v2.2.0/packaging/fpk/cmd/main#L56-L88)准备权限后用包用户运行服务。[飞牛 FAQ](https://developer.fnnas.com/docs/faq/)明确限制该配置及长期 root 服务，[权限说明](https://developer.fnnas.com/docs/core-concepts/privilege/)另述生命周期准备情形。HeyPlay 优先使用包用户和必要附加组，先验证受支持的时钟授权路径。无法满足时明确停用 AirPlay 2，保留 DLNA 与可用的 AirPlay 1。
