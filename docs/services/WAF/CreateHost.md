# CreateHost

创建云模式防护域名

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/instance`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --hostname
    required    string    body    域名（域名只能由字母、数字、-、_和.组成，长度不能超过64个字符，如www.domain.com）
  --proxy
    required    boolean    body    防护域名是否使用代理 
     - false：不使用代理 
     - true：使用代理
  --server.[N].address
    required    string    body    客户端访问的源站服务器的IP地址
  --server.[N].back_protocol
    required    string    body    **参数解释：**
    WAF转发客户端请求到防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  --server.[N].front_protocol
    required    string    body    **参数解释：**
    客户端请求访问防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  --server.[N].port
    required    integer    body    WAF转发客户端请求到源站服务的业务端口
  --server.[N].type
    required    string    body    源站地址为ipv4或ipv6
  --certificateid
    optional    string    body    证书id，通过查询证书列表接口（ListCertificates）接口获取证书id 
     - 对外协议为HTTP时不需要填写 
     - 对外协议HTTPS时为必填参数
  --certificatename
    optional    string    body    证书名 
     - 对外协议为HTTP时不需要填写 
     - 对外协议HTTPS时为必填参数
  --description
    optional    string    body    域名描述
  --exclusive_ip
    optional    boolean    body    是否使用独享ip 
     - true：使用独享ip 
     - false：不使用独享ip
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
  --lb_algorithm
    optional    string    body    **参数解释：**
    LB负载均衡，仅专业版和企业版支持配置负载均衡算法
    **约束限制：**
    不涉及
    **取值范围：**
     - ip_hash: 源IP Hash,将某个IP的请求定向到同一个服务器
     - round_robin: 加权轮询,所有请求将按权重轮流分配给源站服务器
     - session_hash: 将某个Session标识的请求定向到同一个源站服务器，请确保在域名添加完毕后配置攻击惩罚的流量标识，否则Session Hash配置不生效
    
    **默认取值：**
    不涉及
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
  --policyid
    optional    string    body    防护域名初始绑定的策略ID,可以通过策略名称调用查询防护策略列表（ListPolicy）接口查询到对应的策略id
  --server.[N].weight
    optional    integer    body    源站权重，负载均衡算法将按该权重将请求分配给源站，默认值是1，云模式的冗余字段
  --web_tag
    optional    string    body    网站名称，对应WAF控制台域名详情中的网站名称
```

## 请求示例

1. 执行 `hcloud WAF CreateHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreateHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "certificateid": "value",
    "certificatename": "value",
    "description": "value",
    "exclusive_ip": true,
    "forward_header_map": {
      "{*}": "value"
    },
    "hostname": "value",
    "lb_algorithm": "value",
    "paid_type": "value",
    "policyid": "value",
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
    "web_tag": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF CreateHost --cli-profile=profileName --cli-jsonInput=request.json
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
    string    策略id
  access_code
    string    cname前缀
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
  protocol
    string    返回的客户端协议类型
  certificateid
    string    返回的证书id
  certificatename
    string    证书名称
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
  timestamp
    integer    创建防护域名的时间
  exclusive_ip
    boolean    是否使用独享ip 
     - true：使用独享ip 
     - false：不使用独享ip
  web_tag
    string    网站名称，对应WAF控制台域名详情中的网站名称
  http2_enable
    boolean    是否支持http2 
     - true：表示支持http2 
     - false：表示不支持http2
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
  extend.{*}
    string    扩展字段，用于保存防护域名的一些配置信息。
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
  "access_code": "1b18879b9d064f8bbcbf8abce7294cac",
  "access_status": 0,
  "block_page": {
    "template": "default"
  },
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
  "id": "31af669f567246c289771694f2112289",
  "policyid": "41cba8aee2e94bcdbf57460874205494",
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
    }
  ],
  "timestamp": 1650527546420,
  "web_tag": ""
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
