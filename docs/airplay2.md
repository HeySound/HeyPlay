# AirPlay 2 与连续切歌

提交飞牛应用中心审核的版本为 `1.3.2`，对应 [GitHub 社区版](https://github.com/HeySound/HeyPlay/releases/tag/v1.3.2)。[1.1.2 旧版](https://github.com/HeySound/HeyPlay/releases/tag/v1.1.2)仍可下载。

## 怎么看当前模式

开启 AirPlay 后查看协议名称下方的提示。若主面板显示了分配的音箱名，请打开「按协议分配」。开启「AirPlay 1 兼容模式」并点「应用」可改用 AirPlay 1 接收，关闭并应用会重新尝试 AirPlay 2。切换会短暂重启接收服务。

| 显示 | 含义 |
| --- | --- |
| 优先 AirPlay 2 | 还未确认接收进程已启动 |
| AirPlay 2 | 原生时钟与接收进程已启动，本机 RTSP OPTIONS 请求成功。手机发现、配对与出声仍需实测 |
| AirPlay 1 · 时钟端口占用 | 发现已有 UDP 监听，保留原服务并尝试 AirPlay 1 |
| AirPlay 1 · 时钟不可用 / AirPlay 2 未就绪 | 检查本机低端口权限、Avahi、系统 D-Bus 和 TCP 17002 |
| AirPlay 1 · 兼容模式 | 已选择 AirPlay 1 兼容模式 |

两种模式共用 AirPlay 开关、输出分配、音量与静音。启动时只有一个 AirPlay 接收器。原生接收进程运行中退出时面板会显示中断，可重新开启 AirPlay。可选配[小爱音箱组合](airplay2-group.md)，音频经 HeyPlay 转发到支持妙播的音箱。仅网络输出模式下时钟不可用时会停止该路接收，防止本地音箱意外出声。当前尚未验证家庭 App、跨房间同步和同协议多设备并发。请仅在可信局域网启用。

## 音箱由谁播放

- **同一只音箱**只有一个写入端。新投送准备期间，原音源可以继续播放。首个完整音频块写入成功后，新会话接管，旧输入被取消。失败的解码和过期的结束通知不能接管音箱。
- **不同音箱**分别仲裁。可以让 DLNA 用 USB 音箱，同时让 AirPlay 使用独立的 3.5 mm 输出。
- **手动点歌优先于自动续播**。DLNA 自然结束时先判断是否已有新投送，真正打开下一首解码器时再次检查。延迟到达的「下一首」不能替刚选中但尚未按播放的曲目启动解码。
- **端到端延迟仍由发送端、接收缓存与音箱共同决定**。已经写进设备的尾音无法撤回。若发送端重新发起一次完整投送，会被视作新请求。

## 本地验证范围

在 ARM64 Linux 虚拟机里，独立 AirPlay 2 发送端能用 PTP 投送实时流和缓冲流，ALSA 虚拟声卡测到了指定频率。macOS 原生选择器能发现 HeyPlay，但在虚拟网桥上未能建立时钟同步。Apple 设备到飞牛实体音箱的播放仍待验证。[测试环境和方法](development.md#heyplay-120)

## 如何验证

先调低音箱音量，保持三项开启。用同一首可播放的本地音频排除服务授权和曲库差异。建议记录发送端系统、应用版本、接收模式、操作顺序和异常时刻，反馈时隐藏地址和账号。

| 操作 | 预期 |
| --- | --- |
| 在 iPhone 或 Mac 控制中心选择 HeyPlay，播放、锁屏后恢复 | 能发现、连接、持续出声并响应音量 |
| 连续手动切换十首，暂停后再继续 | 最后选中的歌播放，没有旧歌自行重播 |
| DLNA 启用自动下一首，在上一首快结束时用 AirPlay 接管 | 新音源开始后，旧队列不抢回音箱 |
| 暂停 DLNA，改用妙播，再从旧设备点停止 | 当前妙播继续，其他监听仍可发现 |
| 分别分配 USB 与独立模拟输出，再切歌 | 另一只音箱不受影响 |

[回归测试](../lab/miair/handoff_test.go.txt)覆盖接管、排队、端口冲突和迟到的下一首。[原生音频桥测试](../lab/miair/air2_test.go.txt)检查被拆分的双声道采样、字节序与 RTSP 应答。

## 运行条件与权限

原生组件使用 [Shairport Sync](https://github.com/mikebrady/shairport-sync/tree/ae361563cc0b67bd123899e6a12f13eaa5ce00b0) 和 [NQPTP 1.2.9](https://github.com/mikebrady/nqptp/tree/1.2.9)。它们来自 [MiAir Plus 2.2.0](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0) 的固定运行库。见[源码及校验清单](https://github.com/HeySound/HeyPlay/tree/sources/1.3.2/runtime)。AirPlay 2 使用 TCP 17002、PTP UDP 319/320、回环 UDP 9000、动态会话端口和 Avahi。请勿向公网转发。

依据[飞牛应用权限说明](https://developer.fnnas.com/docs/core-concepts/privilege)，社区版在启动时准备目录和时钟权限。按层校正应用根目录、`runtime`、`runtime/bin` 的属主与写权限，不递归改动其他目录。升级时若私有配置属主发生变化，启动脚本会为接收设置、妙播设备标识、AirPlay 2 运行配置和启动锁恢复包用户访问。只处理指定目录中的普通单链接文件，跳过符号链接。仅对通过摘要与文件属性检查的 NQPTP 独立副本设置 `CAP_NET_BIND_SERVICE`。随后降权为 heyplay 用户，接收进程和面板均以包用户运行，沿用 audio 附加组。不会安装系统服务或停止其他接收器。启动脚本声明 `run-as=root`，商店检查会提示 `privilege.root`，此版供社区本地打包使用。
