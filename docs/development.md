# 飞牛开发与本地验证

2026-12-27。独立检查包 `heyplaycheck` 有基础版 0.1.0 和 Intel 自测版 0.2.0。两者使用相同包名，均未附带 Shairport Sync、NQPTP、FFmpeg，也不提供实际播放入口。

## Intel 接收器 0.4.2

2026-12-27，先从飞牛桌面核对 0.4.1 正在等待投送，三协议、自动恢复、原 USB 音箱和有线接口均保留。使用飞牛本地终端做只读检查，完成后退出本次会话。

| 检查 | 升级前的实机结果 |
| --- | --- |
| 平台和播放设备 | x86_64，内核枚举了 Intel PCH 模拟输出、HDMI、PC Speaker 和 USB Audio。所选 USB 播放节点处于关闭状态，与空闲时释放声卡一致 |
| 接收器 | 小米妙播的 TCP 8899 处于监听状态。其余协议从面板核对开关，未进行真实手机投送和试听 |
| 蓝牙硬件 | 未枚举到 HCI 控制器，标准 USB 蓝牙接口和 rfkill 也没有匹配项。当前内核附带 bluetooth 和 btusb 模块，无法仅由此确认具体适配器的驱动和固件是否匹配 |
| 蓝牙服务 | 普通用户执行与 0.4.2 相同的 busctl NameHasOwner 查询，BlueZ 和 BlueALSA 均返回 false。对应常用软件包和系统服务单元未找到，PipeWire 也未安装 |

0.4.2 调试包保留三种接收协议，在原面板增加[只读检测](../lab/miair/bluetooth_probe.go.txt)。面板打开和「重新检测」时查询，常规状态轮询不重复探测。仅管理员可访问。使用固定命令和有限的本地属性，禁用服务自动启动，无法访问时保留不确定状态。未增加系统权限，未引入模拟配对按钮或真实配对操作。

**实机升级结果**　通过飞牛应用中心将原应用原位升级到 0.4.2，应用详情与接收器面板的版本一致。没有手动重开协议。面板显示「等待投送」，经典 AirPlay、DLNA、小米妙播和自动恢复均开启，USB 输出、有线网卡和 30% 软件音量上限保留。

从「蓝牙接收」打开设备检测，应用用户读到系统未识别控制器，BlueZ 和 BlueALSA 未运行，音频接收端尚未确认。首次打开后有一次未能定位到「重新检测」按钮，重新进入后点击「重新检测」成功，结果与系统检查一致，返回主面板后设置保持不变。未修改系统服务，未开启配对，未进行手机发现或音箱出声测试。

