package main

// Arbor（原 Reader）是独立的原生桌面应用，仓库归属 Annouimo/Arbor。
// 下一轮实现统一应用名称、窗口与界面文案、Go 模块及内部导入路径、
// MyGo 应用标识、安装包、构建脚本和说明中的当前名称；历史记录保留原称。
// 应用图标已选定 B「生长」方案，矢量源文件为 resources/arbor-icon.svg。
// 由此生成构建所需 PNG/平台图标资源，统一窗口与界面品牌标识；
// 可按平台规范调整留白和栅格尺寸，保留树形与配色，不重新设计。
// 使用 Go、MyGo 1.0 原生 UI 与系统 Git，不引入 WebView 或 JavaScript 运行时。
// 从已做过部分验证的 v1.0.0-beta.11 起步，采用 1.0 保留模式与细粒度响应式更新；
// 框架、CLI、文档和 Skills 版本对应，不移植旧版即时模式应用架构。
// 应用启动时尽量少做工作；没有实际阅读请求时，不主动访问网络。
// 旧版 Web 实现不进入新应用的运行时。
import (
	reader "github.com/annouimo-web/reader/ui"
	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	_ "github.com/egoist/mygo/plugins/automation"
	"github.com/egoist/mygo/ui"
	"log"
	"os"
)

func main() {
	mygo.App.SetLanguages("zh-Hans")
	mygo.App.WhenReady(func() {
		a := reader.New()
		w := mygo.NewWindow(mygo.WindowOptions{Title: "Reader", MinWidth: 780, MinHeight: 460, Width: 1360, Height: 820, Content: ui.View(a.View)})
		w.OnClose(func(_ *mygo.CloseEvent) { a.Close() })
		mygo.App.OnWillQuit(func(_ *mygo.QuitEvent) { a.Close() })
	})
	if err := mygo.App.Run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
