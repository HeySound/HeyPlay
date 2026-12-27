# 华为 HiPlay 音箱接收端调查

2026-12-27 · 目标为 Intel x86_64 飞牛，后续考虑 ARM64。

**存在第三方商用音箱，尚未找到可以直接集成到 HeyPlay 的开源 Linux 接收端。** 需要让华为手机在投播列表中识别出 HiPlay 音箱，完成连接、认证、音频传输和控制。HeyPlay 0.4.1 可测试应用内 DLNA，未实现这些 HiPlay 能力。开发分支已验证外部接收端交出解码音频后的本机播放环节。

## 怎样判断一个项目是否可用

[华为开发文档](https://developer.huawei.com/consumer/cn/doc/harmonyOS-faqs/faqs-avsession-27/)将 Cast+ 的 PCM 模式对应到 HiPlay 音响，Stream 模式主要面向智慧屏等设备，标准 DLNA 又是一条独立路径。[AVSession 协议类型](https://developer.huawei.com/consumer/cn/doc/harmonyos-references/arkts-apis-avsession-e/)列出音频投播类型。应用能调用投播选择器，只能说明发送端有入口。PCM 描述播放方式，不能据此假定网络上传送裸 PCM。

[HiPlay 官网](https://consumer.huawei.com/cn/phones/hiplay/)和[连接说明](https://consumer.huawei.com/cn/phones/hiplay/connection-method/)面向用户。[兼容音响清单](https://consumer.huawei.com/cn/phones/hiplay/available-sound/)包含第三方设备。[艾索洛接收端说明](https://www.eversolo.com/musicservice/zh/hiplay.html)提到私有协议与认证。音箱能在普通投屏、蓝牙或 DLNA 列表出现，均不能作为通过证据。

## 公开源码核对

检索 GitHub 的项目名、README 和源码，补查 Gitee、GitCode、音响与飞牛社区。关键词包括 `HiPlay`、`Huawei HiPlay`、`CastPlus`、`CAST_PLUS_AUDIO`、`TYPE_CAST_PLUS_AUDIO`、`PCM cast`、`HiPlay DLNA`、华为音频投播、接收端和音频流转。下表列出相关实现和容易混淆的命中。范围限于当日可公开找到的资料，无法排除未被索引、改名或私有的实现。

| 项目或证据 | 实际能力 | 对 HeyPlay 的价值 |
| --- | --- | --- |
| OpenHarmony multimedia_av_session 的 [PCM 会话](https://github.com/openharmony/multimedia_av_session/blob/000ed1e3b8dc9e2cdb44aabd9a91807fecd6ff9e/services/session/server/pcm_cast_session.cpp#L350-L366)和 [HiPlay 识别](https://github.com/openharmony/multimedia_av_session/blob/000ed1e3b8dc9e2cdb44aabd9a91807fecd6ff9e/services/session/adapter/collaboration_manager_hiplay.cpp#L86-L94) | 通过路由器发起投播、添加目标设备，按音频投播类型识别 | 可以定位手机侧调用边界，未见可运行的 Linux 音箱服务 |
| [CastEngine 类型定义](https://github.com/openharmony/castengine_cast_framework/blob/9eebff48d7453c596283ceb1cb21d4337565e21b/interfaces/inner_api/include/cast_engine_common.h#L238-L247) | 区分 CAST_PLUS_AUDIO、镜像、Stream 和 DLNA | 可据此排除只实现其他类型的项目 |
| [castengine_cast_plus_stream 构建文件](https://github.com/openharmony/castengine_cast_plus_stream/blob/29dbb17ba7888f4d0c9b831df3b98751df025547/BUILD.gn#L43-L72) | 依赖 OpenHarmony 的 IPC、播放器和音频框架 | Stream 组件不足以接收 HiPlay 音箱会话 |
| [castengine_wifi_display](https://github.com/openharmony/castengine_wifi_display/blob/eecc825ab2a2c5d75ab0317e7dd84a1f559e21a1/README_zh.md#L10-L14)、[华为 CastEngine 示例](https://github.com/huaweicodelabs/CastEngine) | Miracast、Android 投屏示例 | 目标是屏幕投射 |
| [Uotan-Dev/CastPlus](https://github.com/Uotan-Dev/CastPlus)、[jseparator/CastPlus](https://github.com/jseparator/CastPlus) | 无线镜像，后者报告在部分新机上接收 H.264 与 AAC | 可参考镜像接收，尚无以 HiPlay 音箱身份被发现和接收 PCM 的证据 |
| [weekdayjast/MiracastReceiver](https://github.com/weekdayjast/MiracastReceiver)、[cucumberer/MiracastReceiver](https://github.com/cucumberer/MiracastReceiver) | Android 电视接收投屏 | 设备角色和系统均不同 |
| [anye1998/HiPlay](https://github.com/anye1998/HiPlay)、[anpplex/HiPlay](https://github.com/anpplex/HiPlay) | 分别是 HiCar、CarPlay 车机项目 | 同名，排除 |
| [pykefcontrol](https://github.com/N0ciple/pykefcontrol)、[eversignal](https://github.com/malbers/eversignal) | 控制已有音箱或显示播放器信息 | 不能代替音箱中的接收程序 |

## 接入选择

[StreamUnlimited 的 StreamSDK Lite](https://www.streamunlimited.com/streamsdk-lite/)明确列出 Huawei HiPlay、Linux 容器、StreamAPI 和 ALSA / PipeWire。公开列举的平台包括 Realtek、Amlogic、NXP。尚未确认 Intel x86_64、普通 NAS 的软件授权和 FPK 分发条件。该厂商也列出 TME Connect，需和标准 DLNA、QPlay 分开验收。

向[厂商](https://www.streamunlimited.com/contact-us/)咨询时，先确认以下条件。尚未发送询问或提交申请。

1. 能否面向用户自有的通用 x86_64 Linux NAS 授权，是否要求指定芯片、设备身份、无线接口、独立服务或容器权限。有线 NAS 与同网 Wi-Fi 手机能否连接。ARM64 是否有单独运行库。
2. 是否提供可测试的接收端、示例和认证流程。能否在飞牛应用商店分发、如何计费、产品名称和 HiPlay 标识如何使用。
3. 能否把解码 PCM、格式变化、停止、音量和元数据交给本地进程。若只提供 ALSA 或 PipeWire 直出，先验证能否通过受控虚拟输出衔接 HeyPlay。避免两个进程各自打开 USB 声卡。
4. 确认接收模块与当前 GPL 组件各自的使用、组合和再分发条件，获准后再设计二进制交付。

## 已实现和待验证

[本地音频入口](../lab/miair/pcm_input.go.txt)接受明确格式的双声道 PCM，统一到 44.1 kHz、16 位，复用选定的输出、音量上限与首帧交接。[实验](../lab/README.md#外部接收端与蓝牙实验)验证了 6 种采样率和 3 种位深的组合。参数是 HeyPlay 实验支持范围，不能据此推断 HiPlay 的实际格式或高解析度无损透传。代码没有对网络开放原始音频端口。

真机验收要用[支持的华为手机和音乐应用](https://consumer.huawei.com/cn/support/content/zh-cn16092129/)，确认以下结果。

- 手机在目标入口显示 HeyPlay 且带 HiPlay 标识。单独关闭 DLNA 和蓝牙，以排除误判。
- 完成首次连接和重新连接，收到持续音频并在选定的 USB 或模拟音箱实际听到声音。记录音量控制、暂停、切歌、锁屏和退出。
- 用 AirPlay 或 DLNA 接管，确认旧会话停止且不能打断新会话。断网或启动失败时其他协议仍可工作。

当前可以先做[华为手机的 DLNA 对照测试](music-apps.md#华为手机的对照测试)。[蓝牙接收实验](bluetooth.md)是另一种跨品牌媒体音频输入，不提供 HiPlay 发现。
