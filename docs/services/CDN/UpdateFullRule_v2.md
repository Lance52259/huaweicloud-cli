# UpdateFullRule

全量更新规则引擎规则。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/domains/{{domain_name}}/rules/full-update`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_name
    required    string    path    **参数解释：**
    加速域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].conditions.match.logic
    required    string    body    **参数解释：**
    逻辑运算符
    **约束限制：**
    不涉及
    **取值范围：**
    - and: 与关系
    - or: 或关系
    
    **默认取值：**
    不涉及
  --rules.[N].name
    required    string    body    **参数解释：**
    规则名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-50个字符
    - 由中文字符、英文字母、数字及“-”、“_”组成
    
    **默认取值：**
    不涉及
  --rules.[N].priority
    required    integer    body    **参数解释：**
    规则的优先级，数值越大，优先级越高
    **约束限制：**
    优先级不能重复
    **取值范围：**
    1-1000
    **默认取值：**
    不涉及
  --rules.[N].status
    required    string    body    **参数解释：**
    是否开启规则
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 开启
    - off: 关闭
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].access_control.type
    optional    string    body    **参数解释：**
    访问控制类型
    **约束限制：**
    不涉及
    **取值范围：**
    - block: 拒绝
    - trust: 允许
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].browser_cache_rule.cache_type
    optional    string    body    **参数解释：**
    缓存生效类型
    **约束限制：**
    不涉及
    **取值范围：**
    - follow_origin: 遵循源站的缓存策略，即Cache-Control头部的设置
    - ttl: 浏览器缓存遵循当前规则设置的过期时间
    - never: 浏览器不缓存资源
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].browser_cache_rule.ttl
    optional    integer    body    **参数解释：**
    缓存过期时间
    **约束限制：**
    - 最大支持365天
    - 当缓存生效类型为ttl时必填
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].browser_cache_rule.ttl_unit
    optional    string    body    **参数解释：**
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
  --rules.[N].actions.[N].cache_rule.follow_origin
    optional    string    body    **参数解释：**
    缓存过期时间来源，设置CDN节点的缓存遵循源站还是CDN侧的配置
    **约束限制：**
    不涉及
    **取值范围：**
    - on: CDN节点的缓存过期时间遵循源站的设置
    - off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
    - min_ttl: CDN节点的缓存过期时间取缓存规则和源站二者的最小值
    
    **默认取值：**
    off: CDN节点的缓存过期时间遵循“缓存规则”中的“缓存过期时间”
  --rules.[N].actions.[N].cache_rule.force_cache
    optional    string    body    **参数解释：**
    强制缓存：CDN节点缓存过期时间是否忽略源站响应头Cache-Control中的no-cache、private、no-store字段
    **约束限制：**
    强制缓存与缓存过期时间来源功能配合使用，具体使用限制及配置效果请参考CDN用户指南的配置节点缓存规则章节
    **取值范围：**
    - on: 打开强制缓存
    - off: 关闭强制缓存
    
    **默认取值：**
    off: 关闭强制缓存
  --rules.[N].actions.[N].cache_rule.ttl
    optional    integer    body    **参数解释：**
    资源在CDN节点的缓存过期时间
    **约束限制：**
    最大支持365天
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].cache_rule.ttl_unit
    optional    string    body    **参数解释：**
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
  --rules.[N].actions.[N].error_code_cache.[N].code
    optional    integer    body    **参数解释：**
    需要缓存的错误码
    **约束限制：**
    不涉及
    **取值范围：**
    - 3xx: 301, 302
    - 4xx: 400, 403, 404, 405, 414
    - 5xx: 501, 502, 503, 504
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].error_code_cache.[N].ttl
    optional    integer    body    **参数解释：**
    错误码缓存时间
    **约束限制：**
    不涉及
    **取值范围：**
    0-31536000，单位：秒
    > 3XX状态码缓存时间范围为0-20s
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].bucket_access_key
    optional    string    body    **参数解释：**
    第三方对象存储访问密钥
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].bucket_name
    optional    string    body    **参数解释：**
    第三方对象存储名称
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].bucket_region
    optional    string    body    **参数解释：**
    第三方对象存储区域
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].bucket_secret_key
    optional    string    body    **参数解释：**
    第三方对象存储密钥
    **约束限制：**
    源站类型为第三方桶时必填
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].host_name
    optional    string    body    **参数解释：**
    回源HOST
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    加速域名
  --rules.[N].actions.[N].flexible_origin.[N].http_port
    optional    integer    body    **参数解释：**
    HTTP端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    80
  --rules.[N].actions.[N].flexible_origin.[N].https_port
    optional    integer    body    **参数解释：**
    HTTPS端口
    **约束限制：**
    不涉及
    **取值范围：**
    1-65535
    **默认取值：**
    443
  --rules.[N].actions.[N].flexible_origin.[N].ip_or_domain
    optional    string    body    **参数解释：**
    源站IP或者域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].obs_bucket_type
    optional    string    body    **参数解释：**
    OBS桶类型
    **约束限制：**
    源站类型是“OBS桶域名”时需要传该参数
    **取值范围：**
    - private: 私有桶
    - public: 公有桶
    
    **默认取值：**
    public: 公有桶
  --rules.[N].actions.[N].flexible_origin.[N].origin_protocol
    optional    string    body    **参数解释：**
    指定CDN回源时的请求协议
    **约束限制：**
    不涉及
    **取值范围：**
    - follow: 协议跟随
    - http: http协议
    - https: https协议
    
    **默认取值：**
    http: http协议
  --rules.[N].actions.[N].flexible_origin.[N].priority
    optional    integer    body    **参数解释：**
    优先级，值越大优先级越高
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].flexible_origin.[N].sources_type
    optional    string    body    **参数解释：**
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
  --rules.[N].actions.[N].flexible_origin.[N].weight
    optional    integer    body    **参数解释：**
    权重，值越大回源到该源站的次数越多。多个优先级相同的源站，由权重决定回源到各个源站的比例
    **约束限制：**
    不涉及
    **取值范围：**
    1-100
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].http_response_header.[N].action
    optional    string    body    设置http响应头操作类型，取值“set/delete”。set代表设置，delete代表删除。
  --rules.[N].actions.[N].http_response_header.[N].name
    optional    string    body    设置HTTP响应头参数。取值："Content-Disposition", "Content-Language", "Access-Control-Allow-Origin","Access-Control-Allow-Methods", "Access-Control-Max-Age", "Access-Control-Expose-Headers"或自定义头部。格式要求：长度1-100，以字母开头，可以使用字母、数字和短横杠。
  --rules.[N].actions.[N].http_response_header.[N].value
    optional    string    body    设置HTTP响应头参数的值。自定义HTTP响应头参数长度范围1-256，支持字母、数字和特定字符（.-_*#!&+|^~'"/:;,=@?<>）。
  --rules.[N].actions.[N].origin_request_header.[N].action
    optional    string    body    回源请求头设置类型。delete：删除，set：设置。同一个请求头字段只允许删除或者设置。设置：若原始回源请求中不存在该字段，先执行新增再执行设置。
  --rules.[N].actions.[N].origin_request_header.[N].name
    optional    string    body    设置回源请求头参数。格式要求：由数字，大小写字母，中划线组成，只能以字母开头。
  --rules.[N].actions.[N].origin_request_header.[N].value
    optional    string    body    设置回源请求头参数的值。当为删除动作时，可不填。格式要求：长度1-512。不支持中文，不支持变量配置，如：$client_ip,$remote_port等。
  --rules.[N].actions.[N].origin_request_url_rewrite.rewrite_type
    optional    string    body    **参数解释：**
    改写方式
    **约束限制：**
    不涉及
    **取值范围：**
    - simple: 精确改写
    - wildcard: 捕获改写
    - regex: 正则改写（白名单功能，请提交工单开放该配置）
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].origin_request_url_rewrite.source_url
    optional    string    body    **参数解释：**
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
  --rules.[N].actions.[N].origin_request_url_rewrite.target_url
    optional    string    body    **参数解释：**
    替换后的URI
    **约束限制：**
    **取值范围：**
    - 1-256个字符
    - 以正斜线（/）开头的URI，不含http(s)://头及域名
    
    > 通配符 * 可通过$n捕获（n=1,2,3...，例如：/newtest/$1/$2.jpg）
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].request_limit_rule.limit_rate_after
    optional    integer    body    **参数解释：**
    限速条件
    > 例如：type=size，limit_rate_after=50表示从传输50个字节后开始限速且限速值为limit_rate_value
    
    **约束限制：**
    不涉及
    **取值范围：**
    0-1073741824，单位：byte
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].request_limit_rule.limit_rate_value
    optional    integer    body    **参数解释：**
    限速值，即达到限速条件后的最大访问速度
    **约束限制：**
    不涉及
    **取值范围：**
    0-104857600，单位：Bps
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].request_url_rewrite.execution_mode
    optional    string    body    **参数解释：**
    执行规则
    **约束限制：**
    不涉及
    **取值范围：**
    - redirect: 如果请求的URL匹配了当前规则，该请求将被重定向到目标Path。执行完当前规则后，当存在其他配置规则时，会继续匹配剩余规则
    - break: 如果请求的URL匹配了当前规则，请求将被改写为目标Path。执行完当前规则后，当存在其他配置规则时，将不再匹配剩余规则，此时不支持配置重定向Host和重定向状态码，返回状态码200
    
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].request_url_rewrite.inherit_param
    optional    string    body    **参数解释：**
    重定向URL是否携带请求参数
    **约束限制：**
    不涉及
    **取值范围：**
    - on: 携带
    - off: 不携带
    
    **默认取值：**
    on: 携带
  --rules.[N].actions.[N].request_url_rewrite.redirect_host
    optional    string    body    **参数解释：**
    支持将客户端请求重定向到其他域名
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-255个字符
    - 必须以http://或https://开头
    
    **默认取值：**
    不填时默认为当前域名
  --rules.[N].actions.[N].request_url_rewrite.redirect_status_code
    optional    integer    body    **参数解释：**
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
  --rules.[N].actions.[N].request_url_rewrite.redirect_url
    optional    string    body    **参数解释：**
    重定向URL
    **约束限制：**
    - 重定向后的URL，以正斜线（/）开头，不含http://头及域名，如：/test/index.html
    - 当匹配类型为全路径时，"\*"可以用“$1”捕获，例如：匹配内容为/test/\*.jpg，重定向URL配置为/newtest/$1.jpg，则用户请求/test/11.jpg时，$1捕获11，重定向后请求的URL为/newtest/11.jpg
    
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --rules.[N].actions.[N].request_url_rewrite.rewrite_type
    optional    string    body    **参数解释：**
    改写方式
    **约束限制：**
    - regex为白名单controlled功能，非白名单用户不开放
    
    **取值范围：**
    - simple: 精确改写
    - regex: 正则改写
    
    **默认取值：**
    simple: 精确改写
  --rules.[N].actions.[N].request_url_rewrite.source_url
    optional    string    body    **参数解释：**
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
  --rules.[N].conditions.match.criteria.[N].case_sensitive
    optional    boolean    body    **参数解释：**
    是否区分大小写
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 区分大小写
    - false: 不区分大小写
    
    **默认取值：**
    false: 不区分大小写
  --rules.[N].conditions.match.criteria.[N].logic
    optional    string    body    **参数解释：**
    嵌套条件逻辑运算符
    **约束限制：**
    不涉及
    **取值范围：**
    - and: 与关系
    - or: 或关系
    
    **默认取值：**
    不涉及
  --rules.[N].conditions.match.criteria.[N].match_pattern.[N]
    optional    array<string>    body    **参数解释：**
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
  --rules.[N].conditions.match.criteria.[N].match_target_name
    optional    string    body    **参数解释：**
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
  --rules.[N].conditions.match.criteria.[N].match_target_type
    optional    string    body    **参数解释：**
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
  --rules.[N].conditions.match.criteria.[N].match_type
    optional    string    body    **参数解释：**
    匹配算法
    **约束限制：**
    不涉及
    **取值范围：**
    contains：包含匹配，匹配到match_pattern任意一个条件即匹配成功
    **默认取值：**
    不涉及
  --rules.[N].conditions.match.criteria.[N].negate
    optional    boolean    body    **参数解释：**
    是否取反，与match_type配合使用。例：negate配置为true，match_type配置为contains，则实际业务逻辑将转换为not_contains
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 取反
    - false: 不取反
    
    **默认取值：**
    false: 不取反
  --rules.[N].rule_id
    optional    string    body    **参数解释：**
    规则ID，可以通过查询规则引擎列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDN UpdateFullRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDN UpdateFullRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "rules": [
      {
        "actions": [
          {
            "access_control": {
              "type": "string"
            },
            "browser_cache_rule": {
              "cache_type": "ttl",
              "ttl": 20,
              "ttl_unit": "h"
            },
            "cache_rule": {
              "follow_origin": "string",
              "force_cache": "string",
              "ttl": 0,
              "ttl_unit": "string"
            },
            "error_code_cache": [
              {
                "code": 403,
                "ttl": 60
              }
            ],
            "flexible_origin": [
              {
                "bucket_access_key": "string",
                "bucket_name": "string",
                "bucket_region": "string",
                "bucket_secret_key": "string",
                "host_name": "string",
                "http_port": 0,
                "https_port": 0,
                "ip_or_domain": "string",
                "obs_bucket_type": "string",
                "origin_protocol": "string",
                "priority": 0,
                "sources_type": "string",
                "weight": 1
              }
            ],
            "http_response_header": [
              {
                "action": "string",
                "name": "string",
                "value": "string"
              }
            ],
            "origin_request_header": [
              {
                "action": "set",
                "name": "header",
                "value": "value"
              }
            ],
            "origin_request_url_rewrite": {
              "rewrite_type": "string",
              "source_url": "string",
              "target_url": "string"
            },
            "request_limit_rule": {
              "limit_rate_after": 1024,
              "limit_rate_value": 0
            },
            "request_url_rewrite": {
              "execution_mode": "redirect",
              "inherit_param": "string",
              "redirect_host": "http://www.example.com",
              "redirect_status_code": 301,
              "redirect_url": "/test/index.html",
              "rewrite_type": "simple",
              "source_url": "string"
            }
          }
        ],
        "conditions": {
          "match": {
            "criteria": [
              {
                "case_sensitive": true,
                "logic": "string",
                "match_pattern": [
                  {}
                ],
                "match_target_name": "string",
                "match_target_type": "string",
                "match_type": "string",
                "negate": true
              }
            ],
            "logic": "string"
          }
        },
        "name": "string",
        "priority": 0,
        "rule_id": "string",
        "status": "string"
      }
    ]
  },
  "path": {
    "domain_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDN UpdateFullRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
