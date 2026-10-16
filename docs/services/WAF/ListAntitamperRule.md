# ListAntitamperRule

查询防篡改规则列表

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/policy/{{policy_id}}/antitamper`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --policy_id
    required    string    path    **参数解释：**
    防护策略id，您可以通过调用查询防护策略列表（ListPolicy）获取策略id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
  --page
    optional    integer    query    分页查询时，返回第几页数据。默认值为1，表示返回第1页数据。
  --pagesize
    optional    integer    query    分页查询时，每页包含多少条结果。范围1-100，默认值为10，表示每页包含10条结果。
```

## 请求示例

1. 执行 `hcloud WAF ListAntitamperRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAntitamperRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "policy_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "page": 1,
    "pagesize": 1
  }
}
```

```bash
hcloud WAF ListAntitamperRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    网页防篡改规则总条数
  items.[N].id
    string    规则id
  items.[N].policyid
    string    该规则所属防护策略的id
  items.[N].timestamp
    integer    创建规则的时间戳
  items.[N].description
    string    该规则备注
  items.[N].status
    integer    **参数解释：**
    规则状态标识，用于指定规则的启用或关闭状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：关闭
     - 1：开启
    **默认取值：**
    不涉及
  items.[N].hostname
    string    防篡改的域名
  items.[N].url
    string    防篡改的url
  items.[N].policyname
    string    策略名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "description": "",
      "hostname": "www.demo.com",
      "id": "b77c3182957b46ed8f808a1998245cc4",
      "policyid": "bdba8e224cbd4d11915f244c991d1720",
      "status": 0,
      "timestamp": 1647499571037,
      "url": "/sdf"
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
