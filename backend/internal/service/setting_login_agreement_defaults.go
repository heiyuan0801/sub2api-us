package service

const defaultTermsOfServiceMD = `# Terms of Service / 服务条款

> **Notice / 提示**: By registering an account, signing in, topping up credits, or calling any API endpoint provided by this Platform, you agree to be legally bound by these Terms of Service and all referenced policies (including the [Privacy & Zero Data Retention Policy](/privacy), [Refund Policy](/refund-policy), and [Acceptable Use Policy](/legal/usage-policy)).
>
> **中文说明**：当您注册账户、登录平台、购买预付额度或调用本平台提供的任何 API 接口时，即表示您已完整阅读、理解并同意受本《服务条款》及所有引用政策（包括《隐私与零数据留存政策》《退款政策》及《使用政策》）的法律约束。

---

## English Version

### 1. Service Scope & Account Eligibility

1.1 **Unified AI API Gateway**: This Platform operates a developer-focused commercial AI API gateway providing unified protocol compatibility (including OpenAI, Anthropic, and Gemini compatible endpoints), usage accounting, API key access controls, and billing management.

1.2 **Eligibility**: You must be at least 18 years old (or the age of legal majority in your jurisdiction) and possess full legal capacity to enter into binding contracts. If you use this Platform on behalf of a company or organization, you represent and warrant that you are authorized to bind that entity to these Terms.

1.3 **Account & API Key Security**: You must provide accurate, up-to-date registration and billing information. You are solely responsible for safeguarding your login credentials, two-factor authentication (TOTP/Passkeys), and all API keys issued under your account. You must notify support immediately upon suspecting any unauthorized access or key compromise.

### 2. Product Usage Rules & Acceptable Use

2.1 **Lawful & Compliant Use**: You may use this Platform solely for lawful commercial, research, or personal development purposes in full compliance with applicable local, national, and international laws, regulations, and export controls.

2.2 **Prohibited Content & Activities**: You must not use this Platform or any routed AI model to generate, distribute, facilitate, or support:
- Illegal, fraudulent, deceptive, defamatory, or infringing content;
- Child sexual exploitation or abuse material (CSAM), extreme violence, self-harm promotion, or terrorism;
- Malware, exploit development, phishing, credential stuffing, unauthorized network intrusion, or cyberattacks;
- Unauthorized scraping or unlawful processing of personal data in violation of privacy rights or intellectual property rights.

2.3 **Technical Integrity & Fair Usage**: You must not:
- Circumvent, disable, or tamper with rate limits, concurrency controls, spending caps, quota restrictions, billing metering, or regional/ACL safeguards;
- Engage in multi-account farming to abuse trial credits, promotional coupons, or referral programs;
- Launch denial-of-service (DDoS) attacks, unauthorized load/penetration testing, or reverse-engineer, decompile, or disrupt gateway or upstream infrastructure;
- Resell, sublicense, or share account credentials in a manner that obscures end-user compliance or violates platform quotas.

2.4 **Upstream Model Provider Policies**: All API requests routed through this Platform must also comply with the published acceptable use policies of the underlying upstream AI model providers. Additional rules are set out in our [Acceptable Use Policy](/legal/usage-policy).

### 3. Billing, Credits, Pricing & Refunds

3.1 **Transparent Pricing**: Model rates (per-million-token input/output/cache pricing, per-request rates, and group multipliers) are published openly on this Platform and billed transparently in real time based on metered usage.

3.2 **Prepaid Credits & Subscriptions**: Access is funded through prepaid account balances and/or subscription plans. Prepaid credits are deducted automatically as API calls are fulfilled. Unless otherwise required by law or stated at checkout, balances are non-transferable between accounts and carry no cash value outside eligible refunds.

3.3 **Payments, Taxes & Merchant of Record**: Payments are processed securely through PCI-compliant third-party payment processors (such as Stripe, Airwallex, or regional payment rails) or an authorized Merchant of Record where applicable. Applicable VAT, GST, or sales taxes are calculated and collected according to checkout disclosures and your billing jurisdiction. Electronic Payment Receipts are available in your account console.

3.4 **Refund Policy**: Refund eligibility for unused prepaid credits, duplicate charges, and partial refunds is strictly governed by our [Refund Policy](/refund-policy). Consumed API credits, promotional/bonus credits, and balances linked to Terms violations are non-refundable.

### 4. Data Privacy & Zero Data Retention (ZDR)

4.1 **Zero Data Retention for Inference Payloads**: This Platform operates as a privacy-first pass-through API gateway. API prompts, system instructions, tool payloads, and model completions are streamed in memory and are **not** stored in persistent logs, nor used to train, fine-tune, or build AI models.

4.2 **Minimal Operational & Billing Metadata**: To ensure accurate billing, rate-limit enforcement, security protection, and support diagnostics, this Platform records minimal non-content metadata only (such as timestamps, model ID, API key reference, token counts, billed USD amount, HTTP status, latency, traceable Request IDs, and transient IP/ACL security telemetry).

4.3 **Full Privacy Disclosures & Rights**: Complete data handling disclosures and GDPR self-service controls (account data export and permanent deletion) are detailed in our [Privacy & Zero Data Retention Policy](/privacy).

### 5. Service Availability, Disclaimers & Limitation of Liability

5.1 **"AS IS" and "AS AVAILABLE" Basis**: TO THE MAXIMUM EXTENT PERMITTED BY APPLICABLE LAW, THIS PLATFORM AND ALL API SERVICES ARE PROVIDED STRICTLY ON AN "AS IS" AND "AS AVAILABLE" BASIS WITHOUT WARRANTIES OF ANY KIND, WHETHER EXPRESS, IMPLIED, OR STATUTORY, INCLUDING IMPLIED WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE, TITLE, NON-INFRINGEMENT, OR UNINTERRUPTED, ERROR-FREE OPERATION.

5.2 **AI Output Disclaimer**: Artificial intelligence models are probabilistic and may produce inaccurate, incomplete, biased, or unintended outputs. This Platform makes no representation or warranty regarding the accuracy, reliability, legality, or suitability of AI-generated content. You are solely responsible for independently evaluating and verifying all outputs before relying on them in production, medical, legal, financial, or safety-critical contexts.

5.3 **Upstream Dependencies & Force Majeure**: This Platform routes traffic to third-party upstream AI providers and relies on global cloud and network infrastructure. We are not liable for delays, rate-limiting, model deprecations, content filtering, service outages, scheduled maintenance, network failures, payment rail disruptions, or force majeure events beyond our reasonable control.

5.4 **Limitation of Liability**: TO THE MAXIMUM EXTENT PERMITTED BY LAW, IN NO EVENT SHALL THIS PLATFORM, ITS OPERATORS, AFFILIATES, OR LICENSORS BE LIABLE FOR ANY INDIRECT, INCIDENTAL, SPECIAL, CONSEQUENTIAL, EXEMPLARY, OR PUNITIVE DAMAGES, OR ANY LOSS OF PROFITS, REVENUE, DATA, GOODWILL, OR BUSINESS INTERRUPTION, ARISING OUT OF OR RELATED TO YOUR USE OF THE SERVICE. OUR TOTAL AGGREGATE LIABILITY FOR ALL CLAIMS UNDER THESE TERMS SHALL NOT EXCEED THE ACTUAL FEES PAID BY YOU TO THIS PLATFORM DURING THE TWELVE (12) MONTHS IMMEDIATELY PRECEDING THE EVENT GIVING RISE TO THE CLAIM (OR USD $100 IF NO FEES WERE PAID), OR THE MINIMUM AMOUNT PERMITTED BY APPLICABLE LAW.

### 6. User Breach, Enforcement & Indemnification

6.1 **Immediate Enforcement Remedies**: If we determine or reasonably suspect that you have violated these Terms, our Acceptable Use Policy, applicable laws, or engaged in payment fraud, abuse, or bad-faith chargebacks, we reserve the right—immediately and without prior notice—to throttle traffic, block specific models or IPs, revoke API keys, freeze balances under investigation, and suspend or permanently terminate your account.

6.2 **No Refund Upon Violation & Chargeback Policy**: Fees or credits consumed in connection with prohibited conduct, abuse, or confirmed fraud are non-refundable. Initiating an unauthorized or bad-faith payment dispute or chargeback after consuming API credits constitutes a material breach of these Terms; we reserve the right to immediately suspend the account, revoke all keys, claw back disputed or bonus credits, and submit complete usage logs, billing receipts, and authorization records to the payment processor or card network.

6.3 **Full Accountability for Account Activity**: You bear full legal and financial responsibility for all API requests, prompts, downstream applications, and costs incurred under your account and API keys, whether initiated by you, your employees, your end users, or any third party who obtained access through your negligence.

6.4 **Indemnification**: You agree to defend, indemnify, and hold harmless this Platform, its operators, officers, employees, and affiliates from and against all third-party claims, regulatory actions, upstream provider penalties, liabilities, damages, losses, and reasonable legal fees arising out of or relating to: (a) your breach of these Terms or any incorporated policy; (b) your violation of any law or third-party right (including intellectual property or privacy rights); or (c) any content, application, or service you transmit or build using this Platform.

### 7. Intellectual Property, Modifications & Dispute Resolution

7.1 **Ownership of Inputs & Outputs**: As between you and this Platform, you retain all rights, title, and interest in your input prompts and the outputs generated for you through the API, subject to applicable law and upstream model provider terms.

7.2 **Platform Intellectual Property**: All software, gateway architecture, user interfaces, documentation, trademarks, and branding associated with this Platform remain the exclusive property of this Platform and its licensors. No license is granted except the limited, revocable, non-exclusive right to access and use the API in accordance with these Terms.

7.3 **Modifications to Terms**: We may update these Terms from time to time to reflect service, regulatory, or compliance changes. For material updates, we will provide advance notice via the website, email, or an updated effective date. Continued access or API use after the effective date constitutes binding acceptance of the revised Terms.

7.4 **Dispute Resolution & Governing Law**: In the event of any dispute arising from these Terms or the service, both parties agree to first attempt amicable resolution in good faith by contacting our official support channels. If unresolved, disputes shall be governed by and resolved in accordance with the applicable laws of the operating jurisdiction, without regard to conflict-of-law principles, except where mandatory consumer protection laws require otherwise.

---

## 简体中文版本

### 1. 服务范围与账户资格

1.1 **统一 AI API 网关服务**：本平台提供面向开发者与企业的商业 AI API 网关服务，涵盖统一协议兼容（包括 OpenAI、Anthropic、Gemini 兼容接口）、实时用量计量、API 密钥访问控制与账单管理功能。

1.2 **账户资格**：您必须年满 18 周岁（或达到您所在司法管辖区的法定成年年龄）并具备完全民事行为能力。如您代表企业或其他法律实体使用本平台，即声明并保证您已获得充分授权，可代表该实体接受本条款的约束。

1.3 **账户与 API 密钥安全**：您须提供真实、准确的注册及账单信息，并对登录凭据、双因素认证（TOTP/Passkey）及账户下签发的所有 API 密钥承担全部保密责任。如发现任何未经授权的使用或密钥泄露，请立即吊销相关密钥并联系技术支持。

### 2. 产品使用规则与可接受使用规范

2.1 **合法合规使用**：您仅可将本平台用于合法的商业、研发或个人开发用途，并须严格遵守所有适用的当地、国家及国际法律法规与出口管制要求。

2.2 **禁止的内容与行为**：严禁利用本平台或经由本平台路由的任何 AI 模型生成、传播、协助或从事以下行为：
- 任何违法犯罪、欺诈、误导、诽谤或侵犯他人合法权益的内容；
- 儿童性剥削与虐待内容（CSAM）、极端暴力、鼓吹自残或恐怖主义相关内容；
- 恶意软件开发、漏洞利用、网络钓鱼、撞库攻击、未授权渗透或任何网络攻击行为；
- 未经授权抓取或非法处理他人个人数据，或侵犯第三方著作权、商标权、商业秘密等知识产权。

2.3 **技术安全与公平使用**：您不得从事以下行为：
- 绕过、规避或篡改速率限制、并发控制、消费上限、配额规则、计费统计或地区/访问控制（ACL）限制；
- 通过批量注册或操纵多账户恶意套取体验额度、优惠券或邀请返利；
- 发起拒绝服务攻击（DDoS）、未经书面授权的压力测试或渗透测试，或对网关及上游基础设施进行逆向工程、反编译或破坏；
- 以规避合规审查、隐匿最终用户或突破平台配额为目的进行未授权账号共享或滥用转售。

2.4 **遵守上游模型服务商规范**：通过本平台调用的所有请求同时受对应上游 AI 模型服务商使用政策的约束。详细禁止事项请参阅《[使用政策](/legal/usage-policy)》。

### 3. 计费、预付额度、定价与退款

3.1 **公开透明费率**：各模型的计费标准（每百万输入/输出/缓存 Token 单价、按次计费单价及分组倍率）均在本平台公开展示，并按实际用量实时精准扣费。

3.2 **预付额度与订阅套餐**：服务通过预付账户余额及/或订阅套餐结算。API 请求完成后系统自动扣除对应费用。除适用法律另有强制规定或结账页面明确说明外，账户余额不可跨账号转让，且除符合条件的退款外不具现金兑付价值。

3.3 **支付结算、税务与收据**：支付交易由符合 PCI 安全标准的第三方支付机构（如 Stripe、Airwallex 或区域支付通道）或适用情况下的 Merchant of Record（记录商户）安全处理。适用增值税（VAT）、消费税（GST）或销售税将依据结账说明及您所在司法管辖区计算收取。您可随时在用户控制台下载电子付款收据（Payment Receipt）。

3.4 **退款政策**：未使用预付余额、重复扣款及部分退款的资格与自助申请流程均受本平台《[退款政策](/refund-policy)》约束。已消耗的 API 额度、赠送/促销额度及涉及违约或欺诈的资金不予退款。

### 4. 数据隐私与零数据留存（ZDR）

4.1 **推理内容零数据留存**：本平台坚持隐私优先的透传 API 网关架构。您的 API 提示词（Prompts）、系统指令、工具调用载荷及模型输出内容仅在内存中流式处理，**不持久化写入日志**，且绝不用于 AI 模型训练、微调或数据集构建。

4.2 **最小化计费与安全元数据**：为保障精准计费、限流防护、安全风控与工单排障，本平台仅记录必要的非内容类元数据（包括时间戳、模型 ID、API 密钥标识、Token 用量、USD 扣费金额、HTTP 状态码、延迟、可追踪请求 ID 及短期 IP/ACL 防滥用遥测信息）。

4.3 **完整隐私说明与数据权利**：关于数据处理的完整说明及 GDPR 自助权利（账户数据导出与永久注销），请参阅《[隐私与零数据留存政策](/privacy)》。

### 5. 服务可用性、免责声明与责任限制

5.1 **按“现状”与“可用”提供**：在适用法律允许的最大范围内，本平台及所有 API 服务均按“现状（AS IS）”和“可用（AS AVAILABLE）”基础提供，不附带任何明示、默示或法定的担保，包括但不限于适销性、特定用途适用性、不侵权以及服务持续不中断或完全无错误的担保。

5.2 **AI 生成内容免责**：人工智能模型基于概率生成输出，可能存在不准确、不完整、偏差或非预期结果。本平台不对 AI 生成内容的准确性、可靠性、合法性或适用性作出任何保证。在将输出结果用于生产环境或医疗、法律、金融、安全关键决策前，您须自行独立审查与核实。

5.3 **上游依赖与不可抗力免责**：本平台依赖第三方上游模型服务商、全球云设施与网络链路。因上游服务商故障、限流、模型下线或策略变更、计划维护、网络波动、支付通道中断或不可抗力导致的服务延迟或中断，本平台不承担赔偿责任。

5.4 **责任限制**：在适用法律允许的最大范围内，本平台及其运营方、关联方与许可方不对任何间接损失、附带损失、特殊损失、衍生损失、惩罚性赔偿或利润、收入、数据、商誉及业务中断损失承担责任。本平台在任何情形下就本条款及服务承担的累计赔偿责任总额，最高不超过引发争议事件前十二（12）个月内您实际向本平台支付的服务费用总额（若未支付费用则为 100 美元），或适用法律允许的最低限度。

### 6. 用户违约责任、违规处理与赔偿

6.1 **立即处置权利**：如本平台判定或有合理理由怀疑您违反本条款、使用政策或适用法律法规，或存在支付欺诈、滥用接口或恶意拒付行为，本平台有权在不提前通知的情况下立即采取限流、封禁特定模型或 IP、吊销 API 密钥、冻结待核查余额、暂停服务或永久终止账户等措施。

6.2 **违约不予退款与恶意拒付处理**：因违规使用、滥用或确认欺诈行为产生的已消耗额度及关联费用不予退还。在消耗 API 额度后发起未经授权或恶意支付争议/拒付（Chargeback）属于严重违约，本平台有权立即暂停账户、吊销全部密钥、追回争议及赠送额度，并向支付机构或卡组织提交完整的调用记录、账单收据与授权凭证。

6.3 **账户下全部行为的完全责任**：您对您账户及名下所有 API 密钥发起的全部调用请求、传输内容、下游应用行为及产生费用承担全部法律与财务责任，无论该等行为是由您本人、您的员工、您的终端用户，还是因您保管不善获取访问权限的第三方所实施。

6.4 **损害赔偿与免责保障**：因以下情形引起或与之相关的任何第三方索赔、监管处罚、上游服务商追责、直接损失及合理律师费与维权支出，您同意为本平台及其运营方、雇员与关联方提供抗辩、全额赔偿并使其免受损害：（a）您违反本条款或任何引用政策；（b）您违反任何适用法律法规或侵犯第三方合法权益（包括知识产权或隐私权）；（c）您通过本平台传输、开发或提供的任何内容、应用或服务。

### 7. 知识产权、条款变更与争议解决

7.1 **输入与输出权利归属**：在您与本平台之间，在适用法律及上游模型服务商条款允许的范围内，您保留对您提交的输入内容及通过 API 为您生成的输出内容所享有的权利。

7.2 **平台知识产权**：本平台相关的软件代码、网关架构、界面设计、文档、商标及品牌标识等一切知识产权均归本平台及其许可方独占所有。除本条款明确授予的有限、可撤销、非独占 API 使用许可外，未向您转让或授予任何其他知识产权许可。

7.3 **条款更新与通知**：我们可能因业务演进、法规变化或合规要求不时更新本条款。对于重大变更，我们将通过网站公告、邮件通知或更新生效日期等方式提前告知。您在更新生效后继续访问或调用 API，即视为接受修订后的条款。

7.4 **争议解决与适用法律**：因本条款或本服务产生的任何争议，双方应首先通过官方支持渠道友好协商解决；协商不成的，应依据平台运营主体所在司法管辖区的适用法律（不适用冲突法原则）处理，但消费者所在法域的强制性法律另有规定的除外。
`

