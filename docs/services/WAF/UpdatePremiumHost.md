# UpdatePremiumHost

修改独享模式域名配置，在没有填入源站信息server的原始数据的情况下，则新的源站信息server会覆盖源站信息，而不是新增源站。此外，请求体可只传需要更新的部分。

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/premium-waf/host/{{host_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释：**
    域名id，通过 ”查询独享模式域名列表“（ListPremiumHost）获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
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
  --access_status
    optional    integer    body    **参数解释：**
    域名接入状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 未接入
     - 1: 已接入
    **默认取值：**
    不涉及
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
     - cipher_5：加密算法为AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH 
     - cipher_6：加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256 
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
  --flag.pci_3ds
    optional    string    body    是否开启pci_3ds合规认证，该参数需要与tls和cipher参数同时使用，且tls参数值需要设置为TLS v1.2，cipher参数值设置为cipher_2。注：pci_3ds合规认证开启后不支持关闭，在开启pci_3ds合规认证前，请先阅读帮助中心Web应用防火墙WAF文档中关于pci_3ds合规认证的说明 
     - true：开启 
     - false：不开启
  --flag.pci_dss
    optional    string    body    是否开启pci_dss合规认证，该参数需要与tls和cipher参数同时使用，且tls参数值需要设置为TLS v1.2，cipher参数值设置为cipher_2。注：在开启pci_dss合规认证前，请先阅读帮助中心Web应用防火墙WAF文档中关于pci_dss合规认证的说明 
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
     - $origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
  --locked
    optional    integer    body    预留参数，用于后期设计冻结域名，解锁域名功能，目前暂不支持
  --mode
    optional    string    body    独享模式特殊域名模式（仅特殊模式需要，如elb）
  --pool_ids.[N]
    optional    array<string>    body    特殊模式域名所属独享引擎组（仅特殊模式需要，如elb）
  --protect_status
    optional    integer    body    **参数解释：**
    域名防护状态标识，用于指定域名在WAF中的防护运行状态
    **约束限制：**
    不涉及
    **取值范围：**
     - -1：bypass，该域名的请求直接到达其后端服务器，不再经过WAF
     - 0：暂停防护，WAF只转发该域名的请求，不做攻击检测
     - 1：开启防护，WAF根据您配置的策略进行攻击检测
    **默认取值：**
    不涉及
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
  --server.[N].vpc_id
    optional    string    body    VPC id,通过以下步骤获取VPC id： 
     - 1.找到独享引擎所在的虚拟私有云名称，VPC\子网这一列就是VPC的名称：登录WAF的控制台->单击系统管理->独享引擎->VPC\子网 
     - 2.登录虚拟私有云 VPC控制台->虚拟私有云->单击虚拟私有云的名称->基本信息的ID
  --server.[N].weight
    optional    integer    body    源站权重，负载均衡算法将按该权重将请求分配给源站，默认值是1，云模式的冗余字段
  --timeout_config.connect_timeout
    optional    integer    body    WAF连接源站超时配置
  --timeout_config.read_timeout
    optional    integer    body    WAF接收源站响应超时配置
  --timeout_config.send_timeout
    optional    integer    body    WAF发送请求到源站超时配置
  --timestamp
    optional    integer    body    时间戳
  --tls
    optional    string    body    配置的最低TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，对于低于最低TLS版本的请求，将无法正常访问网站
  --traffic_mark.cookie
    optional    string    body    Session标记，用于Cookie恶意请求的攻击惩罚功能。在选择Cookie拦截的攻击惩罚功能前，必须配置该标识
  --traffic_mark.params
    optional    string    body    User标记，用于Params恶意请求的攻击惩罚功能。在选择Params拦截的攻击惩罚功能前，必须配置该标识。
  --traffic_mark.sip.[N]
    optional    array<string>    body    IP标记，客户端最原始的IP地址的HTTP请求头字段。
```

## 请求示例

1. 执行 `hcloud WAF UpdatePremiumHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdatePremiumHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_status": 1,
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
    "flag": {
      "pci_3ds": "value",
      "pci_dss": "value"
    },
    "forward_header_map": {
      "{*}": "value"
    },
    "locked": 1,
    "mode": "value",
    "pool_ids": [
      {}
    ],
    "protect_status": 1,
    "proxy": true,
    "server": [
      {
        "address": "value",
        "back_protocol": "value",
        "front_protocol": "value",
        "port": 1,
        "type": "value",
        "vpc_id": "value",
        "weight": 1
      }
    ],
    "timeout_config": {
      "connect_timeout": 1,
      "read_timeout": 1,
      "send_timeout": 1
    },
    "timestamp": 1,
    "tls": "value",
    "traffic_mark": {
      "cookie": "value",
      "params": "value",
      "sip": [
        {}
      ]
    }
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdatePremiumHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    域名id
  hostname
    string    创建的独享模式防护域名
  protocol
    string    对外协议，客户端（例如浏览器）请求访问网站的协议类型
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
  server.[N].vpc_id
    string    VPC id,通过以下步骤获取VPC id： 
     - 1.找到独享引擎所在的虚拟私有云名称，VPC\子网这一列就是VPC的名称：登录WAF的控制台->单击系统管理->独享引擎->VPC\子网 
     - 2.登录虚拟私有云 VPC控制台->虚拟私有云->单击虚拟私有云的名称->基本信息的ID
  proxy
    boolean    防护域名是否使用代理 
     - false：不使用代理 
     - true：使用代理
  locked
    integer    预留参数，用于后期设计冻结域名，解锁域名功能，目前暂不支持
  timestamp
    integer    创建防护域名的时间
  tls
    string    配置的最低TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，对于低于最低TLS版本的请求，将无法正常访问网站
  cipher
    string    加密套件（cipher_1，cipher_2，cipher_3，cipher_4，cipher_default）：
     - cipher_1： 加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!DES:!MD5:!PSK:!RC4:!kRSA:!SRP:!3DES:!DSS:!EXP:!CAMELLIA:@STRENGTH 
     - cipher_2：加密算法为EECDH+AESGCM:EDH+AESGCM 
     - cipher_3：加密算法为ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-SHA384:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH 
     - cipher_4：加密算法为ECDHE-RSA-AES256-GCM-SHA384:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!EDH 
     - cipher_5：加密算法为AES128-SHA:AES256-SHA:AES128-SHA256:AES256-SHA256:HIGH:!MEDIUM:!LOW:!aNULL:!eNULL:!EXPORT:!DES:!MD5:!PSK:!RC4:!DHE:@STRENGTH 
     - cipher_6：加密算法为ECDHE-ECDSA-AES256-GCM-SHA384:ECDHE-RSA-AES256-GCM-SHA384:ECDHE-ECDSA-AES128-GCM-SHA256:ECDHE-RSA-AES128-GCM-SHA256:ECDHE-ECDSA-AES256-SHA384:ECDHE-RSA-AES256-SHA384:ECDHE-ECDSA-AES128-SHA256:ECDHE-RSA-AES128-SHA256 
     - cipher_default： 加密算法为ECDHE-RSA-AES256-SHA384:AES256-SHA256:RC4:HIGH:!MD5:!aNULL:!eNULL:!NULL:!DH:!EDH:!AESGCM
  extend.{*}
    string    扩展字段，用于保存防护域名的一些配置信息。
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
  mode
    string    云模式elb接入域名返回此字段：elb-shared
  loadbalancer_id
    string    云模式elb接入域名返回此字段，表示负载均衡器（ELB）id
  listener_id
    string    云模式elb接入域名返回此字段，表示监听器id
  protocol_port
    integer    云模式elb接入域名返回此字段， 表示业务端口
  description
    string    域名描述
  policyid
    string    防护域名初始绑定的策略ID,可以通过策略名称调用查询防护策略列表（ListPolicy）接口查询到对应的策略id
  domainid
    string    账号ID,对应华为云控制台用户名->我的凭证->账号ID
  projectid
    string    项目ID，对应华为云控制台用户名->我的凭证->项目列表->项目ID
  enterprise_project_id
    string    企业项目ID，对应华为云控制台用户名->企业->项目管理->点击项目名称->ID
  certificateid
    string    https证书id
  certificatename
    string    证书名称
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
  web_tag
    string    网站名称，对应WAF控制台域名详情中的网站名称
  lb_algorithm
    string    LB负载均衡，默认轮询，不支持修改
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
  traffic_mark.sip.[N]
    array<string>    IP标记，客户端最原始的IP地址的HTTP请求头字段。
  traffic_mark.cookie
    string    Session标记，用于Cookie恶意请求的攻击惩罚功能。在选择Cookie拦截的攻击惩罚功能前，必须配置该标识
  traffic_mark.params
    string    User标记，用于Params恶意请求的攻击惩罚功能。在选择Params拦截的攻击惩罚功能前，必须配置该标识。
  timeout_config.connect_timeout
    integer    WAF连接源站超时配置
  timeout_config.send_timeout
    integer    WAF发送请求到源站超时配置
  timeout_config.read_timeout
    integer    WAF接收源站响应超时配置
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
     - $origin_uri 
     - $request_length 
     - $ssl_server_name 
     - $ssl_protocol 
     - $ssl_curves 
     - $ssl_session_reused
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_status": 0,
  "description": "",
  "domainid": "d4ecb00b031941ce9171b7bc3386883f",
  "enterprise_project_id": "0",
  "flag": {
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostname": "www.demo.com",
  "id": "27995fb98a2d4928a1e453e65ee8117a",
  "locked": 0,
  "policyid": "9555cda636ef4ca294dfe4b14bc94c47",
  "projectid": "05e33ecd328025dd2f7fc00696201fb4",
  "protect_status": 1,
  "protocol": "HTTP",
  "proxy": false,
  "server": [
    {
      "address": "192.168.0.209",
      "back_protocol": "HTTP",
      "front_protocol": "HTTP",
      "port": 80,
      "type": "ipv4",
      "vpc_id": "cf6dbace-b36a-4d51-ae04-52a8459ae247",
      "weight": 1
    }
  ],
  "timestamp": 1650590814885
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
