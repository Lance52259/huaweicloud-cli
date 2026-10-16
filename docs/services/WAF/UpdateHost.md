# UpdateHost

更新云模式防护域名配置，在没有填入源站信息server的原始数据的情况下，则新的源站信息server会覆盖源站信息，而不是新增源站。此外，请求体可只传需要更新的部分。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PATCH /v1/{{project_id}}/waf/instance/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    域名id，您可以通过调用查询云模式防护域名列表（ListHost）获取域名id
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
  --block_page.custom_page.content
    optional    string    body    根据选择的“页面类型”配置对应的页面内容，具体示例可以参考“Web应用防火墙 WAF”用户手册
  --block_page.custom_page.content_type
    optional    string    body    **参数解释：**
    “自定义”告警页面内容类型
    **约束限制：**
    不涉及
    **取值范围：**
     - text/html
     - text/xml
     - application/json
    **默认取值：**
    不涉及
  --block_page.custom_page.status_code
    optional    string    body    返回状态码
  --block_page.redirect_url
    optional    string    body    “重定向”页面URL
  --block_page.template
    optional    string    body    模板名称，默认页面请输入default，自定义告警页面时请输入custom，重定向请输入redirect
  --certificateid
    optional    string    body    证书id，通过查询证书列表接口（ListCertificates）接口获取证书id 
     - 对外协议为HTTP时不需要填写 
     - 对外协议HTTPS时为必填参数
  --certificatename
    optional    string    body    证书名 
     - 对外协议为HTTP时不需要填写 
     - 对外协议HTTPS时为必填参数
  --cipher
    optional    string    body    加密套件（cipher_1，cipher_2，cipher_3，cipher_4，cipher_default）：
     - cipher_1： 加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH 
     - cipher_2：加密算法为EECDH+AESGCM:EDH+AESGCM 
     - cipher_3：加密算法为ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH 
     - cipher_4：加密算法为ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH 
      cipher_5：加密算法为AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH 
      cipher_6：加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256 
     - cipher_default： 加密算法为ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
  --circuit_breaker.block_time
    optional    integer    body    初次触发宕机的保护时间，即WAF将停止转发用户请求的时间。
  --circuit_breaker.dead_num
    optional    integer    body    502/504数量阈值，每30s累加的502/504数量阈值
  --circuit_breaker.dead_ratio
    optional    number    body    502/504数量占比(%)，总请求数量中502/504数量占比达到所设定值，并且与数量阈值同时满足时触发宕机保护
  --circuit_breaker.superposition_num
    optional    integer    body    连续触发时，保护时间延长最大倍数，叠加周期为3600s。例如，“初次保护时间”设置为180s，“连续触发叠加系数”设置为3。 
     - 当触发次数为2（即小于3）时，保护时间为360s。 
     - 当次数大于等于3时，保护时间为540s。 
     - 当累计保护时间超过1小时（3600s），叠加次数会从头计数。
  --circuit_breaker.sus_block_time
    optional    integer    body    读等待URL请求数量超过阈值后的熔断时间，达到数量阈值所触发的保护时间，即WAF将停止转发用户请求的时间。
  --circuit_breaker.suspend_num
    optional    integer    body    读等待URL请求数量阈值，读等待URL请求数量到达设定值即触发连接保护
  --circuit_breaker.switch
    optional    boolean    body    熔断开关，是否开启连接保护 
     - true：开启连接保护 
     - false: 关闭连接保护
  --exclusive_ip
    optional    boolean    body    是否使用独享ip 
     - true：使用独享ip 
     - false：不使用独享ip
  --extend.{*}
    optional    string    body    扩展字段，用于保存防护域名的一些配置信息。
  --flag.cname
    optional    string    body    old：代表域名使用的老的cname，new：代表域名使用新的cname
  --flag.ipv6
    optional    string    body    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  --flag.is_dual_az
    optional    string    body    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  --flag.pci_3ds
    optional    string    body    是否开启pci_3ds合规认证 
     - true：开启 
     - false：不开启
  --flag.pci_dss
    optional    string    body    是否开启pci_dss合规认证 
     - true：开启 
     - false：不开启
  --forward_header_map.{*}
    optional    string    body    字段转发配置，WAF会将添加的字段插到header中，转给源站；Key不能跟nginx原生字段重复。Value支持的值包括: 
     - $time_local 
     - $request_id 
     - $connection_requests 
     - $tenant_id 
     - $project_id 
     - $remote_addr 
     - $remote_port 
     - $scheme 
     - $request_method 
     - $http_host 
     -$origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
  --http2_enable
    optional    boolean    body    是否支持http2 
     - true：表示支持http2 
     - false：表示不支持http2
  --ipv6_enable
    optional    boolean    body    是否开启IPv6防护，仅专业版和企业版支持IPv6防护。 
     - true：开启IPv6防护 
     - false：关闭IPV6防护
  --paid_type
    optional    string    body    **参数解释：**
    套餐付费模式标识，用于指定套餐的计费方式
    **约束限制：**
    不涉及
    **取值范围：**
     - prePaid:包周期模式
     - postPaid:按需模式
    
    **默认取值：**
    prePaid
  --proxy
    optional    boolean    body    防护域名是否使用代理 
     - false：不使用代理 
     - true：使用代理
  --server.[N].address
    optional    string    body    客户端访问的源站服务器的IP地址
  --server.[N].back_protocol
    optional    string    body    **参数解释：**
    WAF转发客户端请求到防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  --server.[N].front_protocol
    optional    string    body    **参数解释：**
    客户端请求访问防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  --server.[N].port
    optional    integer    body    WAF转发客户端请求到源站服务的业务端口
  --server.[N].type
    optional    string    body    源站地址为ipv4或ipv6
  --server.[N].weight
    optional    integer    body    源站权重，负载均衡算法将按该权重将请求分配给源站，默认值是1，云模式的冗余字段
  --timeout_config.connect_timeout
    optional    integer    body    WAF连接源站超时配置
  --timeout_config.read_timeout
    optional    integer    body    WAF接收源站响应超时配置
  --timeout_config.send_timeout
    optional    integer    body    WAF发送请求到源站超时配置
  --tls
    optional    string    body    配置的最低TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，对于低于最低TLS版本的请求，将无法正常访问网站
  --traffic_mark.cookie
    optional    string    body    Session标记，用于Cookie恶意请求的攻击惩罚功能。在选择Cookie拦截的攻击惩罚功能前，必须配置该标识
  --traffic_mark.params
    optional    string    body    User标记，用于Params恶意请求的攻击惩罚功能。在选择Params拦截的攻击惩罚功能前，必须配置该标识。
  --traffic_mark.sip.[N]
    optional    array<string>    body    IP标记，客户端最原始的IP地址的HTTP请求头字段。
  --web_tag
    optional    string    body    网站名称，对应WAF控制台域名详情中的网站名称
