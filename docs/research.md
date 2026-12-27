# 飞牛无线音频接收器调研

核验日期为 2026-12-27。下文区分发布附件、源代码、作者测试记录和用户反馈。本轮没有在真实 NAS 上试听这些软件。

[后续源码评估](source-review.md)比对了两个正式标签、发布包和测试结果。当前以该评估的复用建议和版本边界为准。

## 先回答要不要做

**可实现，核心组合已有成品。** 在现有设备上尽快听到声音，可以先对照 FusionPlay 与 MiAir Plus。若两者在同一台机器上都正常，开发 HeyPlay 的价值主要来自更简单的安装、可信的故障提示和更可靠的交接。若它们都看不到声卡，应优先核实内核、虚拟机透传和应用权限。再打一个套件无法补齐缺失的驱动。

这里的目标是「手机或电脑 → 局域网 → NAS 解码 → NAS 本地音频输出」。文中的 DLNA 指 UPnP AV MediaRenderer（DMR）。仅提供曲库共享、控制其他网络音箱，或把 NAS 的音乐推给 HomePod，都只覆盖部分需求。

## 最接近的项目

| 项目与可用包 | 和目标重合的部分 | 需要留意 |
| --- | --- | --- |
| [FusionPlay v1.7.18](https://github.com/youyoudezhuzhu/FusionPlay/releases/tag/v1.7.18) · 12 月 10 日 | 该发布标签有 x86_64 和 ARM64 两个飞牛 FPK。原生 Rust 后端，AirPlay 2、DLNA、小米妙播，支持选择 ALSA 声卡，当前为单实例、单一启用输出。 | [套件清单](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/package/manifest#L7-L11)为 1.7.18，旧文档里的多实例说明已经过时。AGPL-3.0-only。 |
| [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0) · 12 月 23 日 | 发布页有 x86、arm、all 三种 FPK。板载、USB DAC 和 USB 声卡可免小米登录直出，支持经典 AirPlay、AirPlay 2 和 DLNA，有试音与权限诊断。 | [该版文档](https://github.com/BearHero520/miair-plus/blob/v2.2.0/README.md)将 AirPlay 2 标成可选预览，单接收实例选一个目标。依赖系统 Avahi、D-Bus 及可用的 PTP 端口。GPL-3.0。 |
| [MiXPlay 隔空妙播](https://github.com/juneix/MiXPlay) · [v1.5.1](https://github.com/juneix/MiXPlay/releases/tag/v1.5.1) 12 月 14 日 | 支持 NAS 接有线音箱、AirPlay、DLNA、小米妙播。[v1.5.0](https://github.com/juneix/MiXPlay/releases/tag/v1.5.0) 增加 DLNA 接收。 | 作者将 AirPlay 2 接收列在「头号玩家」一栏。[产品页](https://5nav.eu.org/app/mixplay)标注闭源。README 有 12 月 6 日审核中的说明，未从 v1.5.1 发布附件找到公开 FPK，当前商店状态需另核对。 |
| [声桥 DualCast v0.2.1](https://github.com/liuayueeryuan0313/dualcast-audio/releases/tag/v0.2.1) · 12 月 6 日 | [说明](https://github.com/liuayueeryuan0313/dualcast-audio)列有 AirPlay 2、DLNA、小米妙播共享声卡。 | 该版仅见 ARM64 FPK，运行依赖 Docker。部分内容有非商业许可限制。 |

**哪些“同时”是真的？**

- FusionPlay v1.7.18 用[会话编号](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/session.rs#L82-L123)区分主音源。[配置校验](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/config.rs#L246-L255)仅保留第一个启用的设备，[新增实例接口](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/backend/src/http.rs#L317-L346)返回 410。[历史验证记录](https://github.com/youyoudezhuzhu/FusionPlay/blob/v1.7.18/fnos/VERIFICATION.md)里的分房间并发测试不代表这个版本仍能配置多实例。
- [MiAir Plus 本地控制器](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/controller.go#L147-L166)和[直出代码](https://github.com/BearHero520/miair-plus/blob/v2.2.0/internal/localaudio/controller.go#L309-L316)按同一音箱先停旧会话。[作者测试](https://github.com/BearHero520/miair-plus/blob/v2.2.0/docs/COMPATIBILITY.md)覆盖了 Linux 双架构的时钟、广播和 RTSP。仍需实测具体手机、USB 设备和 App。
- 两者已经覆盖“双协议接收 + 本地声卡”的核心需求。未找到可以直接证明同一声卡混合两路不同音乐、在目标 NAS 上长期稳定的实机材料。

## 飞牛原有「隔空播放」到底怎么了

[原应用产品页](https://5nav.eu.org/app/airplay2)列出基于 Shairport Sync 的 Docker 应用、3.5 mm、USB 和调音台。[配套文档](https://5nav.eu.org/note/airplay2)的更新状态不足以判断项目是否停更。根据[介绍视频下的公开反馈](https://www.bilibili.com/video/BV12Fo7BiEc7/)整理了以下测试场景。

| 反馈现象 | HeyPlay 对应的验证 |
| --- | --- |
| USB 自测有声，投送静音 | 在同一输出上比较自测、AirPlay 和 DLNA 的写入及静音状态。 |
| 自测正常，同网手机找不到设备 | 核对网络接口、Bonjour 广播和无线客户端隔离。 |
| 默认选中 HDMI，切换失败 | 同时保留 HDMI 与模拟口，重启后复核绑定。 |
| 无法识别声卡 | 核对内核枚举、设备节点、应用权限和音频设备类型。 |

反馈未能确认完整版本链，不能据此估算故障率或认定原应用已停止维护。

另有[第三方独立的 fnOS Native AirPlay 2](https://github.com/gg159753/fnos-native-airplay2/releases/tag/v1.0.0)，10 月 1 日发布 x86_64 原生 FPK，使用 Shairport Sync 5.5.2 与 NQPTP 1.2.8，优先模拟输出，无 DLNA。[论坛讨论](https://club.fnnas.com/forum.php?mod=viewthread&tid=75113)有人称端口占用，具体端口未证实。其[故障指南](https://github.com/gg159753/fnos-native-airplay2/blob/main/docs/troubleshooting.md)可用于排查。不要把这两个项目的反馈、版本号和架构混在一起。

## 群晖和音乐服务器能借鉴什么

| 参考项目 | 实际方向和借鉴点 |
| --- | --- |
| [群晖 SynoCommunity Shairport Sync](https://synocommunity.com/package/shairport-sync) | AirPlay 2 → NAS 的 USB 音频。5.6.2-4，配 NQPTP 1.2.9。[打包清单](https://github.com/SynoCommunity/spksrc/blob/master/spk/shairport-sync/Makefile)限定 DSM 6，依赖 AudioStation 驱动支持。可参考依赖封装，不能推定 DSM 7 或 fnOS 兼容。 |
| [LyraNest Local Output](https://github.com/WHWgogogo/LyraNest-Local-Output) 与 [AirPlay Bridge](https://github.com/WHWgogogo/LyraNest-AirPlay-Bridge) | 前者用 MPD 和 ALSA 将自有曲库送到 3.5 mm 或 USB，依赖 LyraNest 主服务，CC BY-NC-SA 4.0。后者把曲库音频送往 HomePod 等接收器。适合参考设备选择和本地播放。 |
| [Songloft v2.13.17](https://github.com/songloft-org/songloft/releases/tag/v2.13.17) | 自托管曲库，带飞牛 FPK。[播放器接口](https://github.com/songloft-org/songloft/blob/main/docs/media-players.md)管理网络音箱、分组和 Lynx。未找到让 NAS 本机通用接收 AirPlay 2 与 DLNA 的证据。 |
| [飞牛 DLNA 音频桥](https://github.com/leaf8384/fnos-dlna-renderer) | x86 的 DMR 单协议对照。关注切歌时只换 URI、紧随其后的 Seek(0)、迟到的结束事件以及首播音量。 |
| [moOde](https://github.com/moode-player/docs/blob/main/moode_audio_infrastructure.md) | Raspberry Pi 音频系统，可参考 MPD 和独立接收服务在同一设备上的协作。 |

## 命名

保留 **HeyPlay** 作为仓库名。对外可用 **HeyPlay · 飞牛音频接收器**，和 HeyBuds、HeySpeaker 容易关联。[已有游戏服务使用 Heyplay](https://heyplay.io/)，发布前仍需做名称与商标检索。备选 **HeySink** 强调音频接收端，**HeyBridge** 强调手机与有线音箱之间的连接，**HeyDock** 强调接入 NAS 的硬件。备选名均未做商标清查。
