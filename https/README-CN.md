# wang-s3-https

[English](README.md) | 简体中文 | [API](docs/api/zh-CN/index.html)

原生 Linux x64 musl 的可选 TLS1.3 S3 SigV4 传输子包，根包不引入TLS；
原明文本地接口仍只允许诊断回环。独立可信域名、数字IPv4端点、端口、
DER CA、签名Host及凭据；TLS验证通过后才发送签名应用数据，不自动
查DNS、跳转、重放、信任跳过或降级明文。
FetchVerified 支持GET/HEAD/PUT/DELETE，暂拒POST；
ReadRangeVerified 共享根包≤1MiB有界精确范围及强ETag/If-Match，
后续读须明确同一表示身份，ETag非校验和，不分配整个对象。
原生Linux x64明确链接可信同编译器TLS静态库及unwind；
不支持VM/WBC/其他原生目标、系统CA、实际AWS、multipart/XML。

实际 Kiri Linux x64 静态9/9，独立TLS1.3 Go对端：
精确签名二进制PUT及查询、1TiB逻辑4字节范围、错误CA及域名、
URL域名不匹配派发前拒绝、302无重放、错误/重复ETag、截断。
未发送真实云凭据或访问AWS。可信编译器和库哈希及复现脚本见
[英文契约](README.md)。根包回归VM/Native各5/5，以及实际本地7/7。

公开同源冷安装验收：S3根/HTTPS子包同一85b40755，HTTP根/HTTPS
子包同一10438542；四条v3锁记录严格检查通过，锁字节不变，
已安装子包来源验证的4项API与独立源码一致，双语确定性生成通过。
未重复原生运行或重编静态库；独立冷缓存已清理。

`ListObjectsVerified` 共享根包精确签名、媒体状态及XML范围验证，
独立可信端点/名称/DER CA，不自动续页或重放。Linux x64 合成TLS1.3
独立Go HMAC报文9/9：首续页、桶错误、200错误XML、跳转、错误CA/名称
无HTTP、范围不符无TCP、截断。严格12/408/64，20MiB专属临时目录已清理。
非真实AWS。

### 类型化小多段生命周期

四个Verified接口显式处理非空单末段≤896KiB，独立可信TLS，
无通用POST、自动重试或隐藏终止。Unknown保留已知upload ID，禁止重放。
实际Linux x64 TLS1.3独立HMAC 11/11；完成/终止/大段TCP前拒绝/启动
错误/重复ETag/完成200 Error/跳转/截断/错误信任名称无HTTP/范围错误
无TCP。仅实际4字节，严格12/450/70，20MiB专属目录已清理。
`WANG_S3_NATIVE_PROFILE=multipart` 可运行精确冷安装门禁。非真实AWS，
未证明正常≥5MiB流式分段、持久恢复或并行远端清理。

精确公开源码ee52473根/HTTPS及HTTP1043854根/HTTPS冷安装四条v3，
严格11/365/61，VM不联网前置拒绝通过；锁字节不变SHA256
`46e89eb2d9070a816f66bdc21f45bd9fd3f88201b7c474f14d67ae23dc38db39`。
安装子包源码来源API9/7与直接源码逐项一致，确定性锚点通过。
1.4MiB专属冷目录已清理，未重复原生TLS11/11编译。

## 当前持有文件多段流式上传

使用HTTP精确根及HTTPS ec19cda，`PlanMultipart`、`OpenMultipartSource`、
`InitiateMultipartVerified`、逐段显式`UploadMultipartPartVerified`、
`CompleteMultipartVerified`或`AbortMultipartVerified`，结束/失败都显式
`source.Close()`。非末段至少5MiB，末段正长度，逻辑最多10,000×5GiB。
同一持有描述符以64KiB窗口读，官方链式签名精确固定线缆长度、
逐段回执及每段截止≤60s；无全文件缓冲、预哈希、重开路径、重试/跳转。
发送前、窗口间、零终止前大小校验不等于不可变快照，等长原地改写
无法检测，调用方管理文件版本；头发送后任何不明确效果保留ID并
Unknown，禁止重放或终止直到独立对账。ETag非摘要。
实际Linux x64原生TLS1.3独立Go对端9/9，5MiB非末段+4字节末段完成，
每签名、线缆长度、有序ETag精确；小流、终止、源长错、发送前变更、
途中截断无零终止/Unknown、重复ETag、错CA无HTTP、错范围无上传。
合成稀疏文件5MiB+4逻辑，仅四字节尾部落盘，实际转移5MiB+4；
专属20MiB交叉构建及guest临时清理。严格12/482/75、私有句柄直读及
反射拒绝、纯多段VM/Native各3/3。非真实AWS、持久恢复或其他平台证明。

