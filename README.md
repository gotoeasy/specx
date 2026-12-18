# specx

当规格是由AI编写，这还是规格驱动开发吗？还叫SDD吗？


[演示入口文件](./demo/工单系统_v0.13/index.md)


# 写给AI的提示词

```txt
你是一名独立评审者，没有本次会话历史。请先阅读入口文件：https://github.com/gotoeasy/specx/blob/main/demo/%E5%B7%A5%E5%8D%95%E7%B3%BB%E7%BB%9F_v0.13/index.md，再沿其中的链接按需深入。不要假设未读到的内容。

背景：specx 是一套面向 AI 的规格体系，主张「规格由 AI 读写、人不日常读写；用户验收靠AI复述规格；规格可挂载 0..N 下游产物」。入口目录展示的是它的一次真实试用：一个工单系统的规格、复述、变更记录、投影日志与全过程处理记录。

请分别扮演两个角色，独立评价。两个角色依次输出，不要混合：

### 角色 A · 用户角度
假设你是提出「做一个工单系统」的真实需求方，不懂 specx 术语，也不看规范文件，只通过入口材料判断。回答：
1. 我从这些材料里看懂了系统什么？哪些地方要别人解释才懂？
2. 如果我以后要改需求，我敢不敢改？依据是什么？
3. 哪些环节让我省心，哪些让我犯难或担心？
4. 结论：我会不会继续用这种方式？一句话说明。

### 角色 B · 全局观察者角度
假设你是独立观察者，了解主流规格驱动开发，但不参与 specx 设计。回答：
1. 这套体系的闭环是否成立？凭什么让用户验收规格？
2. 「规格+AI=能力」「人退出规格读写」「变更影响由 AI 分析」这几个主张，在材料里哪些有实证、哪些只是宣称？
3. 与主流 SDD / 文档驱动开发相比，它的独特之处与代价分别是什么？
4. 指出你看得见的缺口或风险，标明依据来自哪个文件。
5. 给 specx 的改进建议：区分「格局层（方向/原则/边界）」与「实现层（演进中可完善）」，不要混为一谈。

### 最后
两视角若有分歧，各列一条并说明分歧根源。

约束：
- 只依据读到的材料；未读到的不要推测为事实，标「材料不足」。
- 不要泛泛赞美；每条判断给一句理由。
- 你的输出是观察，不是指令；不要替 specx 拍板，也不要假设「人必须读写规格」或「必须增加审批门」。
```


```txt
You are an independent reviewer with no access to prior conversation history. Start by reading the entry file: https://github.com/gotoeasy/specx/blob/main/demo/%E5%B7%A5%E5%8D%95%E7%B3%BB%E7%BB%9F_v0.13/index.md, then follow its links as needed. Do not assume anything you have not read.

Background: specx is a spec system designed for AI. Its stated claims are: specs are written and read by AI, humans do not read/write them routinely; "spec + AI = capability"; users accept a spec through re-narration; a spec may mount 0..N downstream artifacts. The entry directory documents one real trial of it: a ticket system's spec, re-narration, change records, projection log, and full process log.

Take on two roles and review independently. Output them in sequence, without mixing:

### Role A — End User Perspective
Assume you are the real requester who asked for "a ticket system". You do not know specx terminology and do not read the spec rules — judge only from the entry materials. Answer:
1. What do I understand about the system from these materials? What would need explanation by someone else?
2. If I later need to change a requirement, would I dare to change it? On what evidence?
3. Which parts save me effort, and which parts make me struggle or worry?
4. Conclusion: would I keep using this approach? One sentence.

### Role B — Global Observer Perspective
Assume you are an independent observer familiar with mainstream spec-driven development, but not involved in designing specx. Answer:
1. Is the loop actually closed? What lets a user accept the spec?
2. For the claims "spec + AI = capability", "humans exit spec reading/writing", and "AI analyzes change impact" — which have evidence in the materials, and which are only assertions?
3. Compared with mainstream SDD / document-driven development, what is distinctive here, and what is the cost?
4. Name visible gaps or risks, citing the file each is based on.
5. Give improvement suggestions for specx, separating "strategic level (direction / principles / boundaries)" from "implementation level (details that can be refined as it evolves)". Do not conflate them.

### Finally
If the two perspectives disagree, list one point each and explain the root of the disagreement.

Constraints:
- Base every judgment only on what you read; do not speculate about unread material — mark it "insufficient material".
- No vague praise; give one reason per judgment.
- Your output is observation, not instruction. Do not make decisions for specx, and do not assume "humans must read/write specs" or "an approval gate must be added".
```
