<p align="center"><img src="packaging/receiver/icons/ICON_256.PNG" width="88" alt="HeyPlay"></p>

# HeyPlay 1.0

把 USB 音箱、USB DAC 或 3.5 mm 有源音箱接到飞牛 NAS，手机就能通过局域网投送音乐。HeyPlay 是一款独立的 fnOS 原生应用，支持经典 AirPlay、DLNA 和实验性小米妙播。

**[下载 1.0.0 社区版](https://github.com/HeySound/HeyPlay-Releases/releases/tag/v1.0.0)** · [42 秒操作演示](https://www.bilibili.com/video/BV1CW2jz9EDE/) · [本地打包](docs/local-build.md) · [从源码编译](BUILD.md) · [反馈问题](https://github.com/HeySound/HeyPlay-Releases/issues)

本次面向 x86-64 飞牛，提供源码和预编译的 fnpack 工程。尚无商店签名安装包。开发者可在 macOS 或 Linux 上用官方 fnpack 打包。ARM 设备请暂缓。

![HeyPlay 桌面面板](docs/images/desktop-dark.png)

## 三步开始投送

1. 用飞牛管理员账号打开 HeyPlay。选中实际接线的音频输出，以及与手机同网的网卡。
2. 点「开启服务」让三种协议一起待机，也可以单独点开一种。请只在可信局域网开启，同网设备可以发起投送。
3. 在手机或电脑的投送列表中选择 **HeyPlay**。第一次播放前请先调低音箱音量。

| 使用场景 | 投送入口 | 支持范围 |
| --- | --- | --- |
| iPhone 或 Mac | 控制中心 → 隔空播放 | 经典 AirPlay，不支持 AirPlay 2 和多房间同步 |
| 带 DLNA 投放功能的音乐应用 | 播放页 → 设备投放 | 取决于应用版本、网络权限和曲目，未承诺 QPlay 或会员加密曲目兼容 |
| 部分小米手机和平板 | 控制中心 → 小米妙播 | 实验性，需设备与系统版本支持 |

三种协议共用一个输出，每次播放一路。切换协议、网卡或音箱可能短暂中断。开启自动恢复后，应用重启时会尝试恢复上次接收设置。手动停止后保持关闭。蓝牙入口只检查接收条件，暂不提供配对或 A2DP 播放。

<p>
<img src="docs/images/phone-light.png" width="31%" alt="手机浅色模式">
<img src="docs/images/phone-dark.png" width="31%" alt="手机深色模式">
<img src="docs/images/choice-light.png" width="31%" alt="选择 USB 或 3.5 mm 音频输出">
</p>

以上为 1.0 实际界面搭配示例设备。无需安装单独的兼容性检查应用。

## 没有声音或搜不到

- **搜不到**　先检查手机的本地网络权限、所选网卡、访客 Wi-Fi 隔离和组播。若只缺一个入口，查看对应开关及端口占用提示。
- **已连接但无声**　USB 供电不一定支持 USB 音频。检查输入模式和实体音量，确认没有其他程序独占声卡。软件音量上限为 30%。
- **DLNA 无法播放**　先用能直接投放的普通音频排查。为保护本机管理服务，HeyPlay 不拉取指向 NAS 本机地址的媒体链接。可以尝试手机或同网其他设备提供的媒体。
- **反馈时**　请说明 NAS 架构、fnOS 版本、音频接口、手机型号、应用、协议和发生故障的步骤。发图前请遮住地址、账号和设备标识，切勿发送登录凭据或带授权参数的音频网址。

## 版本与许可

早期 0.4.x 版本在 Intel 飞牛上做过升级和设置恢复测试。1.0.0 已通过本地竞态检查、三协议回环、桌面和模拟手机界面检查。实际声卡与手机组合仍需验证。

接收器基于 [MiAir Plus v2.2.0](https://github.com/BearHero520/miair-plus/tree/78b830eb9e62003dfe1fe615a04c93cef807c2ae) 修改，感谢上游贡献者。HeyPlay 独立维护，与其他飞牛隔空播放应用无升级关联。接收器采用 [GNU GPL v3](COPYING)。详见[上游说明](UPSTREAM-MIAIR.md)、[Go 依赖许可](THIRD-PARTY-GO.txt)、[界面](packaging/receiver/LICENSE.ios27)和[图标](packaging/receiver/LICENSE.material)许可。FFmpeg、ALSA、[LAME](https://lame.sourceforge.io/) 和 OpenSSL 的对应源码及许可见同版发布附件。
