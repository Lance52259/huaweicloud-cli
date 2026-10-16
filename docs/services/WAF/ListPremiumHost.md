# ListPremiumHost

查询独享模式域名列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/premium-waf/host`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --hostname
    optional    string    query    域名
  --page
    optional    string    query    分页查询时，返回第几页数据。默认值为1，表示返回第1页数据。
  --pagesize
    optional    string    query    分页查询时，每页包含多少条结果。范围1-100，默认值为10，表示每页包含10条结果。如果需要一次查全部域名，该参数值填-1。
  --policyname
    optional    string    query    策略名称
  --protect_status
    optional    integer    query    **参数解释：**
    域名防护状态标识，用于指定域名在WAF中的防护运行状态
    **约束限制：**
    不涉及
    **取值范围：**
     - -1：bypass，该域名的请求直接到达其后端服务器，不再经过WAF
     - 0：暂停防护，WAF只转发该域名的请求，不做攻击检测
     - 1：开启防护，WAF根据您配置的策略进行攻击检测
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListPremiumHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListPremiumHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "hostname": "value",
    "page": "value",
    "pagesize": "value",
    "policyname": "value",
    "protect_status": 1
  }
}
```

```bash
hcloud WAF ListPremiumHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    全部防护域名的数量
  items.[N].id
    string    域名id
  items.[N].hostname
    string    域名
  items.[N].extend.{*}
    string    扩展字段，用于保存防护域名的一些配置信息。
  items.[N].region
    string    华为云区域ID，控制台创建的域名会携带此参数，api调用创建的域名此参数为空，可以通过华为云上地区和终端节点文档查询区域ID对应的中文名称
  items.[N].flag.pci_3ds
    string    是否开启pci_3ds合规认证 
     - true：开启 
     - false：不开启
  items.[N].flag.pci_dss
    string    是否开启pci_dss合规认证 
     - true：开启 
     - false：不开启
  items.[N].flag.cname
    string    old：代表域名使用的老的cname，new：代表域名使用新的cname
  items.[N].flag.is_dual_az
    string    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  items.[N].flag.ipv6
    string    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  items.[N].description
    string    域名描述
  items.[N].policyid
    string    防护域名初始绑定的防护策略ID,可以通过策略名称调用查询防护策略列表（ListPolicy）接口查询到对应的策略id
  items.[N].protect_status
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
  items.[N].access_status
    integer    **参数解释：**
    域名接入状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 未接入
     - 1: 已接入
    **默认取值：**
    不涉及
  items.[N].web_tag
    string    网站名称，对应WAF控制台域名详情中的网站名称
  items.[N].hostid
    string    域名id，和id的值是一样的，属于冗余字段
  items.[N].enterprise_project_id
    string    企业项目id
  items.[N].pool_ids.[N]
    array<string>    云模式elb接入域名返回此字段，表示域名所属独享引擎组
  items.[N].loadbalancer_id
    string    云模式elb接入域名返回此字段，表示负载均衡器（ELB）id
  items.[N].protocol_port
    integer    云模式elb接入域名返回此字段，表示业务端口
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "access_status": 0,
      "description": "",
      "extend": {},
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
  ],
  "total": 1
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
