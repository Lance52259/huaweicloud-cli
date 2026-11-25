# ShowAppliedTemplateRecord

查询域名模板应用记录。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/tml-apply-records`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    **参数解释：**
    每页应用记录的数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-10000
    **默认取值：**
    30
  --offset
    optional    integer    query    **参数解释：**
    查询的页码
    **约束限制：**
    不涉及
    **取值范围：**
    0-65535
    **默认取值：**
    0
  --operator_id
    optional    string    query    **参数解释：**
    域名模板操作ID，可以通过本接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_id
    optional    string    query    **参数解释：**
    域名模板ID，可以通过查询域名模板列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --tml_name
    optional    string    query    **参数解释：**
    域名模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-100个字符
    - 仅支持字母、数字、中文、下划线（_）、中横线（-）
    
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 10,
    "offset": 0,
    "operator_id": "baf0a4e5118c41aea9dde6979ddf467b",
    "tml_id": "d7477d43ab704d0e91a818e906bc9899",
    "tml_name": "tml_name"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN ShowAppliedTemplateRecord/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    查询域名模板总数
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].status
    string    **参数解释：**
    应用模板结果
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 应用模板成功
    - fail: 应用模板失败
    
    **默认取值：**
    不涉及
  elements.[N].operator_id
    string    **参数解释：**
    操作ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].tml_name
    string    **参数解释：**
    域名模板名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-100个字符
    - 仅支持字母、数字、中文、下划线（_）、中横线（-）
    
    **默认取值：**
    不涉及
  elements.[N].remark
    string    **参数解释：**
    域名模板描述
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].tml_id
    string    **参数解释：**
    域名模板ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].apply_time
    integer    **参数解释：**
    域名模板应用时间，Unix时间戳格式，单位为毫秒
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].type
    integer    **参数解释：**
    域名模板类型
    **约束限制：**
    不涉及
    **取值范围：**
    - 1: 系统预置模板
    - 2: 租户自定义模板
    
    **默认取值：**
    不涉及
  elements.[N].account_id
    string    **参数解释：**
    账户ID
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].resources.[N].status
    string    **参数解释：**
    应用模板状态（域名粒度）
    **约束限制：**
    不涉及
    **取值范围：**
    - success: 应用模板成功
    - fail: 应用模板失败
    
    **默认取值：**
    不涉及
  elements.[N].resources.[N].domain_name
    string    **参数解释：**
    域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].resources.[N].error_msg
    string    **参数解释：**
    错误信息
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.http_response_header.[N].name
    string    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  elements.[N].configs.http_response_header.[N].value
    string    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  elements.[N].configs.http_response_header.[N].action
    string    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  elements.[N].configs.cache_rules.[N].match_type
    string    **参数解释：**
    匹配类型
    **约束限制：**
    不涉及
    **取值范围：**
    - all: 匹配所有文件
    - file_extension: 按文件后缀匹配
    - catalog: 按目录匹配
    - full_path: 全路径匹配
    - home_page: 按首页匹配
    
    **默认取值：**
    不涉及
  elements.[N].configs.cache_rules.[N].match_value
    string    **参数解释：**
    缓存规则匹配内容
    **约束限制：**
    - 当match_type为all时，置空
    - 当match_type为file_extension时，为文件后缀，输入首字符为“.”，以“,”或“;”分隔，如.jpg,.zip,.exe，并且输入的文件名后缀总数不超过100个，总字符不超过1000
    - 当match_type为catalog时，为目录路径，输入要求以“/”作为首字符， 以“,”或“;”分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过20个，总字符不超过255
    - 当match_type为full_path时，为全路径，输入要求以“/”作为首字符，支持匹配指定目录下的具体文件，或者带通配符“\*”的文件，单条全路径缓存规则里仅支持配置一个全路径，如/test/index.html或/test/\*.jpg，不可配置/*
    - 当match_type为home_page时，置空
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.cache_rules.[N].ttl
    integer    **参数解释：**
    资源在CDN节点的缓存过期时间，单位由ttl_unit参数指定
    **约束限制：**
    最大支持365天
    **取值范围：**
    不涉及
    **默认取值：**
    0
  elements.[N].configs.cache_rules.[N].ttl_unit
    string    **参数解释：**
    缓存过期时间单位
    **约束限制：**
    不涉及
    **取值范围：**
    - s: 秒
    - m: 分
    - h: 小时
    - d: 天
    
    **默认取值：**
    不涉及
  elements.[N].configs.cache_rules.[N].priority
    integer    **参数解释：**
    缓存规则的优先级，数值越大，优先级越高
    **约束限制：**
    优先级不能相同
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  elements.[N].configs.cache_rules.[N].follow_origin
    string    **参数解释：**
    缓存过期时间来源，设置CDN节点的缓存遵循源站还是CDN侧的配置
    **约束限制：**
    不涉及
    **取值范围：**
    - on: CDN节点的缓存过期时间遵循源站的设置
    - off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
    - min_ttl: CDN节点的缓存过期时间取缓存规则和源站二者的最小值
    
    **默认取值：**
    off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
  elements.[N].configs.cache_rules.[N].force_cache
    string    **参数解释：**
    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段
    **约束限制：**
    强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节
    **取值范围：**
    - on: 打开强制缓存
    - off: 关闭强制缓存
    
    **默认取值：**
    off: 关闭强制缓存
  elements.[N].configs.cache_rules.[N].url_parameter_type
    string    **参数解释：**
    URL参数
    **约束限制：**
    不涉及
    **取值范围：**
    - del_params: 忽略指定URL参数
    - reserve_params: 保留指定URL参数
    - ignore_url_params: 忽略全部URL参数
    - full_url: 使用完整URL参数
    
    **默认取值：**
    full_url: 使用完整URL参数
  elements.[N].configs.cache_rules.[N].url_parameter_value
    string    **参数解释：**
    URL参数值
    **约束限制：**
    - 最多配置30条参数值
    - 以“,”或“;”分隔
    - 当url_parameter_type为del_params或reserve_params时必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.cache_rules.[N].stale_while_revalidate
    string    **参数解释：**
    如果您的源站的Cache-Control头部设置了stale-while-revalidate=***（***为时间），可以在CDN侧开启SWR开关，当CDN节点缓存的资源过期后，如果客户端请求该资源时过期时间没有超过stale-while-revalidate设置的时间，浏览器仍然返回已缓存的资源，同时cdn节点会回源请求最新的资源并缓存，用户再次请求时就会得到最新的资源。
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    off: 关闭
  elements.[N].configs.origin_follow302_status
    string    **参数解释：**
    开启回源跟随，当源站地址因业务需求做了301/302 重定向，CDN节点会先跳转到301/302对应地址获取资源，缓存后再返回给用户
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  elements.[N].configs.compress.status
    string    智能压缩开关（on：开启，off：关闭）。
  elements.[N].configs.compress.type
    string    智能压缩类型（gzip：gzip压缩，br：brotli压缩）。
  elements.[N].configs.compress.file_type
    string    压缩格式，内容总长度不可超过200个字符，
     多种格式用“,”分割，每组内容不可超过50个字符，
    开启状态下，首次传空时默认值为.js,.html,.css,.xml,.json,.shtml,.htm，否则为上次设置的结果。
  elements.[N].configs.compress.compress_min_length
    integer    压缩区间最小范围
  elements.[N].configs.compress.compress_max_length
    integer    压缩区间最大范围
  elements.[N].configs.origin_range_status
    string    **参数解释：**
    Range回源，开启后，源站在收到CDN节点回源请求时，根据HTTP请求头中的Range信息返回指定范围的数据给CDN节点
    **约束限制：**
    开启Range回源的前提是您的源站支持Range请求，即HTTP请求头中包含Range字段，否则可能导致回源失败
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  elements.[N].configs.ip_filter.type
    string    IP黑白名单类型，off：关闭IP黑白名单，black：IP黑名单，white：IP白名单。
  elements.[N].configs.ip_filter.value
    string    配置IP黑白名单，当type=off时，非必传， 支持IPv6,支持配置IP地址和IP&掩码格式的网段, 多条规则用“,”分割,最多支持配置500个, 多个完全重复的IP/IP段将合并为一个,不支持带通配符的地址，如192.168.0.*。
  elements.[N].configs.referer.type
    string    Referer黑白名单类型，off：关闭Referer黑白名单，black：Referer黑名单，white：Referer白名单。
  elements.[N].configs.referer.value
    string    域名或IP地址，以“,”进行分割，域名、IP地址可以混合输入，支持泛域名和带端口的域名。域名、IP地址总数不超过500个，端口取值范围1-65535。
  elements.[N].configs.referer.include_empty
    boolean    是否包含空Referer，如果是黑名单并开启该选项，则表示无referer不允许访问，如果是白名单并开启该选项，则表示无referer允许访问，true:包含空，false：不包含空，默认值false。
  elements.[N].configs.user_agent_filter.type
    string    UA黑白名单类型
    off：关闭UA黑白名单;
    black：UA黑名单;
    white：UA白名单;
  elements.[N].configs.user_agent_filter.value
    string    配置UA黑白名单，当type=off时，非必传。最多配置50条规则，单条规则不超过100个字符，多条规则用“,”分割。
  elements.[N].configs.user_agent_filter.include_empty
    boolean    是否包含空User-Agent，true:包含，false：不包含。空User-Agent是指没有User-Agent字段或者该字段的值为空。如果黑名单且该字段值为true，则表示空User-Agent不允许访问，如果是白名单且该字段值为true，则表示空User-Agent允许访问。设置User-Agent黑名单时，默认值为false，设置User-Agent白名单时，默认值为true。
  elements.[N].configs.user_agent_filter.ua_list.[N]
    array<string>    配置UA黑白名单，当type=off时，非必传。最多配置10条规则，单条规则不超过100个字符,同时配置value和ua_list时，ua_list生效。
  elements.[N].configs.flow_limit_strategy.[N].strategy_type
    string    **参数解释：**
     用量统计类型
    **约束限制：**
    不涉及
    **取值范围：**
    - instant: 瞬时用量
    - hour: 累计用量（小时）
    - day: 累计用量（天）
    
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].item_type
    string    **参数解释：**
     用量封顶类型
    **约束限制：**
    不涉及
    **取值范围：**
    - bandwidth: 带宽封顶，单位: bit/s
    - traffic: 流量封顶，单位: byte
    
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].limit_value
    integer    **参数解释：**
    用量封顶阈值，域名用量达到该阈值后，将会停用域名
    **约束限制：**
    不涉及
    **取值范围：**
    1000000-10000000000000
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].alarm_percent_threshold
    integer    **参数解释：**
    用量告警阈值，域名用量达到该阈值后，将会发送告警
    **约束限制：**
    不涉及
    **取值范围：**
    10-90
    **默认取值：**
    不涉及
  elements.[N].configs.flow_limit_strategy.[N].ban_time
    integer    **参数解释：**
    域名封禁周期
    **约束限制：**
    ban_time设置为0时，表示不自动解封，需要客户手动解封域名
    **取值范围：**
    - 0: 不自动解封
    - 60: 60分钟，即1个小时
    - 720: 720分钟，即12个小时
    - 1440: 1440分钟，即24个小时
    - 4320: 4320分钟，即3天
    
    **默认取值：**
    0
  elements.[N].configs.origin_request_header.[N].name
    string    设置回源请求头参数。格式要求：由数字，大小写字母，中划线组成，只能以字母开头。
  elements.[N].configs.origin_request_header.[N].value
    string    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1-512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  elements.[N].configs.origin_request_header.[N].action
    string    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  elements.[N].configs.https.https_status
    string    **参数解释：**
    证书配置开关
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    **默认取值：**
    不涉及
  elements.[N].configs.https.certificate_type
    string    **参数解释：**
    证书类型
    **约束限制：**
    不涉及
    **取值范围：**
    - server: 国际证书
    - server_sm: 国密证书
    **默认取值：**
    不涉及
  elements.[N].configs.https.certificate_source
    integer    **参数解释：**
    证书来源
    **约束限制：**
    证书开启时必传
    **取值范围：**
    - 0: 自有证书
    - 2: SCM证书
    **默认取值：**
    不涉及
  elements.[N].configs.https.scm_certificate_id
    string    **参数解释：**
    SCM证书ID，可使用云证书与管理服务（CCM）的查询证书列表接口获取
    **约束限制：**
    配置SCM证书时必传
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.https.certificate_name
    string    **参数解释：**
    证书名称
    **约束限制：**
    - 当证书开启时必传
    - 3-64个字符
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.https.certificate_value
    string    **参数解释：**
    HTTPS协议使用的证书内容
    **约束限制：**
    - 仅支持PEM编码格式
    - 当证书开启时必传
    -  需要传入完整证书链
    **取值范围：**
    证书链长度不超过20KB
    **默认取值：**
    不涉及
  elements.[N].configs.https.private_key
    string    **参数解释：**
    HTTPS协议使用的私钥
    **约束限制：**
    - 当证书开启时必传
    - 仅支持PEM编码格式
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.https.enc_certificate_value
    string    **参数解释：**
    加密证书内容
    **约束限制：**
    - 证书类型为国密证书时必传
    - 仅支持PEM编码格式
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.https.enc_private_key
    string    **参数解释：**
    加密私钥内容
    **约束限制：**
    - 证书类型为国密证书时必传
    - 仅支持PEM编码格式
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.https.certificates.[N].certificate_source
    integer    证书来源，0：自有证书。2：SCM证书。
  elements.[N].configs.https.certificates.[N].scm_certificate_id
    string    SCM证书id
  elements.[N].configs.https.certificates.[N].certificate_type
    string    证书类型，server：国际证书；server_sm：国密证书。
  elements.[N].configs.https.certificates.[N].certificate_name
    string    证书名字，长度限制为3-64字符。
  elements.[N].configs.https.certificates.[N].certificate_value
    string    HTTPS协议使用的证书内容。
     > PEM编码格式。
  elements.[N].configs.https.certificates.[N].private_key
    string    HTTPS协议使用的私钥。
     > PEM编码格式。
  elements.[N].configs.https.certificates.[N].enc_certificate_value
    string    加密证书内容，证书类型为国密证书时必传。
     > PEM编码格式。
  elements.[N].configs.https.certificates.[N].enc_private_key
    string    加密私钥内容，证书类型为国密证书时必传。
     > PEM编码格式。
  elements.[N].configs.https.http2_status
    string    **参数解释：**
    HTTP/2开关，支持客户端采用HTTP/2协议访问CDN节点
    **约束限制：**
    https_status=off时，该值不生效
    **取值范围：**
    - on: 是
    - off: 否
    **默认取值：**
    off: 否
  elements.[N].configs.https.ocsp_stapling_status
    string    **参数解释：**
    是否开启ocsp stapling
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 是
    - off: 否
    **默认取值：**
    不涉及
  elements.[N].configs.quic.status
    string    状态，on：打开，off：关闭。
  elements.[N].configs.force_redirect.status
    string    强制跳转开关（on：打开，off：关闭）。
  elements.[N].configs.force_redirect.type
    string    强制跳转类型（http：强制跳转HTTP，https：强制跳转HTTPS）。
  elements.[N].configs.force_redirect.redirect_code
    integer    重定向跳转码301,302。
  elements.[N].configs.https_tls_version.tls_version
    string    **参数解释：**
    传输层安全性协议，即TLS版本配置
    **约束限制：**
    - 不可全部关闭
    - 需开启连续或单个版本号，例：不可仅开启TLS1.0/1.2而关闭TLS1.1
    - 多版本开启时，使用“,”拼接，例：TLSv1.1,TLSv1.2
    - 配置TLS版本需要先开启HTTPS国际证书
    
    **取值范围：**
    目前支持TLSv1.0/1.1/1.2/1.3四个版本的协议
    
    **默认取值：**
    不涉及
  elements.[N].configs.https_tls_version.cipher_suite_group
    string    **参数解释：**
    加密算法套件组
    **约束限制：**
    TLS版本仅选择1.0和（或）1.1时，不支持选择强加密套件。
    **取值范围：**
    - default: 默认加密套件
    - general: 一般加密套件
    - strict: 强加密套件
    - custom: 自定义加密套件
    
    **默认取值：**
    不涉及
  elements.[N].configs.https_tls_version.cipher_suite
    string    **参数解释：**
    加密套件
    **约束限制：**
    - 当选择自定义加密套件时，必传
    - 选择多个加密套件是以“,”分隔
    
    **取值范围：**
    - ECDHE-ECDSA-AES128-GCM-SHA256
    - ECDHE-ECDSA-AES256-GCM-SHA384
    - ECDHE-RSA-AES128-GCM-SHA256
    - ECDHE-RSA-AES256-GCM-SHA384
    - DHE-RSA-AES128-GCM-SHA256
    - DHE-RSA-AES256-GCM-SHA384
    - ECDHE-ECDSA-AES128-SHA256
    - ECDHE-ECDSA-AES256-SHA384
    - ECDHE-RSA-AES128-SHA
    - ECDHE-RSA-AES128-SHA256
    - ECDHE-RSA-AES256-SHA
    - ECDHE-RSA-AES256-SHA384
    - DHE-RSA-AES128-SHA
    - DHE-RSA-AES128-SHA256
    - DHE-RSA-AES256-SHA
    - DHE-RSA-AES256-SHA256
    - AES128-GCM-SHA256
    - AES256-GCM-SHA384
    - AES128-SHA256
    - AES256-SHA256
    - ECDHE-ECDSA-CHACHA20-POLY1305
    - ECDHE-RSA-CHACHA20-POLY1305
    - DHE-RSA-CHACHA20-POLY1305
    - ECDHE-ECDSA-AES128-SHA
    - ECDHE-ECDSA-AES256-SHA
    - AES128-SHA
    - AES256-SHA
    - DES-CBC3-SHA
    - RC4-SHA
    
    **默认取值：**
    不涉及
  elements.[N].configs.access_area_filter.[N].type
    string    规则类型，黑、白名单二选一。
      - black: 黑名单，如果匹配到黑名单规则，则黑名单所选区域内的用户将无法访问当前资源，返回403状态码。
      - white: 白名单，白名单所选区域以外的用户均无法访问当前资源，返回403状态码。
  elements.[N].configs.access_area_filter.[N].content_type
    string    生效类型。
      - all: 所有文件，所有文件均遵循配置的规则。
      - file_directory: 目录路径，指定目录路径的资源遵循配置的规则。
      - file_path: 全路径，指定路径的资源遵循配置的规则。
  elements.[N].configs.access_area_filter.[N].content_value
    string    生效规则。当content_type为all时，为空或不传。
    当content_type为file_directory时，输入要求以“/”作为首字符，多个目录以“,”进行分隔，如/test/folder01,/test/folder02，并且输入的目录路径总数不超过100个。
    当content_type为file_path时，输入要求以“/”或“\*”作为首字符，支持配置通配符“\*”，通配符不能连续出现且不能超过两个。多个路径以“,”进行分割，如/test/a.txt,/test/b.txt，并且输出的总数不能超过100个。
      > - 不允许配置两条完全一样的白名单或黑名单规则。
      > - 仅允许配置一条生效类型为“所有文件”的规则。
  elements.[N].configs.access_area_filter.[N].area
    string    配置规则适用的区域，多个区域以“,”进行分隔，支持的区域如：CN_IN：中国大陆，AF：阿富汗，IE：爱尔兰，EG：埃及，AU：澳大利亚等。具体的位置编码参见《附录-地理位置编码》查询。
  elements.[N].configs.access_area_filter.[N].exception_ip
    string    例外IP，配置指定IP不执行当前规则。
  elements.[N].configs.url_auth.status
    string    是否开启URL鉴权，on：开启,off：关闭。
  elements.[N].configs.url_auth.type
    string    鉴权方式
    type_a：鉴权方式A
    type_b：鉴权方式B
    type_c1：鉴权方式C1
    type_c2：鉴权方式C2
  elements.[N].configs.url_auth.expire_time
    integer    过期时间：范围：0-31536000单位为秒。
  elements.[N].configs.url_auth.sign_method
    string    加密的算法
    可选择md5或sha256。
  elements.[N].configs.url_auth.match_type
    string    鉴权范围
    - all：所有文件
    - include_file_extension：指定后缀文件参与鉴权
    - exclude_file_extension：指定后缀文件不参与鉴权
  elements.[N].configs.url_auth.match_rule
    string    鉴权文件匹配规则，当match_type为all时，置空。当match_type为include_file_extension或exclude_file_extension时，输入文件后缀，后缀以“.”为首字符，多个后缀以“,”分隔，如.jpg,.zip,.exe。
  elements.[N].configs.url_auth.inherit_config.status
    string    是否开启鉴权继承，on：开启,off：关闭。
  elements.[N].configs.url_auth.inherit_config.inherit_type
    string    **参数解释：**
    为m3u8/mpd索引文件下的ts/mp4文件添加鉴权参数，解决因鉴权不通过导致的ts/mp4文件无法播放的问题
    **约束限制：**
    - 输入多个参数时用“,”分隔，例如“m3u8,mpd”
    - 开启鉴权继承时，该参数必填
    
    **取值范围：**
    - m3u8
    - mpd
    
    **默认取值：**
    不涉及
  elements.[N].configs.url_auth.inherit_config.inherit_time_type
    string    鉴权继承的文件类型时间,
    sys_time：当前系统时间，parent_url_time：与m3u8和mpd访问链接保持一致。
     > 开启鉴权继承时，该参数必填。
  elements.[N].configs.url_auth.key
    string    鉴权KEY
    由6-32位大小写字母、数字构成。
  elements.[N].configs.url_auth.backup_key
    string    鉴权KEY（备）
    由6-32位大小写字母、数字构成。
  elements.[N].configs.url_auth.sign_arg
    string    鉴权参数：1-100位可以由大小写字母、数字、下划线构成（不能以数字开头）。
  elements.[N].configs.url_auth.time_format
    string    时间格式
    dec：十进制
    hex：十六进制
    鉴权方式A：只支持十进制
    鉴权方式B：只支持十进制
    鉴权方式C1：只支持十六进制鉴权方式
    鉴权方式C2：支持十进制/十六进制
  elements.[N].configs.url_auth.time_arg
    string    时间参数名称：当type为“type_c2”时，该字段可选。由1-100个字符组成。必须以字母开头，后面可以衔接任意数字、字母和下划线，不允许出现其他特殊符号。鉴权方式为C2时，不传或传空默认设置为“timestamp”。
  elements.[N].configs.rules.[N].rule_id
    string    **参数解释：**
    规则id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  elements.[N].configs.rules.[N].name
    string    **参数解释：**
    规则名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  elements.[N].configs.rules.[N].status
    string    规则状态，on：开启，off：关闭。
  elements.[N].configs.rules.[N].priority
    integer    **参数解释：**
    此条规则的优先级，数值越大，优先级越高。
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
  elements.[N].configs.rules.[N].conditions.match.logic
    string    **参数解释：**
    逻辑运算符
    **约束限制：**
    不涉及
    **取值范围：**
    - and: 与关系
    - or: 或关系
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_target_type
    string    **参数解释：**
    匹配目标类型
    **约束限制：**
    不涉及
    **取值范围：**
    - scheme: 客户端请求使用的协议类型
    - method: 客户端请求IP使用的请求方法
    - path: 客户端请求URL路径
    - arg: 客户端请求URL中的查询参数
    - extension: 客户端请求IP内容的文件后缀
    - filename: 客户端请求IP内容的文件名称
    - header: HTTP请求头部
    - clientip: 客户端请求IP的客户端IP
    - clientip_version: 客户端请求IP的客户端IP版本
    - ua: 客户端请求IP头中的User-Agent
    - ngx_variable: Nginx变量
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_target_name
    string    **参数解释：**
    匹配目标名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 当匹配目标类型为scheme、method、path、extension、filename、ua时，该值为空
    - 当匹配目标类型为arg时表示查询参数名，长度1-100，由数字，大小写字母，中划线和下划线组成，只能以字母开头
    - 当匹配目标类型为header时表示请求头的名称，长度1-100，由数字，大小写字母，中划线和下划线组成，只能以字母开头
    - 当匹配目标类型为clientip时表示ip来源，取值：connect：建联IP；xff：x-forwarded-for头
    - 当匹配目标类型为clientip_version时表示ip版本来源，取值：connect：建联IP；xff：x-forwarded-for头
    - 当匹配目标类型为ngx_variable时表示Nginx变量名，仅支持$protocol、$arg_、$http_、$scheme、$uri、$ssl_protocol、$ssl_server_name、$remote_addr、$http2、$request_method、$sent_http_
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_type
    string    **参数解释：**
    匹配算法
    **约束限制：**
    不涉及
    **取值范围：**
    contains：包含匹配，匹配到match_pattern任意一个条件即匹配成功
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].match_pattern.[N]
    array<string>    **参数解释：**
    匹配内容
    **约束限制：**
    不涉及
    **取值范围：**
    - 当匹配目标类型为scheme时，取值：HTTP，HTTPS
    - 当匹配目标类型为method时，取值：GET，PUT，POST，DELETE，HEAD，OPTIONS，PATCH，TRACE，CONNECT
    - 当匹配目标类型为clientip_version时，取值：IPv4，IPv6
    - 当匹配目标类型为path和ua时，支持配置通配符“*”
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].negate
    boolean    **参数解释：**
    是否取反，与match_type配合使用。例：negate配置为true，match_type配置为contains，则实际业务逻辑将转换为not_contains
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 取反
    - false: 不取反
    
    **默认取值：**
    false: 不取反
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].case_sensitive
    boolean    **参数解释：**
    是否区分大小写
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 区分大小写
    - false: 不区分大小写
    
    **默认取值：**
    false: 不区分大小写
  elements.[N].configs.rules.[N].conditions.match.criteria.[N].logic
    string    **参数解释：**
    嵌套条件逻辑运算符
    **约束限制：**
    不涉及
    **取值范围：**
    - and: 与关系
    - or: 或关系
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].sources_type
    string    **参数解释：**
    源站类型
    **约束限制：**
    不涉及
    **取值范围：**
    - ipaddr: 源站IP
    - domain: 源站域名
    - obs_bucket: OBS桶域名
    - third_bucket: 第三方桶域名
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].ip_or_domain
    string    **参数解释：**
    源站IP或者域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].obs_bucket_type
    string    **参数解释：**
    OBS桶类型
    **约束限制：**
    源站类型是“OBS桶域名”时需要传该参数
    **取值范围：**
    - private: 私有桶
    - public: 公有桶
    
    **默认取值：**
    public: 公有桶
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_access_key
    string    **参数解释：**
    第三方对象存储访问密钥
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_secret_key
    string    **参数解释：**
    第三方对象存储密钥
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_region
    string    **参数解释：**
    第三方对象存储区域
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].bucket_name
    string    **参数解释：**
    第三方对象存储名称
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].host_name
    string    **参数解释：**
    回源HOST
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    加速域名
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].origin_protocol
    string    **参数解释：**
    指定CDN回源时的请求协议
    **约束限制：**
    不涉及
    **取值范围：**
    - follow: 协议跟随
    - http: http协议
    - https: https协议
    
    **默认取值：**
    http: http协议
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].http_port
    integer    **参数解释：**
    HTTP端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    80
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].https_port
    integer    **参数解释：**
    HTTPS端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    443
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].priority
    integer    **参数解释：**
    优先级，值越大优先级越高
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].flexible_origin.[N].weight
    integer    **参数解释：**
    权重，值越大回源到该源站的次数越多。多个优先级相同的源站，由权重决定回源到各个源站的比例
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].origin_request_header.[N].name
    string    设置回源请求头参数。格式要求：由数字，大小写字母，中划线组成，只能以字母开头。
  elements.[N].configs.rules.[N].actions.[N].origin_request_header.[N].value
    string    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1-512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  elements.[N].configs.rules.[N].actions.[N].origin_request_header.[N].action
    string    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  elements.[N].configs.rules.[N].actions.[N].http_response_header.[N].name
    string    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  elements.[N].configs.rules.[N].actions.[N].http_response_header.[N].value
    string    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  elements.[N].configs.rules.[N].actions.[N].http_response_header.[N].action
    string    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  elements.[N].configs.rules.[N].actions.[N].access_control.type
    string    **参数解释：**
    访问控制类型
    **约束限制：**
    不涉及
    **取值范围：**
    - block: 拒绝
    - trust: 允许
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].request_limit_rule.limit_rate_after
    integer    **参数解释：**
    限速条件
    > 例如：type=size，limit_rate_after=50表示从传输50个字节后开始限速且限速值为limit_rate_value
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-1073741824，单位：byte
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].request_limit_rule.limit_rate_value
    integer    **参数解释：**
    限速值，即达到限速条件后的最大访问速度
    **约束限制：**
    不涉及
    **取值范围：**
    0-104857600，单位：Bps
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].origin_request_url_rewrite.rewrite_type
    string    **参数解释：**
    改写方式
    **约束限制：**
    不涉及
    **取值范围：**
    - simple: 精确改写
    - wildcard: 捕获改写
    - regex: 正则改写（白名单功能，请提交工单开放该配置）
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].origin_request_url_rewrite.source_url
    string    **参数解释：**
    需要替换的URI
    **约束限制：**
    当rewrite_type为wildcard或regex时，该参数必填
    当rewrite_type为regex时，该参数必填必须以“^/”开始，如：^/test
    **取值范围：**
    - 1-512个字符
    - 支持通配符\*匹配，如：/test/\*/\*.mp4
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].origin_request_url_rewrite.target_url
    string    **参数解释：**
    替换后的URI
    **约束限制：**
    **取值范围：**
    - 1-256个字符
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    > 通配符 * 可通过$n捕获（n=1,2,3...，例如：/newtest/$1/$2.jpg）
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].cache_rule.ttl
    integer    **参数解释：**
    资源在CDN节点的缓存过期时间
    **约束限制：**
    最大支持365天
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].cache_rule.ttl_unit
    string    **参数解释：**
    缓存过期时间单位
    **约束限制：**
    不涉及
    **取值范围：**
    - s: 秒
    - m: 分
    - h: 小时
    - d: 天
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].cache_rule.follow_origin
    string    **参数解释：**
    缓存过期时间来源，设置CDN节点的缓存遵循源站还是CDN侧的配置
    **约束限制：**
    不涉及
    **取值范围：**
    - on: CDN节点的缓存过期时间遵循源站的设置
    - off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
    - min_ttl: CDN节点的缓存过期时间取缓存规则和源站二者的最小值
    
    **默认取值：**
    off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
  elements.[N].configs.rules.[N].actions.[N].cache_rule.force_cache
    string    **参数解释：**
    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段
    **约束限制：**
    强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节
    **取值范围：**
    - on: 打开强制缓存
    - off: 关闭强制缓存
    
    **默认取值：**
    off: 关闭强制缓存
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.rewrite_type
    string    **参数解释：**
    改写方式
    **约束限制：**
    - regex为白名单controlled功能，非白名单用户不开放
    
    **取值范围：**
    - simple: 精确改写
    - regex: 正则改写
    
    **默认取值：**
    simple: 精确改写
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.source_url
    string    **参数解释：**
    需要替换的URI
    **约束限制：**
    - 当rewrite_type为wildcard或regex时必填
    - 当rewrite_type为regex时必须以“^/”开始，如：^/test
    
    **取值范围：**
    - 1-512个字符
    - 支持通配符\*匹配，如：/test/\*/\*.mp4
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.redirect_status_code
    integer    **参数解释：**
    重定向状态码
    **约束限制：**
    不涉及
    **取值范围：**
    - 301: 资源被永久转移。
    - 302: 由于不可预见的原因该页面暂不可用。
    - 303: 用于PUT或POST请求完成之后进行页面跳转，防止由于页面刷新导致的操作的重复触发。
    - 307: 由于不可预见的原因该页面暂不可用。
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.redirect_url
    string    **参数解释：**
    重定向URL
    **约束限制：**
    - 重定向后的URL，以正斜线（/）开头，不含http://头及域名，如：/test/index.html
    - 当匹配类型为全路径时，"\*"可以用“$1”捕获，例如：匹配内容为/test/\*.jpg，重定向URL配置为/newtest/$1.jpg，则用户请求/test/11.jpg时，$1捕获11，重定向后请求的URL为/newtest/11.jpg
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.redirect_host
    string    **参数解释：**
    支持将客户端请求重定向到其他域名
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-255个字符
    - 必须以http://或https://开头
    
    **默认取值：**
    不填时默认为当前域名
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.execution_mode
    string    **参数解释：**
    执行规则
    **约束限制：**
    不涉及
    **取值范围：**
    - redirect: 如果请求的URL匹配了当前规则，该请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，会继续匹配剩余规则
    - break: 如果请求的URL匹配了当前规则，请求将被改写为目标Path。执行完当前规则后，当存在其他配置规则时，将不再匹配剩余规则，此时不支持配置重定向Host和重定向状态码，返回状态码200
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].request_url_rewrite.inherit_param
    string    **参数解释：**
    重定向URL是否携带请求参数
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 携带
    - off: 不携带
    
    **默认取值：**
    on: 携带
  elements.[N].configs.rules.[N].actions.[N].browser_cache_rule.cache_type
    string    **参数解释：**
    缓存生效类型
    **约束限制：**
    不涉及
    **取值范围：**
    - follow_origin: 遵循源站的缓存策略，即Cache-Control头部的设置
    - ttl: 浏览器缓存遵循当前规则设置的过期时间
    - never: 浏览器不缓存资源
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].browser_cache_rule.ttl
    integer    **参数解释：**
    缓存过期时间
    **约束限制：**
    - 最大支持365天
    - 当缓存生效类型为ttl时必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].browser_cache_rule.ttl_unit
    string    **参数解释：**
    缓存过期时间单位
    **约束限制：**
    当缓存生效类型为ttl时必填
    **取值范围：**
    - s：秒
    - m：分种
    - h：小时
    - d：天
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].error_code_cache.[N].code
    integer    **参数解释：**
    需要缓存的错误码
    **约束限制：**
    不涉及
    **取值范围：**
    - 3xx: 301, 302
    - 4xx: 400, 403, 404, 405, 414
    - 5xx: 501, 502, 503, 504
    
    **默认取值：**
    不涉及
  elements.[N].configs.rules.[N].actions.[N].error_code_cache.[N].ttl
    integer    **参数解释：**
    错误码缓存时间
    **约束限制：**
    不涉及
    **取值范围：**
    0-31536000，单位：秒
    > 3XX状态码缓存时间范围为0-20s
    
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "account_id": "example****************accountid",
      "apply_time": 1700000000000,
      "configs": {
        "http_response_header": [
          {
            "action": "set",
            "name": "Content-Disposition",
            "value": "example"
          }
        ]
      },
      "operator_id": "example********************tmlid",
      "resources": [
        {
          "domain_name": "www.example.com",
          "error_msg": "",
          "status": "success"
        }
      ],
      "status": "success",
      "tml_id": "example********************tmlid",
      "tml_name": "example",
      "type": 2
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