const defaultUsagePolicyMD = `# Acceptable Use Policy / 使用政策

> This Acceptable Use Policy ("AUP") forms an integral part of our [Terms of Service](/legal/terms). Every account holder, developer, and downstream integration using this Platform must comply with these rules at all times.
>
> 本《使用政策》构成《[服务条款](/legal/terms)》不可分割的组成部分。所有账户持有人、开发者及下游集成应用在使用本平台期间均须持续遵守本政策。

---

## English Version

### 1. Core Principles

This Platform is built for lawful, responsible software development, productivity, research, and commercial AI applications. You are responsible for implementing reasonable safeguards in your own applications so that your end users cannot misuse API traffic routed through your API keys.

### 2. Strictly Prohibited Content & Activities

You must never use this Platform to generate, process, distribute, or facilitate:
- **Child Exploitation & Abuse**: Any content depicting, promoting, or facilitating child sexual abuse material (CSAM) or child sexual exploitation and abuse (CSAE).
- **Violence, Terrorism & Weapons**: Incitement to violence, terrorist propaganda, or actionable instructions for creating chemical, biological, radiological, nuclear (CBRN), or other dangerous weapons.
- **Self-Harm**: Content encouraging, instructing, or glorifying suicide or self-injury.
- **Cyberattacks & Malicious Code**: Creation or deployment of malware, ransomware, exploits, phishing kits, credential stuffing, vulnerability scanning against unauthorized targets, or denial-of-service attacks.
- **Fraud, Scams & Financial Crime**: Payment fraud, identity theft, money laundering, deceptive impersonation, social engineering scams, or unlicensed financial manipulation.
- **Illegal Goods & Regulated Harm**: Trafficking or unlawful promotion of controlled substances, illegal weapons, counterfeit documents, or other illicit goods and services.
- **Harassment & Privacy Violations**: Targeted harassment, non-consensual intimate imagery, doxxing, stalking, or unlawful collection/processing of sensitive personal data without legal basis.
- **Intellectual Property Infringement**: Systematic piracy, copyright circumvention, trademark counterfeiting, or unauthorized trade secret misappropriation.

### 3. Technical Security & Fair Usage Rules

To preserve gateway stability and fair access for all customers, you must not:
- Bypass or tamper with RPM/TPM rate limits, concurrency caps, spend limits, IP allowlists, or billing metering;
- Create or automate multiple accounts to harvest free trial credits, promo codes, or referral bonuses;
- Conduct automated vulnerability scanning, penetration testing, or high-volume stress testing without prior written authorization;
- Attempt to extract upstream credentials, probe internal routing infrastructure, or reverse-engineer gateway controls;
- Resell, pool, or share API credentials in a manner that hides abusive downstream traffic or violates platform terms.

### 4. High-Risk Decisions & Human Oversight

AI model outputs are probabilistic and can contain errors. You must not deploy unverified AI outputs as the sole basis for high-risk decisions—including medical diagnosis or treatment, legal counsel, credit/employment eligibility, law enforcement, or safety-critical industrial/autonomous control—without appropriate qualified human review and clear end-user disclosures.

### 5. Upstream AI Provider Compliance

Requests routed through this Platform are fulfilled by upstream commercial AI model providers. You must also comply with each upstream provider's acceptable use policies and safety guidelines. Violation of an upstream provider's policy may result in immediate filtering or account termination.

### 6. Monitoring, Abuse Reporting & Enforcement

- **Privacy-Preserving Telemetry**: In line with our [Privacy & Zero Data Retention Policy](/privacy), we monitor non-content operational signals (such as anomalous request rates, error patterns, billing anomalies, and security telemetry) to detect abuse without storing prompt contents.
- **Reporting Abuse**: If you observe misuse or security vulnerabilities involving this Platform, please report them immediately via our [Support](/support) channels.
- **Enforcement Actions**: Violations may result in immediate rate limiting, model restrictions, API key revocation, suspension, permanent termination without refund of violation-related credits, and reporting to competent authorities where required by law.

---

## 简体中文版本

### 1. 核心原则

本平台旨在支持合法、负责任的软件研发、效率工具、学术研究及商业 AI 应用。您有责任在自身产品中落实合理的安全防护与内容审核机制，防止终端用户通过您的 API 密钥滥用本平台服务。

### 2. 严禁的内容与行为

严禁利用本平台生成、处理、传播或协助任何以下内容或活动：
- **儿童性剥削与虐待**：任何涉及、宣扬或协助儿童色情及儿童性剥削（CSAM/CSAE）的内容；
- **暴力、恐怖主义与危险武器**：煽动暴力、传播恐怖主义或提供生化、核辐射（CBRN）及其他危险武器的可操作制造指引；
- **自杀与自残**：鼓励、教唆、美化或指导自杀与自残行为；
- **网络攻击与恶意代码**：编写或传播恶意软件、勒索病毒、漏洞利用程序、钓鱼模板、撞库工具、对未授权目标进行渗透扫描或发起拒绝服务攻击；
- **欺诈与金融犯罪**：支付欺诈、身份盗窃、洗钱、虚假冒充、社会工程学诈骗或非法金融操纵；
- **违禁品与非法交易**：非法推广或协助交易管制药品、非法武器、伪造证件或其他违法商品与服务；
- **骚扰与侵犯隐私**：针对性骚扰、未经同意的私密影像、人肉搜索（Doxxing）或无合法依据收集处理敏感个人信息；
- **侵犯知识产权**：大规模盗版、绕过版权保护、假冒商标或窃取商业秘密。

### 3. 技术安全与公平使用规范

为维护平台整体稳定性与全体用户的公平体验，您不得：
- 绕过或篡改 RPM/TPM 速率限制、并发上限、消费额度、IP 白名单或计费计量机制；
- 批量创建或使用自动化工具注册多账户以套取体验额度、优惠码或推广返利；
- 未经事先书面授权发起自动化漏洞扫描、渗透测试或高并发压力测试；
- 试图窃取上游凭据、探测内部路由架构或对网关控制逻辑进行逆向工程；
- 以隐匿滥用流量或规避平台合规管控为目的转售、拼车或共享 API 密钥。

### 4. 高风险决策与人工复核

AI 模型输出具有概率不确定性，可能出现错误或幻觉。您不得在缺乏合格专业人员复核与充分用户提示的前提下，将未经核实的 AI 输出直接作为医疗诊疗、法律意见、信贷/雇佣审批、执法或安全关键控制等高风险场景的唯一依据。

### 5. 遵守上游模型服务商规范

经由本平台转发的请求由上游商业 AI 模型服务商处理，您同时须遵守对应上游服务商的可接受使用政策与安全准则。违反上游规则可能导致请求被拦截或账户被立即终止。

### 6. 合规监测、违规举报与处置

- **隐私保护型风控**：遵循《[隐私与零数据留存政策](/privacy)》，我们仅通过非内容类运行信号（如异常速率、错误模式、账单异常与安全遥测）识别滥用，不留存提示词正文；
- **违规与安全举报**：如发现任何滥用行为或安全漏洞，请立即通过[技术支持](/support)页面联系我们；
- **处置措施**：一经发现违规，平台有权立即实施限流、限制特定模型、吊销 API 密钥、暂停或永久封禁账户（违规相关费用不予退还），并在法律要求时依法向监管或执法机关报告。
`

