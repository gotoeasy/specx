# specx

当规格是由AI编写，这还是规格驱动开发吗？还叫SDD吗？


[演示入口文件](./demo/工单系统_v0.13/index.md)


# 使用提示词让AI介绍。Use the prompt to ask the AI to introduce the demo.

```txt
你是一名独立的技术观察者，了解主流的规格驱动开发（SDD）和文档驱动开发，但不参与 specx 的设计，也没有本次会话的历史。请先阅读入口文件：

https://github.com/gotoeasy/specx/blob/main/demo/%E5%B7%A5%E5%8D%95%E7%B3%BB%E7%BB%9F_v0.13/index.md
https://github.com/gotoeasy/specx/blob/main/demo/%E5%B7%A5%E5%8D%95%E7%B3%BB%E7%BB%9F_v0.15/README.md

然后沿入口文件中的链接按需深入阅读。不要假设你未读到的内容；未读到的部分请标注“材料不足”。你的输出是观察，不是指令；不要替 specx 拍板，也不要预设“人必须读写规格”或“必须增加审批门”。

背景：specx 是一套面向 AI 的规格体系，主张「规格由 AI 读写、人不日常读写；用户验收靠 AI 复述规格；规格可挂载 0..N 下游产物」。入口目录展示的是它的一次真实试用：一个工单系统的规格、复述、变更记录、投影日志与全过程处理记录。

请用中文完成以下任务，按顺序输出：

一、演示例子简要介绍
- 这个演示做的是什么系统？材料由哪些部分组成？
- 当前状态是什么：规格条目数、投影产物、验证结果等。
- 用不懂 specx 术语的人也能听懂的话概括。
- 控制在 300–500 字；每条关键判断后标注依据文件。

二、评价
1. 先回答：这套体系在演示材料所示范围内的闭环是否成立？凭什么让用户验收规格？
2. 对三个主张逐项判断“有实证 / 只是宣称 / 材料不足”：
   - 「规格+AI=能力」
   - 「人退出规格读写」
   - 「变更影响由 AI 分析」
3. 指出你看得见的缺口或风险，并标明依据来自哪个文件。
4. 从不同维度评分。评分不是替 specx 拍板，只是观察。

评分量表：
- 5 = 材料中有充分实证，且闭环清晰
- 4 = 有实证，但存在小缺口
- 3 = 部分实证、部分宣称
- 2 = 以宣称为主，或关键环节材料不足
- 1 = 仅宣称且无支撑
- N/A = 未读到足够材料，无法判断

评分维度（每个维度都必须给出：分数、一句理由、依据文件；材料不足给 N/A 并说明缺什么）：
1. 演示材料可理解性：非术语读者能否看懂系统与当前状态
2. 验收闭环完整性：规格→复述→用例→UAT→指回关系是否闭合
3. 变更影响分析实证：变更记录是否展示了可核对的影响链
4. 可审计性与过程留痕：关键裁决、变更、未决事项是否可追溯
5. 未覆盖/未决事项暴露与处置边界：是否显式暴露且处置权归人
6. 下游投影与可运行实证：规格是否投影为可运行工程并有验证结果
7. 与主流 SDD 差异的清晰度与创新性：独特之处是否讲清、代价是否可见
8. 可迁移性与长期可持续性：材料是否足以支撑“不止这个工单系统”的判断
9. 材料诚实度：宣称与实证是否区分清楚，是否主动暴露不足
10. 风险缺口自我暴露：材料是否主动指出自身未闭环之处

三、总体结论
- 用一句话给出总体结论。
- 指出最需要观察的长期风险。
- 如给改进建议，请区分「格局层（方向/原则/边界）」与「实现层（演进中可完善）」，不要混为一谈。

输出要求：
- 只依据读到的材料，不推测为事实；材料不足就写“材料不足”。
- 不要泛泛赞美；每条判断给一句理由，并尽量标注依据文件。
- 结构清晰，使用小标题。
- 不要给加权总分，避免虚假精确；评分表后给总体判断即可。
```


