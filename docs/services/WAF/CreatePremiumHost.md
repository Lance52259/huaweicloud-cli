# CreatePremiumHost

创建独享模式域名或者创建云模式ELB接入模式域名

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/premium-waf/host`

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
    required    string    body    防护域名或IP（可带端口）
  --proxy
    required    boolean    body    防护域名是否使用代理 
     - false：不使用代理 
     - true：使用代理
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
  --description
    optional    string    body    防护域名备注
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
  --listener_id
    optional    string    body    监听器id，可在ELB侧监听器页签下查询其id；不输入时，负载均衡器（ELB）下的所有监听器都将接入WAF防护，包括该ELB下未来新增的符合条件的监听器，添加云模式elb接入域名时，可考虑输入此项id
  --loadbalancer_id
    optional    string    body    添加云模式elb接入域名时，必填，负载均衡器（ELB）id,可以在ELB侧查询其id
  --mode
    optional    string    body    添加云模式elb接入域名时，必填，请输入elb-shared，否则不输入
  --policyid
    optional    string    body    防护域名初始绑定的防护策略ID,可以通过策略名称调用查询防护策略列表（ListPolicy）接口查询到对应的策略id
  --protocol_port
    optional    integer    body    业务端口，添加云模式elb接入域名时，此为必须输入的值（0 - 65535）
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
  --web_tag
    optional    string    body    网站名称，对应WAF控制台域名详情中的网站名称
```

## 请求示例

1. 执行 `hcloud WAF CreatePremiumHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF CreatePremiumHost --skeleton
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
    "description": "value",
    "forward_header_map": {
      "{*}": "value"
    },
    "hostname": "value",
    "listener_id": "value",
    "loadbalancer_id": "value",
    "mode": "value",
    "policyid": "value",
    "protocol_port": 1,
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
hcloud WAF CreatePremiumHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    域名id
  hostname
    string    防护域名
  protocol
    string    **参数解释：**
    对外协议，客户端（例如浏览器）请求访问网站的协议类型
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
     - HTTP&HTTPS: 同时
    **默认取值：**
    不涉及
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
    boolean    是否使用代理 
     - true：代表使用代理 
     - false：代表未使用代理
  locked
    integer    域名冻结状态，0表示未冻结，1表示为冻结，冗余参数
  timestamp
    integer    创建域名的时间，13位毫秒时间戳
  tls
    string    配置的最低TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，对于低于最低TLS版本的请求，将无法正常访问网站
  cipher
    string    对外协议为https时才有cipher参数，加密套件（cipher_1，cipher_2，cipher_3，cipher_4，cipher_default）：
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
    string    防护域名初始绑定的防护策略ID,可以通过策略名称调用查询防护策略列表（ListPolicy）接口查询到对应的策略id
  domainid
    string    账号ID,对应华为云控制台用户名->我的凭证->账号ID
  projectid
    string    项目ID，对应华为云控制台用户名->我的凭证->项目列表->项目ID
  enterprise_project_id
    string    企业项目ID，对应华为云控制台用户名->企业->项目管理->点击项目名称->ID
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
  "id": "51a5649e52d341a9bb802044950969dc",
  "locked": 0,
  "policyid": "1607df035bc847b582ce9c838c083b88",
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
      "vpc_id": "cf6dbace-b36a-4d51-ae04-52a3319ae247",
      "weight": 1
    }
  ],
  "timestamp": 1650596007113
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
