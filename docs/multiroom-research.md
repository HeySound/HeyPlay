# HeyPlay 多设备投送与同步播放调研

2026-12-27 · 基于 [HeyPlay v1.0.0](https://github.com/HeySound/HeyPlay-Releases/tree/v1.0.0) 和下列开源实现。本文是工程评估与实验建议，未在飞牛实测双路出声或同步精度。

**建议本次修订版先处理单路无声、输出选择和设备发现。下一轮先验证 USB 与 3.5 mm 独立播放，再试同曲同步。** 如果目标是让一台手机在客厅和书房播放同一首歌，手机只需投给 HeyPlay 一次。由 NAS 解码一次并分发带时间戳的音频，避免两台手机各自播放时引入无法观测的起点差、暂停和换曲。

## 同时连接有四种含义

| 场景 | 可行路线 | 主要约束 |
| --- | --- | --- |
| 两台手机用不同协议，各放各的歌 | iPhone 用 AirPlay 投给客厅 USB，另一台手机用 DLNA 投给书房模拟口。每个输出独立仲裁、音量和停止。 | 两首歌无需彼此校时。两路都选一只音箱时，继续执行单路接管。若要混音，需要独立增益、限幅和中断策略，另作功能。 |
| 两台手机用同一种协议，各放各的歌 | 每个房间有稳定名称和独立身份。AirPlay 分开服务实例、标识和端口，DLNA 分开 UUID、渲染器、事件与控制状态。 | 先测两路 DLNA 和两路经典 AirPlay。妙播先保留一个可指定房间的接收端。 |
| 一首歌在本机多只音箱同步播放 | 输入可选任一种协议，NAS 每次选一个主音源，向各自独立缓冲的 USB 和模拟输出分发同一时间线。 | 即使接在同一台 NAS，两张声卡也可能有不同的时钟、缓冲及音箱内部处理延迟。 |
| 一首歌投给多个网络音箱 | 同协议优先用设备原生分组控制或可定时播放的发送端。跨协议需要逐种实现发送、时钟映射及反馈。 | 现有协议模块是接收端。普通 DLNA 拉流、只能接收厂商私有协议的小爱音箱，都不能靠勾选协议获得精确同步。 |

## USB 和 3.5 mm 能接几路

[多音箱待办](https://github.com/HeySound/HeyPlay-Releases/issues/1)先用两只 USB、USB 加模拟输出、两路独立模拟输出来验收。多只 USB DAC 需处理同型号设备区分、热插拔后编号变化和供电。板载 3.5 mm 与 USB 声卡的 3.5 mm 可形成两路。机箱前后插孔若共用同一模拟通道或有自动静音联动，不能单独分配。独立多声道声卡还可研究按左右声道对拆分，须以驱动实际支持的声道映射为准。普通一分二线只能复制同一信号。

## 现有代码的限制

[启动逻辑](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/receiver/stack.go#L142-L170)为一个输出创建一个 `audioBus`，三种接收协议共用它。[Port](../internal/output/port.go) 在第一块完整 PCM 写入后切换所有者。分房间应以持久房间 ID 绑定物理端点，禁止两个房间占用同一硬件别名。多个房间共用一个发现服务时，各房间要分别发布、更新和撤销。

- 同一 [AirPlay 实例](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/internal/airplay/server.go#L344-L356)忙时对第二个 SETUP 返回 503。[DLNA SetURI](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/internal/dlna/renderer.go#L129-L149)会覆盖当前播放状态。小米妙播除 TCP 控制口外还[绑定固定 UDP 55982](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/internal/miplay/lyra.go#L71-L85)，同一 IP 上单改 TCP 端口不够。
- 当前[写入路径](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/internal/localaudio/sink.go#L163-L185)通过管道喂给 FFmpeg 或 aplay。写入完成只能说明下游接受了字节，不能测出喇叭何时发声。需要能回报硬件队列深度和时间戳的输出后端，或接入具备这类能力的现有引擎。
- [已有固定延迟缓冲](https://github.com/HeySound/HeyPlay-Releases/blob/v1.0.0/internal/localaudio/sink.go#L284-L350)在当前单路入口未启用。按代码做帧数推演，44.1 kHz、每块 441 帧、目标 15 ms 即 661 帧，首块输出 441 帧静音，第二块只输出 221 帧音频，缺 220 帧前导静音。`Flush` 关闭下游前也没有写出保留的尾帧。复用前需加跨块边界测试，正常结束应排空尾音，切歌和取消则丢弃旧帧。

## 可直接借鉴的实现

| 项目与证据 | 对 HeyPlay 的意义 |
| --- | --- |
| [MiAir Plus 2.2 起播机制](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/media/sync.go#L13-L119) · [上游限制](https://github.com/BearHero520/miair-plus/blob/v2.2.0/README.md#L72-L75) | 最接近现有 Go 代码。等待各 HTTP 客户端到齐或超时，以同一字节位置起播，支持校准。起始内容相同仍可能因接收机缓冲产生时差。 |
| [FusionPlay 漂移控制](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/audio/engine.rs#L783-L808) · [实例限制](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/config.rs#L296-L302) | 每路根据缓冲区占用调整重采样比率。可借鉴控制策略，飞牛版该标签的配置仍限制单个启用设备。 |
| [PipeWire combine-stream 源码](https://github.com/PipeWire/pipewire/blob/3181412573359289be7f18a160dc1e702095608a/src/modules/module-combine-stream.c#L567-L602) · [独立时钟与重采样](https://docs.pipewire.org/page_man_pipewire-props_7.html) | 开启延迟补偿后，以最慢一路为基准补齐其他输出。跨时钟由音频图的自适应重采样处理。[本台飞牛早期检查](development.md#intel-接收器-042)未发现 PipeWire，适合作对照，避免默认依赖系统服务。 |
| [Shairport Sync](https://github.com/mikebrady/shairport-sync#synchronised-audio) · [播出误差计算](https://github.com/mikebrady/shairport-sync/blob/a3d52b80aa6aad8f51626781fc584bf2823d8d2d/player.c#L4492-L4510) | 对比源指定时间与硬件预计播出时间，微调帧数。经标准输出再转发时，后级缓冲需重新测量。 |
| [OwnTone 多房间管道示例](https://owntone.github.io/owntone-server/library/) · [输出分发](https://github.com/owntone/owntone-server/blob/9ff14f74ca06455b277978fcc412fdb1c282a6b4/src/outputs.c#L1275-L1290) · [RAOP 同步包](https://github.com/owntone/owntone-server/blob/9ff14f74ca06455b277978fcc412fdb1c282a6b4/src/outputs/raop.c#L3016-L3085) | 可将接收后的 PCM 送入发送服务，再分发给多只兼容 AirPlay 音箱。[本地 ALSA 可尝试与 AirPlay 对齐](https://owntone.github.io/owntone-server/audio-outputs/local-audio/)。需要另测配对和二次缓冲。 |
| [Snapcast](https://github.com/snapcast/snapcast) · [客户端校速](https://github.com/snapcast/snapcast/blob/8425cd33efe14e5d38812b0426f683663f021d13/client/stream.cpp#L370-L432) · [ALSA 延迟](https://github.com/snapcast/snapcast/blob/8425cd33efe14e5d38812b0426f683663f021d13/client/player/alsa_player.cpp#L539-L555) | 每房间用 Snapclient，通过服务器时钟和带时间戳的音频块同步。NAS 本地音箱也应走同一时间线。成品音箱若不能运行客户端，需额外接收设备。 |
| [Sendspin 时钟规范](https://www.sendspin-audio.com/spec/1.0.0-rc2/) · [Music Assistant 分组](https://www.music-assistant.io/faq/groups/)与[校准](https://www.music-assistant.io/player-support/sendspin/) | 协议用四时间戳估计时钟偏差与漂移。可对接部分混合组，可用手机收音校准固定延迟。[部分 Cast 设备不提供定时控制](https://www.music-assistant.io/player-support/google-cast/)。普通异构分组只保证同曲。 |
| [AirConnect 的 RTP 到 HTTP 转发](https://github.com/philippe44/AirConnect/blob/master/README.md) | 跨协议可让设备出声，但 HTTP 拉流端内部缓冲不可控。没有端点反馈时仅标记“同曲播放”，不宣传多房间精准同步或视频口型同步。 |

## 延迟怎么控制

1. **固定差值**。按同一单调时钟给解码后的音频帧编号。各路估计从提交到出声的延迟，快路多等 `最大延迟 − 本路延迟`。例如 25 和 85 ms 两路，给前者补 60 ms，再统一留出防抖余量。组内对齐通常增加按键到出声的等待时间。
2. **长期漂移**。相对时钟误差 50 ppm，十分钟就能累积约 30 ms。结合 [ALSA 时间戳和排队帧数](https://docs.kernel.org/sound/designs/timestamping.html)估算已播帧，滤掉瞬时抖动，再按误差趋势小幅连续调节各路采样率。固定补偿滑块只能纠正起点。设备内的 DSP 延迟另用声学校准。
3. **异常恢复**。每路独立的有界缓冲和写线程，慢设备不能拖住其余音箱。欠载、热拔插、跳转时丢弃过期帧，按同一未来时间重新加入并短暂淡入。记录每路漂移、欠载和重同步次数。不能确认设备身份时暂停该路，避免误投别的房间。

## 进入下一版前的实验

- 先在虚拟输出验证两路交接、同时暂停、单路卡死和会话取消，再用 Intel 飞牛上真实接线的 USB 与 3.5 mm 输出。分别测 AirPlay + DLNA、双 DLNA、双 AirPlay，左右房间互换，检查音量、停止和重连互不干扰。
- 同曲时用短脉冲和同一采集时钟记录两路，互相关计算相对偏差。电气回录测硬件，固定听音位置再用麦克风测功放、音箱和声程。手机录音需用户主动允许，校准只保留偏移值。
- 建议实验门槛为连续播放 60 分钟，44.1 和 48 kHz 设备分别覆盖，报告启动偏差、稳态绝对偏差 P95、最大值、漂移趋势及中断次数。本地同房间先以稳态 P95 ≤ 2 ms 为目标，受控跨房间先以 ≤ 5 ms 为目标。另做暂停、跳转、断网及重入各 10 次，单独统计恢复耗时。目标值仅用于筛选原型，未达到时仍可保留分房间独立播放。
