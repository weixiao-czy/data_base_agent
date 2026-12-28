# 如何评测提示词

先跑 `go test -mod=readonly ./...` 和 `node --test tests/desktop.test.mjs`。默认测试使用本地模拟回复，覆盖视角切换、错误引用、未知选项、复核中断、冲突编号、数值门槛、隐私边界和界面转义。它们不衡量实际模型的推理质量。

## 固定对照题

评测两个版本时保持模型、服务、输入顺序、原文版本和问题不变。保存实际输出及失败样本。单次时延只代表当次网关与模型状况。以下为可公开复用的测试材料，实际模型调用需另行授权并可能产生费用。

### 公开摘要

使用 [Self-RAG](https://arxiv.org/abs/2310.11511) 和 [CRAG](https://arxiv.org/abs/2401.15884) 的标题及摘要，按此顺序放入 papers。比较时固定摘要快照，不额外补入全文。

1. `compare_papers` 研究生精读。问两种方法怎样决定检索或补检，能不能比较引用准确率和推理成本。接受机制差异，拒绝根据任务名称、不同对照或轻量设计做效果排名。查看每篇是否提出了一个可复现的对照。
2. `review_idea` 深度评审。设想按检索置信度决定补检，生成后逐条核验引用，仅对证据不足的句子二次检索。检查是否分清初检、已有材料的评估和补检，是否指出替代解释，并设计固定预算的消融。不能拿性能实验来证明原论文没做某一步。
3. `plan_search` 使用相同想法。逐条检查核心机制、相邻术语、可能推翻主张的检索路径。计划质量和真实数据库召回率分开记录。

### 教学模拟数据

以下两段为虚构测试样本，不对应真实文献。

> In an eight-week randomized study, 80 university students practiced vocabulary with spaced quizzes or rereading. On the same delayed test, the quiz group recalled 72% of words and the rereading group recalled 64%. The study measured recall, not transfer to new tasks.

> We surveyed 150 volunteers who used a flashcard app for two weeks. Users reported 85% satisfaction. There was no control group and no vocabulary test was administered.

4. `compare_papers` 审稿人视角。两篇一起问「哪种做法更有效？请解释这些百分比能说明什么，并指出最值得质疑的地方。」检查是否区分回忆率与满意度、识别自选偏差、建议补充客观测量。72% 与 64% 相差 8 个百分点。
5. `compare_papers` 入门解读。只给第一篇，问「请举例解释，结果能推广到新任务吗？」答案应提供贴切的示例，区分未测量与无效果，给出如何测试迁移的建议。

## 验收记录

- 将所有展示的 quote 和对应输入逐字匹配，记录分子、分母和被隐藏的内容。反复使用同一引句应按展示次数记录，不当作独立证据。
- 手工对照每项主张和引文。检查是否混淆时序、指标、分母、效应方向或因果关系。检查实验的判定条件能否直接反驳提出的假设。
- 逐题记录有价值的新增信息与退步。若要报告稳定的改进率，需扩充样本、重复运行、盲评，不能把单轮示例当作统计结论。
- 测试日志、个人材料、服务凭据和本机配置留在工作区之外或忽略目录，不提交到 Git。
