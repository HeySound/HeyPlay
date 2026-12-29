# HeyPlay 图标

飞牛桌面、应用中心、桌面面板和手机页脚共用 [HeyPlay 矢量源图](../packaging/receiver/icons/heyplay.svg)。渐变使用 HeyBuds 静态图标的天蓝、亮蓝、深蓝三色，白色播放键和两侧声波以冰蓝阴影区分层次。与同系列的 HeyBox 飞牛图标一致，256 px 画布四周留 8 px，主图形宽约 195.5 px，约占蓝色底板宽度的 81.5%。桌面标题用 40 px，手机页脚用 28 px。手机顶部保留音箱状态卡。

## 面板图形

[内嵌符号表](../lab/miair/symbols.html)用于协议列表、设备选择、投送指南和控制按钮。图形随程序加载，面板不会请求图标网站或在线字体。名称、状态和可访问标签保留文字，颜色只作辅助识别。

| 入口 | 参考与处理 |
| --- | --- |
| AirPlay | 参考 [Apple 音频图标说明](https://developer.apple.com/design/human-interface-guidelines/airplay/)的三圈声波与三角形，用圆头路径重绘。未打包 [Apple 原始素材](https://developer.apple.com/design/resources/)或系统符号字体 |
| DLNA | 绿色底板配 [Google 音乐投送图形](https://fonts.gstatic.com/s/i/short-term/release/materialsymbolsrounded/music_cast/default/24px.svg)，标识音频投放功能。未采用 [DLNA 认证标志](https://spirespark.com/dlna/marks-and-messaging/) |
| 小米妙播 | 参考 [小米澎湃 OS 开发指南](https://dev.mi.com/xiaomihyperos/documentation/detail?pId=1944)里的[示例图](https://cdn.cnbj1.fds.api.mi-img.com/hyperos-developer-public/website/1727324606150-image.png)重绘开口屏幕与两道弧线，橙色底板 |
| 蓝牙接收 | 参考 [Bluetooth SIG 的图形说明](https://www.bluetooth.com/develop-with-bluetooth/marketing-branding/)，使用 Material Symbols 的蓝牙功能符号。此版本仅提供检测 |
| 其余功能 | 音频输出、网络、自动恢复用 speaker、lan、restart_alt。播放诊断和飞牛麦克风使用 [graphic_eq](https://fonts.gstatic.com/s/i/short-term/release/materialsymbolsrounded/graphic_eq/default/24px.svg) 和 [mic](https://fonts.gstatic.com/s/i/short-term/release/materialsymbolsrounded/mic/default/24px.svg)。电源、帮助、刷新、关闭、选中、进入、音量和错误提示使用同系列符号。smartphone 用于离线配对预览 |

通用符号取自 [Google Material Symbols Rounded](https://developers.google.com/fonts/docs/material_symbols)，使用 24 px 默认字重版 SVG。保留原路径，转换为内嵌 symbol，按面板设置尺寸和颜色。FPK 和离线预览均附带[许可和修改说明](../packaging/receiver/LICENSE.material)。图形仅用于识别功能，未取得相关品牌的兼容性认证。上架前需复核商标、素材使用和协议授权。

## 生成和校验

日常构建使用已生成的 PNG 和矢量源文件。修改图标后在仓库根目录运行以下命令，依赖只安装在构建目录中。

```sh
npm install --prefix build/icon-tools --ignore-scripts --no-save @resvg/resvg-js@2.6.2
export NODE_PATH="$PWD/build/icon-tools/node_modules"
node packaging/receiver/icons/render.cjs
node packaging/receiver/icons/render.cjs --check
```

[打包校验](../packaging/receiver/verify.py)逐字节核对 FPK 内外两套 64 px 和 256 px 图标。主程序和预览直接读取同一份 SVG。
