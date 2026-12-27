# 飞牛开发与本地验证

2026-12-27。独立检查包 `heyplaycheck` 有基础版 0.1.0 和 Intel 自测版 0.2.0。两者使用相同包名，均未附带 Shairport Sync、NQPTP、FFmpeg，也不提供实际播放入口。

[1.1.0 测试版](#heyplay-110-测试版) · [1.0.1 社区版](#heyplay-101) · [接收器构建](../lab/README.md#intel-接收器-110-测试版) · [多路播放调研](multiroom-research.md)

## Intel 接收器 0.4.4

修复了打开弹窗时关闭按钮的多余焦点框。桌面实测点击音频输出和网络接口不再留下蓝框，键盘 Tab 导航保留焦点。Edge 与 WebKit 的[布局及交互回归](interface.md#本地预览与验证)覆盖无设备、部分启动、等待恢复、重复点击、请求失败和蓝牙查询延迟。手机触控使用模拟环境。

## Intel 接收器 0.4.3

更新应用和协议图标。实机核对音箱与网卡选择器，每个列表仅一项勾选，取消后保留原设置。蓝牙检测重试时弹窗位置与尺寸稳定。触摸、断网和连续提交在本地模拟验证。

## Intel 接收器 0.4.2

增加管理员可用的[蓝牙只读检测](../lab/miair/bluetooth_probe.go.txt)。打开检测页或手动重试时才查询，禁止自动启动系统服务，缺少权限时保留未知状态。实机检测与系统只读查询一致，重试不影响三种接收协议。未验证配对和 A2DP 播放。

## Intel 接收器 0.4.1

实测「停止服务」关闭全部协议，单独切换一项不改变其他两项，最后一项关闭后服务停止。「开启服务」同时启用三项。刷新后保留输出、网络与自动恢复设置。验证范围限于面板操作，音乐应用投送另见[验收步骤](music-apps.md)。

## Intel 接收器 0.4.0

桌面和手机共用[响应式面板](interface.md)。只改自动恢复时无需重启接收器。修改协议、网卡或输出时重新校验，若启动失败且原设备仍匹配，尝试恢复原配置。提交时检查修订号，防止旧页面覆盖新设置。实机验证了升级和面板恢复，失败回退使用模拟测试。

## Intel 接收器 0.3.1

实测停用再启用应用后，三种服务、网卡与输出均自动恢复。接收配置通过临时文件和原子替换保存在应用私有目录。手动停止后保持关闭。旧版无路由记录，首次升级需要选择设备。上述测试未覆盖整机重启、热插拔或同网手机投送。

## Intel 接收器 0.3.0

接收器使用飞牛统一网关、管理员权限及 Unix Socket。应用用户加入 audio 组。妙播设备身份仅保存在应用私有目录。安装与接收模块初始化通过，收到音频后才打开播放设备。未验证手机发现和实际出声。

## Intel 自测包

```sh
# 上游克隆按 lab/README.md 准备，需包含 v2.2.0 标签
./scripts/build.sh x86 lab "$work/miair"
python3 scripts/verify.py x86 --lab
go test -race -tags=receiverlab ./...
```

构建脚本先在开发机运行 [接收器实验程序](../lab/miair/receiver.go.txt) 的回环模式，再为 Linux amd64 生成静态二进制。FPK 中的服务只传固定参数 `-mode check`。管理员首次打开页面时，服务在本机回环地址临时监听，依次请求 DLNA 设备描述、SOAP GetTransportInfo 和经典 AirPlay RTSP OPTIONS。子进程随后退出，检查结果在服务重启前复用。常规刷新只更新设备和端口。调试包仅供内部联调。

x86_64 实测手动安装、应用启动、统一网关和三项控制请求均通过，播放节点具有读写权限。该测试不涵盖音频解码、实际写入、手机发现和 AirPlay 2 同步。

0.3.0 已根据这次结果随包提供 x86 播放组件，无须用户另外安装 FFmpeg。

## 商店的架构选择

同一份代码、同一个应用标识，同批发布建议共用版本号。按飞牛 [Manifest](https://developer.fnnas.com/docs/core-concepts/manifest/) 和 [FAQ](https://developer.fnnas.com/docs/faq/) 分别打包 `platform=x86`（linux/amd64）与 `platform=arm`（linux/arm64）。两种 CPU 各自构建和测试原生程序、动态库和时钟组件，分别签名。避免把两套运行库装进一个 all 包。[上架流程第 4、5 节](https://developer.fnnas.com/docs/quick-started/publish-application/)允许一次上传一个或多个平台。可先提交 x86，ARM 实测通过后在后续版本加入。

## 工具和入口

| 用途 | 版本或入口 |
| --- | --- |
| 打包 | [官方 fnpack](https://developer.fnnas.com/docs/cli/fnpack/) 1.3.4。按开发机架构选择版本。 |
| 代码与测试 | Go 标准库，验证版本为 Go 1.27.5，交叉编译 Linux amd64 和 arm64。Bash、Python 3、curl、shasum。 |
| 规范与检查 | [FNOSP/fnos-developer-skill](https://github.com/FNOSP/fnos-developer-skill/tree/ef941f19266db51ea8f8f3654e1c4ffc5d2a7286) 1.2.0。另核对了[官方更新日志](https://developer.fnnas.com/docs/update-log/)、[文档索引](https://developer.fnnas.com/llms.txt)和[权限规范](https://developer.fnnas.com/docs/core-concepts/privilege/)。 |
| 目标设备 | fnOS 测试机、系统的 sh、flock、可访问的 /proc 与统一网关。设备上的 [appcenter-cli](https://developer.fnnas.com/docs/cli/appcentercli/) 可辅助测试，不需要在开发机安装。 |
| 上架 | [申请账号](https://developer.fnnas.com/console/register) · [签名](https://developer.fnnas.com/docs/quick-started/app-signing/) · [发布流程](https://developer.fnnas.com/docs/quick-started/publish-application/) |

## 基础版 0.1.0 代码和权限

```text
probe/                     内核状态解析、管理页面、Unix Socket 和单元测试
packaging/
  manifest                 独立诊断包标识
  config/privilege         包用户及 audio 附加组
  config/resource          空对象，不申请共享目录或开放 API
  app/ui/config            桌面入口和本地网关映射
  cmd/main                 启停、进程匹配与健康检查
scripts/
  smoke.sh                 在开发机启动临时 Unix Socket 测试
  build.sh                 每次新建 fnpack 工程，只复制清单中的文件
  verify.py                检查两个 FPK 的主清单、资源、执行位及 ELF 架构
```

构建时使用 `fnpack create` 的基础图标、空向导和无操作的安装、配置、升级及卸载钩子。以后发布接收器时需准备正式图标、版本和真实页面截图。

- 只在包用户下运行。诊断目的在于验证加入 `audio` 后是否确有播放节点读写权限。该组在部分机器上还可访问录音设备，检查代码只对播放节点做权限查询，不打开设备或录制。实际属组与授权行为以测试机为准。
- 页面使用[统一网关](https://developer.fnnas.com/docs/core-concepts/gateway-registration/)的 `/app/heyplaycheck`，检查网关转发的用户 ID 和管理员标记。只在应用目标目录创建属主可访问的 `check.sock`，不监听 TCP/UDP。0.2.0 在测试机已成功连接。若本地健康检查正常而页面返回 502，先核对网关身份和支持的权限方式。
- 读取 /proc/asound/pcm，仅展示播放端点类型、数字地址和权限判断。数字地址只用于这次排查。读取 /proc/net 的 TCP 与 UDP 表及低端口策略。结果按常用端口汇总，不显示本机 IP、设备名、进程或硬件序列号。缺少数据时标明未知。
- 端口已有绑定不一定影响应用。音频设备有读写权限也不能证明没有被占用、能正常解码或能听到声音。检查包不会调整音量、安装驱动、终止其他服务或更改网络策略。

## 复现基础版构建

在仓库根目录执行。构建脚本会查找本地安装的技能校验器，其他位置可通过 `FNOS_VALIDATOR` 指定。脚本固定使用 `--nosign`，无须登录开发者中心。

```sh
fnpack --help
fnpack build --help
go test -count=1 ./...
go vet ./...
./scripts/smoke.sh
./scripts/build.sh x86
./scripts/build.sh arm
python3 scripts/verify.py
```

| 2026-12-27 的本地测试 | 结果及边界 |
| --- | --- |
| 5 组 Go 测试、go vet、Shell 语法检查 | 通过。覆盖模拟输出和 USB 的测试样例、忽略纯采集设备、节点缺失、读写拒绝、端口冲突、信息不全、普通账号拒绝。 |
| 开发机 Unix Socket 冒烟测试 | 通过。包括停机状态、占用文件保护、启动、重复启动拒绝、匿名 403、模拟管理员访问、停止与套接字清理。 |
| 技能静态校验 | 两架构均只有一项低级别提示，要求核实 audio 组必要性。无高风险提示不等于通过上架审核。 |
| fnpack 1.3.4 和包内容检查 | x86_64 与 ARM64 均打包成功。核对了包内文件白名单、ELF 架构、脚本执行位、入口和权限。输出目录为 dist，安装包和本机生成文件不提交。 |
| 0.1.0 基础版实机 | 未安装此版本。后续 0.2.0 与接收器结果单独列在上文。 |

## 测试机安装与回退

1. 在专用测试机记录系统版本和架构。按[官方说明](https://developer.fnnas.com/docs/quick-started/test-application/)使用应用中心手动安装。x86_64 对应 `dist/heyplaycheck-0.1.0-x86-debug.fpk`，aarch64 对应 `dist/heyplaycheck-0.1.0-arm-debug.fpk`。未签名包可能有安全提示，不用于公开分发。
2. 如需命令行复测，在测试机上用下列命令。ARM64 需替换文件名。按实际安装状态决定是否启动。CLI 与手动安装的提示可能不同。

```sh
appcenter-cli install-fpk heyplaycheck-0.1.0-x86-debug.fpk
appcenter-cli list
appcenter-cli start heyplaycheck
```

3. 管理员从飞牛桌面打开页面，插拔 USB 后手动重新检查。分别验证普通用户拒绝、无授权、无声卡、已有协议服务、重复启停及重启恢复。不因显示占用就关闭现有服务。
4. 用更高版本的同包名测试升级，核对入口、权限、无重复进程。测试失败时停止并通过应用中心卸载检查包。检查包没有共享数据和需要迁移的设置。保留此前验证过的构建供回退，遵循系统的版本限制。

## 正式签名准备

开发者中心要求名称、邮箱、邮件验证码、申请说明和协议确认。申请通过后经邮件激活。每位开发者同一时间最多一张有效证书，签发前核实账号与现有证书归属，不注销其他有效证书。

在仓库外的受限目录生成签名请求，只将 CSR 提交给开发者中心。下载证书后，在独立签名目录导入对应文件。示例命令如下。

```sh
fnpack cert import -key ./developer.key -crt ./developer.crt
fnpack cert status
```

发行时在审核过的完整应用暂存目录运行 `fnpack build`。检查签名、证书和校验清单，复测最终包，再按流程上传、提审并单独发布。检查工具的开发构建脚本不承担发布任务。凭据、个人邮箱、私钥、证书和原始设备记录均不得进入仓库。

## HeyPlay 1.0.0

[1.0.0 源码快照](https://github.com/HeySound/HeyPlay/tree/v1.0.0)保留用于复现历史版本。当前发行包见[下载页](https://github.com/HeySound/HeyPlay/releases/tag/v1.0.1)。

- 修复 DLNA 监听绑定失败后回环代理残留，限制慢请求，核对解码器退出结果，异常退出不再触发正常切歌。限制媒体协议并拒绝从 NAS 本机地址取流，包括本机的局域网地址。此限制也适用于本机媒体库 URL。
- 损坏或超限的配置停止恢复。首次主动点开启后选完设备自动执行原动作，取消选择不会启动。DLNA 标识、面板和 manifest 使用同一版本。
- Go 静态检查和竞态检测、接收器三轮竞态检查、合成音频与三协议回环通过。Edge 和 WebKit 模拟触控各检查六组布局和 11 次设置提交，覆盖取消、首次只开 DLNA、总开关和不重载控制。未按发送 App 分别验证真实曲目。
- `scripts/package-source.py` 从固定上游提交和补丁生成带 vendor 的源码及许可。解压源码重建的接收器与 FPK 内程序 SHA-256 一致。运行时按同版归档核对了 110 个文件，未在 Debian 重新编译全部依赖。安装工程由 `scripts/local-project.py` 从 `HEYPLAY_PROJECT_OUT` 导出的干净目录生成，校验 131 个工程文件，macOS 使用官方 fnpack 1.3.4 的本地调试打包通过。

## HeyPlay 1.0.1

从评论中先处理自测有声但投送无声、USB 和模拟口选错、启动时声卡未就绪，再考虑分区和同步。广播网卡与音箱端点在「播放诊断」中可同时核对。协议开关和现有配置格式保持不变。

- 观察每个协议经音量处理后交给共同输出的 PCM。显示当前或上次协议、最近一秒是否存在非零样本及写入错误。未保留音频内容、曲目或媒体 URL。未收到音频既可能是连接问题也可能是解码问题。
- 在已选端点空闲时由管理员主动检查。复用播放设备打开路径，写 150 ms 的 44.1 kHz 双声道全零样本，等待 FFmpeg 退出。新投送优先，手动检查不参与会话切换或修改设置。检查成功只能证明写入链路工作。
- 修复启动时 FFmpeg 执行失败后 ALSA 检测结果一直失败的问题，后续恢复可重新探测。未改系统混音器或驱动。
- 本地执行 Go 静态检查和竞态检测、三协议回环、打包与 110 项运行库校验。已测跨协议静音状态隔离、空闲检查和首帧抢占、权限与过期页面校验、声卡消失。多设备调研及排期见[研究记录](multiroom-research.md)。
- 在 x86_64 飞牛上原位升级后，协议和设备设置保留。USB 静音写入首次失败，未改设置连续复测三次均通过，包括闲置后复测。
- 首次失败原因未确定。本地隔离进程验证表明，非零退出和三秒超时都会显示同一失败提示，均能释放资源。后续可细分检查失败的阶段。此轮实机验证范围不包括手机投送、实体音箱出声和其他音频输出。
- 1.0.1 首发为 x86_64，后补充 ARM64 实验工程。用[1.0.1 构建资料](https://github.com/HeySound/HeyPlay/tree/sources/1.0.1)重建两种架构的接收器，核对二进制摘要、运行库和 fnpack 打包结果。ARM64 未做飞牛实机验证。

## HeyPlay 1.1.0 测试版

2026-12-27。为经典 AirPlay、DLNA 和实验性小米妙播各保留一个接收端，按声卡播放端点分配独立音频通道。同一端点只打开一次。DLNA 的曲目结束判断绑定到它自己的输出。

- 1.0.1 配置无须转换，未指定的协议继续跟随默认输出。管理员可以在服务停止时编辑，不会因此启用服务。设置一次提交并保存，修改运行中的分配会重建接收服务。
- 启动时按原网卡和启用协议的输出校验。若 USB 尚未就绪，等待约一分钟后只恢复已确认的线路。开卡前再次校验。能够从系统读取 USB 物理端口时，在应用私有配置中记录端口用于区分同型号设备。不读取序列号。设备换口或原标识变化时需要重新选择。
- 手动同时检查先确认所有目标空闲，再并发打开、写入 150 毫秒静音并等待退出，每轮最多五秒。每六毫秒查看播放节点状态，连续两轮均为 RUNNING 或 DRAINING 时报告观测到并行。无权限或未采到重叠时只报告写入结果，不持久化状态。
- 本地 Go 静态检查、竞态回归、三协议回环通过。三路虚拟音箱并发、同一端点接管、单路故障隔离、设置恢复、并发静音与投送抢占均有测试。Edge 和 WebKit 各测六组布局、十一项既有操作、五种诊断场景、八次分配与诊断提交。测试设备见[操作说明](interface.md#按协议分配音箱)。
- Intel 未签名测试包通过 fnpack、包内容检查和 110 项运行库校验。源码归档重建的接收器 SHA-256 为 facf348e35ed82e36405eae0da78d6602c56d814f4917da3948aa907bffbb134，与包中程序一致。未发行测试包。

### Intel 飞牛双路实测

从 1.0.1 原位升级到 1.1.0 测试版，协议、自动恢复、音频输出和网络设置均保留。将 DLNA 分配到模拟口，AirPlay 与小米妙播分配到 USB。停用再启用应用后，分配自动恢复。

重启应用前后各运行一次「同时检查全部」。每次两路均成功写入 150 毫秒全零音频，观测到两路 PCM 同时播放或排空缓冲。双 USB 组合仅经过模拟测试。静音检查不验证音箱实际出声。
