<div align="center">

# 📚 文献检索 Agent

**把一句「我想研究……」，变成一张能顺着读下去的文献地图。**

[下载 Windows 桌面版](https://github.com/weixiao-czy/LiteratureAgent/releases/latest/download/LiteratureSearchAgent.exe)　·　[新版亮点](https://github.com/weixiao-czy/LiteratureAgent/releases/tag/v2.4.1)　·　[接入你的 Agent](docs/native.md#外部-agent-接入)　·　[从源码构建](#从源码构建)

Windows x64　／　中文界面　／　无需密钥即可开始　／　MIT 开源

</div>

![浅色工作台，在对话框里写下关于 Transformer 与机器翻译的研究问题](docs/images/workspace.png)

下周要做组会分享。你搜了一个 `Transformer`，打开十几个标签页，读到第五篇，突然发现自己连第一篇为什么要收藏都忘了。

**如果能重来，你最想先弄清哪一个问题？**

> 「我想研究 Transformer 为什么能取代循环神经网络做机器翻译，第一篇该读什么？」

打开 **文献检索 Agent**，把这句话原样放进去。关键词可以慢慢找，先把你好奇的事说清楚。

## 💡 这个想法，有人做过吗？

> 能否在检索增强生成（RAG）中加入引用核验，减少医学问答中的幻觉？

打开 **Idea 查重**，点一下「试用示例」。你可以把完整的想法写在第一栏，只把愿意公开检索的关键词放进第二栏。

应用会同时查 **Crossref、arXiv、OpenAlex 和 Europe PMC**。点开「检索范围」，能看到各库返回了多少候选、哪些请求没成功。找到相似论文后，先读它的原句。关键词都对得上，作者真的做了同一个实验吗？

![Idea 查重，核对检索范围、论文题名、重合术语和原文依据](docs/images/idea.png)

试着反过来问一句，**如果我的想法已经有人做过，他们会用什么词来描述它？** 点「寻找反例」，改一改建议的检索词，再搜一轮。来回切换两轮结果，看看换个叫法之后，有没有哪篇论文让你想重新写一遍选题。

想再深入一点？选 1–5 篇有摘要的论文，确认后让 **AI 创新性分析** 对照已有工作，提出可能的差异和验证方案。初筛按原词匹配，AI 依据摘要解读。两者都可能漏掉相关研究，不能凭结果断言首创。

### 如果评审只问一个问题，你最怕他问什么？

「加了一个新模块，效果更好。那如果把增加的计算预算也给原来的方法，差距还在吗？」

在 **AI 创新性分析** 里勾选 **深度评审**。它会再读一遍你选中的引句，尝试挑出最有力的反对意见。你能看到值得验证的最小改动、还要回原文核实的问题、预实验、对照与消融建议，以及下一轮可以搜索的词。展开「核对依据」，就能对照每条建议的出处。

深度评审默认关闭。开启后通常由两次模型调用增加到三次。模拟评审给你的是待检验的建议，检索词由你决定是否使用。

## 🧭 从这个问题出发，试着走一遍

### 先挑一条值得追的线索

你关心的是翻译得更准，还是训练得更快？这两个问题会把你带到不同的论文里。

选 **对话澄清**，逐步缩小范围。遇到拿不准的地方，直接跳过。最后拿到一张 **需求翻译卡**，上面列着研究问题、关键词、建议检索式和还没想清楚的地方。你可以改完再搜。

**开始检索前，先看一眼实际会发出去的词。** 比如你想比较单头与多头注意力，可以选 `multi-head attention single-head`。想找理论分析，切到 `multi-head attention expressivity`。也可以直接改写输入框。模型未配置或生成计划失败时，翻译卡会标明本地规则和原因。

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

同一篇论文，带着不同任务来读。

| 你想弄清什么 | 选择视角 | 重点看什么 |
|---|---|---|
| 第一次接触，能举个例子吗？ | 入门解读 | 通俗解释和一个检验理解的小问题 |
| 准备复现，先改哪个参数？ | 研究生精读 | 设计选择、要核对的设置和单因素实验 |
| 组会上可能被问到什么？ | 审稿人视角 | 替代解释、混杂因素和建议补做的实验 |

导读里的例子和实验设想标为推论。论文本身的发现和局限仍可以在下方逐格查看。

有时最有用的发现，恰恰是「摘要里没写」。把缺的那项记进 **个人文献库**，下次打开全文就知道该找什么了。引句匹配只验证原句存在，推论还要自己判断。

### 把那句「摘要里没写」，追到原文里

打开 **PDF 阅读**，试着问 [Self-RAG](https://arxiv.org/abs/2310.11511) 一句。

> 作者给大多数任务设置的 retrieval threshold 是多少？ALCE 也一样吗？

先看它准备读哪几页，再决定要不要发给模型。回答里有个小小的页码按钮，点一下，回到那段给出实验设置的原文。只想自己翻？直接搜关键词，全文搜索在本机完成。

**AI 解读会多做一轮核查。** 哪些话原文直接支持，哪些是有待验证的推论，哪些还缺证据，分开标出来。生成和核查使用同一个模型，普通解读通常会产生两次调用。关键数字仍值得自己核对一遍。

## 🚀 第一次用，先不用配任何东西

1. [下载 Windows x64 单文件版](https://github.com/weixiao-czy/LiteratureAgent/releases/latest/download/LiteratureSearchAgent.exe)，保存到可写目录，双击 `LiteratureSearchAgent.exe`。若系统缺少 [WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)，按提示安装即可。
2. 在首页点一个示例问题，或者直接贴入自己的选题。右上角可以切换深浅外观。
3. 试试 `Ctrl K` 找回上次的对话，`Ctrl N` 开个新题。想备份笔记，点 **设置 → 打开文件夹**。

### 为什么没填 API Key 也能用？

| 你想做的事 | 需要什么 |
| --- | --- |
| 澄清方向、生成基础翻译卡、管理收藏和笔记、对照已有摘要 | 本机即可，使用本地规则 |
| 查论文、生成文献地图、追踪引文、Idea 查重初筛 | 连接公开数据库，无需模型密钥 |
| 让模型参与澄清和规划、生成 AI 证据矩阵、AI 创新性分析 | 自备模型密钥，可能产生费用 |

澄清消息下方会显示「本地规则 · 模板提问」或「模型生成」。无密钥时，程序根据关键词和轮次挑选预设问题，打字动效来自桌面界面。

发布版不附带 API Key。设置里的默认服务地址和模型名只是预填项。桌面端会沿用本机 `%USERPROFILE%\.databaseagent\config.json` 中的设置，密钥以明文保存，请勿分享这个文件。公开检索会发送检索词或论文标识，AI 解读会发送相关论文标题、摘要和问题。Idea 的本地初筛只发送公开检索词，选择 AI 创新性分析并确认后才会向模型发送完整想法与勾选的论文标题和摘要。

## 🔌 也想让自己的 Agent 帮忙查文献？

双击打开桌面，传入 `--mcp` 参数就能让同一个 EXE 作为 MCP 服务运行。在桌面侧栏点 **外部 Agent → 复制配置**，合并到支持 stdio 的 MCP 客户端里，就可以试着交给它这样一个任务。

> 帮我找 5 篇关于神经机器翻译的论文。先给我看检索式，等我确认后再查。把有摘要的论文放在一起，列出每篇用了哪些评测数据。

十个工具涵盖澄清、规划、检索、地图、引文、摘要对比、Idea 查重、反例检索和创新性分析。MCP 服务独立运行，不读取桌面密钥、个人文献库和对话。[查看工具参数与 Codex 配置示例](docs/native.md#外部-agent-接入)

## 从源码构建

Windows x64 安装 [Go 1.26 或更高版本](https://go.dev/dl/)，[下载源码](https://github.com/weixiao-czy/LiteratureAgent/archive/refs/heads/master.zip) 并解压。在 `go.mod` 所在目录运行一条命令。

```powershell
go run ./tools/build
```

生成的 `output/LiteratureSearchAgent.exe` 同时支持桌面和 MCP。首次编译会下载 Go 依赖，无需 Python、Node.js 或 Wails CLI。

<details>
<summary>开发、测试与打包</summary>

- `cmd/desktop` 包含 Wails 窗口、前端和本地存储。
- `internal/mcpserver` 实现 stdio 服务，`cmd/literature-mcp` 保留独立编译入口。
- `internal` 包含检索规划、论文检索、文献地图、引文网络和摘要解读。系统提示词集中在 [internal/prompts](internal/prompts)，随 Go 编译嵌入 EXE。[如何评测提示词](docs/evaluation.md)
- `tools` 负责 Windows 资源、编译和打包。

```powershell
go mod verify
go test -mod=readonly ./...
go vet -mod=readonly ./...
node --test tests/desktop.test.mjs
./tools/release.ps1
```

前端测试使用 Node.js 22.12+，无需安装 npm 依赖。PowerShell 7 发布脚本编译单个 EXE，验证 MCP 握手和十项工具，再输出 SHA-256。

</details>

## 🤝 一起把找论文这件事做得更顺手

如果有一个选题让它搜偏了，欢迎带着**脱敏后的问题和你期待找到的论文**来 [提个 Issue](https://github.com/weixiao-czy/LiteratureAgent/issues)。这样的例子对改进检索特别有用。

感谢 [weixiao-czy](https://github.com/weixiao-czy)、[SunSean-1145](https://github.com/SunSean-1145) 和 [CNOFNee](https://github.com/CNOFNee) 一起做出这个项目。欢迎 PR，也欢迎把它分享给下一位正在准备组会的同学。

[MIT License](LICENSE) · [桌面与 MCP 使用手册](docs/native.md) · [版本记录](https://github.com/weixiao-czy/LiteratureAgent/releases)
