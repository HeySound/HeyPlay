# HeyPlay 桌面与手机面板

第一次使用时，在飞牛桌面或手机 App 以管理员身份打开 **HeyPlay**。选好「音频输出」和与手机在同一局域网的「网络接口」，再点「开启服务」。接的是 USB 音箱就选对应的 USB 设备。主板 3.5 mm 接口通常属于模拟输出。

看到「等待投送」后，用手机的投送列表选择 **HeyPlay**。在面板点「投送指南」可以查看各协议的入口。显示「正在接收音频」表示接收端已有音源，仍需在现场确认音箱出声。

## 日常操作

| 操作 | 结果 |
| --- | --- |
| 点开关或整行 | 编辑协议或自动恢复，运行中可点「取消」还原 |
| 只更改「自动恢复」后应用 | 单独保存这一项，保持当前会话，也保留暂时启动失败的协议偏好 |
| 更换协议、网卡或音箱后应用 | 短暂中断接收。新服务完全无法启动时尝试恢复原设置。部分协议失败时列出原因，其余服务继续 |
| 点「停止服务」 | 停止接收，并记住关闭状态。之后需手动开启 |
| 另一个窗口保存了设置 | 未编辑的页面自动同步，正在编辑的页面会提示刷新，旧表单不能覆盖新设置 |

面板下方显示 30% 软件音量上限。它不改变音箱自身的硬件音量。手机投送测试见[网易云音乐和 QQ 音乐](music-apps.md)。

## 手机入口

[应用入口配置](../packaging/receiver/app/ui/config)沿用桌面端的飞牛网关和管理员校验，无须在 NAS 另开管理端口。按照[飞牛 WebUI 容器规范](https://developer.fnnas.com/docs/core-concepts/app-entry/)，飞牛 App 1.36.0 及以上支持 `feature.app`。保留原生返回按钮，允许横竖屏和「请求桌面模式」。旧版本忽略这些配置，默认容器内仍按实际宽度排版。

[同一份模板](../lab/miair/panel.html)在宽度不超过 720 CSS 像素时切成单列。使用系统选择器切换音箱与网卡，适配安全区域、深色外观和减少动态效果偏好。后台页面停止轮询，回到前台再更新。无需字体下载、外部脚本或网络图片。

## 设计来源与取舍

参考 [Apple 的 WWDC26 设计更新](https://developer.apple.com/videos/play/wwdc2026/102/)和[材质指引](https://developer.apple.com/design/human-interface-guidelines/materials)。顶栏和操作按钮使用半透明材质，设置区域以实体底色承载文字和开关。音箱和波形是内嵌 SVG。音箱亮起表示已开启，文字仍单独显示接收状态。

| GitHub 项目 | 采用情况 |
| --- | --- |
| [seunghan91/ios27-design-system](https://github.com/seunghan91/ios27-design-system/tree/a112a1b76f57435ad223d926a948d88e12f4a8e7) | 改编开关、材质与配色 CSS，保留 [MIT 许可](../packaging/receiver/LICENSE.ios27)。不引入前端框架或额外构建工具 |
| [Glass-HQ/liquid-glass](https://github.com/Glass-HQ/liquid-glass) | 能模拟下方内容的折射。面板以文字和状态为主，没有引入实时折射 |
| [hwyuanzi/LiquidGlass-UI](https://github.com/hwyuanzi/LiquidGlass-UI) | 提供 Web Components。现有原生表单已能处理选择和提交，保留标准 HTML 控件 |
| [codedgar/Puppertino](https://github.com/codedgar/Puppertino) | Apple 风格 CSS 组件库。该面板仅需几种控件，未引入整套样式 |

## 本地预览与验证

在仓库根目录运行 `go run scripts/preview-panel.go`，打开 [本机模拟面板](http://127.0.0.1:18763/app/heyplay?state=running)。仅绑定本机回环地址。多个页面共用模拟状态，访问带 `state` 参数的地址会重设状态。可用值是 `idle`、`pending`、`running`、`playing`、`partial` 和 `no-output`。模拟器不会扫描设备、启动接收器或播放音频。

2026-12-27 用 Edge 检查 320×568、375×740、390×844、844×390、800×600 和 960×680 等视口。用模拟数据测试长设备名、应用与取消、服务启停、指南关闭、单项失败及空设备列表。用[接收器测试](../lab/miair/receiver_test.go.txt)独立检查管理员权限、旧页面冲突、异常回退和保存后重载。

**仍需在手机实测** 飞牛 App 内的返回和菜单、深浅色切换、横竖屏、安全区域和系统选择器，以及切到音乐应用再返回时的状态更新。浏览器调整视口只能检验网页布局和操作。
