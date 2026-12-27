# 蓝牙音箱接收与新设备配对

2026-12-27 · 本地开发实验。Intel 0.4.1 没有蓝牙入口，实验也没有安装到飞牛。

[蓝牙 A2DP](https://www.bluetooth.com/wp-content/uploads/Files/Specification/HTML/a2dp_v1-4-1_1752513648/A2DP_v1.4.1/out/en/index-en.html) 中手机充当 Source，NAS 充当 Sink。手机蓝牙列表里选中 NAS，手机的媒体音频由 NAS 接收和解码，经 HeyPlay 送往已选的 USB 音箱或 3.5 mm 输出。音箱自身无需支持蓝牙。电话免提、麦克风、LE Audio 与 [HiPlay](hiplay.md) 各有独立需求。

## 用户操作

1. 日常保持蓝牙接收待机，允许已配对且在 HeyPlay 获授权的手机回连。启动服务、应用重启都不主动开放新配对。
2. 新手机第一次使用时，在飞牛 HeyPlay 面板点「连接新设备」。默认 2 分钟。可预选 3 分钟、5 分钟或「持续」。持续模式首次开启前显示确认，手动结束或停服后回到 2 分钟。
3. 在手机的系统蓝牙设置中选择音箱。预览名称为 HeyPlay，真机应显示实际蓝牙适配器名称。回到 HeyPlay 核对设备和双方的六位配对码。没有数字比对能力的设备也要单独确认，不能伪造号码。陌生设备直接拒绝。
4. 每个请求最多等待 30 秒，剩余配对时间不足 30 秒时按较短者处理，系统提前取消也立即失效。每次只处理一台。拒绝、失败或超时不延长原窗口。
5. 限时模式下，系统确认第一台配对成功即提前结束。持续模式下可继续添加，每台都要确认。按「结束配对」或到期只停止新配对，保留已有授权和正在播放的音频。「停止服务」则取消配对及播放。
6. 已配对设备断开后可以从手机重新连接。单纯连接或等待不切换音源。新音频首次成功写入共用输出才接管。

[配对策略](../internal/pairing/window.go)使用一次性请求编号，区分管理员确认与系统配对成功，不持久保存设备地址。所有操作和读取都会检查过期。[离线界面](../lab/bluetooth/pairing.html)复用手机音箱卡片，用演示设备和模拟配对码展示流程。[生成及测试说明](../lab/README.md#外部接收端与蓝牙实验)。

## 设备条件与实现

- 需要支持传统蓝牙 BR/EDR 的控制器、驱动和固件。仅支持 BLE 的适配器或[飞牛蓝牙配网](https://help.fnnas.com/articles/v1/settings/ble)不能证明可收 A2DP。交接资料里曾记录测试环境未检测到蓝牙控制器和接收服务。本轮未重查 NAS，设备能力仍待核实。
- 由宿主 BlueZ 管理设备和配对。使用已有 [BlueALSA](https://github.com/arkq/bluez-alsa) 的 A2DP Sink 解码。确认包用户具备访问系统总线、蓝牙服务和目标声卡的权限。若已有 PipeWire 接管该角色，须先评估已有路由，避免同一控制器重复注册。
- 接手的原型用 bluealsa-aplay 直写声卡。HeyPlay 的 [Go 接收实验](../lab/miair/bluealsa.go.txt)改为调用 [Manager1](https://github.com/arkq/bluez-alsa/blob/v5.0.0/doc/org.bluealsa.Manager1.7.rst) 和 [PCM1.Open](https://github.com/arkq/bluez-alsa/blob/v5.0.0/doc/org.bluealsa.PCM1.7.rst)。在打开前后检查同一适配器、配对、连接、阻止状态、本地授权、方向、序号与格式。只接收单路处于传输状态的立体声媒体流，拒绝空闲、麦克风及反向输出。
- [蓝牙侧的 A2DP-sink 对应本机 PCM source](https://github.com/arkq/bluez-alsa/blob/v5.0.0/src/ba-transport.c#L421-L447)。保留控制句柄，用可中断的管道读取音频。接入同一[音频输出](../lab/miair/audio.go.txt)，遵守 30% 的软件上限。收到新音源后取消旧流，清理不能影响后继音源。没有自动启动蓝牙服务、更换系统默认设备或改硬件混音器。

## 上机前仍缺的工作

- 接入系统提供的配对授权或在有权限的专用适配器上集成 [BlueZ Agent](https://bluez.readthedocs.io/en/latest/agent-api/)。将请求编号绑定到具体设备和系统调用，处理确认、取消、配对失败、授权撤销和忘记设备。管理员确认只授权媒体接收。无授权通道时仅提示使用宿主配对。
- [BlueZ Adapter1](https://bluez.readthedocs.io/en/latest/adapter-api/) 的 Discoverable 和 Pairable 是两个全局设置，各有独立超时。需核实控制权和原状态，避免接管其他服务的配对代理。由后端按截止时间执行取消与恢复，浏览器仅显示倒计时。持续模式也应设置可回收的短期有效期并定期续期，确保进程退出不会永久开放。
- 目前是一次会话入口。需接入服务生命周期、授权记录与蓝牙事件监听，在断开、移除设备、格式变化或授权失效时取消会话。待系统权限与硬件确认后，用实际手机测试配对、锁屏、出声、断开重连、跨协议换源、异常退出恢复。蓝牙缺失时不妨碍其他三种协议。
