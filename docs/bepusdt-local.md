# BEpusdt 内置收款

适用于固定地址收 USDT 的余额充值和套餐购买。Sub2API 自己创建订单、监听主网转账并发放余额或套餐。参考 [BEpusdt 的订单匹配流程](https://github.com/v03413/BEpusdt/blob/8a91be6a155c28cc07db18aaad0ecd06aae71582/docs/api/how-it-works.md)，复用本项目的只读链上校验、支付订单和发放流程。所有网络默认关闭。

## 配置

1. 升级前备份 PostgreSQL，启动时运行迁移 `286_bepusdt_local.sql`。所有应用和任务进程使用相同、显式设置的 `TOTP_ENCRYPTION_KEY`（32 字节，64 个十六进制字符）。已有固定密钥请沿用并妥善备份。至少一个进程需运行后台任务。
2. 在「系统设置 → 支付设置」打开支付总开关。要充值余额时也需允许余额充值。找到「BEpusdt 内置收款」，每次选择一个网络。
3. 填写专用的主网收款地址和可信的公网 HTTPS 节点。每个网络一个地址，严禁与外部收银台、归集钱包或其他收款服务复用。只需要公钥地址，不要输入钱包私钥或助记词。
4. 勾选「允许新订单」，核对网络、代币合约与地址，保存并按提示完成管理员二次验证。保存时会检查主网和转账事件查询能力。节点 URL 和 API Key 加密保存，后台不回显。两项都留空沿用旧配置，更新节点时要一起重填凭据。
5. 在充值中心选择内置 USDT，确认仅有已启用且健康的网络。上线前用自有钱包小额验证收款码、实际到账、订单记录和入账余额。停用外部 BEpusdt 前，保留其服务及回调直至旧订单结清。

| 网络 | 节点要求 | 到账核对 |
| --- | --- | --- |
| TRON · TRC20 | [TronGrid](https://developers.tron.network/reference/get-trc20-transaction-info-by-account-address) 兼容根地址，如 `https://api.trongrid.io`，按需填写 `TRON-PRO-API-KEY` | 主网创世块、已固化区块、[成功交易收据](https://developers.tron.network/reference/gettransactioninfobyid-1)及 Transfer 日志 |
| Ethereum、Polygon PoS、BNB Smart Chain、Arbitrum One、X Layer、Plasma | 对应主网的 [EVM JSON-RPC](https://ethereum.org/developers/docs/apis/json-rpc/) 完整地址，包括服务商分配的路径或令牌 | 链 ID、区块深度、收据、Transfer 日志和主链区块时间。BNB Smart Chain 还要求支持 finalized |

EVM 节点需要支持 `eth_chainId`、`eth_getBlockByNumber`、`eth_blockNumber`、`eth_getLogs`、`eth_getTransactionReceipt`。TRON 的普通 EVM RPC 不能替代 TronGrid 兼容接口。TRON 未填写 API Key 时会主动放慢请求。公共节点仍可能限流，正式收款建议使用带额度的节点。每条链仅匹配设置页展示的合约。单节点的链上数据依赖所选服务商，请使用可信节点。

## 付款与核对

- 订单按 1 USDT 对应 1 USD 报价。正常应用现有充值倍率、赠金、折扣和手续费。系统在报价上增加 `0.000001` 至 `0.009999` USDT 的识别尾数，尾数不计入余额。报价 2.25 时，页面可能显示 `2.251108 USDT`，钱包必须让收款地址实收完整的 `2.251108`。
- 二维码只包含地址。用户应选择正确的网络和代币，复制完整六位小数金额，单笔支付并另付手续费。不要从会自动扣除提现费或限制小数位的平台转账。一个交易哈希只认一单，请勿批量合并支付。
- 平台按收款地址、网络、合约、精确金额、区块时间匹配。以区块时间落在订单创建后、到期或取消前为准。关闭页面不影响后台核对。未付款可从「我的订单」重新打开收款码。付款后请勿取消或重复转账。
- 有在途订单时约每 15 秒检查一次，空闲网络约每分钟检查一次。节点异常或长时间没有成功检查时暂停接新单，恢复后继续核对。确认数影响到账时长。TRON 对已过期的订单额外保留约 30 分钟的索引核对时间，不延长付款期限。
- 关闭网络后继续处理原订单，核对完才能换地址。同一地址和网络的精确金额保留至原到期时间后至少 24 小时。节点故障时可先关闭新订单，保留原地址并替换节点，等候补扫。
- 金额不符、拆单、超时到账、转错网络等情况需人工核对。可从后台订单详情读取网络、精确金额、地址和已绑定的 TxID。已收款但发放失败时，核对凭证后用原订单重试发放。内置模式只读链上数据，不执行转账、自动归集或链上退款。

## 维护和回滚

内置渠道使用 `bepusdt_local`。客户端向 `POST /api/v1/payment/orders` 提交 `payment_type` 和 `usdt_chain`，从返回的 `usdt_invoice` 读取 `chain`、`address` 和字符串 `amount`。恢复时以当前登录用户的订单详情为准。内置订单不接收支付网关回调。旧 `bepusdt` 渠道的下单、回调和查账方式保持不变。

若需要回退，先停用内置渠道并核清在途订单。已有配置、订单或审计记录时只回退程序，保留新表。仅在从未配置和使用的空安装中，停机后可执行 `backend/migrations/rollback/286_bepusdt_local.sql`。
