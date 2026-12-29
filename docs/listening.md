# HeyPlay 1.3.2 · 投送与排查

[返回下载页](../README.md) · [1.3.2 打包指南](local-build.md) · [English](#english)

## 开始投送

[小爱音箱组合](airplay2-group.md)可把一路 AirPlay 2 转发给多个支持妙播的音箱。

本版优先使用 [AirPlay 2](airplay2.md)。在「按协议分配」中可以开启 AirPlay 1 兼容模式。

1. **选音箱。** 安装后，以管理员身份从飞牛桌面或手机 App 打开 HeyPlay。选择实际接线的音频输出，以及与手机同网的网卡。
2. **开服务。** 点「开启服务」让三种协议一起待机，也可以只打开其中一项。同网设备都能发起投送，请仅在可信局域网使用。
3. **选 HeyPlay。** 先调低音箱音量，再从手机或电脑的投送列表选择 **HeyPlay**，播放一首歌。

拖动「音箱音量」滑杆调节当前输出，点喇叭图标静音或恢复。多路输出时点滑杆旁的协议名选择音箱。新音箱默认 30%，请逐步调高。

打开「自动恢复」后，应用重启时会尝试恢复上次的接收设置。手动停止后保持关闭。切换协议、音箱或网卡可能短暂中断播放。

<details>
<summary>手机端示例 · Mobile preview</summary>

<table width="100%">
  <tr><th width="360">浅色模式</th><th width="360">播放诊断</th><th width="360">音频输出</th></tr>
  <tr>
    <td><img src="images/phone-light.png" alt="手机端开启 AirPlay、DLNA 和小米妙播" width="100%"></td>
    <td><img src="images/diagnostic-dark.png" alt="播放诊断显示音频信号、播放组件和当前设备" width="100%"></td>
    <td><img src="images/choice-light.png" alt="选择 USB 音箱、USB DAC 或 3.5 mm 模拟输出" width="100%"></td>
  </tr>
</table>
</details>

## 常见问题

**飞牛 App 提示网页无法打开？** 先用同一账号打开另一个飞牛应用。若也报 `ERR_CONNECTION_CLOSED`，请检查手机代理或 VPN 对 NAS 地址的分流规则。若只有 HeyPlay 打不开，确认应用正在运行，并用管理员账号从飞牛桌面重试。[飞牛连接指南](https://help.fnnas.com/articles/v1/start/install-app)

**更换 USB 音箱时要注意什么？** 换线前先调低实体音箱音量。HeyPlay 检测到不同设备时，请重新选择输出，新音箱从 30% 开始。同型号设备接在同一接口且系统标识相同时，可能无法区分。播放前请核对音量。

**手机搜不到 HeyPlay？** 检查手机的本地网络权限、所选网卡和路由器的访客隔离与组播设置。若只缺一种协议，检查对应开关和端口占用提示。

**连接成功却没有声音？** 打开「播放诊断」，边播放边看「音频信号」。

- **未收到音频**　确认手机选中了 HeyPlay，换一首可投送的歌试试。
- **收到静音数据**　检查手机和播放器的静音、音量设置。
- **有音频信号**　核对声卡、音箱输入模式与实体音量。仅供电的 USB 口还需音频线。检查 HeyPlay 的音箱音量和手机投送音量。

**不用投歌，怎么确认音箱能响？** 停止投送几秒后，点「播放诊断」→「播放测试音」。飞牛会按当前音量（最高 30%）向所选音箱播放 1.2 秒的三声短音。静音时需先恢复音量。

可选用接在飞牛上的麦克风。先在「飞牛麦克风」选中录音输入，再点「播放测试音」。播放成功且收音匹配时显示「测试正常」。麦克风默认关闭，每次最多收音 3 秒。音频只在飞牛内存中处理，不保存、不上传，不申请手机麦克风权限。[查看结果和排查方法](interface.md#播放诊断)。

**不方便发声？** 点「静音检查输出」。它只写入 150 毫秒的静音，不会播放提示音或启用麦克风。首次失败可稍等再试，若持续失败，请检查连接、声卡权限及其他播放器是否独占设备。

**其他应用也在使用同一只 USB 音箱？** 某些语音助手在等待唤醒时也会打开音频输出。可以在空闲时暂时关闭语音助手的麦克风，再做一次静音检查。如果此时能通过，请让两个应用使用不同输出，或在投送结束后恢复语音助手。静音检查能确认写入成功，实际出声仍需试听。

**网易云音乐或 QQ 音乐投不了？** 先确认播放页提供 DLNA 投送入口，再用允许外部播放的普通曲目测试。仅有 QPlay 入口或受保护的曲目可能无法播放。为保护管理服务，HeyPlay 不拉取指向 NAS 本机地址的 DLNA 媒体链接，可改用手机或同网其他设备提供的媒体。

## English

### Local packaging

The community release uses a privileged setup step for NQPTP. Network listeners run as the app user. The fnOS package version is `1.3.2`.

Choose the **x86** (Intel or AMD) or **ARM64** (experimental) project on the [release page](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.2). Use Python 3.8+ and the official [fnpack tool](https://developer.fnnas.com/docs/cli/fnpack/). Set `arch=arm64` for 64-bit ARM. On Linux, replace `shasum -a 256` with `sha256sum`.

```sh
arch=x86_64
project="HeyPlay-1.3.2-${arch}-fnpack-project"
shasum -a 256 "$project.tar.gz"
```

Compare the digest with **SHA-256** in the release notes. Only proceed if the digest matches. In the same terminal, run

```sh
tar -xzf "$project.tar.gz" &&
cd "$project" &&
./build.py --check
```

For a signed build, configure your own [developer certificate](https://developer.fnnas.com/docs/quick-started/app-signing/), run `fnpack cert status`, then run `./build.py`. The package is written to `out/`. Use `./build.py --debug` only for local development on your own test device. Never distribute a debug build or submit it to the store. See the [full packaging guide (中文)](local-build.md).

### Start listening

1. **Select an output.** After installation, open HeyPlay as an administrator on the fnOS desktop or mobile app. Choose your speakers and the network interface on the same LAN as your phone.
2. **Start the receiver.** Tap 开启服务 to start all three protocols, or enable one individually. Anyone on the LAN can send audio, so use a trusted network.
3. **Choose HeyPlay.** Turn the speakers down before selecting **HeyPlay** on your phone or computer. Start a track.

Drag the **音箱音量** slider to adjust the output. Tap the speaker icon to mute or restore it. When using multiple outputs, tap the protocol name next to the slider to choose a speaker. New outputs start at 30%. Increase gradually.

Enable 自动恢复 to restore the previous settings when the app restarts. A manual stop keeps the receiver off. Changing protocols, output or network interface may interrupt playback briefly.

### Troubleshooting

**The panel does not open in the fnOS app.** Try another fnOS app with the same account. If both show `ERR_CONNECTION_CLOSED`, check your mobile proxy or VPN routing for the NAS address. If only HeyPlay fails, check that it is running and open it from the fnOS desktop as an administrator. [fnOS connection guide](https://help.fnnas.com/articles/v1/start/install-app)

**Switching USB speakers.** Turn down the speaker before swapping cables. When HeyPlay detects a different device, select it again. The new output starts at 30%. Two speakers of the same model may share a system identifier on the same port. Check the volume before playing.

**HeyPlay is missing from the device list.** Check local network permissions, the NAS interface, guest network isolation and multicast settings. If one protocol is missing, check its switch and look for port conflicts.

**Connected but silent.** Open 播放诊断 while casting. If no audio arrives, check the selected receiver and try another track. For silent samples, check mute and volume on the sender. For a signal, check the output, speaker input and physical volume. Power-only USB ports require an audio cable. Check both the HeyPlay slider and the sender volume.

**Test a speaker without casting.** With the service on and the output idle, open 播放诊断 and tap 播放测试音. The NAS plays three short pulses over 1.2 seconds at the current speaker volume, capped at 30%. Muted outputs stay muted.

For an automatic check, select a microphone connected to the NAS under 飞牛麦克风 before the test. HeyPlay reports 测试正常 only if playback completes and the microphone detects the expected pattern. Capture is off by default and limited to three seconds per test. Audio stays in NAS memory. Nothing is saved or uploaded. The phone microphone is never used.

**Silent test.** Wait a few seconds after stopping playback and tap 静音检查输出 to write 150 ms of silence without activating a microphone. Retry after a short pause if the first check fails. For repeated failures, check the cable, device permissions and whether another player has exclusive access.

**A track will not cast.** Check that the app offers DLNA for that track. QPlay-only options and protected content may not work. To protect local services, HeyPlay refuses DLNA media URLs that point back to the NAS. Try a file served by your phone or another device on the LAN.
