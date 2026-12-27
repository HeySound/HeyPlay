# 网易云音乐和 QQ 音乐投送测试

2026-12-27 · HeyPlay 0.3.1 · Intel fnOS

**先在两个 App 里分别试 DLNA，再用手机系统输出做对照。** 小米妙播和经典 AirPlay 由手机把音频传给接收器。标准 DLNA 常由 App 提供音频地址，NAS 自己取流。前者能播、后者失败时，先查曲目地址、授权和解码。两条路都搜不到时，先查局域网与权限。

## 在哪里找 HeyPlay

| 发送端 | 先测这个入口 | 再试这个入口 |
| --- | --- | --- |
| 安卓网易云音乐 | 设置里的「连接 DLNA 设备」或播放页的设备选择菜单。部分版本没发现设备时会隐藏图标。[海贝操作指南](https://track.hiby.com/Manual/Find?l=zh&p=DLNA%E5%8A%9F%E8%83%BD%E8%AF%B4%E6%98%8E) | 支持的小米手机在控制中心打开[小米妙播](https://os.mi.com/continuity/abilities/ab0006)，选择 HeyPlay |
| 安卓 QQ 音乐 | 播放页的设备投放，选择标准 DLNA 设备。若出现 QPlay 专区，单独记录列表中是否有 HeyPlay。[华为排查指南](https://consumer.huawei.com/cn/support/content/zh-cn00977288/) | 小米妙播 |
| iPhone 两款 App | 应用内的投放菜单，确认已允许相应 App 访问[本地网络](https://support.apple.com/zh-cn/102229) | [控制中心的隔空播放](https://support.apple.com/zh-cn/105068)。即使 App 没有本地网络权限，系统隔空播放仍可能可用 |
| HarmonyOS 5 及以上 | 先测 QQ 音乐应用内投放，单独记录网易云是否提供入口 | 暂未实现 HiPlay，详见[协议说明](protocols.md) |
| macOS、Windows | Mac 可试系统隔空播放。两款桌面客户端的通用 DLNA 入口未核实 | 分别记录系统、客户端和实际出现的协议 |

[华为音箱支持表](https://consumer.huawei.com/cn/support/content/zh-cn00977484/)列出 Android 与 iOS 的网易云音乐及 QQ 音乐，鸿蒙 5 及以上列出 QQ 音乐，未列网易云。[小米音箱手册](https://ics-resources.xiaomi.com/ics-resources/articles/6066c6ebe4801400d6db9c70.html)对其设备的 iOS 支持说明不同。这些是相关音箱的兼容记录，不能据此保证特定客户端在 HeyPlay 上可用。

## 测试顺序

1. 手机连接 NAS 所在局域网的 Wi-Fi，NAS 可走有线。避免访客网络、客户端隔离和投放手机自建热点。能从外网管理飞牛不能证明手机能收到组播。将 USB 音箱切到 USB 声卡输入，硬件音量先调低。
2. 确认面板三种接收服务已启动，输出正确。分别打开两款 App，在投放菜单搜索 HeyPlay。记录首次发现用时，退出菜单 60 秒后重新打开，检查有无消失或重复。iOS 若显示多个入口，记录选中的是系统隔空播放还是应用内 DLNA。
3. 各选一段有权播放的普通在线内容。先用默认音质，确认连接、首声、30 秒连续播放。再测暂停 10 秒后恢复、拖到曲目中段、下一首、自动连播、音量、静音与恢复。锁屏 2 分钟后检查声音与进度。
4. 用同一设备和同一内容对照系统输出。再分别测可用的无损音质、已获授权的会员曲目、设备本地自有录音。各个音质或资源单独判定。手机能播放不代表给 NAS 的资源可直接访问。避免导出账号、Cookie、链接或下载缓存。
5. 交接时让 App A 通过 DLNA 播放，从系统启动妙播或隔空播放，再回 App A 重新点播放。检查旧流是否停止、新流是否有声、旧会话迟到的停止操作是否影响新流。两个 App 都走 DLNA 时，共用同一个渲染器，另测直接切歌和抢占。
6. 测试应用重启时，从飞牛应用中心停用并启用 HeyPlay。面板内「停止服务」会明确取消恢复。重启后检查设备、协议和应用内重新发现，不能把上次播放自动续播作为通过条件。

### 每次只记一条路径

| 系统与机型 | App 与版本 | 入口 | 资源与音质 | 找到 / 连接 / 有声 | 首声用时 | 暂停 / 拖动 / 切歌 | 锁屏 / 换源 | 刷新面板所见 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 待填 | 网易云音乐 | DLNA | 默认 | 待测 | — | — | — | — |
| 待填 | QQ 音乐 | DLNA | 默认 | 待测 | — | — | — | — |
| 待填 | 同曲目对照 | 小米妙播或经典 AirPlay | 默认 | 待测 | — | — | — | — |

## 代码核查与验证范围

- **网易云音乐的封装兼容性。** [FusionPlay v1.7.18 的接收代码](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/dlna_player.rs#L1125-L1132)记录了网易云投送 FLV 的案例。随包 FFmpeg 是精简构建，未启用 FLV 解复用。HeyPlay 按文件头识别，在本地代理中[提取普通纯音频 FLV](../internal/flvaudio/extract.go)的 AAC-LC 或 MP3 帧。视频、受保护内容、其他编码和 FLV 时间戳定位均不在支持范围。不能推断每个网易云客户端都用 FLV。
- **QQ 音乐与 QPlay。** [上游描述](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/dlna/http.go#L33-L42)含 QPlay:2 字段，但列出了三种标准 UPnP 服务。本项目没有实现或认证完整 QPlay。[百佳泰的认证说明](https://www.allion.com.cn/certification/qplay/)还涉及遥控、同步和多设备测试。0.3.1 移除了未经验证的能力声明，保留标准 DLNA。若某一版只列 QPlay 设备，可能不显示 HeyPlay，需记录版本和入口。
- **两款 App 共用的处理。** 保留 HTTP/HTTPS 原始查询参数、重复参数、中文 DIDL-Lite 元数据、重定向和分段读取。收到 401 或 403 时，应用提示重新投送或使用系统输出，不代登录。解码首帧失败不接管其他协议的输出。进度跳转采用解码后裁剪，长曲目或慢网络可能超过 8 秒首帧时限。
- **已跑的开发机实验。** [回环测试](../lab/miair/music_test.go.txt)用合成信号、模拟资源服务器、真实 FFmpeg 和内存输出。覆盖 FLAC 直连、MP3 重定向、FLV 内 AAC-LC 与 MP3、HTTP 206、403、签名参数原样保留、FLAC 进度跳转和暂停后跨协议换源再播放。测试不接入平台账号，无真实歌曲。两款 App 实际发现、手机端音质档、权限与扬声器出声仍待实测。
