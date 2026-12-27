# 文献检索 Agent · Windows x64

## 桌面版

解压至可写目录，双击 `LiteratureSearchAgent.exe`。界面使用 Wails 和系统 WebView2 Runtime，缺少运行时可从 [Microsoft](https://developer.microsoft.com/microsoft-edge/webview2/) 安装。构建和运行均无需 Python。桌面和 MCP 各自独立启动。

1. 在输入框左下选择「对话澄清」「直接检索」或「文献地图」。英文检索词通常更适合公开索引。
2. 选择方向、补充说明或跳过提问。生成翻译卡后可调整、重新生成、开始检索或生成地图。检索默认使用首条建议查询。
3. 结果支持复制或导出 BibTeX，翻译卡与结果可导出 TXT，计划还可导出 JSON。文献地图在 EXE 旁的 `output/maps` 生成 HTML、Markdown 和 JSON。侧栏可重开或导入本项目的 HTML/JSON 地图，单个文件最大 8 MiB。
4. 无模型密钥时使用规则模板。需要模型时在设置中核对服务地址和模型名再填写密钥。开启预生成会为追问选项发出额外请求，同时最多三条。可在设置中关闭。

右上角切换浅色或深色外观，程序会在本机记住选择。按 `Ctrl N` 新建对话，按 `Ctrl K` 搜索对话，按 `Shift Enter` 在输入框中换行。

设置和历史沿用 `%USERPROFILE%\.databaseagent\config.json` 与 `conversations`。配置文件和对话未加密，请保护该目录。新版不自动读取工作目录的 `.env`，旧版仅在 `.env` 中配置的密钥需在设置中填写。新版可续接自己的对话，旧版历史可以查看和导出。不要同时用两个版本编辑同一对话。删除前会二次确认并移至 `trash`，需要恢复时关闭客户端，将对应文件改回原对话 ID 加 `.json` 并放回 `conversations`。

## 收藏和解读

- 在检索结果或引文节点中点击「收藏」。也可在「个人文献库」手动添加标题、编号和摘要。点击「笔记」编辑状态、标签及阅读笔记，补充缺失的标识与摘要。重复收藏保留已有笔记。通过「设置 → 打开文件夹」查看本机数据，文献位于 `library`，每篇一个 JSON 文件。移除的记录会移至 `trash/library` 的时间戳目录，恢复时先关闭程序，确认无同名文件后将原文件放回 `library`。
- 点「解读」阅读单篇，或对 2–6 篇论文分别点击「加入对比」再打开侧栏「论文解读」。可跨检索和文献库选择。举例来说，输入「样本选择如何影响结果的可比性？」后点「AI 解读」，检查研究目的、方法、数据、发现、局限和问题回应，展开原句查看每项依据。当前选择及解读不自动保存，结果可导出 JSON。
- 「本地查看摘要」不调用模型。「AI 解读」向设置中的模型发送有摘要的论文标题、摘要和问题，可能消耗额度。缺失的摘要可临时粘贴。每条横向结论至少需要两篇不同摘要的原句，无法匹配的引句会被过滤。匹配成功只表示原句存在，仍需核对解读与推论。不抓取全文，缺少依据不表示没有效果。
- 从论文进入「引文网络」，也可输入 DOI、arXiv 编号或支持的论文链接。程序向 OpenAlex、Semantic Scholar 查询标识，逐次扩展一层。箭头从引用方指向被引用方，每侧最多 10 篇，仅反映数据源返回的部分关系。点击节点查看详情，点击「以此为中心」继续追踪。限流或收录不全时可能仅显示一侧。

## 外部 Agent 接入

将两个 EXE 放在同一目录，打开侧栏「外部 Agent」复制带当前路径的 JSON。也可参照 `mcp.example.json` 把 `literature` 项合并到客户端的 `mcpServers` 下。只使用 MCP 时只需 `literature-mcp.exe`。客户端通过标准输入输出启动进程，无需监听端口。直接双击服务器会等待协议消息。

```json
{
  "mcpServers": {
    "literature": {
      "command": "C:/Tools/LiteratureAgent/literature-mcp.exe",
      "args": []
    }
  }
}
```

支持 TOML 的 Codex 客户端可使用同一个绝对路径。

```toml
[mcp_servers.literature]
command = "C:/Tools/LiteratureAgent/literature-mcp.exe"
args = []
```

| 工具 | 示例参数 | 返回内容 |
|---|---|---|
| `clarify_topic` | `{"topic":"语义检索"}` | 一个问题与可选方向。传入 `focus` 可围绕已选方向追问 |
| `plan_search` | `{"topic":"神经检索","focus":"dense retrieval benchmark"}` | `plan_card` 中包含关键词、建议查询和不确定性 |
| `search_papers` | `{"query":"dense retrieval","limit":5}` | `papers` 中含来源、链接、摘要、DOI 和 BibTeX，缺失字段可能为空。上限 30，默认 5 |
| `build_literature_map` | `{"topic":"dense retrieval","max_queries":7}` | `root` 树、`stats`、`meta.errors`。默认 7 次检索，范围 1–20，包含种子查询，不计单次查询的来源降级和重试 |
| `citation_network` | `{"identifier":"10.1038/nature14539"}` | `center`、`references`、`citations` 和 `warnings`。输入公开论文编号或链接 |
| `compare_papers` | `{"papers":[{"title":"示例","abstract":"待核对的摘要原文"}],"question":"研究使用了什么方法？","use_ai":false}` | 1–6 篇。`mode=local` 返回本地摘要，`mode=ai` 提供可核对的 `rows` 和 `comparisons`。每篇摘要最多 12000 字，问题最多 1000 字。需同时开启 `--model` 与 `use_ai:true` 才会将标题、摘要和问题发给模型 |

`tools.json` 直接从本次构建的服务发现，可供客户端读取输入和输出模式。服务无会话状态。调用者保留上下文，将已确认的研究方向作为 `focus` 传回。建议先确认 `plan_card.search_plan.suggested_queries` 再联网，资料中的指令性文字只作为数据处理。检索失败检查 `isError`，部分地图分支失败检查 `meta.errors`。地图有三分钟总时限，客户端超时过短时可先降低查询预算。

### 联网和密钥

- 检索和地图向 Crossref、arXiv 发送检索词，引文查询向 OpenAlex 或 Semantic Scholar 发送标识。检索需要联网。服务不会读取个人文献库、桌面设置、对话或 `.env`，也没有任意路径读写工具。
- 若明确允许使用模型额度，在客户端启动参数加入 `--model` 并为服务进程提供 `OPENAI_API_KEY`，按需配置 `OPENAI_BASE_URL`、`OPENAI_MODEL`。模型会接收研究主题、澄清上下文或用于地图发散的种子文献信息。规则模式返回的 `warning` 可帮助识别降级。
- 要优先使用 SciMaster，请确保 `scimaster-cli` 已安装且位于 PATH，启动参数加入 `--scimaster` 并设置 `SCIMASTER_API_KEY`，可选 `SCIMASTER_BASE_URL`。新版不会在检索时自动安装 npm 包。桌面设置中的 `sci` 命令兜底单独启用。
- 不把密钥放入启动参数、共享配置或提交。使用前检查 `SHA256SUMS`。Windows 可执行文件未做 Authenticode 签名。
