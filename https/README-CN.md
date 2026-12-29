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
