# DeletePremiumHost

删除独享模式域名

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/premium-waf/host/{{host_id}}`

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
  --keepPolicy
    optional    boolean    query    是否保留规则。false表示不保留该域名的防护策略；true表示保留该域名的防护策略。当要删除的防护域名的防护策略防护多个防护域名时，该参数不传。
```

## 请求示例

```bash
hcloud WAF DeletePremiumHost --cli-profile=profileName --project_id=value --host_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    域名id
  hostname
    string    域名
  extend.{*}
    string    扩展字段，用于保存防护域名的一些配置信息。
  region
    string    华为云区域ID，控制台创建的域名会携带此参数，api调用创建的域名此参数为空，可以通过华为云上地区和终端节点文档查询区域ID对应的中文名称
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
    string    域名描述
  policyid
    string    防护域名初始绑定的防护策略ID,可以通过策略名称调用查询防护策略列表（ListPolicy）接口查询到对应的策略id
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
  host_id
    string    域名id，和id的值是一样的，属于冗余字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_status": 0,
  "description": "",
  "flag": {
    "pci_3ds": "false",
    "pci_dss": "false"
  },
  "hostid": "ee896796e1a84f3f85865ae0853d8974",
  "hostname": "www.demo.com",
  "id": "ee896796e1a84f3f85865ae0853d8974",
  "policyid": "df15d0eb84194950a8fdc615b6c012dc",
  "protect_status": 1,
  "region": "cn-north-4"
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
