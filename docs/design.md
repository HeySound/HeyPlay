# 接收方案与实机验收

2026-12-27 更新。[Intel 0.4.1 实机记录](development.md#intel-接收器-041)和[协议支持表](protocols.md)说明已实现的范围。下文列出完整产品目标和未验收部分。

## 用户实际会怎么用

1. 在飞牛应用中心安装一个原生 FPK。按实际设备权限申请音频组，管理页面从飞牛桌面打开。无需另建容器、音乐库或云账号。
2. 列出能播放的声卡，给模拟、USB、HDMI 分组。首次明确选择接了音箱的接口，确认低音量试音后保存。静音、音量上限和软件增益按输出分别保存。
3. 给输出起一个房间名。小米手机使用妙播，iPhone 或 Mac 通过 AirPlay 投送，支持 DLNA 的音乐 App 在设备列表选择同一个房间。显示当前音源、输出及失败环节。
4. 拔掉 USB 音箱时立即标示输出离线并停止写入。重新插回相同设备后恢复可选状态。不要把声音意外送到 HDMI 或另一房间，也不要自动大音量续播。

3.5 mm 需要机器有可用的模拟输出，连接有源音箱、耳放或功放。USB 音箱需能传输数字音频并被内核枚举为播放设备。仅靠 USB 供电、音频走 AUX 的音箱应选 3.5 mm。虚拟机要先验证设备透传。不同用户态程序都看不到节点时，检查硬件与驱动优先。

## 把“同时支持”拆开验收

| 情形 | 建议行为 | 实现成本与风险 |
| --- | --- | --- |
| 多协议同时待机 | 用户可勾选妙播、AirPlay 1 和 DLNA。一个输出，一个名称。 | mDNS 和 SSDP 可以各自工作，发现成功不等于播放成功。 |
| 同一音箱自动换源 | 首版优先。已准备好的新流接管，旧流短淡出并清空；旧端迟到的 Stop 不得影响新流。 | 用单一写入方控制音箱，区分暂停、换曲和新会话。切换失败保留旧流或明确报错。 |
| 模拟口和 USB 分别播不同音乐 | 第二阶段。每卡一个房间，分别控制音量。 | 确认两块声卡能独立打开，接收器使用不同标识与服务端口，不能为每个房间各开一套占同端口的时钟服务。 |
| 同一首歌同时送两只音箱 | 单独开关。优先用[多输出与延迟补偿](https://docs.pipewire.org/page_module_combine_stream.html)作对照。 | 两只 DAC 时钟会漂移，需跟踪缓冲、重采样和回声。不能以同时开始代替长期同步。 |
| 同一声卡同时听两首不同的歌 | 仅做可选实验。多数场景优先切换。 | 可评估 PipeWire 或 [ALSA plug、dmix](https://www.alsa-project.org/alsa-doc/alsa-lib/pcm_plugins.html)，统一采样率，独立增益和限幅。需验证削波、延迟和抢占。 |

## 首选实现与对照

根据[源码评估](source-review.md)，首选实验复用 MiAir Plus 的 Go 接收模块、DLNA 渲染器和本机输出适配，AirPlay 2 先对照其锁定的 Shairport Sync 与 NQPTP。暂不增加另一套 DLNA 常驻服务。重做飞牛管理、会话交接和声卡生命周期，保留独立引擎作为对照。

[HeyPlay 输出控制原型](../internal/output/port.go)按物理端点创建一个 Port，多个输入共用按需打开的写入端。等待接管的请求可以被更新的请求替代。只有写入端完整接受第一块有效 PCM 后才撤销旧输入，空块、解码失败和过期的关闭回调都不能接管。写入失败无法撤回已被声卡接受的部分。当前原型约定 44.1 kHz 双声道 S16_LE，[接收器写入端](../lab/miair/audio.go.txt)按需打开 FFmpeg ALSA，空闲两秒后释放。仍须验证硬件真正出声、阻塞写可中止、设备断开后可重新打开，并测量延时。

### 独立引擎对照组

| 模块 | 候选与依据 | 首个验证点 |
| --- | --- | --- |
| AirPlay 音频 | [Shairport Sync 5.9](https://github.com/mikebrady/shairport-sync/releases/tag/5.9) + [NQPTP 1.2.9](https://github.com/mikebrady/nqptp/releases/tag/1.2.9)。5.9 修复过事件通道超时导致的偶发掉线，不能直接归为旧飞牛包的根因。 | 明确记录当前是 AirPlay 1 还是 AirPlay 2，分别测试实时和缓冲音频。确认 FFmpeg 的 AAC 能力，以及 Avahi、D-Bus 等构建依赖。 |
| DLNA 接收 | [upmpdcli](https://lesbonscomptes.com/upmpdcli/index.html) 1.10.2 + [MPD](https://www.musicpd.org/download.html) 0.25.3。只启用所需的 AV Renderer，管理通道仅本机可达。 | 手机通常交给 NAS 一个 URL，NAS 自己取流。用本地可控 HTTP 音源和真实 App 分别检查媒体可达性、Range、跳转、格式、暂停与换歌。 |
| DLNA 备选 | [gmrender-resurrect 0.3.1](https://github.com/hzeller/gmrender-resurrect/releases/tag/v0.3.1) + GStreamer。 | [明确指定音频输出](https://github.com/hzeller/gmrender-resurrect/blob/v0.3.1/src/output_gstreamer.c#L373-L398)，核验插件体积、解码、事件控制、日志脱敏。若 MPD 方案难以控制接管时机，用同一组用例比较。 |
| 输出 | ALSA。先用单一目标验证直接输出。再评估两路解码后统一送 PCM 给一个音频进程。 | 只用声卡数字下标会受枚举次序影响。优先匹配稳定的硬件标识、USB 拓扑和端点，冲突时让用户确认。保持实时线程与 UI 独立。 |
| 管理 | Go 管理服务与飞牛统一网关。管理页面仅管理员可访问，协议监听仅面向选定的局域网接口。 | 单独检查每个服务的实际就绪状态。禁止在无声卡时悄悄退到空输出并显示播放成功。 |

### 对照组如何验证交接

对照组先在同一输出上分别验证音质和延迟。用 [Shairport Sync 的事件](https://github.com/mikebrady/shairport-sync/blob/5.9/ADVANCED%20TOPICS/Events.md)做单向实验。AirPlay 请求接管时暂停 MPD，使用 [close_on_pause](https://mpd.readthedocs.io/en/stable/plugins.html#alsa) 并核实设备确已释放。有活动的 AirPlay 会话时，DLNA 应明确提示忙。事件钩子要有超时，不能让任一服务无限等待。[默认 active_state_timeout 为 10 秒](https://github.com/mikebrady/shairport-sync/blob/5.9/scripts/shairport-sync.conf)，仅靠活动状态不能证明声卡已经空闲。

双向切换建议用单一输出进程。两条输入先准备首批有效 PCM，再由控制器按输出授予当前会话写入权。收到迟到的旧事件时比较会话编号。若使用管道，要处理格式协商、背压、暂停后的残留、时钟反馈与额外缓冲。与 ALSA 直出对比测量延迟和丢帧，无法守住同步时保留显式切换。暂不承诺 Apple 家庭认证、多房间采样级同步、视频投屏或所有 App 可投。

## 两个容易卡住原生套件的地方

**一是声卡权限。** [飞牛的包用户与附加组](https://developer.fnnas.com/docs/core-concepts/privilege/)允许按实际设备属组申请权限。先看内核是否列出 playback，再查对应的 /dev/snd 节点、包进程实际附加组、ALSA 打开结果、采样格式和混音器。audio 组可能同时授予采集节点访问权，需披露并约束使用。产品只处理播放。自测、AirPlay、DLNA 必须经过同一个已选输出、音量逻辑和格式转换，分别记录收到数据、解码、写入成功及欠载。即使成功写入也不能代替人耳确认。

**二是 AirPlay 2 时钟。** [上游明确要求](https://github.com/mikebrady/shairport-sync/blob/5.9/AIRPLAY2.md)独占 UDP 319、320 并能双向通信。[NQPTP](https://github.com/mikebrady/nqptp)还使用本机控制端口 9000 和共享内存。旧接收器、独立 PTP 服务都可能冲突。先检查现状，禁止按进程名终止其他应用。失败时继续提供 DLNA，并单独显示 AirPlay 2 不可用。AirPlay 1作为可见的可选降级。

- [上游服务文件](https://github.com/mikebrady/nqptp/blob/1.2.9/nqptp.service.in)只给时钟进程低端口能力。该能力覆盖一类端口，授权范围超过 319、320。[MiAir Plus 启动脚本](https://github.com/BearHero520/miair-plus/blob/v2.2.0/packaging/fpk/cmd/main#L56-L88)先用特权准备再降权运行，可参考其检查点。
- [飞牛 FAQ](https://developer.fnnas.com/docs/faq/)明确限制 run-as=root 及长期 root 服务。安装准备例外见[权限文档](https://developer.fnnas.com/docs/core-concepts/privilege/)。必须先在目标版本验证能否以平台接受的方式授权，并确保可执行文件和加载路径受保护。未经核实，不采用全局 sysctl、修改系统服务、放宽设备权限或默认 root 运行。若此路径不成立，先验证不依赖此辅助进程的独立接收栈，或仅发布实测可用的协议。
- AirPlay 服务发现使用 mDNS，DLNA 使用 SSDP。UDP 5353、1900 已有绑定不一定冲突。按所选接口排查跨 VLAN、AP 隔离和多网卡。TCP 7000、5000 是 Shairport Sync 常用服务端口，媒体动态端口另查运行配置。不得将管理或协议端口映射到公网。

## 实机对照与通过标准

以下为拟执行的测试。首次记录 fnOS 版本、CPU 架构、裸机或虚拟机、声卡驱动、发送端系统、App 版本和旧应用包名版本。不要收集用户曲目、带签名的媒体地址或完整日志。

| 场景 | 做法 | 通过条件 |
| --- | --- | --- |
| 建立基线 | 在测试 NAS 上按原设置记录旧包现象。对 FusionPlay、MiAir Plus、候选引擎逐一测试。相同接线、音量和网络，避免多个套件竞争时钟与声卡。 | 每次标出最早失败节点，至少能区分未发现、连接失败、无数据、解码失败、设备忙和写入后静音。 |
| 播放矩阵 | 3.5 mm 与 USB 各测 iPhone、Mac、DLNA 本地 WAV 及实际音乐 App。覆盖 44.1/48 kHz，USB 仅支持 48 kHz 的情形单列。 | 每组均由人确认声音来自指定接口。试音、实际投送和 UI 设备一致。 |
| 抢占恢复 | 连续 20 次交替投送，包含锁屏、暂停、断开、无效 URL、换 URI 后紧跟 Seek(0)、旧流迟到结束事件。 | 记录交接时间和失败次数。不能卡死、串音、突然满音量或由旧会话停止新流。 |
| 热插拔 | 同时启用 HDMI、板载及 USB。插拔 USB 10 次，重启应用与 NAS，改变设备顺序。 | 无错误回退，重新识别绑定设备。身份不确定时要求重新选择。 |
| 故障隔离 | 在专用环境中分别模拟无 audio 权限、无声卡、设备占用、时钟端口占用、发现服务不可用。 | 页面给出具体原因和修复方向，单协议异常不连带另一协议，无伪成功。 |
| 长时间运行 | 连播至少 8 小时，记录延迟、欠载、CPU、内存、异常退出和重连。双卡另测不同曲目与同曲同步。 | 无持续资源增长或不可恢复断流，不将模拟设备通过计入实体音箱结果。 |
| 权限与分发 | 测试普通账号拒绝、更新回滚、应用停止和卸载、诊断导出。 | 不泄露令牌、用户目录或 URL；不修改其他服务和系统配置。 |

DLNA 的媒体地址由外部控制器提供。只允许必要的 HTTP(S) 音频来源，允许用户明确选择的局域网媒体服务器，拒绝本机管理接口、元数据地址和文件协议。每次解析域名和跳转都重查目标，限制响应体、重试和超时。默认日志只记阶段、错误码和聚合指标。音频接收服务与管理服务必须分别控制访问。

## 分发前的核对

- 逐个锁定二进制版本、构建选项、补丁和许可证，准备相应版权声明及必要的可重建源码。核对 [Shairport Sync 组件清单](https://github.com/mikebrady/shairport-sync/blob/5.9/LICENSES)、[NQPTP](https://github.com/mikebrady/nqptp/blob/1.2.9/nqptp.c#L1-L18)、[MPD](https://github.com/MusicPlayerDaemon/MPD/blob/v0.25.3/meson.build#L111)、upmpdcli、FFmpeg 及编解码插件。实验目录包含上游补丁上下文、许可证和回归测试，未随检查工具分发。若采用任一实验实现，按[分发核对项](source-review.md#许可和交付)单独准备源码和声明。
- [飞牛上架协议](https://developer.fnnas.com/app-publishing)要求开发者确保分发授权、第三方许可合规并持续维护。[Apple 的商标指引](https://www.apple.com/legal/intellectual-property/guidelinesfor3rdparties.html)与 [MFi 计划](https://mfi.apple.com/en/how-it-works)需另行评估。兼容性测试无法证明认证或商业授权。产品采用独立名称和图标，发布前核实可使用的兼容描述。
