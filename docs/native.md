# 文献检索 Agent · Windows x64

## 桌面版

将单个 EXE 保存到可写目录，双击 `LiteratureSearchAgent.exe`。界面使用 Wails 和系统 WebView2 Runtime，缺少运行时可从 [Microsoft](https://developer.microsoft.com/microsoft-edge/webview2/) 安装。构建和运行均无需 Python。桌面和 MCP 各自独立启动。

1. 在输入框左下选择「对话澄清」「直接检索」或「文献地图」。英文检索词通常更适合公开索引。
2. 选择方向、补充说明或跳过提问。生成翻译卡后可调整、重新生成、开始检索或生成地图。检索默认使用首条建议查询。
3. 结果支持复制或导出 BibTeX，翻译卡与结果可导出 TXT，计划还可导出 JSON。文献地图在 EXE 旁的 `output/maps` 生成 HTML、Markdown 和 JSON。侧栏可重开或导入本项目的 HTML/JSON 地图，单个文件最大 8 MiB。
4. 无模型密钥时使用规则模板。需要模型时在设置中核对服务地址和模型名再填写密钥。开启预生成会为追问选项发出额外请求，同时最多三条。可在设置中关闭。

右上角切换浅色或深色外观，程序会在本机记住选择。按 `Ctrl N` 新建对话，按 `Ctrl K` 搜索对话，按 `Shift Enter` 在输入框中换行。

设置和历史沿用 `%USERPROFILE%\.databaseagent\config.json` 与 `conversations`。配置文件和对话未加密，请保护该目录。新版不自动读取工作目录的 `.env`，旧版仅在 `.env` 中配置的密钥需在设置中填写。新版可续接自己的对话，旧版历史可以查看和导出。不要同时用两个版本编辑同一对话。删除前会二次确认并移至 `trash`，需要恢复时关闭客户端，将对应文件改回原对话 ID 加 `.json` 并放回 `conversations`。

### 检索范围与 Idea 查重

普通检索会并行查询 Crossref、arXiv、OpenAlex 和 Europe PMC，配置 SciMaster 后也会向其检索。各来源候选数在跨库合并前统计，最终展示数量受设置限制。打开「检索来源」可查看部分失败。文献地图保留较轻量的分支查询策略。

1. 打开「Idea 查重」，填入想法和 1–3 组允许发给检索服务的词，每行一组，最长 200 字。推荐英文短语。初筛只发送检索词，不调用模型。
2. 每组保留最多 15 篇，合并后按术语覆盖和题名命中等因素展示最多 10 篇。按中英文原词匹配，不自动翻译。可收藏、加入对比、追踪引文或查看原文。缺少匹配不代表无人做过。
3. 「AI 创新性分析」需单独确认。想法和所选 1–5 篇论文的标题、摘要会提交给配置的模型，可能产生费用。原句校验不保证解读正确。导出的 JSON 含研究想法和论文内容，分享前请脱敏。关闭程序后草稿和未导出的结果不会保留。

4. 点击「寻找反例」查看由首轮公开检索词与候选题名生成的建议。确认 1–3 条新词后再联网，排除首轮提供的论文。可返回首轮并将两轮结果一起导出。匹配只提供核对线索。

### 模拟评审与检索规划

- 普通创新分析分别给出论文依据、待核查差异、可证伪的效果假设和实验。可在发送确认窗口另行勾选「深度评审」。增加的一次请求只包含想法和通过原句匹配的引文，返回候选贡献、研究问题、审稿质疑、可行性、消融方案与反例检索词。程序不会自动执行这些新检索词。
- 同一模型在最后一轮核对各项引文及跨段落矛盾，建议只能标为推论。复核发现矛盾或证据不足时，部分建议会被移除。深度评审失败时仍尽可能返回逐篇分析。桌面版导出 JSON 保留实际展示的建议和对应编号。
- 配置模型后，检索计划会尝试分别用核心机制、相邻说法和可能推翻主张的证据来构造三组检索词。使用前请检查每一组，不要在公开查询中放入未发表的敏感信息。

### PDF 阅读与证据核查

- 从侧栏打开文字型 PDF，在本机解析并按文件页码搜索。最多 32 MiB、500 页、200 万字。扫描件请先做 OCR。提取时会调整空白、断词和连字，双栏、图表、公式可能有误，请对照原文件。
- 输入问题，最好带上论文原词。客户端按词语和短语选择合计不超过 22000 字的完整页面。超过预算的单页会跳过。预览页码并同意后，将所选页的文字与问题发给模型。点回答页码回到提取的原文。未选页面不参与作答。关闭文件清除本次阅读视图。
- PDF 问答、摘要解读和快速创新分析通常调用两次同一模型，深度评审通常三次，生成后用新会话核查证据。引句在本地匹配，结论标为原文直接支持、推论或证据不足。矛盾项会移除，复核失败会隐藏未核实内容。模型可能遗漏或误判。实验提案需另行验证。
- 桌面设置可调整模型超时，默认每次 180 秒。遇到 502、503、504 最多额外重试一次。多阶段总时间可超过单次超时，重试可能增加费用。可取消等待，服务端可能已处理请求。

## 收藏和解读

- 在单篇解读或论文对读中选择入门解读、研究生精读（默认）或审稿人视角，再点 AI 解读。三种视角分别强调具体例子、复现实验和质疑与补验。导读建议附原句，在同一份报告中与证据矩阵分开展示。切换后需重新生成，不会自动发送材料。

- 在检索结果或引文节点中点击「收藏」。也可在「个人文献库」手动添加标题、编号和摘要。点击「笔记」编辑状态、标签及阅读笔记，补充缺失的标识与摘要。重复收藏保留已有笔记。通过「设置 → 打开文件夹」查看本机数据，文献位于 `library`，每篇一个 JSON 文件。移除的记录会移至 `trash/library` 的时间戳目录，恢复时先关闭程序，确认无同名文件后将原文件放回 `library`。
- 点「解读」阅读单篇，或对 2–6 篇论文分别点击「加入对比」再打开侧栏「论文解读」。可跨检索和文献库选择。举例来说，输入「样本选择如何影响结果的可比性？」后点「AI 解读」，检查研究目的、方法、数据、发现、局限和问题回应，展开原句查看每项依据。当前选择及解读不自动保存，结果可导出 JSON。
- 「本地查看摘要」不调用模型。「AI 解读」向设置中的模型发送有摘要的论文标题、摘要和问题，可能消耗额度。缺失的摘要可临时粘贴。每条横向结论至少需要两篇不同摘要的原句，无法匹配的引句会被过滤。匹配成功只表示原句存在，仍需核对解读与推论。不抓取全文，缺少依据不表示没有效果。
- 从论文进入「引文网络」，也可输入 DOI、arXiv 编号或支持的论文链接。程序向 OpenAlex、Semantic Scholar 查询标识，逐次扩展一层。箭头从引用方指向被引用方，每侧最多 10 篇，仅反映数据源返回的部分关系。点击节点查看详情，点击「以此为中心」继续追踪。限流或收录不全时可能仅显示一侧。

## 外部 Agent 接入

打开侧栏「外部 Agent」复制带当前路径的 JSON，或参考 [配置示例](../config/mcp.example.json)。从旧版升级时，将启动程序改为主 EXE，并把 `--mcp` 放在参数第一位。客户端通过标准输入输出启动进程，不监听端口，无需打开桌面。移动程序后请更新路径。

```json
{
  "mcpServers": {
    "literature": {
      "command": "C:/Tools/LiteratureAgent/LiteratureSearchAgent.exe",
      "args": ["--mcp"]
    }
  }
}
```

支持 TOML 的 Codex 客户端可使用同一个绝对路径。

```toml
[mcp_servers.literature]
command = "C:/Tools/LiteratureAgent/LiteratureSearchAgent.exe"
args = ["--mcp"]
```

| 工具 | 示例参数 | 返回内容 |
|---|---|---|
| `clarify_topic` | `{"topic":"语义检索"}` | 一个问题与可选方向。传入 `focus` 可围绕已选方向追问 |
| `plan_search` | `{"topic":"神经检索","focus":"dense retrieval benchmark"}` | `plan_card` 中包含关键词、建议查询和不确定性 |
| `search_papers` | `{"query":"dense retrieval","limit":5}` | `papers` 中含来源、链接、摘要、DOI 和 BibTeX，缺失字段可能为空。上限 30，默认 5 |
| `build_literature_map` | `{"topic":"dense retrieval","max_queries":7}` | `root` 树、`stats`、`meta.errors`。默认 7 次检索，范围 1–20，包含种子查询，不计单次查询的来源降级和重试 |
| `citation_network` | `{"identifier":"10.1038/nature14539"}` | `center`、`references`、`citations` 和 `warnings`。输入公开论文编号或链接 |
| `check_idea` | `{"idea":"降低问答中的幻觉","queries":["citation verification","retrieval augmented generation"]}` | 仅将 queries 发给检索服务，本机对照想法与候选，返回检索范围、相似论文、原文和验证建议。调用方仍会接触原始想法 |
| `preview_counter` | `{"queries":["retrieval augmented generation"]}` | 离线生成建议。可选 papers 为首轮 matches 中的 paper 对象，最多 10 篇 |
| `counter_search` | `{"seed":{"queries":["retrieval augmented generation"]},"idea":"按需检索","queries":["active retrieval augmented generation"]}` | seed 与预览输入一致。只发送确认过的新 queries，排除 seed.papers 中的论文 |
| `review_idea` | `{"idea":"引入引用核验","papers":[{"title":"示例","abstract":"待核对的论文摘要原文"}],"use_ai":true}` | 需确认授权，服务启用 `--model` 且请求设置 `use_ai:true`，将想法与 1–5 篇论文标题、摘要发送给模型，返回附引句的创新假设和验证方案 |
| `compare_papers` | `{"papers":[{"title":"示例","abstract":"待核对的摘要原文"}],"question":"研究使用了什么方法？","use_ai":false}` | 1–6 篇。`mode=local` 返回本地摘要，`mode=ai` 提供可核对的 `rows` 和 `comparisons`。每篇摘要最多 12000 字，问题最多 1000 字。需同时开启 `--model` 与 `use_ai:true` 才会将标题、摘要和问题发给模型 |

两个可选参数保持原有调用兼容。未知值会被拒绝。

- `compare_papers` 支持 `perspective`，取值为 `beginner`、`researcher`（默认）或 `reviewer`。可选的 `rows[].insight` 和 `rows[].next` 分别为导读及下一步建议，含引句与复核状态。本地模式不调用模型。
- `review_idea` 支持 `depth`，默认 `quick`。只有获得额外调用授权后才传 `deep`。返回的 `panel[].indices` 对应 `findings[].index` 及原始 papers 的一基编号。调用方应检查 warning 和实际返回的条目。建议将客户端总超时设置为能覆盖各阶段请求的时长。

客户端通过 `tools/list` 获取当前十个工具的输入和输出模式。服务无会话状态。调用者保留上下文，将已确认的研究方向作为 `focus` 传回。建议先确认 `plan_card.search_plan.suggested_queries` 再联网，资料中的指令性文字只作为数据处理。检索失败检查 `isError`，部分地图分支失败检查 `meta.errors`。地图有三分钟总时限，客户端超时过短时可先降低查询预算。

### 联网和密钥

- 普通检索和 Idea 初筛向四个公开来源发送检索词，地图使用 Crossref、arXiv 等来源，引文查询向 OpenAlex 或 Semantic Scholar 发送标识。检索需要联网。服务不会读取个人文献库、桌面设置、对话或 `.env`，也没有任意路径读写工具。
- 若明确允许使用模型额度，在客户端启动参数加入 `--model` 并为服务进程提供 `OPENAI_API_KEY`，按需配置 `OPENAI_BASE_URL`、`OPENAI_MODEL`。模型会接收研究主题、澄清上下文或用于地图发散的种子文献信息。规则模式返回的 `warning` 可帮助识别降级。
- 要同时使用 SciMaster，请确保 `scimaster-cli` 已安装且位于 PATH，启动参数加入 `--scimaster` 并设置 `SCIMASTER_API_KEY`，可选 `SCIMASTER_BASE_URL`。新版不会在检索时自动安装 npm 包。桌面设置中的 `sci` 命令兜底单独启用。
- 不把密钥放入启动参数、共享配置或提交。使用前比对 Release 页面提供的 SHA-256。Windows 可执行文件未做 Authenticode 签名。