```

## 请求示例

1. 执行 `hcloud WAF UpdateHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdateHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "block_page": {
      "custom_page": {
        "content": "value",
        "content_type": "value",
        "status_code": "value"
      },
      "redirect_url": "value",
      "template": "value"
    },
    "certificateid": "value",
    "certificatename": "value",
    "cipher": "value",
    "circuit_breaker": {
      "block_time": 1,
      "dead_num": 1,
      "dead_ratio": 1,
      "superposition_num": 1,
      "sus_block_time": 1,
      "suspend_num": 1,
      "switch": true
    },
    "exclusive_ip": true,
    "extend": {
      "{*}": "value"
    },
    "flag": {
      "cname": "value",
      "ipv6": "value",
      "is_dual_az": "value",
      "pci_3ds": "value",
      "pci_dss": "value"
    },
    "forward_header_map": {
      "{*}": "value"
    },
    "http2_enable": true,
    "ipv6_enable": true,
    "paid_type": "value",
    "proxy": true,
    "server": [
      {
        "address": "value",
        "back_protocol": "value",
        "front_protocol": "value",
        "port": 1,
        "type": "value",
        "weight": 1
      }
    ],
    "timeout_config": {
      "connect_timeout": 1,
      "read_timeout": 1,
      "send_timeout": 1
    },
    "tls": "value",
    "traffic_mark": {
      "cookie": "value",
      "params": "value",
      "sip": [
        {}
      ]
    },
    "web_tag": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdateHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    域名id
  hostname
    string    创建的云模式防护域名
  policyid
    string    防护域名的防护策略id
  domainid
    string    账号ID,对应华为云控制台用户名->我的凭证->账号ID
  projectid
    string    项目ID，对应华为云控制台用户名->我的凭证->项目列表->项目ID
  enterprise_project_id
    string    企业项目ID，对应华为云控制台用户名->企业->项目管理->点击项目名称->ID
  protocol
    string    后端包含的协议类型：HTTPS、HTTP、HTTP&HTTPS
  server.[N].front_protocol
    string    **参数解释：**
    客户端请求访问防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  server.[N].back_protocol
    string    **参数解释：**
    WAF转发客户端请求到防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  server.[N].weight
    integer    源站权重，负载均衡算法将按该权重将请求分配给源站，默认值是1，云模式的冗余字段
  server.[N].address
    string    客户端访问的源站服务器的IP地址
  server.[N].port
    integer    WAF转发客户端请求到源站服务的业务端口
  server.[N].type
    string    源站地址为ipv4或ipv6
  proxy
    boolean    防护域名是否使用代理 
     - false：不使用代理 
     - true：使用代理
  protect_status
    integer    **参数解释：**
    域名防护状态标识，用于指定域名在WAF中的防护运行状态
    **约束限制：**
    不涉及
    **取值范围：**
     - -1：bypass，该域名的请求直接到达其后端服务器，不再经过WAF
     - 0：暂停防护，WAF只转发该域名的请求，不做攻击检测
     - 1：开启防护，WAF根据您配置的策略进行攻击检测
    
    **默认取值：**
    不涉及
  access_status
    integer    **参数解释：**
    域名接入状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 未接入
     - 1: 已接入
    
    **默认取值：**
    不涉及
  access_code
    string    cname前缀
  locked
    integer    预留参数，用于后期设计冻结域名，解锁域名功能，目前暂不支持
  timestamp
    integer    创建防护域名的时间戳（毫秒）
  certificateid
    string    https证书id
  certificatename
    string    证书名称
  tls
    string    配置的最低TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，对于低于最低TLS版本的请求，将无法正常访问网站
  cipher
    string    加密套件（cipher_1，cipher_2，cipher_3，cipher_4，cipher_default）：
     - cipher_1： 加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH 
     - cipher_2：加密算法为EECDH+AESGCM:EDH+AESGCM 
     - cipher_3：加密算法为ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH 
     - cipher_4：加密算法为ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH 
      cipher_5：加密算法为AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH 
      cipher_6：加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256 
     - cipher_default： 加密算法为ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
  block_page.template
    string    模板名称，默认页面请输入default，自定义告警页面时请输入custom，重定向请输入redirect
  block_page.custom_page.status_code
    string    返回状态码
  block_page.custom_page.content_type
    string    **参数解释：**
    “自定义”告警页面内容类型
    **约束限制：**
    不涉及
    **取值范围：**
     - text/html
     - text/xml
     - application/json
    **默认取值：**
    不涉及
  block_page.custom_page.content
    string    根据选择的“页面类型”配置对应的页面内容，具体示例可以参考“Web应用防火墙 WAF”用户手册
  block_page.redirect_url
    string    “重定向”页面URL
  extend.{*}
    string    扩展字段，用于保存防护域名的一些配置信息。
  web_tag
    string    网站名称，对应WAF控制台域名详情中的网站名称
  traffic_mark.sip.[N]
    array<string>    IP标记，客户端最原始的IP地址的HTTP请求头字段。
  traffic_mark.cookie
    string    Session标记，用于Cookie恶意请求的攻击惩罚功能。在选择Cookie拦截的攻击惩罚功能前，必须配置该标识
  traffic_mark.params
    string    User标记，用于Params恶意请求的攻击惩罚功能。在选择Params拦截的攻击惩罚功能前，必须配置该标识。
  circuit_breaker.switch
    boolean    熔断开关，是否开启连接保护 
     - true：开启连接保护 
     - false: 关闭连接保护
  circuit_breaker.dead_num
    integer    502/504数量阈值，每30s累加的502/504数量阈值
  circuit_breaker.dead_ratio
    number    502/504数量占比(%)，总请求数量中502/504数量占比达到所设定值，并且与数量阈值同时满足时触发宕机保护
  circuit_breaker.block_time
    integer    初次触发宕机的保护时间，即WAF将停止转发用户请求的时间。
  circuit_breaker.superposition_num
    integer    连续触发时，保护时间延长最大倍数，叠加周期为3600s。例如，“初次保护时间”设置为180s，“连续触发叠加系数”设置为3。 
     - 当触发次数为2（即小于3）时，保护时间为360s。 
     - 当次数大于等于3时，保护时间为540s。 
     - 当累计保护时间超过1小时（3600s），叠加次数会从头计数。
  circuit_breaker.suspend_num
    integer    读等待URL请求数量阈值，读等待URL请求数量到达设定值即触发连接保护
  circuit_breaker.sus_block_time
    integer    读等待URL请求数量超过阈值后的熔断时间，达到数量阈值所触发的保护时间，即WAF将停止转发用户请求的时间。
  lb_algorithm
    string    **参数解释：**
    LB负载均衡，仅专业版和企业版支持配置负载均衡算法
    **约束限制：**
    不涉及
    **取值范围：**
     - ip_hash: 源IP Hash,将某个IP的请求定向到同一个服务器
     - round_robin: 加权轮询,所有请求将按权重轮流分配给源站服务器
     - session_hash: 将某个Session标识的请求定向到同一个源站服务器，请确保在域名添加完毕后配置攻击惩罚的流量标识，否则Session Hash配置不生效
    
    **默认取值：**
    不涉及
  timeout_config.connect_timeout
    integer    WAF连接源站超时配置
  timeout_config.send_timeout
    integer    WAF发送请求到源站超时配置
  timeout_config.read_timeout
    integer    WAF接收源站响应超时配置
  flag.pci_3ds
    string    是否开启pci_3ds合规认证 
     - true：开启 
     - false：不开启
  flag.pci_dss
    string    是否开启pci_dss合规认证 
     - true：开启 
     - false：不开启
  flag.cname
    string    old：代表域名使用的老的cname，new：代表域名使用新的cname
  flag.is_dual_az
    string    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  flag.ipv6
    string    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  description
    string    网站备注
  http2_enable
    boolean    是否支持http2 
     - true：表示支持http2 
     - false：表示不支持http2
  exclusive_ip
    boolean    是否使用独享ip 
     - true：使用独享ip 
     - false：不使用独享ip
  access_progress.[N].step
    integer    步骤 
     - 1: 指回源IP加白 
     - 2: 指本地验证 
     - 3：指修改DNS解析
  access_progress.[N].status
    integer    **参数解释：**
    步骤完成状态标识，用于指示对应步骤的完成情况
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：未完成这个步骤
     - 1：已完成这个步骤
    **默认取值：**
    不涉及
  forward_header_map.{*}
    string    字段转发配置，WAF会将添加的字段插到header中，转给源站；Key不能跟nginx原生字段重复。Value支持的值包括: 
     - $time_local 
     - $request_id 
     - $connection_requests 
     - $tenant_id 
     - $project_id 
     - $remote_addr 
     - $remote_port 
     - $scheme 
     - $request_method 
     - $http_host 
     -$origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_code": "4f5372610cdc44f7970759fcca138c81",
  "access_status": 0,
  "block_page": {
    "template": "default"
  },
  "description": "",
  "domainid": "d4ecb00b031941ce9171b7bc3386883f",
  "enterprise_project_id": "0",
  "exclusive_ip": false,
  "flag": {
    "cname": "new",
    "ipv6": "false",
    "is_dual_az": "true",
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostname": "www.demo.com",
  "http2_enable": false,
  "id": "e91ad96e379b4bea84f8fcda3d153370",
  "locked": 0,
  "policyid": "f385eceedf7c4c34a4d1def19eafbe85",
  "projectid": "0456cf04d6f64725ab02ed5bd2efdfa4",
  "protect_status": 1,
  "protocol": "HTTP",
  "proxy": false,
  "server": [
    {
      "address": "x.x.x.x",
      "back_protocol": "HTTP",
      "front_protocol": "HTTP",
      "port": 80,
      "type": "ipv4",
      "weight": 1
    },
    {
      "address": "1.1.1.4",
      "back_protocol": "HTTP",
      "front_protocol": "HTTP",
      "port": 80,
      "type": "ipv4",
      "weight": 1
    }
  ],
  "timestamp": 1650423573577,
  "web_tag": "we"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
