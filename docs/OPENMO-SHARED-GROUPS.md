# OpenMo 共享群

## 接入与权限

客户端直接访问 `https://openmo.dev/api/v1/openmo/groups`。下表的路径相对该前缀，根路径不加尾斜杠。携带本人桌面会话或含 `profile devices` 权限的移动会话。使用 Bearer 认证，API Key、网页登录 JWT 和中转设备凭证均不可用。用户 ID 一律为十进制字符串，群、伙伴、邀请和消息 ID 均为 UUID。响应直接返回 JSON，错误码在 `error.code`。限流时尊重 Retry-After。

共享群与电脑本机群独立。只有活跃成员能读取共享群，读取范围从最近一次入群之后开始。消息序号在群内递增。成员离开时该成员的伙伴一并移出。群主可以移出其他成员或伙伴，不能代用、编辑其他人的伙伴。移出后须由群主创建新邀请才能重新加入。群主只能解散自己的群。

只允许伙伴所属用户主动请求自己的伙伴发言。普通文字中的 @ 提及不会触发模型、计费、工具、桌面远控或后台任务。发言时服务端再次校验群、成员、伙伴及其所属用户。共享群服务不执行模型推理，也不请求或保存模型密钥。上线前应明确告知用户，群内消息由官网存储，参与者可主动让自己的模型读取可见消息并发言。禁止自动上传本机群、文件、私聊、伙伴私有提示词和日志。

## 客户端调用

| 操作 | 请求 | 核心字段 |
| --- | --- | --- |
| 建群、列表 | POST 或 GET 根路径 | 创建传 name，返回 group_id。列表返回 user_id 和 groups，包含 next_seq、last_read_seq、unread_count、last_message、revision、成员和伙伴数量。 |
| 详情、改名 | GET 或 PATCH /{id} | 详情包含 members、companions。修改传 name 和 expected_revision，冲突后刷新。 |
| 解散 | POST /{id}/dissolve | 需显式 confirm=true。 |
| 创建和查看邀请 | POST 或 GET /{id}/invites | expires_in_hours 默认 24，范围 1–168。max_uses 默认 1，范围 1–200。仅创建时返回 url。列表仅返回可用邀请的元数据。 |
| 撤销邀请 | DELETE /{id}/invites/{invite_id} | 仅群主可用。 |
| 预览、接受 | POST /api/v1/openmo/group-invites/preview 或 /api/v1/openmo/group-invites/accept（完整路径） | 从 `https://openmo.dev/g#<token>` 取片段，校验为 43 个 Base64URL 字符，仅在 JSON 正文传 token。先显示预览，再由用户确认。接受返回 group_id。 |
| 退出或移出 | DELETE /{id}/members/{user_id} | 普通成员只能退出。 |
| 添加伙伴 | POST /{id}/companions | 提交 local_bot_id、name 和可选 avatar、avatar_color、description。返回 companion_id。其他人看不到 local_bot_id。 |
| 修改或移出伙伴 | PATCH 或 DELETE /{id}/companions/{companion_id} | 编辑提交完整公开资料，不可改所属用户或本机绑定。 |
| 发言 | POST /{id}/messages | 提交 client_msg_id、sender_kind、content_text。human 无伙伴 ID，companion 须传 sender_companion_id。重试时复用原 ID 和原文，成功返回消息。 |
| 读取消息 | GET /{id}/messages | 默认最近 50 条。用 after_seq 追新或 before_seq 翻旧，两者互斥。limit 范围 1–100。返回 messages、has_more、next_seq、revision。列表始终升序。追新按本页最后一条 seq 继续，不能直接跳到群内最大序号。 |
| 已读 | POST /{id}/read | 提交实际看过的 seq，进度只能前进。 |

请求体上限为 16 KiB，消息最多 8000 字符且不超过 12000 UTF-8 字节。每人最多创建 20 个活跃群，最多同时参加 100 个群。每群最多 50 人，每人每群最多 5 位伙伴。伙伴头像仅支持预设或单个受支持的图符。未提供公开用户名或用户名疑似邮箱时使用账号编号。

## 部署与验收

- 备份数据库并应用 `291_openmo_shared_groups.sql`。复用现有 PostgreSQL、Redis 与官网 HTTPS 入口。代理需将 `/g`、`/api/v1/openmo/groups`、`/api/v1/openmo/group-invites` 及其子路径交给同一新版官网服务，禁止缓存、记录认证头和请求正文。邀请落地页不加载第三方脚本，复制后由用户粘贴进客户端。
- 注销账号时，在原注销事务内撤销本人邀请、退出参与的群、移除本人伙伴并解散本人创建的群。历史消息可能保留。回滚应用时保留群表，停用写入，核对回滚期间产生的注销记录后再恢复。
- 使用两个隔离账号验证邀请过期和撤销、重新入群、伙伴归属、消息翻页、断网重试和清理。确认群主也不能冒用成员伙伴，@ 他人的伙伴不会发起任何模型请求。客户端更新前，已有版本不会显示共享群入口。