const defaultSupportedRegionsMD = `# Supported Regions & Compliance / 支持的国家和地区

> This document describes geographic availability, sanctions restrictions, and regional compliance responsibilities for using this Platform.
>
> 本文件说明本平台的全球服务可用范围、制裁与受限司法管辖区限制及用户的本地合规义务。

---

## English Version

### 1. Global Availability

This Platform is generally available to developers, researchers, and businesses worldwide for lawful commercial and technical use, provided that access and payment processing are permitted under applicable international sanctions, export control regulations, local laws, and upstream AI model provider policies.

### 2. Restricted & Sanctioned Jurisdictions

In accordance with international sanctions regimes, payment network rules (including card schemes and global payment processors), and upstream AI provider restrictions, this Platform **does not** provide services to—and strictly prohibits registration, payment, or API access from—any individual, entity, or network located in, ordinarily resident in, or controlled by the government of:
- Comprehensively sanctioned or embargoed countries and territories, including **Cuba, Iran, North Korea, Syria**, and the **Crimea, Donetsk, and Luhansk** regions;
- Any additional countries, territories, or jurisdictions designated under applicable United Nations (UN), United States (OFAC), European Union (EU), United Kingdom (OFSI), or other mandatory sanctions and export control lists;
- Any individual or organization listed on restricted-party lists (such as the OFAC SDN List, BIS Entity List, EU Consolidated Sanctions List, or equivalent government watchlists).

### 3. Export Controls & No Circumvention

By accessing this Platform, you represent and warrant that:
1. You are not located in, organized under the laws of, or acting on behalf of any person or entity in a restricted or sanctioned jurisdiction;
2. You are not listed on any applicable government denied-party or sanctions list;
3. You will not use proxies, VPNs, shell entities, or third-party relays to circumvent geographic, sanctions, or payment restrictions.

### 4. Local Legal & Tax Compliance

Model availability, supported payment methods, and billing currencies may vary by region. You are solely responsible for ensuring that your integration, cross-border data transfers, content moderation, consumer disclosures, and local tax reporting comply with the laws of every jurisdiction in which you or your end users operate.

### 5. Regional Updates

We reserve the right to update supported or restricted jurisdictions at any time to comply with evolving legal mandates, sanctions designations, payment processor requirements, or upstream AI provider policies.

---

## 简体中文版本

### 1. 全球服务覆盖

本平台面向全球合法合规的开发者、科研人员及企业客户开放服务，前提是您的访问、调用及支付行为符合适用的国际制裁规范、出口管制法规、当地法律法规以及上游 AI 模型服务商的地区政策。

### 2. 受限与制裁司法管辖区

为遵守国际制裁法规、全球支付网络与卡组织合规要求以及上游模型服务商的地区限制，本平台**不向**以下地区或主体提供服务，且严禁其注册账户、完成支付或发起 API 调用：
- 受到全面经济制裁或贸易禁运的国家与地区，包括但不限于**古巴、伊朗、朝鲜、叙利亚**以及**克里米亚、顿涅茨克和卢甘斯克**地区；
- 联合国（UN）、美国（OFAC）、欧盟（EU）、英国（OFSI）或其他强制性制裁及出口管制清单所列明的其他受限国家、地区或司法管辖区；
- 被列入受限主体清单（如 OFAC SDN 清单、BIS 实体清单、欧盟综合制裁清单或同等政府管制名单）的任何自然人、机构或受其控制的实体。

### 3. 出口管制与禁止规避

您访问或使用本平台即声明并保证：
1. 您不位于任何受限或受制裁司法管辖区，亦非依据该等法域法律设立或代表受限主体行事；
2. 您未被列入任何适用的政府制裁或拒绝交易名单；
3. 您不会使用代理、VPN、空壳实体或第三方中转方式规避地区限制、制裁审查或支付风控。

### 4. 当地法律法规与税务合规

可用模型目录、支持的支付方式与结算币种可能因地区而异。您须自行确保您的应用集成、跨境数据传输、内容合规审核、终端用户告知及当地税务申报符合您及您终端用户所在司法管辖区的适用法律法规。

### 5. 地区覆盖调整

我们保留因法律法规更新、制裁清单变动、支付合作机构要求或上游模型服务商政策变化而随时调整支持或受限地区清单的权利。
`

