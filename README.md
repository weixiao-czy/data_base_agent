<div align="center">

# 📚 文献检索 Agent

**把一句「我想研究……」，变成一张能顺着读下去的文献地图。**

[下载 Windows 桌面版](https://github.com/weixiao-czy/data_base_agent/releases/latest/download/LiteratureAgent-windows-x64.zip)　·　[新版亮点](https://github.com/weixiao-czy/data_base_agent/releases/tag/v2.1.0)　·　[接入你的 Agent](docs/native.md#外部-agent-接入)　·　[从源码构建](#从源码构建)

Windows x64　／　中文界面　／　无需密钥即可开始　／　MIT 开源

</div>

![浅色工作台，在对话框里写下关于 Transformer 与机器翻译的研究问题](docs/images/workspace.png)

下周要做组会分享。你搜了一个 `Transformer`，打开十几个标签页，读到第五篇，突然发现自己连第一篇为什么要收藏都忘了。

**如果能重来，你最想先弄清哪一个问题？**

> 「我想研究 Transformer 为什么能取代循环神经网络做机器翻译，第一篇该读什么？」

打开 **文献检索 Agent**，把这句话原样放进去。关键词可以慢慢找，先把你好奇的事说清楚。

## 🧭 从这个问题出发，试着走一遍

### 先挑一条值得追的线索

你关心的是翻译得更准，还是训练得更快？这两个问题会把你带到不同的论文里。

选 **对话澄清**，逐步缩小范围。遇到拿不准的地方，直接跳过。最后拿到一张 **需求翻译卡**，上面列着研究问题、关键词、建议检索式和还没想清楚的地方。你可以改完再搜。

已经有了关键词？切到 **直接检索**，试试 `Transformer neural machine translation`。想先看看这个领域有哪些方向？选 **文献地图**，从综述、方法、数据集和评测等分支展开。地图可以导出成独立 HTML，留到组会上边讲边点。

### 找到一篇好论文，顺着它再走两步

打开 **引文网络**，输入 [Attention Is All You Need](https://arxiv.org/abs/1706.03762) 的编号 `1706.03762`。向右看，它借鉴了哪些前人的工作？向左看，后来又有谁引用了它？

![深色引文网络，以 Attention Is All You Need 为中心，左侧是引用它的工作，右侧是它的参考文献](docs/images/citations.png)

*桌面实机截图。每侧最多展示 10 篇，结果随公开索引的收录和限流情况变化。*

图里有个有趣的岔路。明明从机器翻译出发，左边却冒出了一篇 **Swin Transformer**。点击节点，选 **以此为中心**，就可以顺着这条线索去看看计算机视觉里的工作。怕跑题？先点 **收藏**，下次再读。

### 把几篇论文放在一起，问同一个问题

选 2–6 篇论文，点 **加入对比 → 论文解读**。可以从实验条件问起。

> 哪几篇报告了训练时间？它们用的是同一套数据、同一种硬件吗？哪些数字可以直接比？

**本地查看摘要** 可以并排读原文。配置模型后，**AI 解读** 会把研究目的、方法、数据、发现和局限整理成证据矩阵。展开原句，就能回到各篇摘要里核对。

有时最有用的发现，恰恰是「摘要里没写」。把缺的那项记进 **个人文献库**，下次打开全文就知道该找什么了。引句匹配只验证原句存在，推论还要自己判断。

## 🚀 第一次用，先不用配任何东西

1. [下载 Windows x64 压缩包](https://github.com/weixiao-czy/data_base_agent/releases/latest/download/LiteratureAgent-windows-x64.zip)，解压到可写目录，双击 `LiteratureSearchAgent.exe`。若系统缺少 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)，按提示安装即可。
2. 在首页点一个示例问题，或者直接贴入自己的选题。右上角可以切换深浅外观。
3. 试试 `Ctrl K` 找回上次的对话，`Ctrl N` 开个新题。想备份笔记，点 **设置 → 打开文件夹**。

### 为什么没填 API Key 也能用？

| 你想做的事 | 需要什么 |
| --- | --- |
| 澄清方向、生成基础翻译卡、管理收藏和笔记、对照已有摘要 | 本机即可，使用本地规则 |
| 查论文、生成文献地图、追踪引文 | 连接公开数据库，无需模型密钥 |
| 让模型参与澄清和规划、生成 AI 证据矩阵 | 自备模型密钥，可能产生费用 |

发布包不附带 API Key。设置里的默认服务地址和模型名只是预填项。桌面端会沿用本机 `%USERPROFILE%\.databaseagent\config.json` 中的设置，密钥以明文保存，请勿分享这个文件。公开检索会发送检索词或论文标识，AI 解读会发送相关论文标题、摘要和问题。

## 🔌 也想让自己的 Agent 帮忙查文献？

同一个压缩包里还有一个 `literature-mcp.exe`。在桌面侧栏点 **外部 Agent → 复制配置**，合并到支持 stdio 的 MCP 客户端里，就可以试着交给它这样一个任务。

> 帮我找 5 篇关于神经机器翻译的论文。先给我看检索式，等我确认后再查。把有摘要的论文放在一起，列出每篇用了哪些评测数据。

六个工具涵盖澄清、规划、检索、地图、引文和摘要对比。MCP 服务独立运行，不读取桌面密钥、个人文献库和对话。[查看工具参数与 Codex 配置示例](docs/native.md#外部-agent-接入)

## 从源码构建

Windows x64 安装 [Go 1.26 或更高版本](https://go.dev/dl/)，[下载源码](https://github.com/weixiao-czy/data_base_agent/archive/refs/heads/master.zip) 并解压。在 `go.mod` 所在目录运行一条命令。

```powershell
go run ./tools/build
```

在 `output/LiteratureAgent-windows-x64/` 里就能找到桌面和 MCP 两个 EXE。首次编译会下载 Go 依赖，无需 Python、Node.js 或 Wails CLI。

<details>
<summary>开发、测试与打包</summary>

- `cmd/desktop` 包含 Wails 窗口、前端和本地存储。
- `cmd/literature-mcp` 提供独立的 stdio MCP 服务。
- `internal` 包含检索规划、论文检索、文献地图、引文网络和摘要解读。
- `tools` 负责 Windows 资源、编译和打包。

```powershell
go mod verify
go test -mod=readonly ./...
go vet -mod=readonly ./...
node --test tests/desktop.test.mjs
./tools/release.ps1
```

前端测试使用 Node.js 22.12+，无需安装 npm 依赖。PowerShell 7 打包脚本会检查 MCP 工具发现，生成含工具定义、配置示例、使用说明和校验清单的 ZIP。

</details>

## 🤝 一起把找论文这件事做得更顺手

如果有一个选题让它搜偏了，欢迎带着**脱敏后的问题和你期待找到的论文**来 [提个 Issue](https://github.com/weixiao-czy/data_base_agent/issues)。这样的例子对改进检索特别有用。

感谢 [weixiao-czy](https://github.com/weixiao-czy)、[SunSean-1145](https://github.com/SunSean-1145) 和 [CNOFNee](https://github.com/CNOFNee) 一起做出这个项目。欢迎 PR，也欢迎把它分享给下一位正在准备组会的同学。

[MIT License](LICENSE) · [桌面与 MCP 使用手册](docs/native.md) · [版本记录](https://github.com/weixiao-czy/data_base_agent/releases)
