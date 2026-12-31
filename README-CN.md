# wang-s3

[English](README.md) | 简体中文 | [API](docs/api/zh-CN/index.html)

Wang 实现的有界 S3 SigV4 请求签名及明确受限的本机回环对象接口。
本阶段是签名与独立合成 HTTP 报文验证，**不是生产 AWS S3 安全客户端**。

- `Sign`：纯签名，不联网。调用方提供可信小写主机、原始UTF8路径、
  `Query`查询对、实际新UTC时间、区域、访问密钥、秘密及可选会话令牌。
  路径只编码一次、不归一化；查询按编码后的键和值排序，支持重复键；
  完整载荷SHA256，不支持预签名、SigV4a、自动凭据或时钟。
  签名头及令牌敏感，不得打印记录。
- `FetchLocal`：只允许 127.0.0.1:port 明文诊断传输，只用一次性测试凭据，
  不可使用真实云密钥。GET/HEAD/PUT/DELETE；不自动跳转、重放；
  暂拒绝POST，HTTP失败不返回原始正文，不提供完整S3 XML错误协议。
- `ReadRangeLocal`：单次窗口1字节至1MiB；64位偏移和总长度，
  检查精确206、强引用ETag、Content-Range及真实正文长度。
  初始0偏移后续须显式传回相同ETag，使用签名If-Match。
  ETag是表示身份而非完整内容哈希；调用方负责持久化、恢复及校验。
- 单次签名载荷≤896KiB，响应线上数据≤4MiB，超时1..60000ms；
  原始路径≤2048字节、查询及额外头各≤32项、编码后URL≤4096、
  签名头≤16KiB。具体契约见英文及已生成双语API。

验证：精确 Wang 1.0.10 macOS arm64；严格所有权检查，官方签名向量
及非法输入 VM/Native 各4/4；独立 Python 回环签名校验及二进制PUT、
1TiB逻辑范围、错误范围/ETag、302禁止跳转、截断、重复ETag拒绝
VM/Native各7/7。只产生4字节范围测试载荷，未申请1TiB磁盘。
精确HTTP依赖独立冷安装、锁不变及4个VM测试通过。未验证真实S3、
TLS、Windows/Linux原生执行、multipart、ListObjectsV2、吞吐量。

参见 [英文完整命令](README.md)、[PLAN](PLAN.md)。

可选[原生TLS1.3 HTTPS子包](https/README-CN.md)已实际通过Kiri Linux x64
静态9/9。根包继续TLS-free，共用精确PrepareRange及ValidateRangeResponse；
无真实AWS或其他平台验收。

### 显式 ListObjectsV2 分页

`ListSpec` 绑定桶/前缀/分隔符、1–256项及调用方持有的不透明令牌；
签名一次编码；仅合成回环网络。纯XML解码256KiB，仅五种预定义实体，
拒绝DTD、外部实体、CDATA、未知属性、Owner/RestoreStatus 扩展或部分结果；已允许下方所述的已知校验算法和类型元数据，但不视为完整性验证。
键、前缀、分隔符URL解码一次，令牌绝不URL解码；校验桶、返回范围、
计数、媒体类型、令牌重复及精确64位大小。无自动分页、快照、真实AWS、
目录桶、远程明文；签名请求目标长度进一步限制令牌。严格8/306/54，
纯VM/Native各3/3，独立HMAC报文各8/8，仅1TiB逻辑元数据。

可选 `S3Https.ListObjectsVerified` 实际 Linux x64 TLS1.3 分页验收9/9，
参见[HTTPS验收](https/README-CN.md)，根包范围不变。

### 纯显式多段上传规划

精确逻辑长度上限53,687,091,200,000字节（10,000×5GiB，约48.8TiB），
非末段至少5MiB、最多10,000段。规划及回执、签名描述、完成和终止
函数均纯操作，并非实际远端回执。严格连续编号、精确长度及ETag、
调用方持有upload ID；复制重新验证状态，不自动重放。HTTP200 Error
或异常完成不算成功，不跟随Location；204不证明远端并行分段全部清除。
Unknown阻止继续直至调用方对账。当前HTTP正文仅允许≤896KiB末段，
当时纯规划阶段未实现普通多段流式传输及实际变更。纯VM/Native各3/3，48.8TiB
仅逻辑规划及四字节正文，严格8/330/59。

实际类型化本机合成生命周期：`InitiateMultipartLocal`、
`UploadMultipartFinalLocal`、`CompleteMultipartLocal`、`AbortMultipartLocal`。
仅非空单段≤896KiB，较大规划TCP前拒绝；通用FetchLocal仍禁止POST。
每次变更由调用方显式决定，精确媒体、ID、ETag及正文。发送后异常/
非成功/截断为Unknown，保留已知上传ID，禁止重放/终止；无自动对账，
非真实服务。严格8/343/60，独立HMAC TCP VM/Native各8/8，仅4字节。

经验证原生HTTPS小多段生命周期Linux x64 TLS1.3实际11/11，
见[历史验收](https/README-CN.md)，当时大流式上传仍待处理。

### 纯 AWS SigV4 流式签名