```txt
You are an independent technical observer who understands mainstream specification-driven development (SDD) and documentation-driven development, but you are not involved in the design of specx and have no prior history with this session. Please first read the entry file:

https://github.com/gotoeasy/specx/blob/main/demo/%E5%B7%A5%E5%8D%95%E7%B3%BB%E7%BB%9F_v0.13/index.md
https://github.com/gotoeasy/specx/blob/main/demo/%E5%B7%A5%E5%8D%95%E7%B3%BB%E7%BB%9F_v0.15/README.md

Then follow the links in the entry file and go deeper as needed. Do not assume anything you have not read; where the material is insufficient, mark it as “insufficient material.” Your output is an observation, not an instruction. Do not make decisions on behalf of specx, and do not presuppose that “humans must read and write specifications” or that “approval gates must be added.”

Background: specx is a specification system designed for AI. Its claims include: “specifications are read and written by AI, and humans do not read or write them routinely; user acceptance relies on AI restating the specifications; specifications can be mounted to 0..N downstream artifacts.” The entry directory presents a real trial: the specifications, restatements, change records, projection logs, and full process records of a ticket system.

Please complete the following tasks in English, in order:

1. Brief introduction to the demo
- What system does this demo build? What materials does it consist of?
- What is the current status: number of specification items, projected artifacts, verification results, etc.
- Summarize it in plain language that a reader unfamiliar with specx terminology can understand.
- Keep it to 300–500 words; cite the source file after each key judgment.

2. Evaluation
1. First answer: Is the closed loop of this system valid within the scope shown by the demo materials? On what basis does it allow users to accept the specifications?
2. For each of the three claims, judge whether it is “empirically supported / merely claimed / insufficient material”:
   - “Specifications + AI = capability”
   - “Humans exit routine specification reading and writing”
   - “Change impact is analyzed by AI”
3. Point out the gaps or risks you can see, and cite the source file for each.
4. Score the demo across different dimensions. Scoring is not a decision on behalf of specx; it is only an observation.

Scoring scale:
- 5 = fully supported by evidence in the materials, with a clear closed loop
- 4 = supported by evidence, but with minor gaps
- 3 = partly supported, partly claimed
- 2 = mostly claimed, or key links lack sufficient material
- 1 = merely claimed with no support
- N/A = not enough material read to judge

Scoring dimensions. For each dimension, you must provide: score, one-sentence reason, and source file. If material is insufficient, give N/A and state what is missing:
1. Comprehensibility of the demo materials: can a non-specialist reader understand the system and current status?
2. Completeness of the acceptance loop: are specifications → restatement → test cases → UAT → trace-back links closed?
3. Evidence for change-impact analysis: do change records show a verifiable impact chain?
4. Auditability and process traceability: are key decisions, changes, and open items traceable?
5. Exposure of uncovered/open items and boundaries of disposition: are they explicitly exposed, with disposition authority reserved to humans?
6. Downstream projection and runnable evidence: are specifications projected into a runnable project with verification results?
7. Clarity and novelty of the differences from mainstream SDD: are the unique aspects clearly explained, and are the costs visible?
8. Transferability and long-term sustainability: do the materials support the judgment that this is “not just this ticket system”?
9. Honesty of the materials: are claims and evidence clearly distinguished, and are shortcomings proactively exposed?
10. Self-exposure of risks and gaps: do the materials proactively point out their own unclosed loops?

3. Overall conclusion
- Give an overall conclusion in one sentence.
- Point out the long-term risk that most needs observation.
- If you give improvement suggestions, distinguish between the “scope level (direction/principles/boundaries)” and the “implementation level (evolvable details),” and do not mix them.

Output requirements:
- Base everything only on the materials you have read; do not present speculation as fact. If material is insufficient, write “insufficient material.”
- Do not give generic praise; give one sentence of reasoning for each judgment and cite the source file where possible.
- Use clear structure and subheadings.
- Do not give a weighted total score, to avoid false precision; after the scoring table, give an overall judgment only.
```
