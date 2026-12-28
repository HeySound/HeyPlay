# AirPlay 2 Beta 与连续切歌

飞牛应用中心版本为 `1.2.0-1`，对应 [GitHub 预发布版](https://github.com/HeySound/HeyPlay/releases/tag/v1.2.0-beta.1)。[1.1.2 稳定版](https://github.com/HeySound/HeyPlay/releases/tag/v1.1.2)仍可下载。

## 怎么看当前模式

开启 AirPlay 后查看协议名称下方的提示。若主面板显示了分配的音箱名，请打开「按协议分配」。开启「经典兼容模式」并点「应用」可改用经典接收，关闭并应用会重新尝试 AirPlay 2。切换会短暂重启接收服务。

| 显示 | 含义 |
| --- | --- |
| 优先 AirPlay 2 · Beta | 还未确认接收进程已启动 |
| AirPlay 2 · Beta | 原生时钟与接收进程已启动，本机 RTSP OPTIONS 请求成功。手机发现、配对与出声仍需实测 |
| 经典模式 · 时钟端口占用 | 发现已有 UDP 监听，保留原服务并尝试经典模式 |
| 经典模式 · 时钟不可用 / AirPlay 2 未就绪 | 检查本机低端口权限、Avahi、系统 D-Bus 和 TCP 17002 |
| 经典隔空播放 · iPhone 与 Mac | 已选择经典兼容模式 |

两种模式共用 AirPlay 开关、输出分配、音量与静音。启动时只有一个 AirPlay 接收器。原生接收进程运行中退出时面板会显示中断，可重新开启 AirPlay。此版面向单个音频接收端，尚未验证家庭 App、跨房间同步和同协议多设备并发。请仅在可信局域网启用。

## 音箱由谁播放

- **同一只音箱**只有一个写入端。新投送准备期间，原音源可以继续播放。首个完整音频块写入成功后，新会话接管，旧输入被取消。失败的解码和过期的结束通知不能接管音箱。
- **不同音箱**分别仲裁。可以让 DLNA 用 USB 音箱，同时让 AirPlay 使用独立的 3.5 mm 输出。
- **手动点歌优先于自动续播**。DLNA 自然结束时先判断是否已有新投送，真正打开下一首解码器时再次检查。延迟到达的「下一首」不能替刚选中但尚未按播放的曲目启动解码。
- **端到端延迟仍由发送端、接收缓存与音箱共同决定**。已经写进设备的尾音无法撤回。若发送端重新发起一次完整投送，会被视作新请求。

## 如何验证

先调低音箱音量，保持三项开启。用同一首可播放的本地音频排除服务授权和曲库差异。建议记录发送端系统、应用版本、接收模式、操作顺序和异常时刻，反馈时隐藏地址和账号。

| 操作 | 预期 |
| --- | --- |
| 在 iPhone 或 Mac 控制中心选择 HeyPlay，播放、锁屏后恢复 | 能发现、连接、持续出声并响应音量 |
| 连续手动切换十首，暂停后再继续 | 最后选中的歌播放，没有旧歌自行重播 |
| DLNA 启用自动下一首，在上一首快结束时用 AirPlay 接管 | 新音源开始后，旧队列不抢回音箱 |
| 暂停 DLNA，改用妙播，再从旧设备点停止 | 当前妙播继续，其他监听仍可发现 |
| 分别分配 USB 与独立模拟输出，再切歌 | 另一只音箱不受影响 |

[回归测试](../lab/miair/handoff_test.go.txt)覆盖接管、排队、端口冲突和迟到的下一首。[原生音频桥测试](../lab/miair/air2_test.go.txt)检查被拆分的双声道采样、字节序与 RTSP 应答。回环测试不验证 Apple 设备的真实发现和配对。

## 运行条件与权限

原生组件使用 [Shairport Sync](https://github.com/mikebrady/shairport-sync/tree/ae361563cc0b67bd123899e6a12f13eaa5ce00b0) 和 [NQPTP 1.2.9](https://github.com/mikebrady/nqptp/tree/1.2.9)。它们来自 [MiAir Plus 2.2.0](https://github.com/BearHero520/miair-plus/releases/tag/v2.2.0) 的固定运行库。见[源码及校验清单](https://github.com/HeySound/HeyPlay/tree/sources/1.2.0-beta.1/runtime)。AirPlay 2 使用 TCP 17002、PTP UDP 319/320、回环 UDP 9000、动态会话端口和 Avahi。请勿向公网转发。

依据[飞牛应用权限说明](https://developer.fnnas.com/docs/core-concepts/privilege)，本地测试版在生命周期脚本中准备目录和时钟权限。仅对通过摘要与文件属性检查的 NQPTP 二进制设置 `CAP_NET_BIND_SERVICE`。随后降权为 heyplay 用户，接收进程和面板均以包用户运行，沿用 audio 附加组。不会安装系统服务或停止其他接收器。启动脚本声明 `run-as=root`，商店检查会提示 `privilege.root`，此版仅用于社区测试。
