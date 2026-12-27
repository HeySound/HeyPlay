# HeyPlay 能接收哪些投送

2026-12-27，Intel 调试版 0.4.3。三种接收服务可同时开启，统一使用 HeyPlay 名称，共用一块选定的播放设备。每次只听到一路音频。切换音源时，旧会话继续播放，直到新会话的第一块完整 PCM 写入成功。暂不混音，也不同时向主板和 USB 输出。

| 手机上的入口 | 0.4.3 已有实现 | 仍需实测 |
| --- | --- | --- |
| iPhone、Mac 的隔空播放 | 经典 AirPlay 音频。面板不启用 AirPlay 2 | 发现和真实音频。另测 AirPlay 2 的时钟权限、端口冲突、休眠恢复 |
| 应用内 DLNA / UPnP 投放 | 音频 MediaRenderer。应用须能向播放器提供可读取的资源 | 华为音乐等应用的发现、曲目可用性、切歌和音量控制。受版权保护或需应用登录的资源可能无法播放 |
| [小米妙播](https://os.mi.com/continuity/abilities/ab0006) | MiPlay 实验性音箱接收，可独立启停。复用 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/v2.2.0/internal/miplay) 的发现、控制和媒体模块 | 小米或 Redmi 手机发现、连接、开始播放、暂停和重新连接，记录机型和系统版本 |

## 同时开启与自动发现

0.3.1 在 Intel 测试机上同时启动成功，升级至 [0.4.0](development.md#intel-接收器-040) 后也已自动恢复。[0.4.1](development.md#intel-接收器-041) 起，选好可信局域网和输出后，点「开启服务」全开，也可以直接点某项单开。升级至 [0.4.2](development.md#intel-接收器-042) 后三协议和原 USB 输出自动恢复，蓝牙检测独立运行。[自动恢复](../lab/miair/preferences.go.txt)只匹配上次选择的接口、地址、稳定 ALSA 标识与设备名。应用启动时等待设备最多约一分钟，无法匹配就提示重选。手动停止后不会自动开启。重启应用不会自动续播音乐，也无法保证某个手机应用自动选中音箱。

| 接收服务 | 关键网络资源 | 可能冲突 |
| --- | --- | --- |
| 小米妙播 | 局域网 TCP 8899、UDP 55982，mDNS UDP 5353 | 其他妙播程序占用同一固定端口 |
| 经典 AirPlay | RAOP 服务，动态 TCP 端口和会话数据端口，mDNS UDP 5353 | 与妙播使用不同服务名，共用组播端口。其他 mDNS 实现独占监听或多网卡组播异常时仍可能影响发现 |
| DLNA | SSDP UDP 1900、动态 HTTP 端口，取流代理仅监听回环地址 | SSDP 独占、组播被隔离或资源过期 |
| AirPlay 2 | 另需验证 PTP 的 UDP 319、320 等资源 | 0.4.1 未启用，旧接收器与 HeyPlay 仍可能抢占同一块物理声卡 |

妙播在接收服务开启时定期刷新发现记录，关闭时撤回。某个协议启动失败不影响已启动的其他协议。手机需要能收到对应组播并完成连接。外网管理页能打开，不能证明跨网段可发现设备。

[网易云音乐与 QQ 音乐的入口、验证结果和实机用例](music-apps.md)

## 小米妙播

在飞牛桌面打开 HeyPlay，选择和手机同网段的网络接口及实际接线的输出。保留小米妙播勾选，点击「开启服务」。按[小米操作说明](https://os.mi.com/continuity/abilities/ab0006)，在支持妙播的手机控制中心选择音频设备，查找 HeyPlay。仅测试手机到 NAS 的音频投送，不控制小爱音箱，不要求填写小米账号。暂未获得小米认证，也不承诺无损、多房间或所有澎湃 OS 版本兼容。

- 选择可信局域网，避免使用设备彼此隔离的访客网络。手机和 NAS 需要能交换组播数据。远程打开飞牛管理页不会把手机接入 NAS 局域网。请勿向公网转发接收端口。
- 实现使用 mDNS、UDP 55982 和 TCP 8899 等资源。端口占用时报告失败，其余成功启动的协议可以继续使用。服务已启动只能说明监听和初始化成功。
- 处理链为接收媒体流、随包 FFmpeg 解码、44.1 kHz 双声道 16 位 PCM、HeyPlay 共用写入端、ALSA。妙播和经典 AirPlay 各有单独的软件音量。默认 15%，上限 30%。实体音箱的功放音量仍由设备控制。
- 若已发现却无声，分别记录手机是否显示已连接、刷新后面板的音源提示、是否报告声卡写入失败、其他服务是否正在占用声卡。用同一台手机同一段自有录音分别测试 3.5 mm 和 USB，停止服务后再换设备。

### 哪个接口会出声

USB 声卡输出、主板模拟插孔和主板小喇叭是不同的端点。USB 音箱若还支持蓝牙，需要在音箱上选 USB 声卡输入。仅用 USB 取电的模拟音箱须通过音频线接到模拟输出。[Linux 的 snd-pcsp](https://docs.kernel.org/sound/alsa-configuration.html#module-snd-pcsp) 用于内部 PC 扬声器，可以配置成只发提示音。这个版本把它从音乐输出列表排除，设备拔出后不会自动切到它。

## OPPO vivo 与荣耀

2026-12-27 核对手机厂商资料、公开开发者入口与 GitHub 接收端。对这三家，当前可落地的共同路径是手机音乐应用内的标准 DLNA。每个机型和应用版本仍需实测。没有找到能让普通有线 Linux x86 NAS 充当以下品牌专属 Wi-Fi 音箱的可分发接收 SDK 或开源实现。

| 手机平台 | 已确认的厂商能力 | 对 HeyPlay 的意义 |
| --- | --- | --- |
| OPPO / ColorOS | [F27 的 Music Party](https://www.oppo.com/in/newsroom/press/oppo-f27-launched/) 可扫码让多部兼容手机同步播放。[双耳机共享](https://www.oppo.com/cn/intelligent-ecosystem/)针对两副耳机 | 同步播放限官方所述场景。先验证两款音乐应用能否通过 DLNA 发现、起播和换曲。OPPO 与一加分别记录机型和系统 |
| vivo / iQOO | [TWS 5 Pro 的 Wi-Fi 音频](https://www.vivo.com.cn/vivo/vivotws5pro/)使用适配手机和耳机之间的点对点链路，列表含网易云和 QQ 音乐。[智慧投屏](https://bbs.vivo.com.cn/newbbs/thread/38014538)以大屏和电脑为目标 | 专用耳机链路没有提供通用 NAS 接收方式。[部分旧机型的 DLNA 共享](https://www.vivo.com.cn/instructions/index?modelName=PD1709&pageId=24960)也不能证明当前手机支持全系统音频投放。分别测试 OriginOS 上的音乐应用入口 |
| 荣耀 / MagicOS | [应用接续](https://www.honor.com/cn/support/content/zh-cn15891263/)依赖支持的同账号设备和应用。[音频分享](https://www.honor.com/cn/support/content/zh-cn15894614/)使用蓝牙 Auracast。[官方指引](https://www.honor.com/cn/support/content/zh-cn15384529/)区分系统与应用内 DLNA | 优先用应用内投放。区分 QQ 音乐的 QPlay 和普通 DLNA，额外检查返回桌面及锁屏后的连续播放 |

[互传联盟的文件传输实现](https://github.com/est/mtapy)、[荣耀跨端服务示例](https://github.com/HONORDevelopers/ServiceSharing-Kit-demo)和 [MiracleCast](https://github.com/albfan/miraclecast) 分别处理文件、服务调用和屏幕镜像，均未作为音箱协议引入。跨品牌的系统媒体播放另见[蓝牙音箱接收实验](bluetooth.md)。当前未启用蓝牙。

## 鸿蒙和星闪

[HUAWEI HiPlay](https://consumer.huawei.com/cn/phones/hiplay/) 是华为无线流媒体技术，官网列出 HarmonyOS 6.0 及以上手机和平板、兼容音响以及直连方式。[华为开发者 FAQ](https://developer.huawei.com/consumer/cn/doc/harmonyOS-faqs/faqs-avsession-27/) 将 Cast+ 的 PCM 模式对应到 HiPlay，并说明第三方设备可以实现 DLNA 接收。手机应用的投播选择器 SDK 不能直接用作 NAS 接收器。本次未找到可集成并分发的公开 Linux x86_64 HiPlay 接收端 SDK，详见[开源代码核对、商用 SDK 与接收端验证](hiplay.md)。

先测华为音乐的 DLNA 路径。根据[华为操作说明](https://consumer.huawei.com/cn/support/content/zh-cn00977484/)，HarmonyOS 5.0 及以上在播放页左下角选择「投播设备」。这是应用内投播，能否发现 HeyPlay、能否播特定曲目均待核实。不要把它标成 HiPlay 或全系统音频转发。

[星闪 E2.0](https://consumer.huawei.com/cn/support/content/zh-cn16074568/) 涵盖星闪音频。[华为硬件支持表](https://consumer.huawei.com/cn/support/content/zh-cn16074557/) 把星闪与星闪音频单独列项。手机有星闪开关也可能仅支持键鼠等功能。普通 NAS 的以太网和 Wi-Fi 无法通过安装 FPK 增加星闪射频能力。后续只有在手机与接收硬件均支持音频，并且接收器向 Linux 提供可用的音频输入或厂商接口时再考虑。

## 其他候选

1. [蓝牙 A2DP Sink](https://pipewire.pages.freedesktop.org/wireplumber/daemon/configuration/bluetooth.html) 可补充手机系统音频。已在本地模拟新设备配对与 BlueALSA 收流，实机仍须检查硬件、系统总线权限和音频后端。
2. [Spotify Connect](https://developer.spotify.com/business/documentation/commercial-hardware/onboarding) 面向 Spotify 播放，正式产品需评估其合作与准入流程。
3. [Google Cast](https://developers.google.com/cast/docs/overview) 提供接收应用开发方式，但公开的 Web Receiver / Android TV 接收应用依赖相应的 Cast 平台。尚不能据此让任意 Linux NAS 成为原生接收器。

0.4.2 仅加入[蓝牙条件检测](bluetooth.md)，尚未增加新的接收协议。先完成已有三种接收方式在真实设备上的发现、出声与交接测试。
