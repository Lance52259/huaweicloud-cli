# ListAntileakagePolicyRules

查询所有策略防敏感信息泄露规则

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/waf/rule/antileakage`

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
  --page
    optional    integer    query    **参数解释：**
    分页查询时，返回第几页数据
    **约束限制：**
    不涉及
    **取值范围：**
    page参数的实际有效范围取决于总数据量和pagesize的取值，不能大于总页数
    **默认取值：**
    1
  --pagesize
    optional    integer    query    **参数解释：**
    分页查询时，每页包含的结果条数
    **约束限制：**
    不涉及
    **取值范围：**
    [0, 总数据量]
    **默认取值：**
    1000
  --policyids
    optional    string    query    **参数解释：**
    防护策略id，您可以通过调用查询防护策略列表（ListPolicy）获取策略id；设置此参数后可查询指定策略下的规则，可以设置多个
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF ListAntileakagePolicyRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListAntileakagePolicyRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "page": 1,
    "pagesize": 1,
    "policyids": "value"
  }
}
```

```bash
hcloud WAF ListAntileakagePolicyRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    防泄露规则数量
  items.[N].id
    string    规则id
  items.[N].policyid
    string    策略id
  items.[N].policyname
    string    策略名称
  items.[N].url
    string    规则应用的url
  items.[N].category
    string    类别（响应码：code，敏感信息：sensitive）
  items.[N].contents.[N]
    array<string>    规则内容
  items.[N].timestamp
    integer    创建规则时间戳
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
  items.[N].description
    string    规则描述
  items.[N].action.category
    string    操作类型。 
     - block：过滤。 
     - log：仅记录
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "action": {
        "category": "block"
      },
      "category": "sensitive",
      "contents": [
        "id_card"
      ],
      "description": "demo",
      "id": "82c4f04f84fd4b2b9ba4b4ea0df8ee82",
      "policyid": "2fcbcb23ef0d48d99d24d7dcff00307d",
      "policyname": "test",
      "status": 1,
      "timestamp": 1668152426471,
      "url": "/attack"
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
