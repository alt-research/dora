# 独立 8288/PQC devnet 与 Dora 全页面数据审计

阶段记录：首轮 d4ee2302、第二轮 67b34414 的原始证据均保留。最终运行实现为 33c2e3c9，包含 VRF 就绪重试与私有区块/收据下载修复；两网最终数据验收及原库恢复已完成；启动性能门槛单独保留失败结论。

日期：2026-12-07。主网络 Dora：`http://127.0.0.1:49080`；保留网络：`http://127.0.0.1:50080`。

## 结论

**已跑通用户选定的私有 genesis 版本的真实 PQC 共识、EL 交易签名聚合、证明验证和历史读取；尚未达到“完整 8288 mempool 递归聚合链路”的要求。Dora 也确有数据展示错误，本轮已修复并部署。**

不能用“持续出块”“聚合服务 ready”或“Dora 有 aggregate 标签”替代完整功能验收。这里分别核对规范要求、真实密码学、EL/CL 原始数据、网页和索引文件。

本轮覆盖全部公开 GET 路由声明对应的页面类别、参数分支、128 个验证者、固定 144 笔交易和所有相关保留 payload；检查分页、懒加载 tab、JSON 与原始证明下载。并非宣称对两条链所有空区块及任意未来分页都做了第三方独立验签。历史恢复保留既有 source-bound 冷备/恢复证据；新增本轮磁盘故障恢复见专节，不重新初始化或重放签名器历史。

## 验收基线与来源

用户授权的配置是 `pq8288-87000095-sighash-v1`：从 genesis 激活 PQ，使用私有 signature-hash 交易 ID 连接完整/剥离两种表示，保留 mode-3 PROOF/HASCLAIM 组合。旧 BLS 启动和 fork 迁移不是本次启动的门槛。

