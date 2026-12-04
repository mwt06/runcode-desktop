package desktop

// testBuild 是"测试版构建"标记，构建时经 ldflags 注入：
//
//	go build -ldflags "-X github.com/wt68/runcode/internal/desktop.testBuild=1"
//
// （打包走 scripts/build-desktop.sh --test，它会连同品牌 ldflags 一起配好。）
// 测试版总开关：上下文审核；浏览器自动化默认开启（RUNCODE_BROWSER_AUTO=0 可关）。
var testBuild = ""

// IsTestBuild reports whether this binary was built as a 测试版 (ldflags-injected).
func IsTestBuild() bool { return testBuild != "" }
