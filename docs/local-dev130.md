# HeyPlay 1.3.0-dev · 本地验证

以下仅记录飞牛 1.3.0-1 的开发工程。[正式版操作说明](local-build.md)适用于 1.3.0-3。Intel 或 AMD 选 x86_64，64 位 ARM 选 arm64。解压后在工程目录使用 Python 3。

~~~sh
python3 build.py --check
python3 build.py --debug
~~~

第二步需要官方 fnpack，生成仅供本地测试的未签名包。应用仍由 root 启动脚本准备时钟权限，接收器以应用用户运行。请使用可信局域网。升级会短暂中断接收，请先备份设置。

先选本地音箱和网卡，开启 AirPlay，确认显示 AirPlay 2。打开「小爱音箱组合」搜索并选择同网的妙播设备。首次测试先调低音箱音量。应用组合后，在苹果端勾选 HeyPlay，也可同时选中 HomePod。跨品牌同步效果待实体设备核验。清空并移除组合可恢复本地播放。

Go 接收器适用 GPL-3.0，独立的 HeyPlay Group 适用 AGPL-3.0-only。组件对应源码、依赖与许可见 heyplay/app/runtime/licenses/HeyPlay-Group-source.tar.gz 和 Group-AGPL.txt。
