# 架构与演进方向

## 两条入口，共用研究逻辑

原项目通过对话把模糊的研究需求收敛成翻译卡。确认后可以检索一组论文，也可以从种子文献展开六个研究维度。SciMaster 是项目调用的上游服务。新增的 MCP 服务器面向外部 Agent，可以单独启动，不依赖桌面窗口。

| 责任 | Go 桌面与 MCP 共用 | Python 兼容入口 |
|---|---|---|
| 复述、追问、计划卡和降级规则 | `internal/planning` | `src/agent`、`src/llm` |
| 来源优先级、元数据、去重 | `internal/search` | `src/search/factory.py`、`src/search` |
| 地图发散、查询预算、导入与渲染 | `internal/litmap` | `src/litmap`、`src/agent/maps.py` |
| 双向引文和基于摘要的证据核对 | `internal/citations`、`internal/reading` | 无 |
| 展示与持久化 | `cmd/desktop`、`cmd/desktop/web` | `src/gui`、`src/presentation` |
| 外部调用 | `cmd/literature-mcp` | 原版只作为 SciMaster 客户端 |

两个语言实现共同使用 `src/prompts/*.md` 和 `src/litmap/template.html`。Go 编译时嵌入这些文件。修改提示词或地图字段后应同时验证两端。Python 版保留原有终端和 GUI 菜单差异。Go 版有自己的数据模型和网络实现，规则措辞、去重、分支分配及部分输出顺序可能不同。

桌面端按对话保存状态。每次请求有独立编号，切换对话或停止时取消请求，旧回复无法覆盖当前对话。预生成仅对已配置模型且确认开启的会话生效，限制三个并发追问。导入地图只解析 JSON 数据，使用随程序分发的模板重新绘制。外部 MCP 服务不共享用户的桌面历史或设置。

## 回归验证

在仓库根目录执行。桌面构建使用 Windows x64。前端测试使用 Node 22.12+，无需 npm 包。Python 测试在装有原项目依赖的环境运行。

```powershell
go test ./...
go vet ./...
node --test tests/desktop.test.mjs
python -m unittest discover -s tests
Get-ChildItem tools/test_*.py | ForEach-Object { python $_.FullName }
./tools/release.ps1
```

发版前另用不含密钥的测试用户检查对话、停止、历史恢复、旧地图导入与外链、配置复制、导出和窗口缩放。MCP 冒烟验证依次执行 initialize、notifications/initialized、tools/list、tools/call，并检查标准输出只有协议消息。使用单独的测试主题访问公共接口，避免把私人对话发给外部服务。

签名版本标签推送后，`.github/workflows/release.yml` 在 Windows 环境从对应源码测试和构建，发布 ZIP 与外部 SHA256 校验文件。发布包中的 `SHA256SUMS` 校验解压后的文件。

如果首次推送标签未触发构建，可在 master 的 `.github/release-version.txt` 指定已存在的版本标签并提交，或在 Actions 中手动运行 Windows release。工作流只允许构建当前历史中的版本标签，不覆盖已有 Release。

## 建议的下一步

| 优先级 | 功能 | 首版验收 |
|---|---|---|
| 1 | 可复现的检索记录 | 保存实际查询、来源、执行时间、失败分支和去重依据。相同计划重跑后能列出新增、消失、重复的 DOI，并区分来源故障 |
| 2 | Zotero 互通 | 以本机文献库为基础，导出无重复引用键的 BibTeX / RIS，联网同步单独授权 |
| 3 | 保存引文路径 | 保存查询过的节点、引文来源与扩展过程，再次打开时按需刷新 |
| 4 | 授权全文精读 | 用户选取本机 PDF，核对页码、表格、引句，与现有摘要证据分开呈现 |

建议优先做检索记录。它直接复用已有计划卡和元数据，还能让外部 Agent 在给出结论时说明查了哪些来源、哪些分支失败了。