精确公开流式源码ee0843d及HTTP ec19cda根/HTTPS冷安装四条v3，
严格12/482/75、VM缺失来源及无网络前置拒绝通过，锁字节不变
SHA256 `ca082216f73545c5d8c29b5b3940485448320063733a13a26b1c79eb5abb8dca`。
安装S3子包API14/12及HTTP子包20/10与直接源码逐项匹配、确定性
EN/ZH检查通过，1.6MiB专属缓存删除；未重复原生9/9。

## 经验证可恢复下载窗口

`ReadDownloadWindowVerified`绑定游标主机/路径/强ETag及独立可信端点/
名称/CA，一次签名HTTPS范围；调用方独立提案、分段不覆盖发布/精确
对账及检查点独立发布/对账。无自动推进、重试、覆盖、扫描或全文件
合并；独立信任摘要非签名或历史审计，双文件不原子也无断电保证。
实际Linux x64 TLS1.3独立HMAC 7/7：4+3字节双窗口持久发布/恢复/
对账、1TiB逻辑偏移实际3字节（合成可信前态，无前段历史）、错ETag/
总长无文件、占用错误字节保留、错CA无HTTP、错范围无TCP。严格
12/522/81，20MiB专属构建及guest小文件清理。`download`验收配置，
无大磁盘及真实云凭据。

精确当前下载源码517078f及HTTP ec19cda根/HTTPS冷安装四条v3，
严格12/522/81，VM无网络前置拒绝，锁字节不变SHA256
`6c355d92ece65e63e8b446c221bd233f2a7471a70d4e2177b62f8c26ec30e533`。
安装子包API15/13与直接源码一致，确定性EN/ZH检查，1.9MiB专属
冷缓存清理。实际原生7/7独立，不重复构建。

当前官方目标为 CWANG=0 内置验证提供者，无用户外部TLS库或C工具链。测试驱动默认0，拒绝外部档案变量，独立锁缓存、仅允许Git用于锁定源码校验的PATH与干净HOME构建（无外部C编译器/工具链），实际子进程仅CWANG=0及空PATH；不自动回退。明确选择1及审核档案仅用于历史过渡兼容，不计入官方验收。上述原生TLS实测为历史外部提供者结果，stock0实际回执待独立验证。
默认可选独立验收使用明确哈希的预构建Linux amd64 peer；缺失即报告不可用，不隐式编译。维护者可显式选择WANG_GATE_PREPARE_PEER=1准备独立测试peer，无Go依赖下载。
用户允许外部 Git 处理包获取及锁定源码校验；编译与运行不得依赖外部C工具链或档案。实际子进程仍空PATH。

## stock0 编译器内置提供器实际收据

根和 HTTPS 子包精确 `8a04065654733a0998493e52c8a1a11578dcf7b3`，HTTP 根和 HTTPS 子包 `ec19cda03c975cf88c085ef19447426253bcdcb7`，v3 四行，锁哈希不变。Wang 1.0.10 编译器 SHA256 `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`，公共核心8b3b3140；干净 HOME、仅 Git 源码托管 PATH、严格 12/540/83 模块/函数/结构、无外部 TLS archive/C 编译器/SDK。实际 Linux amd64 静态 ELF `ac5c3965602bc45d14b0f3f6bedf0c9df2b8dd880f2059213927f029b248c728`。**10/10 真实合成签名 TLS 分段组装；非特权 UID65534，持有式发布，错误 ETag/总长/证书链/CA/范围、已占用/竞争/过早结束拒绝**。物理 AArch64 Kiri 上缓存 amd64 guest、1 CPU/256MiB、network-none，合成临时目录及容器已清理。不推断物理 x64 性能、真实集群/云凭证、其他目标或 VM/WBC TLS。独立测试工具不是应用依赖，复现见英文 README。

## Canonical migration receipt

Current source requires PascalCase aliases `S3`, `S3Https`, `WangHttp`, `WangHttps`. Historical lower-alias dependency examples and old HTTP pins above remain historical proof only; current exact HTTP source efa2511f6d8a63b89f3a1be14b043e4e487c2206. CWANG=0 Mac retirement compiler19f2689062bb: root strict ownership clean, 17/17 existing local synthetic VM tests, optional HTTPS local same-candidate graph 11/553/83 ownership clean. No actual cloud/service or new native/TLS peer acceptance.
Existing external private owner/reflection/transport denial probes passed on canonical local graph; no network.
