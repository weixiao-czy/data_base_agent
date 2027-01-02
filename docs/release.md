## v3.1.1 · 左边读论文，右边问 AI

**Windows 修复**　改用系统原生文件选择框，修复部分 WebView2 环境中选完 PDF 后客户端意外退出的问题。已下载 v3.1.0 的用户建议更新。

读到一半遇见一个值得追问的结论，直接在 PDF 里把它选中。右侧会带上这段原文，回答里的页码还能带你跳回去。

![内嵌 PDF 阅读器和右侧 AI 解读区，示例文档使用模拟数据](https://raw.githubusercontent.com/weixiao-czy/LiteratureAgent/v3.1.1/docs/images/reader.png)

- **原版阅读**　内置 Mozilla PDF.js，可看图表和公式，支持缩略图、目录、搜索与缩放。阅读和批注无需密钥。
- **批注跟着副本走**　高亮、评论、手绘、文字框与图片可另存到新 PDF。原文件保持不变。关闭前请先保存。
- **按需解读**　可以让模型读选区、当前页或自动选出的相关页。先预览文字，确认后再发送。需自行配置模型，可能产生费用。扫描件可阅读和手绘，问答需要文字层。
- **从一个输入框开始**　默认对话澄清，随时可点「直接检索」确认关键词。找到论文后再选择「生成文献地图」，保留本次检索结果。

Windows x64 用户请下载 **LiteratureSearchAgent.exe**。需要近期版本的 WebView2。v2.5.0 及以上可在设置中更新。单个 EXE 仍内置 10 个 MCP 工具，MCP 不读取桌面 PDF。

[使用说明](https://github.com/weixiao-czy/LiteratureAgent/blob/v3.1.1/docs/native.md) · [PDF.js 许可](https://github.com/weixiao-czy/LiteratureAgent/blob/v3.1.1/internal/pdfviewer/NOTICE.md) · [源码变更](https://github.com/weixiao-czy/LiteratureAgent/compare/v3.0.0...v3.1.1)