[当前 Intel 构建](../lab/README.md#intel-接收器-042)及本地验证通过三协议回环、三轮接收器竞态测试、蓝牙检测模拟用例、管理权限和包结构检查。在 320×500、375×667、390×748 和 1100×596 视口打开设备检测、重新检测和返回，所有开关保持原状态。此处使用本机预览服务，未以蓝牙硬件进行配对或出声测试。

## Intel 接收器 0.4.1

2026-12-27，在原 Intel 飞牛上将未签名 x86 调试包从 0.4.0 升级至 0.4.1。通过飞牛网关在真实接收器上运行以下操作，按面板实际状态记录。

| 操作 | 实机结果 |
| --- | --- |
| 停止服务 | 三项全关，仍保留原 USB 输出和有线接口 |
| 单独点 DLNA | 仅 DLNA 启动 |
| 依次点 AirPlay、小米妙播 | 先两项，再三项，状态显示等待投送 |
| 依次关闭 AirPlay、小米妙播、DLNA | 只在最后一项关闭时停止服务 |
| 开启服务 | 三项同时开启。查看音箱与网卡选择面板，均显示正确的当前设备，取消后未修改 |
| 刷新后从飞牛桌面再次打开 | 版本 0.4.1，三项和自动恢复均开启，原 USB 音箱和有线网卡保留 |

本次只测开关和面板。音乐 App 投放、主板模拟输出、真实出声和 USB 热插拔尚未验证。用户在 0.4.0 的手机操作为开关测试，不能据此判断播放异常。接收状态约每 6 秒更新，接收器将音频写入输出后才显示音源。当前不存原始播放日志，瞬时失败、手机端发现及连接过程可能无法从页面回溯。

[响应式面板与本地预览](interface.md) · [Intel 构建](../lab/README.md#intel-接收器-042) · [音乐应用验收](music-apps.md)

## Intel 接收器 0.4.0

2026-12-27，在原 Intel 飞牛上从 0.3.1 更新未签名的 x86 包。应用中心完成更新并自动启用。进入桌面嵌入窗口后，面板版本为 0.4.0，显示「服务已开启」「等待投送」。小米妙播、经典 AirPlay 和 DLNA 均已开启。原有线网络、USB 音箱和自动恢复保留。打开并关闭投送指南、刷新面板后状态一致。未更改其他应用，未主动试音。未在实体手机的飞牛 App 内验收。

桌面与手机共用[响应式面板](interface.md)。应用标识保留 `heyplay`，桌面标题、应用中心显示名和投送名称统一为 HeyPlay。运行中仅改自动恢复时，独立更新偏好，不重启接收器。改变协议、网卡或输出时重新校验设备。如果新组合完全启动失败且原设备仍匹配，尝试恢复原配置。跨窗口提交校验修订号，避免旧页面覆盖新设置。

[构建命令](../lab/README.md#intel-接收器-042)和[本地模拟步骤](interface.md#本地预览与验证)。已执行 Go 竞态检查、静态检查、三轮接收器测试、协议回环、fnpack 打包和包内容校验。启停、切换输出、异常恢复等变更测试使用本地模拟环境，实机仅验证更新和面板状态。手机播放的验收项见[应用测试](music-apps.md)。

## Intel 接收器 0.3.1

2026-12-27，在同一台 Intel 飞牛上使用未签名 x86 包原位更新 0.3.0。应用中心显示 0.3.1。首次选择物理有线网卡、USB 声卡输出，保留默认勾选的三种协议和自动恢复。面板报告小米妙播、经典 AirPlay、DLNA 全部启动，等待投送。随后在应用中心停用 HeyPlay，确认按钮变为「启用」，重新启用，未在面板操作启动。三种服务、原网卡和 USB 输出均自动恢复。没有重启 NAS 或变更其他应用。

接收配置通过临时文件和原子替换保存到应用私有目录 `receiver.json`。手动停止接收会保存关闭状态。旧版没有已选路由记录，首次升级需重新指定一次。系统启用应用与面板启用接收是两个操作。

[当前版本构建](../lab/README.md#intel-接收器-042) · [端口和恢复条件](protocols.md) · [音乐 App 分项测试](music-apps.md)

开发机与 NAS 不在同一 IPv4 网段，从开发机未发现 HeyPlay 的 RAOP 名称或 DLNA 响应。实际同网手机发现、客户端登录与曲目兼容性、音箱出声、重启 NAS 和热插拔均未验收。三种服务同时初始化成功并不代表系统中其他播放程序已经释放声卡。

## Intel 接收器 0.3.0

独立应用 `heyplay`，使用飞牛统一网关和管理员身份，经 Unix Socket 访问面板。包用户加入 audio 组。开机和应用重启后只启动面板，不持久化接收开关、网卡或输出。妙播设备身份保存在应用私有目录。请勿将该目录、带网络地址的截图或设备日志放入仓库。

[历史构建与回归命令](https://github.com/HeySound/HeyPlay/blob/e894d94/lab/README.md#intel-接收器-030) · [各协议测试步骤](protocols.md) · [打包目录](../packaging/receiver/)

2026-12-27 在 Intel x86_64、fnOS 1.2.1202 上完成手动安装。应用中心显示版本 0.3.0，管理员面板首次打开显示服务关闭。可列出板载模拟、USB 和 HDMI 输出。在物理有线网卡上只打开妙播，选择 USB 数字音箱。面板显示「小米妙播已启动」「等待投送」。由启动代码可知随包 FFmpeg 对 ALSA 的检查通过、妙播控制与发现模块初始化成功。此前的诊断包和其他应用保留。

尚未用真实手机验证发现、投送和音箱出声。0.3.0 在收到音频后才打开播放节点。页面需点击「刷新状态」查看当前音源和声卡写入反馈。软件音量限制不改变设备硬件音量。未实测 USB 重插、板载模拟输出、三协议局域网并发或多设备切换。完成 x86 验收后再打包 ARM64。

## Intel 自测包

```sh
# 上游克隆按 lab/README.md 准备，需包含 v2.2.0 标签
./scripts/build.sh x86 lab "$work/miair"
python3 scripts/verify.py x86 --lab
go test -race -tags=receiverlab ./...
```

构建脚本先在开发机运行 [接收器实验程序](../lab/miair/receiver.go.txt) 的回环模式，再为 Linux amd64 生成静态二进制。FPK 中的服务只传固定参数 `-mode check`。管理员首次打开页面时，服务在本机回环地址临时监听，依次请求 DLNA 设备描述、SOAP GetTransportInfo 和经典 AirPlay RTSP OPTIONS。子进程随后退出，检查结果在服务重启前复用。常规刷新只更新设备和端口。调试包仅供内部联调。

在 Intel x86_64、fnOS 1.2.1202 上实测，手动安装、包用户启动、统一网关和三项控制请求均通过。模拟输出候选和 USB 播放节点具备读写权限。应用进程 PATH 没有找到 ffmpeg、aplay。UDP 319、320、9000 和 TCP 7000 已被占用，未确定所属进程。未更改现有接收器或音量。实测不涵盖音频解码、真实写入、手机发现和 AirPlay 2 同步。

0.3.0 已根据这次结果随包提供 x86 播放组件，无须用户另外安装 FFmpeg。

## 商店的架构选择

同一份代码、同一个应用标识，同批发布建议共用版本号。按飞牛 [Manifest](https://developer.fnnas.com/docs/core-concepts/manifest/) 和 [FAQ](https://developer.fnnas.com/docs/faq/) 分别打包 `platform=x86`（linux/amd64）与 `platform=arm`（linux/arm64）。两种 CPU 各自构建和测试原生程序、动态库和时钟组件，分别签名。避免把两套运行库装进一个 all 包。[上架流程第 4、5 节](https://developer.fnnas.com/docs/quick-started/publish-application/)允许一次上传一个或多个平台。可先提交 x86，ARM 实测通过后在后续版本加入。

## 工具和入口

| 用途 | 版本或入口 |
| --- | --- |
| 打包 | [官方 fnpack](https://developer.fnnas.com/docs/cli/fnpack/) 1.3.4。使用与开发机匹配的版本，本次为 darwin-arm64。 |
| 代码与测试 | Go 标准库，本次开发机为 Go 1.27.5，交叉编译 Linux amd64 和 arm64。Bash、Python 3、curl、shasum。 |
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

在仓库外的受限目录生成签名请求，只将 CSR 提交给开发者中心。下载证书后，在独立签名目录导入对应文件。以下是后续操作示例，本次没有导入或提交。

```sh
fnpack cert import -key ./developer.key -crt ./developer.crt
fnpack cert status
```

发行时在审核过的完整应用暂存目录运行 `fnpack build`。检查签名、证书和校验清单，复测最终包，再按流程上传、提审并单独发布。检查工具的开发构建脚本不承担发布任务。凭据、个人邮箱、私钥、证书和原始设备记录均不得进入仓库。