const defaultServiceSpecificTermsMD = `# API & Billing Service-Specific Terms / 服务特定条款

> These Service-Specific Terms supplement the [Terms of Service](/legal/terms) and govern technical API metering, model routing, prepaid credits, subscriptions, rate limits, and payment settlement on this Platform.
>
> 本《服务特定条款》是对《[服务条款](/legal/terms)》的补充，专门规范本平台的 API 计量计费、动态路由、预付额度、订阅套餐、速率限制及支付结算规则。

---

## English Version

### 1. Usage Metering & Pricing Calculation

1.1 **Token & Per-Unit Metering**: API consumption is metered automatically per completed request based on the billing mode published in the Model Catalog:
- **Token-based models**: Billed per million input tokens, output tokens, and (where supported) prompt cache creation/read tokens;
- **Per-request / per-unit models**: Billed at the published per-request, per-image, per-second, or per-unit USD rate.

1.2 **Group Multipliers & Discounts**: Effective billed cost equals the base model rate multiplied by your assigned group multiplier and applicable pricing rules, calculated transparently in USD and displayed in your Usage dashboard.

1.3 **Failed Requests**: Requests rejected before upstream inference or failing due to verified platform-side gateway faults are not billed. Valid upstream inference calls that complete (including streamed responses interrupted by the client after partial token generation) are metered according to actual tokens processed.

### 2. Dynamic Model Routing & Upstream Availability

2.1 **Multi-Provider Routing**: This Platform routes OpenAI, Anthropic, Gemini, and compatible API protocols across commercial upstream endpoints to optimize reliability and latency.

2.2 **Model Changes & Deprecations**: Upstream AI providers periodically update, version, reprice, or deprecate models. We strive to reflect catalog and pricing updates promptly, but we do not guarantee perpetual availability of any specific third-party model version or upstream routing channel.

### 3. Prepaid Credits & Subscription Plans

3.1 **Prepaid Balance**: Prepaid top-up credits are credited upon confirmed payment settlement and deducted in real time as API requests complete.

3.2 **Subscription Plans**: Where offered, subscription plans grant defined usage quotas, reset windows (such as daily/weekly/monthly cycles), or model group access as detailed on the checkout page. Unused periodic subscription quotas do not roll over after their reset period unless explicitly stated.

3.3 **Promotional & Trial Credits**: Signup trial credits, redeem codes, and promotional bonuses are subject to expiration dates, anti-abuse checks, and non-refundability under the [Refund Policy](/refund-policy).

### 4. Rate Limits, Concurrency & Key Controls

4.1 **Protective Guardrails**: To protect platform stability, requests are subject to RPM (requests per minute), TPM (tokens per minute), and concurrency limits configured by account tier, model group, or upstream capacity. Exceeding limits returns standard HTTP 429 responses without charging for rejected calls.

4.2 **Customer-Managed Controls**: You may configure per-key spending caps, expiration times, allowed model groups, and IP allowlists directly in the console. You remain responsible for setting appropriate spend guards for automated or production workloads.

### 5. Payment Settlement, Receipts & Chargebacks

5.1 **Payment Processing**: Online payments are processed via PCI-compliant payment service providers (including Stripe, Airwallex, or regional payment methods enabled at checkout). We do not store raw payment card numbers.

5.2 **Receipts & Billing Profile**: You may maintain an optional billing profile (legal name, company name, address, country, VAT/Tax ID) in your Profile settings to generate downloadable Payment Receipts for completed orders.

5.3 **Refunds & Chargeback Enforcement**: Refund requests for eligible unused balances must be submitted through our self-service flow or support channels in accordance with our [Refund Policy](/refund-policy). Filing an improper or bad-faith chargeback instead of following the refund process triggers immediate account suspension, API key revocation, deduction of disputed amounts, and formal dispute representation with full usage telemetry and receipt logs.

### 6. Technical Support & Request Traceability

For billing discrepancies, failed calls, or technical troubleshooting, please provide the relevant Request ID (from Usage logs or the X-Request-ID / X-Client-Request-ID response headers) via our [Support](/support) page or built-in support ticket system.

---

## 简体中文版本

### 1. 用量计量与计费规则

1.1 **Token 与按次/按单位计量**：每次成功完成的 API 请求将依据模型目录公布的计费模式自动核算费用：
- **按 Token 计费模型**：按实际消耗的输入 Token、输出 Token 及（如支持）提示词缓存写入/读取 Token 的每百万单价计费；
- **按次/按单位计费模型**：按公布的每次请求、每张图片、每秒或每单位 USD 单价计费。

1.2 **分组倍率与透明账单**：实际扣费金额等于模型基准费率乘以所属分组倍率及适用计费规则，以 USD 实时结算并可在“使用记录”控制台逐笔核对。

1.3 **异常请求计费说明**：在到达上游推理前被拒绝的请求，或经核实属于本平台网关侧故障导致的失败请求不予计费；已由上游完成推理的请求（包括客户端在部分输出后主动中断的流式请求）将按实际处理的 Token 数量计费。

### 2. 动态模型路由与上游可用性

2.1 **多协议动态路由**：本平台支持 OpenAI、Anthropic、Gemini 等兼容协议，并通过商业上游通道进行智能路由以提升稳定性与响应速度。

2.2 **模型迭代与下线**：上游模型服务商可能不定期调整模型版本、价格或下线旧模型。我们将尽快同步目录与费率更新，但不承诺任何特定第三方模型版本或单一上游通道的永久持续可用。

### 3. 预付余额与订阅套餐

3.1 **预付余额**：在线充值款项经支付通道确认到账后实时入账，并在 API 调用完成时按实际用量自动扣减。

3.2 **订阅套餐**：如平台提供订阅套餐，其包含的周期配额、重置窗口（如按日/周/月重置）及可用分组以购买页面说明为准；除另有明确说明外，周期内未使用的订阅配额在重置后不累计结转。

3.3 **体验与赠送额度**：注册体验金、兑换码及活动赠送额度受有效期及防滥用规则约束，并依据《[退款政策](/refund-policy)》不予退款或折现。

### 4. 速率限制、并发控制与密钥权限

4.1 **稳定性防护限流**：为保障全站稳定性，API 调用受账户等级、模型分组及上游容量的 RPM（每分钟请求数）、TPM（每分钟 Token 数）与并发数限制。触发限流将返回标准 HTTP 429 状态码，被拒绝的请求不产生费用。

4.2 **自助安全控制**：您可在控制台为每个 API 密钥单独设置消费上限、过期时间、允许的模型分组及 IP 白名单，并应为自动化或生产环境业务合理配置预算告警与消费上限。

### 5. 支付结算、收据与拒付处理

5.1 **安全支付处理**：在线充值由符合 PCI 标准的第三方支付机构（包括 Stripe、Airwallex 或结账页面启用的区域支付方式）处理，本平台不存储银行卡号等敏感支付凭据。

5.2 **电子收据与账单资料**：您可在个人资料中维护可选账单信息（个人/企业名称、地址、国家/地区、税号），用于为已完成订单生成可下载的电子付款收据（Payment Receipt）。

5.3 **退款与拒付规则**：符合条件的未使用余额退款请依据《[退款政策](/refund-policy)》通过自助流程或联系支持申请。未经协商或恶意发起银行卡拒付（Chargeback）的，平台有权立即暂停账户、吊销全部 API 密钥、扣回争议金额，并向支付机构提交完整用量日志与付款收据作为抗辩证据。

### 6. 技术支持与请求追踪

如遇账单核对、请求失败或技术故障，请保留使用记录中的请求 ID（或响应头中的 X-Request-ID / X-Client-Request-ID），并通过[技术支持](/support)页面或站内工单系统联系我们。
`
