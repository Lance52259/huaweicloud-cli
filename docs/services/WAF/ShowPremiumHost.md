# ShowPremiumHost

查看独享模式域名配置

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/host/{{host_id}}`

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
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
```

## 请求示例

```bash
hcloud WAF ShowPremiumHost --cli-profile=profileName --project_id=value --host_id=value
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
    string    配置的最低TLS版本（TLS v1.0/TLS v1.1/TLS v1.2）,默认为TLS v1.0版本，对外协议为https时才有tls参数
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
  "certificateid": "360f992501a64de0a65c50a64d1ca7b3",
  "certificatename": "certificatename75315",
  "cipher": "cipher_1",
  "description": "",
  "domainid": "0ee78615ca08419f81f539d97c9ee353",
  "flag": {
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostname": "www.demo.com",
  "id": "ee896796e1a84f3f85865ae0853d8974",
  "locked": 0,
  "policyid": "df15d0eb84194950a8fdc615b6c012dc",
  "projectid": "550500b49078408682d0d4f7d923f3e1",
  "protect_status": 1,
  "protocol": "HTTPS",
  "proxy": false,
  "server": [
    {
      "address": "1.2.3.4",
      "back_protocol": "HTTPS",
      "front_protocol": "HTTPS",
      "port": 443,
      "type": "ipv4",
      "vpc_id": "ebfc553a-386d-4746-b0c2-18ff3f0e903d",
      "weight": 1
    }
  ],
  "timestamp": 1650593801380,
  "tls": "TLS v1.0"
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
