# 📚 文献检索需求翻译 Agent

> 智能文献检索辅助工具，帮你把模糊的研究兴趣翻译成精准的检索计划

[![Python](https://img.shields.io/badge/Python-3.8+-blue.svg)](https://www.python.org/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](http://makeapullrequest.com)

---

## Windows 桌面与 MCP v2.0.0

[下载 Windows x64 压缩包](https://github.com/weixiao-czy/data_base_agent/releases/download/v2.0.0/LiteratureAgent-windows-x64.zip) · [版本说明及校验文件](https://github.com/weixiao-czy/data_base_agent/releases/tag/v2.0.0)

解压后运行 `LiteratureSearchAgent.exe`。把论文收藏到本机文献库，沿引文网络追踪前后工作，或选取最多 6 篇论文，基于摘要比较方法、样本与发现。AI 解读附可展开的原句，调用前请确认模型服务和费用。

从一句研究兴趣开始，经由澄清、翻译卡和真实文献检索，得到可交互的文献地图。新版还可以直接输入检索词，跳过对话。已有 Python CLI 和 PyQt 入口继续保留。

| 使用方式 | 入口 | 适用场景 |
|---|---|---|
| Windows x64 桌面 | `LiteratureSearchAgent.exe` | Go + Wails，使用 WebView2。支持历史检索、续聊、可恢复删除、导出 BibTeX 和打开旧地图 |
| 外部 Agent | `literature-mcp.exe` | 独立 stdio 服务。提供 `clarify_topic`、`plan_search`、`search_papers`、`build_literature_map`、`citation_network` 和 `compare_papers` |
| Python 兼容入口 | `gui_launcher.py`、`src/main.py`、`src/litmap_cli.py` | 原有桌面、交互式 CLI 与批量地图工作流 |

在 Windows x64 上使用 Go 1.26+ 和 PowerShell 7 构建两个 EXE，无需 Python、Node 或 Wails CLI。

```powershell
./tools/release.ps1
```

生成 `output/LiteratureAgent-windows-x64.zip`。脚本只打包指定文件，从实际 MCP 程序读取工具模式并生成 SHA256SUMS。解压后从桌面侧栏「外部 Agent」复制配置，或使用 [MCP 配置示例](config/mcp.example.json)。详见[桌面与接入说明](docs/native.md)和[架构、验证与后续建议](docs/architecture.md)。

##  项目官网

**[https://weixiao-czy.github.io/data_base_agent](https://weixiao-czy.github.io/data_base_agent)**

在线浏览项目介绍、功能演示与需求翻译卡示例，快速了解 Agent 如何帮你把模糊的研究兴趣翻译成精准的检索计划。

---

## 🎯 项目简介 

**你是否遇到过这些问题？**

- ❌ 想搜文献但不知道用什么关键词
- ❌ 检索结果太多太杂，找不到想要的
- ❌ 不清楚自己的研究问题该怎么表述

**本 Agent 来帮你！** 🚀

通过最多 10 轮简单的对话，帮你把模糊的研究兴趣翻译成精准的检索计划，并调用 Crossref / arXiv 公开学术接口检索真实文献。

---

## ✨ 核心特性

### 🤖 智能对话澄清
- 最多 10 轮对话，不会无限追问
- 先给假设，让你修正，而不是空白提问
- 支持跳过、退出，随时掌控节奏

### ⚡ 澄清问题并行预生成

澄清阶段真正难熬的不是思考，而是每次点选后等模型出下一题。这里把这段等待提前藏起来：

- **按选项预生成**：当前题一展示，就为每个选项各开一个后台任务，在上下文里加入「假设用户选了这个选项」，预先生成对应的下一题；每个任务仍只生成一道题，上下文结构与真实作答后完全一致
- **并行有上限**：同时最多 3 个预生成请求，避免触发 API 限流
- **选中即取用**：点击选项后直接取匹配分支，未生成完就只等它，不重复发请求；自由输入、文本不匹配或预生成失败会无缝回退到现场生成
- **未选分支作废**：作答或重置后，其余分支立即标记取消，不会串话

效果是模型耗时被藏进用户阅读和选择的时间里，点完选项通常无需再等。代价是每轮会多出几个一次性预生成请求，用少量额外 token 换取交互上的即时反馈。

### 📋 需求翻译卡
自动生成结构化的检索计划：
- ✅ 研究问题解读
- ✅ 关键词组合（主要/变体/相邻领域）
- ✅ 检索查询建议
- ✅ 不确定性标注

### 🔍 文献检索
- **SciMaster MCP**（优先）：通过 MCP 协议调用 SciMaster 检索，需配置 API Key
- **Crossref + arXiv**（自动降级）：免费公开 API，无需 Key，SciMaster 不可用时自动切换
- 返回论文元数据、摘要、URL、DOI、BibTeX
- 检索失败自动降级，用户无感知

### 🗺️ 文献地图 —— 项目特色功能

> 普通检索回答「这次该搜什么」；文献地图回答「做这个项目，应该按什么顺序把文献吃下来」。

![文献地图导图示例](docs/images/litmap.png)

*真实生成示例：`retrieval augmented generation` —— 61 篇文献 · 17 个检索方向 · 三层级结构，双击 HTML 即可离线交互浏览*

它把一次检索升级成一张**按科研项目周期组织**的三层思维导图：

- **种子文献打底**：先检索 12 篇代表性论文作为坐标原点，再由此发散，避免闭门造车
- **六大维度展开**：综述与奠基 → 核心方法 → 任务与应用 → 数据集与评测 → 挑战与开放问题 → 前沿与最新进展，对应「先建立全局认知 → 再定技术路线 → 找可复用的实验基础 → 用领域痛点找选题切口」的完整阅读闭环
- **每一层都是真检索**：17 个检索方向逐条回查 Crossref / arXiv，文献全部挂在真实分支上；全图统一去重，一篇论文只出现一次
- **LLM / 规则双策略**：配置 API Key 时由大模型结合种子文献生成领域化子主题，层级质量更高；无 Key 时自动退回「术语统计 + 维度模板」，离线也能用
- **交互式导图**：节点展开 / 折叠、滚轮缩放、拖拽平移、关键词搜索高亮、点击文献节点查看摘要，单文件自包含、断网可用
- **三种产物**：HTML（交互导图）/ Markdown（层级大纲，可直接贴进笔记）/ JSON（结构化数据，便于二次开发）

```bash
# 命令行生成
python src/litmap_cli.py "retrieval augmented generation"

# GUI 内：翻译卡生成后点选「以树形图查看文献结构」，导图内嵌在应用窗口里浏览
```

对比一下：普通检索给你一列论文，文献地图给你一张**带阅读顺序的领域地图**——先读哪篇综述、沿哪条方法线深入、哪里还有空白，一眼看清。

---

## 🏗️ Python 兼容版项目结构

```
databaseagent/
├── 📁 src/
│   ├── 🤖 agent/          # Agent 核心逻辑
│   │   ├── state_machine.py   # 状态机（控制对话流程）
│   │   ├── clarifier.py       # 澄清器（复述、追问、收敛）
│   │   ── plan_card.py       # 需求翻译卡生成
│   ├── 🔍 search/         # 检索功能
│   │   ├── provider.py        # 检索接口抽象
│   │   ├── fallback_provider.py  # 自动降级链（优先级切换）
│   │   ├── scimaster_mcp.py   # SciMaster MCP 检索（优先）
│   │   ├── real_search.py     # Crossref + arXiv（降级兜底）
│   │   ── scimaster_cli.py   # SciMaster CLI（最后降级）
│   ├── 🗺️ litmap/         # 文献地图
│   │   ├── models.py          # 节点与地图数据结构
│   │   ├── terms.py           # 概念词抽取（缩写/术语）
│   │   ├── expander.py        # 维度发散（LLM/规则双策略）
│   │   ├── builder.py         # 检索 + 去重 + 组装层级
│   │   ├── render.py          # HTML/Markdown/JSON 渲染
│   │   └── cli.py             # 命令行入口
│   ├── 🎨 presentation/   # 结果展示
│   │   ── render_results.py  # 格式化输出
│   ├── 📝 prompts/        # 提示词模板
│   └── ️ gui/            # 桌面 GUI
│       ├── main_window.py     # 主窗口（侧边栏 + 聊天）
│       ├── chat_widget.py     # 聊天显示组件
│       ├── agent_worker.py    # Agent 后台线程
│       ├── settings_dialog.py # 设置对话框
│       └── styles.py          # 样式定义
├── 📁 config/             # 配置文件
├── 📄 gui_launcher.py     # GUI 启动脚本
├── 📄 build_exe.py        # PyInstaller 打包脚本
├── 📄 .env.example        # 环境变量示例
└── 📄 requirements.txt    # 依赖包
```

---

## 🚀 Python 兼容版快速开始

### 1️⃣ 安装依赖

```bash
pip install -r requirements.txt
```

### 2️ 配置环境变量

```bash
# 复制示例配置
cp .env.example .env

# 编辑 .env，填入你的 API Key（可选）
# - 不填 SciMaster Key → 自动使用 Crossref/arXiv（免费）
# - 填入 SciMaster Key → 优先使用 SciMaster，失败自动降级
```

### 3️⃣ 运行 Agent

**命令行模式：**
```bash
python src/main.py
```

**桌面 GUI 模式：**
```bash
python gui_launcher.py
```

GUI 功能：
- 白色纯净风格，类似 Claude 桌面版
- 左侧边栏：对话历史 + 设置
- 气泡式对话界面，类似 OpenWebUI
- 澄清选项以按钮点选，末尾保留「其他」入口自由输入
- 导出需求翻译卡 / 检索结果为 txt
- 文献树形图：翻译卡确认后点选「以树形图查看文献结构」，导图内嵌在应用窗口内，看完可点「返回对话」切回
- 重新查看导图：「最近地图」一键重开最近生成/导入的图；或点「导入树形图文件」选择历史 HTML（默认定位 `output/maps`，并记住上次目录）
- 删除对话前弹出确认卡片，点错也不会直接丢记录
- 设置面板：配置 API Key、Base URL、模型等
- 对话自动保存到本地

**维护原 PyInstaller 版本时的打包方式：**
```bash
pip install pyinstaller
python build_exe.py
```
生成单文件 `dist/LiteratureSearchAgent.exe`，无需 Python 环境、无需附带 `_internal` 目录，双击即用。

### 4️⃣ 开始对话

```
请描述你的研究兴趣：
> 我想做大模型辅助文献检索

我理解你关注的是「大模型辅助文献检索」相关的问题。

你更接近哪个方向？
1. 大模型在文献检索中的应用（交互设计方向）
2. 大模型在文献检索中的应用（算法优化方向）
3. 大模型在文献检索中的应用（效果评估方向）
```

---

## 📊 工作流程

```mermaid
graph LR
    A[用户输入] --> B[复述澄清]
    B --> C[确认理解]
    C --> D{需要追问?}
    D -->|是| E[关键分叉]
    E --> C
    D -->|否| F[生成需求翻译卡]
    F --> G[用户确认]
    G --> H[调用检索]
    H --> I[展示结果]
```

---

## 🎓 设计理念

### 对话式澄清 ≠ 拷问

我们遵循以下原则：

1. **先给假设，再修正** - 不让用户从零开始想
2. **每次只问一个关键问题** - 降低认知负担
3. **最多 10 轮** - 充分澄清，不浪费时间
4. **允许"不知道"** - 用排除法或选项辨认
5. **透明化进度** - 告诉用户还剩几步

---

## 🛠️ 技术栈

- **Python 3.8+** - 主要开发语言
- **状态机模式** - 控制对话流程
- **MCP 协议** - SciMaster 文献检索（优先）
- **Crossref / arXiv API** - 免费文献检索（自动降级）
- **PyYAML** - 需求翻译卡序列化

---

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

如有任何 BUG 或改进建议，欢迎通过 Issue 反馈，或直接联系：<harry20080428@sjtu.edu.cn>

---

## 📄 许可证

本项目基于 [MIT License](LICENSE) 开源。

---

##  团队

文献检索辅助项目

### 贡献者

- [weixiao-czy](https://github.com/weixiao-czy) — 项目负责人
- [SunSean-1145](https://github.com/SunSean-1145) — 团队成员
- [CNOFNee](https://github.com/CNOFNee) — 团队成员

---

<div align="center">

**如果这个项目对你有帮助，请给个 Star ⭐！**

[返回顶部](#-文献检索需求翻译-agent)

</div>
