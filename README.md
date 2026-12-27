# 文献检索 Agent

基于 Go 和 Wails 的 Windows x64 文献检索桌面应用与独立的 MCP 服务。可从研究问题生成检索计划，查找论文、收藏到本机、查看双向引文网络，并对照最多 6 篇论文的摘要和引文依据。

[下载已发布的 Windows 版本](https://github.com/weixiao-czy/data_base_agent/releases/latest) · [桌面使用与 MCP 配置](docs/native.md)

## 从源码构建

在 Windows x64 上安装 [Go](https://go.dev/dl/) 1.26 或更新版本（已验证 1.27.0）。首次构建会下载 `go.mod` 所列的依赖。桌面界面使用系统 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)，HTML、CSS、JavaScript、提示词与地图模板均编入 Go 程序。无需安装 Python、Node.js 或 Wails CLI。

[下载主分支源码](https://github.com/weixiao-czy/data_base_agent/archive/refs/heads/master.zip) 并解压。在包含 `go.mod` 的目录打开终端，运行一条命令。

```powershell
go run ./tools/build
```

| 文件 | 用途 |
| --- | --- |
| `output/LiteratureAgent-windows-x64/LiteratureSearchAgent.exe` | 双击启动桌面客户端 |
| `output/LiteratureAgent-windows-x64/literature-mcp.exe` | 由外部 Agent 通过 stdio 启动 |

直接编译两个程序只需要 Go。打包 ZIP 另需 PowerShell 7。

不配置模型也可使用规则规划、本地文献库及公共源检索。程序不从仓库目录读取 `.env`。桌面密钥保存在用户配置中，MCP 另行配置。请勿将个人配置和文献数据提交到 Git。

## 验证与打包

```powershell
go test ./...
go vet ./...
node --test tests/desktop.test.mjs
./tools/release.ps1
```

前端测试单独使用 Node.js 22.12 或更新版本，无需安装 npm 依赖。PowerShell 7 发布脚本验证 MCP 工具发现，并生成 `output/LiteratureAgent-windows-x64.zip`，包含两个程序、使用说明、MCP 示例、工具定义、许可证和校验清单。

## 代码结构

- `cmd/desktop` 包含 Wails 窗口、界面源码、本地存储和桌面接口。
- `cmd/literature-mcp` 提供六个 MCP 工具，默认不读取桌面历史与凭据。
- `internal` 包含研究计划、检索、地图、引文和摘要解读的共享实现及嵌入资源。
- `tools` 包含 Windows 图标与清单生成、编译和打包工具。

[MIT 许可证](LICENSE)
