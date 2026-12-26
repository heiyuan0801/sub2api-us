# 模型监控与 502 排查

以同组的 `deepseek-v4.1-flash` 和 `deepseek-v4-pro` 为例。Flash 正常时，Pro 仍可能单独返回 502。先在 `/monitor` 核对时间、平台、分组和完整模型名。监控只能描述它覆盖的探测或流量，无法单独判定某次请求的根因。

## 如何读状态

**V1 主动探测**。按各模型自己的检测时间判断新鲜度。有效期为两轮最长调度间隔加一次探测预算，等于两倍的间隔与抖动之和，再加请求、Ping 和缓冲超时。超过有效期或缺少时间的结果归为未知。旧版接口没有有效期字段时仅按已返回的状态判断。

主模型与所有附加模型先合成渠道，再按相同规则合成全局。纯额度检查不参与模型可用性统计。健康、异常、未知三项互斥，分母为参与统计的渠道数。筛选只改变列表。

| 输入或情形 | 预期结果 |
| --- | --- |
| Flash 正常，Pro 为 error 或 failed | 降级，一个异常渠道，健康数为零 |
| 每项都为 error 或 failed | 不可用，表示本轮探测全部失败 |
| 所有模型都慢，或失败与未知并存 | 降级 |
| 正常与未知并存，全部未知，空列表，仅额度检查 | 未知 |
| 有数据且全部正常 | 正常 |
| 刷新失败 | 整体未知，标注上次快照，成功刷新后重新计算 |

**V2 流量监控**。在色块矩阵切换“按模型查看”，也可以打开 `/monitor?breakdown=model`。选择对应卡片或时间桶核对错误分布。默认分组卡片列出达到错误率、首 Token 或生图耗时阈值的模型。即使整体加权分数较高，命中阈值的模型也会使原本健康的行至少显示关注。保留原有分数、样本门槛和忽略错误规则。低样本模型出现错误会单列提示，不能据此判断整组中断。

**耗时**。V1 的主模型对话耗时为完整探测时长，Ping 为网络探测。V2 展示流式首 Token 的 P50。Chat Completions 从请求开始计时，首个非空文本、推理、拒绝内容或工具名及参数增量可以结束计时。此时用户可能还没看到正文。角色、心跳、空增量、仅用量和结束帧均不计入。缺失值保留为空，不能按 0 ms 参与解释。

## 从一条失败请求开始

1. 请用户提供响应头 `X-Client-Request-ID`、`X-Request-ID` 和可用的 `CF-Ray`。优先保留前者，后者可能由调用方提供或经上游覆盖。Ray 只能协助定位边缘请求。请勿发送 API Key、Cookie、完整请求头、请求正文或原始日志。
2. 无 ID 时，收集精确到秒且带时区的时间、账号、分组、模型、接口路径、HTTP 状态、流式开关、是否已收到内容和脱敏错误码。先按该用户及前后两分钟查找，校正时钟后再扩窗。多条候选应保持待确认。日志缺失无法证明客户端有错。
3. 在已授权范围内对照 Ops 错误、用量和网关日志。按用户匹配请求 ID，兼容用量记录的 `client:` 和 `local:` 前缀。结合请求模型、时间与重试顺序核对，不能将不同尝试的编号视为同一条记录。已恢复的 2xx 重试记录不作为最终失败。费用以对应账单为准。
4. 按下表区分证据。历史 `upstream_status_code` 可能含推断值。新增字段记录在对应网关结构化日志中，不回填历史数据。工单诊断仅在 V1 启用时读取当前配置模型的最新有效探测。要判断过去的故障，仍需核对发生时的记录。

| 证据 | 可得结论 |
| --- | --- |
| Chat 上游尝试记录了 `observed_upstream_http=502` | 该次尝试从下一跳收到了 502。继续检查是否重试成功，无法据此指向最终模型厂商 |
| `attempt_result=transport` | 传输阶段失败。继续检查连接、超时、取消及代理日志，不推断收到上游 HTTP 响应 |
| 路由或选取账号失败，未发起上游请求 | 检查网关路由、可用账号和分组配置 |
| `wire_http=200` 且 `logical_status` 为错误 | 已开始响应后发生流内错误，需查终止事件和已输出内容 |
| 只有客户端 502 或边缘错误页 | 对照边缘、入口和网关记录，证据不足时保留未知 |

## 本地回归

在仓库根目录执行，使用本地模拟数据。无需生产凭据。

```sh
(cd backend && go test -tags=unit ./internal/service ./internal/handler ./internal/repository -run 'Test(ChannelMonitor|SupportTicketAI|SupportTicketDiagnostic|RawChatTTFT|ForwardAsRawChatCompletions|ForwardAsChatCompletions|OpenAIResponsesTTFT|OpsErrorLogger|LogOpsStreamError|HandleChatStreamingResponse|OpenAIChat|ChatCompletions)' -count=1)
(cd frontend && pnpm exec vitest run src/utils/__tests__/channelHealth.spec.ts src/views/user/__tests__/ChannelStatus src/components/user/__tests__/Monitor src/features/channel-monitor-v2 src/i18n/__tests__/localeKeyCompleteness.spec.ts src/api/__tests__/channelMonitorV2.spec.ts)
(cd frontend && pnpm exec vue-tsc --noEmit)
```

补充验收场景如下。

- 设置 Flash 成功且流量远高于 Pro，给 Pro 注入低于门槛、刚好达到门槛和全部忽略的错误。依次检查样本不足提示、分组关注、清除提示。点击 Pro 时，错误查询只覆盖所选分组、模型和时间窗。
- 用模拟 SSE 先返回角色帧，再返回推理或正文。验证延迟只写入一次，只有结束帧时为空。分别检查直通、Responses 转 Chat 和 Anthropic 转 Chat。
- 为两个用户设置相同 ID，分别写入失败、已恢复重试和用量记录。验证用户隔离及别名匹配。给 Pro 写入较新的成功探测，旧失败应消失。禁用监控、切换至 V2 或移除 Pro 后，工单不得继续引用旧探测。

## 可复制的 Codex 开发提示词

> 在独立分支检查当前仓库的 V1/V2 监控、Chat 流式计时、Ops 和工单诊断。先用模拟数据复现 Flash 正常但 Pro 返回 502，按本文状态表写失败测试，再做最小修复。统一主模型和附加模型的聚合、过期与未知状态，验证低流量模型不会被分组平均值掩盖。区分完整探测耗时、首个有效输出与首段可见正文。按用户关联请求 ID，区分实收上游响应、传输失败、流内错误及已恢复重试。补齐中英文文案和无 ID 排查路径。运行本文回归命令，列出结果及未覆盖范围。保持计费、重试和权限边界，不连接生产服务，不部署或合并。