64KiB解码分块、精确64位线缆Content-Length、签名零终止；官方初始
及链式签名，无全段缓冲或二次哈希。每逻辑段1字节至5GiB，严格顺序
长度，终止后不可复用。密钥及链状态显式模块private，只读几何，
Head返回独立签名头；仍将签名器/头视为敏感，不宣称安全内存擦除。
Wang1.0.10新编译器实际严格8/355/62，官方三分块黄金向量VM/Native
各3/3（66,824线缆字节），既有签名各5/5；外部直接读/反射写/反射
构造拒绝，反射字段列表不含key。旧1.0.10快照不支持该private。
纯分块签名阶段早于当前已落地的流式HTTP及持有读取器。

当前可选HTTPS已实现正常多段流式上传：同一持有文件、官方SigV4
64KiB链式签名、逐段显式生命周期，无全量缓冲/重试。实际Linux x64
合成9/9，5MiB非末段+4字节末段及精确完成；发送前/途中大小变更
分别拒绝/Unknown。见[验收](https/README-CN.md)。根HTTP精确锁
已更新ec19cda，根明文仅小末段回环诊断。不是真实AWS验收。

### 显式可恢复下载分段

`PlanDownload` 精确绑定可信主机/原始路径/强ETag/总长/窗口（非空对象、
≤1MiB），`BeginDownload`偏移0，单次取范围后`ProposeDownloadWindow`
校验总长/ETag/末尾/长度及SHA256链，提案不公开推进后游标。
`PublishDownloadSegment`仅在调用方拥有的规范相对目录中发布一个
新段，占用不覆盖或自动接受。`ReconcileDownloadSegment`只重新读取
精确持有普通文件大小/SHA；之后独立`PublishDownloadCheckpoint`复核
分段并发布不可变检查点，恢复只接受精确现有段/文本。无扫描、隐藏
删除、双文件原子、断电保证或全文件合并；下一成功前保存可信前态。
恢复需独立可信摘要，不认证同时篡改文本和摘要；目录及内容版本
调用方管理。不推荐TB单文件默认数百万小段，待持有写者。严格9/482/78，
纯VM/Native各2/2含1TiB逻辑偏移；双后端实际不覆盖、占用错误、
恢复、非法UTF8检查点及段篡改拒绝，每后端专属20KiB目录清理。

经验证原生HTTPS恢复窗口Linux x64 TLS1.3实际7/7，含双小窗口
发布/对账、高逻辑偏移及错ETag/总长/占用拒绝，见[验收](https/README-CN.md)。

- Optional Linux x64 anonymous held direct assembly: `OpenDownloadAssembly(plan,destination)`, explicit `AppendRange(checkedRange)` or `AppendSegment(directory,checkedProposal)`, `Cursor()`, `Finish(expectedChain)` or `Abort()`. Existing private parent, exact ETag/size/window chain, <=1MiB windows, no whole-file allocation, no file visible until atomic exclusive publication. Caller must supply authentic checked range and trusted expected chain (not server checksum); saved segment reread via held size+SHA, mismatched window consumes writer. No overwrite/replay, no crash-resume for anonymous file (persisted segment/checkpoint path remains separate). Inspect Committed/VisibilityKnown/PathStable/Durable independently; tmpfs durable=false, never replay unknown/committed. Requires Wang511243f6 or later verified held-writer support; Mac/Win Unsupported. Actual unprivileged Linux amd64 ELF bace3841cb554155df589f161735f83e7587f9f58afa0b302b0ecdba6dd94dda on Kiri AArch64 Docker28.0.0 via amd64 target execution (not physical x64 throughput), UID65534 CapEff0, synthetic7B direct/saved chain exact, occupied/partial/stale/tamper unchanged, 1TiB logical open+abort no allocation. Fixture `integration/DownloadAssembly.wang`. No real AWS or giant data.
- 可选 Linux x64 匿名持有文件组装：显式范围或已校验分段，精确 ETag/长度/链；每窗口<=1MiB、不可见临时文件、不覆盖或重放，提交标记独立。匿名文件不支持崩溃恢复，既有持久化分段方案独立。普通UID实际7字节及1TiB逻辑打开/终止；AArch64宿主 amd64目标执行，非实体 x64 吞吐。

## Canonical migration receipt

Current source requires PascalCase aliases `S3`, `S3Https`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 17/17 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/553/83 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.

### ListObjectsV2 可选校验元数据

每个 Contents 内允许官方十种互不重复的 ChecksumAlgorithm 值及至多一个
ChecksumType（COMPOSITE/FULL_OBJECT），原始标量文本上限16字节、最多额外11字段。
非法、重复、空、嵌套、属性或未知字段均拒绝整页；识别后不保留这些元数据，
不视为内容校验凭据、不改变 ListedObject、ETag、范围和分页。Owner、RestoreStatus、
目录桶及实际内容校验仍独立。官方 Wang 1.1.0 Linux x86_64、CWANG=0、
精确已锁 HTTP 本地路径暂存，严格516/10/0，Source/WBC/native 各2/2，
四项命令退出0且stderr为空，临时目录已清理。仅小型合成 XML，
无真实 S3、网络/TLS、凭据、存储、吞吐、Git安装或其他目标验收，未重跑旧套件。
