# 独立 8288/PQC devnet 与 Dora 全页面数据审计

阶段记录：首轮运行实现为 d4ee2302；后续缓存与 header 下载修复已通过回归，第二轮镜像验收进行中。最终验收完成后更新本段与来源。

日期：2026-12-07。主网络 Dora：`http://127.0.0.1:49080`；保留网络：`http://127.0.0.1:50080`。

## 结论

**已跑通用户选定的私有 genesis 版本的真实 PQC 共识、EL 交易签名聚合、证明验证和历史读取；尚未达到“完整 8288 mempool 递归聚合链路”的要求。Dora 也确有数据展示错误，本轮已修复并部署。**

不能用“持续出块”“聚合服务 ready”或“Dora 有 aggregate 标签”替代完整功能验收。这里分别核对规范要求、真实密码学、EL/CL 原始数据、网页和索引文件。

本轮覆盖全部公开 GET 路由声明对应的页面类别、参数分支、128 个验证者、固定 144 笔交易和所有相关保留 payload；检查分页、懒加载 tab、JSON 与原始证明下载。并非宣称对两条链所有空区块及任意未来分页都做了第三方独立验签。历史恢复沿用既有 source-bound 冷备/恢复证据，本轮不重新初始化或重放签名器历史。

## 验收基线与来源

用户授权的配置是 `pq8288-87000095-sighash-v1`：从 genesis 激活 PQ，使用私有 signature-hash 交易 ID 连接完整/剥离两种表示，保留 mode-3 PROOF/HASCLAIM 组合。旧 BLS 启动和 fork 迁移不是本次启动的门槛。

