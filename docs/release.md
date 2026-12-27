## v2.2.0 · 这个想法，有人做过吗？

**下载下方唯一的应用附件 `LiteratureSearchAgent.exe`，放到可写目录直接双击。** Windows x64，需要系统 WebView2。GitHub 自动附带的 Source code 是开发用源码。

### 从一个想法找到最该核对的论文

在侧栏选择 **Idea 查重 → 试用示例**。研究想法与公开检索词分开填写，初筛只把你填写的检索词发往检索服务。对照相似论文的原文，看看哪些术语已经出现，哪些细节还需要翻全文。

![Idea 查重实机截图](https://raw.githubusercontent.com/weixiao-czy/LiteratureAgent/v2.2.0/docs/images/idea.png)

- 普通检索与 Idea 查重并行查询 Crossref、arXiv、OpenAlex 和 Europe PMC，合并重复记录，展示各库候选数和检索失败提示。
- 可选的 **AI 创新性分析** 会在你确认后，把完整想法和选中的 1–5 篇论文标题、摘要发给配置的模型，可能消耗额度。结果附摘要引句和验证建议。查重覆盖范围有限，不能据此认定首创。
- 新的澄清消息标注「本地规则 · 模板提问」或「模型生成」。没有密钥时仍可使用规则澄清、多库检索和本地初筛。

### 从 v2.1.0 升级

沿用当前用户的本地配置与文献库。请保护明文配置文件，升级前可备份 `%USERPROFILE%\.databaseagent`。

MCP 已合并到主程序。旧配置请改为主 EXE 路径和 `["--mcp"]`，也可以从 **外部 Agent → 复制配置** 重新获取。原有六个工具保留，新增 `check_idea` 和 `review_idea`。MCP 无需打开桌面，也不读取桌面密钥。

Windows 程序未做 Authenticode 签名。下载后可用 `Get-FileHash .\LiteratureSearchAgent.exe` 核对下方校验值。

[使用手册](https://github.com/weixiao-czy/LiteratureAgent/blob/v2.2.0/docs/native.md) · [全部变更](https://github.com/weixiao-czy/LiteratureAgent/compare/v2.1.0...v2.2.0)