- 原始要求：EL 仓库 `docs/plans/pq-devnet-2026-12-04/GENESIS_8288_2026-12-06.md`、`docs/reviews/pq-genesis-8288/STATUS.md`，以及 `docs/reviews/pq8288-operations/GAPS.md`。
- 当前公开 [EIP-8288](https://eips.ethereum.org/EIPS/eip-8288) 的最后修改提交仍是 [7188434f](https://github.com/ethereum/EIPs/blob/7188434ff8a816c192663fb8b150ae344ad52fa3/EIPS/eip-8288.md)，2026-12-05。其 mode-5、mempool wrapper、每秒递归传播、FOCIL 合并/裁剪要求不能被区块级直接聚合替代；`AGGREGATED_VK`、`DEPS_HASH` 仍有 TBD。这里不宣称该公开草案已被原样激活。
- PQ 共识基线：[fe2a31bd beacon-chain](https://github.com/ethereum/consensus-specs/blob/fe2a31bd5314a673b4fcb21ae8b6a353ca824f35/specs/_features/pq/beacon-chain.md)。Validator 公钥为 32 字节 XMSS，VRF root 独立；内部 48 字节 deposit/cache 表示不能当作实际共识公钥输出。
- ETH 日志依据：[EIP-7708](https://eips.ethereum.org/EIPS/eip-7708)。系统地址发出的 Transfer 是原生 ETH 转账，不是 ERC-20 资产。

运行源与镜像：

| 组件 | 固定来源 |
| --- | --- |
| 主网络 EL 与独立 prover、native 审计 worker | Go source `98ec972c65c54f8245afbd92ad01f800279d61cc`，image `a968f9839af3c0d7cd774ac8921049bd9fba2f89b0d0873d90ea10fe54dbd541` |
| 主网络 Lighthouse CL/VC | `d60a798a5754e45a44d680dc5b81576f36bf6a2b`，原有密钥与历史 |
| 保留网络 EL | source `7417a1efccff734c74198e0cdcb824c778facf4f`，image `e99814926dd9db5c201bb6da8da5813d95fccea067c5907eb61a8c9f2b2db24d` |
| 保留网络 CL/VC | source `d89649ccaae3d43da5ce78c555a2e9bdeaea7aef`，image `ccb9cb1913f84ec5cc2baf9fddf4d75882b4b995408f1a1dbe12683fce14b4cd` |
| 保留 EL 配置要求的 worker SHA-256 | `fafdcd1ba26d345a94d5d4daf73d6d9e7ed9f8cb782c7a2ef0accb71036f230a` |
| 主网络及 native 审计 SDK | 0.19.2 / `17cb5cc6bb9af2321cfff3a50ccbeaf612e0113b` |
| 主网络及审计 native worker SHA-256 | `c4c53db2c5ab10acfc3e67fc38125c04b3e95b60ba1e9471a2c24cfaf0f7032a` |
| 本轮 Dora 运行实现 | `33c2e3c915cdfbadfd6b4b6da9ccb2cdc3b520aa` |
| 本轮 Dora image | `609407565b96c3e8cae332e4021d53d3d17bbc13fd61747248d5c6b14f4a2c24` |

保留网络的来源来自实际容器/image inspect，并非按最新主线或主网络镜像推断；native 审计使用新 worker 验证这些历史材料，不能将其版本冒称为保留节点运行版本。源码 diff 显示保留 EL 尚未部署较新 WAL page-reader/并行恢复及独立 prover 接入。分支合并不等于两套网络都已滚动升级。

后续报告与工具提交只增加证据、说明和审计工具，不改变 Dora 运行代码；运行实现不改动 EL/CL、genesis、任何预期根值或签名历史。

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
| CL XMSS、VRF、共识聚合 | 已有原生运行与状态证据 | 本轮独立重建 151 个相关 beacon header 的 SSZ root/domain/signing root 并 native XMSS 验签；attestation aggregate 仍由实际 CL 验证，本轮不把 proposer 验签冒称为另一套 attestation verifier |
| EL 登记/PoP 与 CL 应用 | 预登记路径有真实状态证据 | 固定工作负载中 1 笔交易产生 0x07/08/09 三个请求；state 3 已有验证者/builder 预登记，expiry epoch 8；本地配置 TTL 8 epochs，后续过期清理为 0 符合规则 |
| 全部活跃生命周期 | 未完成当前网络验收 | 没有真实活跃 builder 入金/退出，也没有 eligible-validator exit；unknown-key exit 被忽略不等于完成有效退出 |
| 签名历史与全节点冷恢复 | 既有验收保留 | 原始冷备、空目标恢复、历史 reservation 子集检查与运行镜像证据保留；本轮另做磁盘故障后的原库恢复，不冒称新的空库恢复 |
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
| PQC 总览中的非空 revealed payload | 69 | 67 |
| 全量交易/地址分页所指向的全部保留非空 payload | 84 | 67 |
| 活跃、未 slash 验证者 | 128 | 128 |
| 修复后页面/接口请求数 | 817 | 811 |
| 验证者 key、详情、按 key 查询、列表及 JSON 导出一致 | 128 | 128 |
| 全部规范交易列表收据手续费核对 | 144 | 144 |
| 钱包原始 ETH 余额与 EL 一致 | 3 | 3 |

主网全量交易及三钱包分页中有 **201 条不同包含记录**：144 条规范包含与 57 条历史 orphaned 包含。它们属于 144 个不同交易 ID；保留这些历史记录是正确的，不能把 201 当作 201 笔规范交易。保留网络为 144 条规范包含。跨页核对没有未知归属或手续费错误。

原生密码学检查：

- 124 个规范 aggregate：全部 valid，248 个损坏证明/更改 claim 控制全部拒绝。
- 10 个保留丢弃 payload 的 aggregate：全部 valid，20 个相应控制全部拒绝。证明有效并不使 payload 自动成为规范链。
- 4 个 inline leanSPHINCS 签名：直接 native 验签全部通过，8 个损坏签名/错消息控制全部拒绝。
- 全量分页额外涉及 15 个 beacon orphan：重新核对 EL header、交易 trie、完整/剥离 wire、claims 和 envelope，15 个 aggregate 全部 valid，30 个攻击控制拒绝；其 proposer 签名也全部通过。CL 已不再提供这些孤块 header，但 Dora 保留原始材料，SSZ root 独立重建。总计 149 个 aggregate、298 个攻击控制。
- 151 个相关 beacon proposer XMSS 签名：独立 header/root/domain 推导后全部通过；错 signing root 与修改叶索引的 4 个控制全部拒绝。
- 这些密码学核验驱动只执行 verify，不签 EL 交易、不提交交易、不发起 EL proving job，不读取签名私钥。在线 CL/VC 的正常共识签名和 attestation proving 可继续；运维恢复严格保留原签名历史，冷备只做完整性与 reservation 子集校验。prover 当前进程计数器不被用作这些结论的依据。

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
| D09 | header JSON/SSZ 下载仍使用 96 字节 BLS 签名，截断真实 XMSS 签名 | PQ 分支保留完整 2,404 字节签名；151 份下载与已验签 API 材料逐字节相同，SSZ 总长 2,516；另对 151 份完整 block 导出作独立 SSZ 解码/消息 root 重算，JSON/SSZ 签名相同；136 份 beacon-canonical block 的 SSZ 还与实际 Lighthouse REST 输出逐字节相同，15 份 CL 已不可用的孤块不冒称拥有此对照；legacy wire 不变 |
| D10 | validators 列表前端缓存使用固定 48 字节 vector，命中后把真实 32 字节公钥补零 | 仅前端缓存模型使用可变长 key，并升级缓存命名；真实非零缓存往返 RED→GREEN，冷/热 JSON 与 HTML 均按 32 字节核对 |
| D11 | 启动时部分 validator 详情缺少尚未加载的 VRF root，并把此不完整模型缓存十分钟 | 未就绪的 VRF/余额显式标为 unavailable，并在 5 秒后重新读取；完整 PQ/BLS 模型仍保持原缓存期限；保留初次失败报告并重新检查全部 128 个 VRF root |

| D12 | 收据 JSON 下载使用公开 Frame 解码器，拒绝私有六字段交易；两网真实按钮均返回 400 | 只在明确选择的私有 profile 下使用既有规范化 signature-hash ID，在原 DXTX 中查找完整收据；公开解码不变；篡改 wire 的回归拒绝 |
| D13 | 执行区块 JSON/RLP 下载用 stock 23 字段 header，与真实 25 字段私有 block hash 不同；页面精确大小不可用 | 将完整 header、payload/bid、opaque 交易 trie、proof/claims、withdrawals root 和实际交易 ID 绑定后导出；RLP 保留四字段原生格式，证明独立存储；不绕过哈希校验 |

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

初始两网各 523 请求；扩大到按实际 XMSS key 查询、有效参数、全部真实 keyset 分页后，最终分别 817 和 811 请求。修复后没有 transport、invalid JSON、模板错误或 500；剩余非 200 均有明确的缺参数、关闭功能或不存在数据含义。浏览器 20 个页面类别和 slot/validator/transaction tabs 未发现 JS error 或失败懒加载。

## 保留实现与真实节点接入的边界

EL 中已有 EIP-8504 dependency wrapper 的编码、txpool 内存/替换/过期记账，以及 `pkg/txpool/stark`、`pkg/p2p/gossip` 中的通用聚合/传播组件；这些实现全部保留。“未完成”指选定私有 8288 native 路径尚未把准确 claims 的 wrapper、保留证明覆盖、peer 与实际 builder 接通，不是声称仓库完全没有 wrapper 或 STARK 代码。当前运行路径的直接证据是 [AggregateTransactions](https://github.com/alt-research/eth2030/blob/98ec972c65c54f8245afbd92ad01f800279d61cc/pkg/core/pq8288/builder.go#L64) 仍对选中的完整签名执行 `Prove(ctx, nil, signatures, nil)`。

## 保留目录启动与备份成本

前轮在 native volume 上验收的 18.473s observer / 15.248s cold resume 结论保留其原有存储范围。当前新主网络使用 native EL volumes；另一套保留网络的 EL 仍挂载主机目录。故障后重新打开这些目录时，进程已启动但 RPC 长时间尚未就绪，不能把进程 running 写成启动完成。

保留网络实际运行 `7417a1ef`，尚未包含主网络 `98ec972c` 的 WAL 缓冲与并行恢复优化。下面链接展示主线仍存在的目录枚举成本，不把较新源码误写成旧容器的逐行实现。第一个保留 EL 本次完整库存包含 508,316 个文件，第二个为 515,573；源码 [FileDB.loadIndex](https://github.com/alt-research/eth2030/blob/98ec972c65c54f8245afbd92ad01f800279d61cc/pkg/core/rawdb/filedb_layout.go#L174) 仍要枚举整个目录。本次还通过 guest `/proc` 观察到 EL 持有 `wal-v2` 与 `mpt-history-node` 文件，说明等待包含真实 WAL 恢复；三个待恢复 WAL 分别约 84/87/31 MiB。通过 VirtioFS 的完整启动、WAL 恢复、clone 与逐文件校验成本都必须分别计时，不能把备份时长混作启动时长，也不能把 native-volume 成绩套用到旧主机挂载。并行审计/备份会产生资源竞争，这些观测不是隔离的启动基准。

后续应先在克隆数据上验证 EL/CL 及 worker checksum 的升级兼容性，再把这套旧存储按有完整数据/guard-link/签名历史校验的流程迁移到 native volume，或实现可验证、具备 WAL/crash 原子性约束的持久 metadata index；任何优化必须保留损坏、删除、部分写入、legacy alias 与根值检查，不可跳过恢复校验。本轮恢复不使用临时索引替换数据库。另外完成一项隔离、无网络的原生卷诊断：同一旧 EL image `e9981492`，同一份冷备 508,316 个文件及 guard-link，逐文件 SHA-256 导入新诊断卷（导入耗时 **661.43 秒**，单列），RPC **66.19 秒**就绪，180 秒门槛通过；head 与 144 笔收据的 blockHash/gasUsed/effectiveGasPrice 均与保留网络一致，干净退出后仅删除本轮标记的诊断容器/卷。原备份和运行目录不动。这不是生产迁移，也不是吞吐基准，不能抵消旧 host-bind 180/300 秒恢复门槛失败。见 `native-volume-canary.json`。

## 性能目标尚未达成

| 规范 aggregate 数据 | 主网 | 保留网络 |
| --- | ---: | ---: |
| claims | 140 | 144 |
| 替换的签名 witness bytes | 1,083,600 | 1,114,560 |
| aggregate proof bytes | 8,934,464 | 10,408,360 |
| proof / witness 比例 | 8.25 倍 | 9.34 倍 |

这是当前小批次数据的实际字节比较，排除了 inline、RLP 与网络封装开销，**不是 TPS、gas 节省或完整网络带宽基准**。当前聚合证明比被替换的原始签名更大，不能宣称节省带宽。需要在同一 SDK/参数下，用不同真实批量重新测量规模效应、延迟和证明预算；不能直接外推一个未经实测的盈亏平衡点。

## 后续开发顺序

1. 完成本轮 Dora 修复的最终 CI 与普通 PR 合并；先核对宿主/VM 容量与备份策略并运行实时 EL/CL 健康门槛，保留所有 source-bound 密码学和数据证据。
2. 将仍使用主机挂载的旧保留 EL 存储单独迁移/优化并记录 RPC readiness 时长；其原始库和 guard-link 必须完整备份。随后补齐私有版本 mempool wrapper codec/admission、真实 tx/hash 引用解析、准确 claims、本地验签与覆盖证明持有；没有覆盖不得剥离。
3. 接入 peer 状态、实际传播、每秒调度、expiry/reorg 裁剪、merge/prune 与 builder 对保留聚合的消费，再验证 FOCIL 组合。
4. 用另一轮明确保留新工作负载/nonce 预算的独立网络验收新聚合，不复用或重建现有签名历史；当前历史验证不冒充新的链上 proving campaign。
5. 加入 eligible-validator exit、真实 builder 入金/退出等生命周期案例；分别报告预登记、激活、过期、退出，而非仅检查请求字节。
6. 进行真实批量的大小/延迟/资源/吞吐实验，给出带宽收益范围；公开 mode-5 另设新 profile 和不可变向量，保持当前 genesis 解释不变。

## 构建、测试与保存

完整本地 Go normal/race、受影响 DB/indexer/handler/service 回归、vet、CI 版本 staticcheck、原有 API-doc generation、真实生产 UI/native Docker build 通过。新增纯 Python 审计工具测试与原有主题行为测试都加入/保留 CI；没有跳过测试或修改预期根值。

仅 Dora 被替换。首轮及后续完整备份均保留，最终两网 Dora 备份的文件数与字节见 `deployment-final.json`，完整 SQLite/Pebble 库存 SHA-256 一致；active SQLite integrity 通过。最终备份数量与大小见最终 deployment receipt；没有只备份旧 SQLite 而漏掉 active v2。Dora 替换窗口内，其余 10/9 个服务身份未变；后续磁盘故障另有明确恢复记录，不能声称整个审计期间它们都未重启。早期各 30 次 CL API health sample 只能证明当时接口返回值；最终健康门槛另加三个 EL 实时 header、时间戳、区块推进和 checkpoint 推进。

复现入口：`tools/pqc_explorer_surface_audit.py`、`tools/pqc_display_audit.py`、`tools/pqc_native_retained_audit.py`。后两项分别是公共材料绑定检查与实际 SDK 检查，不互相冒称。附带的 `.txt` driver 与 public witnesses 可复现本轮 inline、XMSS 与跨页面检查；不含私钥、JWT 或聚合服务 token。

数据文件、摘要与源 pin 位于本目录。GitHub 最终提交 CI 与 PR 合并状态以对应 PR 为准，避免在静态报告中将尚未完成的检查写成已经通过。

## 原始失败与来源范围

`surfaces-*-baseline.json` 为初始数据；`surfaces-*-fixed.json` 为 d4ee2302；`surfaces-*-67b34414.json` 为第二轮；最终验收另存，不把中间运行的数据改名冒充最终镜像。`cross-page-startup-cache-failure.json` 保留第二轮缺失 VRF root 的失败结论。native 证明、签名回执来自本轮只读真实 SDK 验证；最终 export parity 把修复下载逐字节绑定到这些输入。

测试曾因宿主磁盘耗尽而无法链接；仅清理已完成导入的临时镜像传输归档和无进程使用的 Go 临时构建目录后重新执行，不修改测试或预期。原始失败日志保留本地，成功结果以重跑及 hosted CI 为准。

## 审计期间磁盘故障与健康检查盲区

宿主文件系统耗尽导致主网络 CL1 `blobs_db` 写入 ENOSPC 后退出。后续保留网络 Dora 的完整复制备份再次耗尽空间，该备份安排有误；仅移除该未完成副本，改用 SHA-256 库存校验的 APFS clone，并清理超过 6 小时未使用的自动生成 Go build cache，首轮释放约 12 GiB，后续再清理同类旧缓存约 12 GiB，合计约 24 GiB；不删除运行镜像、数据库或已核验备份。所有既有已核验备份均保留。

主网络 VM 的 Docker 数据盘 ext4 journal 因 I/O error 中止并转为只读。此时 CL API 的 `is_syncing=false/is_optimistic=false/el_offline=false` 仍可来自已有接受的 head，不能证明 EL 还可工作。先停 VC、其余服务和 VM，保存 40 GiB Docker 数据盘与 20 GiB root disk 的完整冷克隆并逐盘核对 SHA-256；再离线卸载该设备所有 bind mount，执行 `e2fsck -p`，结果见 `disk-fsck.txt`。不在已挂载设备上检查或强行清库。

恢复前只读比较两份完整签名历史：72,335 / 72,706 条叶索引与 signing-root 记录全部保留，每份 64 个 genesis 绑定不变。原容器、原 EL 卷、原配置、原 CL state 和原签名器恢复，没有初始化 unused keys、重新生成 key 或改写历史。Docker 只读期间无法正常保存 exit metadata，后续 255 状态不能冒称 clean-stop receipt；本次属于有完整故障快照和历史完整性核验的 crash recovery。

保留网络 VM 仍为可写，但 FileDB 正确锁住先前写失败后的操作，Engine API 明确报 `reopen required after write failure`。这也导致 beacon 空块继续出现而 EL head 不推进。停稳三个 EL 后完整克隆各自的 FileDB 与 guard-link、校验库存，再原地重开 EL；该网络的 CL/VC 不重启、签名历史不变。其最终恢复和实时验收另存，不把旧成功回执套用为当前健康。

新增 `tools/pqc_devnet_health_audit.py` 直接验证各 EL 最新 header、时效、错误响应，并在多次采样中要求 execution height 与 finalized epoch 均推进；CL cached-success/EL error 与 stale-head 两项回归均通过。恢复后主网络连续 18 次真实 EL/CL 检查通过，execution height 与 finalized epoch 均推进；保留网络最终连续检查也通过，详见 `live-health-retained-final.json`。原先失败样本仍单独保留，不能用单次进程 running 代替。

## 最终复核结果

- Dora 运行镜像固定为 `609407565b96c3e8cae332e4021d53d3d17bbc13fd61747248d5c6b14f4a2c24` / source `33c2e3c9`，后续提交只增加报告与审计工具，不修改运行代码。
- 两网最终 817 / 811 个 GET 请求均无传输、模板、JSON 或 HTTP 500 错误；预期 400/404 与关闭功能单独解释。256 个验证者公钥/VRF、288 笔交易详情与收据手续费、6 个钱包余额核对通过。
- 全分页涉及的 151 个保留 payload 在恢复后重新独立核对 header、trie、完整/剥离交易、claims 与请求；其中 149 份聚合证明逐字节匹配先前 genuine SDK 验证回执，没有重新签名或提交交易。151 份 header 下载保留完整 XMSS 签名。
- 主网络故障后恢复了原容器、原卷、原签名历史；保留网络三个 EL 共 1,483,882 个文件/链接完整 clone 并逐文件 SHA-256 校验后原地恢复。没有删 WAL、清库、回退 genesis 或修改预期根值。
- 保留目录实际首次观测 RPC readiness 与原 300 秒门槛的比较见 `retained-readiness-summary.json`。功能恢复通过不等于旧挂载启动性能通过；下一步优化仍须保留完整 WAL/根值检查。

最终交付提交的 hosted CI、PR 与合并状态以 GitHub 对应 exact head 为准。仓库中的 `hosted-code-ci.json` 是此前完整代码检查通过的精确来源，不冒称最终文档提交或 PR 的检查。

### 私有下载最终验收补充

- D12/D13 修复前两网 22 个下载请求有 6 个 400，失败回执保留；最终 22/22 通过。全部 151 份私有执行区块按四字段 RLP/25 字段 header 独立解码，hash、原始交易 wire、withdrawals 与 payload 一致；288 笔规范收据的 gas/价格/status/bloom/日志及包含身份均与 EL 对照。
- EL 日志有可选扩展 `blockTimestamp`，Dora 原 DXTX 导出未包含这个字段；审计逐项比较所有持久化日志字段，并单独核对 EL 的 timestamp 等于 header。初版直接比较扩展 JSON 的失败回执保留，不声称两种 JSON 字节相同。
- 私有 block JSON 明确带 consensusProfile、rawTransactions、dependencyProof 与已核对的 transactions ID；证明不属于 native block RLP body。私有完整 header 不可用时返回明确错误，不冒造 stock header 匹配。
- 新镜像启动后首轮主网络 validator 页面明确显示 registry loading；短缓存到期、注册表加载后再次全部读取，128 个 VRF/key 正常。该首轮观察与最终 warm 结果分开保留，不把启动期间未就绪伪装成已加载。

新镜像最终真实浏览器复验涵盖两网各 18 个主要页面类别，36/36 返回正常、无 pageerror 或失败资源请求；执行区块页及 11 类下载按钮另外检查。见 `browser-pages-exports-final.json` 与 `private-download-browser-final.json`。

### 空块导出的剩余能力限制

另抽查两网实时最新的无交易区块：header JSON、执行区块 JSON/RLP 均为 200，私有 header/wire 导出可处理空交易列表。但没有 DXTX 的空块，`receipts-json` 仍返回明确的 400 execution data not available，而非空数组；这是尚未改善的导出体验限制，不能把固定非空工作负载的 22/22 结果扩展为所有空块下载都通过。完整原始响应范围见 `latest-empty-block-download-scope.json`。本轮不填造收据或缺失索引。

### Frame 收据 JSON 的现有表示差异

补充比较全部 288 笔规范收据的 payer 及 870 个 frame 的 status/execution gas/state gas，均与 EL 相同，from 也相同。私有 EL RPC 命名为 `frameResults`，Dora 导出命名为 `frameReceipts` 并带重建的 frame 日志；不是逐字节 RPC 转发。另有 288 处 `to` 表示差异：当前私有 EL 把 Frame 交易的顶层 to 返回 null，Dora 读取已归一化的 sender 地址。Dora 源码已有“Frame 的 to 是 sender”的解释；这里明确记录两端不一致，不把它冒称为 RPC 完全相同，也不擅自更改本链语义或历史数据。后续需要决定并统一独立 profile 的 RPC/导出契约。见 `frame-receipt-field-comparison.json`。