- 原始要求：EL 仓库 `docs/plans/pq-devnet-2026-12-04/GENESIS_8288_2026-12-06.md`、`docs/reviews/pq-genesis-8288/STATUS.md`，以及 `docs/reviews/pq8288-operations/GAPS.md`。
- 当前公开 [EIP-8288](https://eips.ethereum.org/EIPS/eip-8288) 的最后修改提交仍是 [7188434f](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md)，2026-12-05。其 mode-5、mempool wrapper、每秒递归传播、FOCIL 合并/裁剪要求不能被区块级直接聚合替代；`AGGREGATED_VK`、`DEPS_HASH` 仍有 TBD。这里不宣称该公开草案已被原样激活。
- PQ 共识基线：[fe2a31bd beacon-chain](https://github.com/ethereum/consensus-specs/blob/fe2a31bd5314a673b4fcb21ae8b6a353ca824f35/specs/_features/pq/beacon-chain.md)。Validator 公钥为 32 字节 XMSS，VRF root 独立；内部 48 字节 deposit/cache 表示不能当作实际共识公钥输出。
- ETH 日志依据：[EIP-7708](https://eips.ethereum.org/EIPS/eip-7708)。系统地址发出的 Transfer 是原生 ETH 转账，不是 ERC-20 资产。

运行源与镜像：

| 组件 | 固定来源 |
| --- | --- |
| EL 与独立 prover | Go source `98ec972c65c54f8245afbd92ad01f800279d61cc`，image `a968f9839af3c0d7cd774ac8921049bd9fba2f89b0d0873d90ea10fe54dbd541` |
| Lighthouse CL/VC | `d60a798a5754e45a44d680dc5b81576f36bf6a2b`，原有密钥与历史 |
| SDK | 0.19.2 / `17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b` |
| 实际 native worker SHA-256 | `c4c53db2c5ab10acfc3e67fc38125c04b3e95b60ba1e9471a2c24cfaf0f7032a` |
| 本轮 Dora 运行实现 | `d4ee230212d4008e8808c0aa0846a6adefec031f` |
| 本轮 Dora image | `89c7df58ede6fde5455cbe4e7ac0633cb79813afd17cd8a522ec4d311d576322` |

后续报告提交只增加证据、说明和工具缓存忽略规则；运行实现不改动 EL/CL、genesis、任何预期根值或签名历史。

## 最早要求逐项对照

| 要求 | 当前结论 | 证据或缺口 |
| --- | --- | --- |
| 独立 genesis 启动 PQC | 已达到选定私有配置 | 两套网络各 128 个 active、unslashed 验证者；3 个 CL/EL peer 持续执行验证并最终确认 |
| EL 使用真实 PQ 交易签名 | 已达到 | 固定工作负载使用 leanSPHINCS；原始完整/剥离 wire、signature-hash ID、收据和 trie 根一致 |
| 完整 PROOF/HASCLAIM 聚合执行 | 已达到已选择的私有组合 | 规范链 57+67 个真实 aggregate 区块，主网另有 2 个完整签名回退区块；应用交易与历史状态已有 process acceptance，本轮重新核对原始材料及收据 |
| 单独部署 8288 聚合服务 | 已达到部署与历史生成验收 | 主网有独立服务和 source/SDK/worker 绑定；现进程 ready、历史生成回执保留。重启后的计数器为 0 不代表链上没有聚合，也不代表本轮产生了新链上聚合 |
| 每个 EL 自行验证准确 claims | 已达到当前区块路径 | 本轮对所有保留聚合重新使用真实 native SDK 验证，并做损坏证明、错 claim 控制；没有用远程服务响应替代本地验证 |
| 原始证明、claims、header、交易根、CL envelope 绑定 | 已达到固定工作负载 | 3 EL peer、全部 288 笔交易页面、全部相关保留 payload/wire/proof 下载核对通过 |
| 不可用与证明无效区分 | 当前控制保留 | 资源限制过紧时 worker 返回 unavailable，本轮未将其当作 INVALID；满足 SDK 资源配置后完成真实验签 |
| CL XMSS、VRF、共识聚合 | 已有原生运行与状态证据 | 本轮独立重建 136 个相关 beacon header 的 SSZ root/domain/signing root 并 native XMSS 验签；attestation aggregate 仍由实际 CL 验证，本轮不把 proposer 验签冒称为另一套 attestation verifier |
| EL 登记/PoP 与 CL 应用 | 预登记路径有真实状态证据 | 固定工作负载中 1 笔交易产生 0x07/08/09 三个请求；state 3 已有验证者/builder 预登记，expiry epoch 8；本地配置 TTL 8 epochs，后续过期清理为 0 符合规则 |
| 全部活跃生命周期 | 未完成当前网络验收 | 没有真实活跃 builder 入金/退出，也没有 eligible-validator exit；unknown-key exit 被忽略不等于完成有效退出 |
| 签名历史与全节点冷恢复 | 既有验收保留 | 原始冷备、空目标恢复、历史 reservation 子集检查与运行镜像证据保留；本轮只读检查不重新做这些操作 |
| mempool wrapper 接收/验证、真实 hash 引用解析 | 未完成 | 原有 gap 仍存在；SDK 的独立 merge/prune 能力不能证明节点已接入 |
| 每秒 wrapper 聚合、peer 广播、expiry/reorg 裁剪、builder 消费保留聚合 | 未完成 | 当前 `AggregateTransactions` 对最终选中的完整签名直接证明，拒绝无 retained coverage 的 aggregate-only 输入；没有建立该完整节点链路的运行证据 |
| FOCIL 的递归依赖证明合并/裁剪 | 未完成组合验收 | 空 inclusion-list 页面及保留实现不构成 wrapper/FOCIL/builder 端到端验证 |
| 公开 mode-5 线格式与 gas/floor | 本链未激活 | 需要独立版本配置与不可变向量；不可静默改写当前私有链 |
| 广义 LEANSTARK 依赖、所有生态应用、全量网络身份 PQ 化 | 未达到/不在当前已验收范围 | 草案中的 LEANSTARK 仍 reserved；不能将既有 SDK 演示或 366 项历史生态目录标为当前网络全通过；ENR/RLPx 等网络身份仍有传统算法 |

## 重新验证的数据

| 数据 | 主网络 49080 | 保留网络 50080 |
| --- | ---: | ---: |
| 固定规范交易 | 144 | 144 |
| 规范 aggregate 区块 | 57 | 67 |
| 完整 inline 签名区块 | 2 | 0 |
| 单独保留的丢弃 EL payload | 10 | 0 |
| 当前页面所见非空 revealed payload | 69 | 67 |
| 活跃、未 slash 验证者 | 128 | 128 |
| 修复后页面/接口请求数 | 811 | 805 |
| 验证者 key、详情、按 key 查询、列表及 JSON 导出一致 | 128 | 128 |
| 全部规范交易列表收据手续费核对 | 144 | 144 |
| 钱包原始 ETH 余额与 EL 一致 | 3 | 3 |

主网全量交易及三钱包分页中有 **201 条不同包含记录**：144 条规范包含与 57 条历史 orphaned 包含。它们属于 144 个不同交易 ID；保留这些历史记录是正确的，不能把 201 当作 201 笔规范交易。保留网络为 144 条规范包含。跨页核对没有未知归属或手续费错误。

原生密码学检查：

- 124 个规范 aggregate：全部 valid，248 个损坏证明/更改 claim 控制全部拒绝。
- 10 个保留丢弃 payload 的 aggregate：全部 valid，20 个相应控制全部拒绝。证明有效并不使 payload 自动成为规范链。
- 4 个 inline leanSPHINCS 签名：直接 native 验签全部通过，8 个损坏签名/错消息控制全部拒绝。
- 136 个相关 beacon proposer XMSS 签名：独立 header/root/domain 推导后全部通过；错 signing root 与修改叶索引的 4 个控制全部拒绝。
- 全过程不签名、不提交新交易、不产生新 proof job，不读取签名私钥或恢复历史。prover 当前进程计数器不被用作这些结论的依据。

例如 slot 363 的 proposer leaf 为 `1610648408`，符合本网络 signer policy 的 `2^15 + 2^29 + 2^30 + 8*363`。这个较大的数值是已分区的真实叶索引，不是解码错误。

## Dora 发现并修复的问题

| 编号 | 问题与实际影响 | 本轮处理 |
| --- | --- | --- |
| D01 | `/api/v1/validator/{真实32字节XMSS key}` 发生 slice-to-array panic；详情、搜索、名称查询等仍假定 48 字节 | 统一规范公钥和内部 deposit/cache key 的转换；校验长度；修复详情、API、prefix filter、搜索；BLS 和历史 48 字节链接继续接受 |
| D02 | `/validators?json` 返回 JSON 后继续渲染 HTML，客户端下载得到 invalid JSON | JSON 响应结束后返回；严格 JSON 黑盒检查与回归通过 |
| D03 | 普通交易/地址/资产相关列表用 beacon canonical 标志推断 EL inclusion，同一交易的历史包含可同时显示 Success | 采用有界、按 execution height 去重的 EL number→hash 查询；保留 orphaned 与 unknown；数字 block URL 也选择实际规范 EL payload；不重写原始索引 flags |
| D04 | 列表手续费按 offered gas-price/cap 计算，详情页却按 receipt effective price | 列表改用实际 effective price；保留 legacy 价格回退；逐一对照全部 288 笔规范交易收据 |
| D05 | EIP-7708 的系统地址原生 ETH 日志被作为 ERC-20，生成假代币和假 token transfer/balance | 新索引不再将其识别为 ERC-20；token/transfer/balance 读取模型排除历史误分类；原始事件、历史 SQL 行均保留；真实 ERC-20 控制通过 |
| D06 | 把 finalized checkpoint 所在 epoch 的后续区块也标记为 finalized；slot/block JSON 的 finalized/scheduled 标签互换 | 使用 checkpoint slot/root 与 ancestry 边界，保留 beacon orphan 判断；修复 JSON 标签并补回归 |
| D07 | epoch 0 同时显示 Finalized 和“该 epoch 不能 justified” | 不用显示索引投票量作共识判决，保留实际 checkpoint finality 并说明索引可不完整 |
| D08 | 配置关闭的 5 类提交页面返回内部错误 500 | 显式返回 action disabled / 404；没有擅自启用或提交登记、存款、退出 |

D04 的实际例子：block 314 中 `gasUsed=512881`、`effectiveGasPrice=3 wei`，正确费用是 **1,538,643 wei**。旧列表采用报价 1403 wei，算成 719,572,043 wei。修复后列表按既有格式近似显示正确费用，详情页保留完整精度。

D03 的旧索引中仍保留 5 处 payload flags 与当前 EL 映射不同的历史观察。它们在 PQC 页继续作为 provenance 显示，不篡改旧记录；新列表使用实际 EL 映射，所以这些历史 flags 不再造成错误的包含结论。

## 旧 SQL 结论的更正

之前“保留网络 137 笔、缺 7 笔”的判断读到了未使用的 **`explorer.sqlite`**。实际运行配置使用 **`explorer-v2.sqlite`**：

- 同一 Linux guest 内只读 transaction 查询：active v2 为 **144 个 ID / 144 行**。
- 正常停止 Dora 后的完整备份中，active v2 为 **144 / 144**，`integrity_check=ok`。
- 未使用的旧文件为 **137 个 ID / 147 行**，仍完整保留。
- 两份文件和两套 Pebble 都在完整备份库存中；没有清空、补造 SQL 或丢历史。

本轮撤回“运行库缺 7 笔”的结论。此前原始 receipt 不改写；新增 [数据库范围更正](active-database-correction.json) 明确解释它测量的是哪个文件。

## 页面类别逐项解释

| 页面类别 | 核对内容与判断 |
| --- | --- |
| 首页、epochs、epoch、slots、blocks、forks | 8 slots/epoch、6 秒 slot、PQ epoch 0、128 validators；区分 epoch checkpoint 与区块 finality；投票统计可滞后，不能据其推导链无效 |
| `/pqc`、逐 block PQC、proof/tx 下载 | 真实 SPHINCS claims、原始/剥离编码、commitment/root、规范/丢弃 payload、CL/EL 聚合分离、当前/parent 请求分离；全部相关材料重核 |
| 交易详情、Frames、全量交易分页、地址及其 tabs | 144 个 ID、原始收据、精确包含、实际 payer/fee、native ETH；历史重复包含保留而不计成额外规范交易 |
| tokens、transfers、token、地址余额 | 修复前的系统地址 ERC-20 是误分类；修复后此固定工作负载没有真实 ERC-20 资产，空表是正确结果；三钱包余额与 RPC 一致 |
| validators、按 index/key 详情、activity、导出、withdrawal dashboard | 全部 128 个 key/VRF root、状态、effective balance；真实 key 查询不 panic；balance 是可缓存的当前视图，不能要求它等于另一时刻的 state balance |
| deposits、withdrawals、consolidations、exits、slashings | 预登记不等于 active deposit；unknown-key exit 不等于有效退出；没有 slashing、活跃退出/合并案例时不能把空表当作相应场景已验收 |
| builders、builder deposits/exits | 当前 active builders=0，真实 CL state 一致；早期预登记曾存在并已过期，不等于有已入金 builder |
| execution/consensus clients、peer map、fork splits | Dora 配置只直接监控 2 个 endpoint，并非声称网络只有 2 个节点；本轮另独立检查第 3 个 peer。隐藏 peer ID/ENR 的字段符合配置 |
| inclusion lists、execution proofs、BAL、blob 等 | 8288 proof、CL attestation proof、EIP-8025 execution proof 是不同对象；EIP-8025/FOCIL/blob 没有真实样例，空数据不构成这些功能的运行验收；BAL 与相关 tab 检查正常 |
| Xatu/CBT、arrival、attesters、tracoor、summary、提交 actions | 未配置/关闭的接口为 404 或明确 disabled；真实页面未发出错误懒加载请求。不将这些不可用功能写成全部通过 |
| 校验错误路径 | 无参数 names/status API、非法 PQ cursor、无样例 proof/blob 路径的 400/404 单独记录，不混同服务错误 |

初始两网各 523 请求；扩大到按实际 XMSS key 查询、有效参数、全部真实 keyset 分页后，分别 811 和 805 请求。修复后没有 transport、invalid JSON、模板错误或 500；剩余非 200 均有明确的缺参数、关闭功能或不存在数据含义。浏览器 20 个页面类别和 slot/validator/transaction tabs 未发现 JS error 或失败懒加载。

## 性能目标尚未达成

| 规范 aggregate 数据 | 主网 | 保留网络 |
| --- | ---: | ---: |
| claims | 140 | 144 |
| 替换的签名 witness bytes | 1,083,600 | 1,114,560 |
| aggregate proof bytes | 8,934,464 | 10,408,360 |
| proof / witness 比例 | 8.25 倍 | 9.34 倍 |

这是当前小批次数据的实际字节比较，排除了 inline、RLP 与网络封装开销，**不是 TPS、gas 节省或完整网络带宽基准**。当前聚合证明比被替换的原始签名更大，不能宣称节省带宽。需要在同一 SDK/参数下，用不同真实批量重新测量规模效应、延迟和证明预算；不能直接外推一个未经实测的盈亏平衡点。

## 后续开发顺序

1. 完成本轮 Dora 修复的最终 CI 与普通 PR 合并，保留所有 source-bound 密码学和数据证据。
2. 补齐私有版本 mempool wrapper codec/admission、真实 tx/hash 引用解析、准确 claims、本地验签与覆盖证明持有；没有覆盖不得剥离。
3. 接入 peer 状态、实际传播、每秒调度、expiry/reorg 裁剪、merge/prune 与 builder 对保留聚合的消费，再验证 FOCIL 组合。
4. 用另一轮明确保留新工作负载/nonce 预算的独立网络验收新聚合，不复用或重建现有签名历史；当前历史验证不冒充新的链上 proving campaign。
5. 加入 eligible-validator exit、真实 builder 入金/退出等生命周期案例；分别报告预登记、激活、过期、退出，而非仅检查请求字节。
6. 进行真实批量的大小/延迟/资源/吞吐实验，给出带宽收益范围；公开 mode-5 另设新 profile 和不可变向量，保持当前 genesis 解释不变。

## 构建、测试与保存

完整本地 Go normal/race、受影响 DB/indexer/handler/service 回归、vet、CI 版本 staticcheck、原有 API-doc generation、真实生产 UI/native Docker build 通过。新增纯 Python 审计工具测试与原有主题行为测试都加入/保留 CI；没有跳过测试或修改预期根值。

仅 Dora 被替换。两网分别完整备份 129 文件 / 690,513,226 bytes 与 386 文件 / 3,117,023,787 bytes，库存 SHA-256 一致；active SQLite integrity 通过。其余 10/9 个服务的容器 ID 与启动时间不变。构建/部署窗口 30 次 health sample 全部执行验证通过，最后两网均推进并有共同 finalized root。

复现入口：`tools/pqc_explorer_surface_audit.py`、`tools/pqc_display_audit.py`、`tools/pqc_native_retained_audit.py`。后两项分别是公共材料绑定检查与实际 SDK 检查，不互相冒称。附带的 `.txt` driver 与 public witnesses 可复现本轮 inline、XMSS 与跨页面检查；不含私钥、JWT 或聚合服务 token。

数据文件、摘要与源 pin 位于本目录。GitHub 最终提交 CI 与 PR 合并状态以对应 PR 为准，避免在静态报告中将尚未完成的检查写成已经通过。
