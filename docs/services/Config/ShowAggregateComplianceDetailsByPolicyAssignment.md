# ShowAggregateComplianceDetailsByPolicyAssignment

返回指定聚合合规规则的评估结果详情。包含评估了哪些资源，以及每个资源是否符合规则。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-states/compliance-details`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --aggregator_id
    required    string    body    资源聚合器ID
  --account_id
    optional    string    body    源帐号ID
  --compliance_state
    optional    string    body    合规结果。
  --policy_assignment_name
    optional    string    body    合规规则名称
  --resource_id
    optional    string    body    资源ID
  --resource_name
    optional    string    body    资源名称
```

## 请求示例

1. 执行 `hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_id": "value",
    "aggregator_id": "value",
    "compliance_state": "value",
    "policy_assignment_name": "value",
    "resource_id": "value",
    "resource_name": "value"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  },
  "policy_states": [
    {
      "compliance_state": "NonCompliant",
      "domain_id": "39f4a9434e0c4bf3806e5aff54adea39",
      "evaluation_time": 1678790655196,
      "policy_assignment_id": "64104fff86952b3af614cabb",
      "policy_assignment_name": "required-tag-check",
      "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
      "region_id": "region1",
      "resource_id": "04d5a1a31c314ebba8c73daa66c6cd12",
      "resource_name": "group1",
      "resource_provider": "iam",
      "resource_type": "groups",
      "trigger_type": "resource"
    },
    {
      "compliance_state": "NonCompliant",
      "domain_id": "39f4a9434e0c4bf3806e5aff54adea39",
      "evaluation_time": 1678790655197,
      "policy_assignment_id": "64104fff86952b3af614cabb",
      "policy_assignment_name": "required-tag-check",
      "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
      "region_id": "global",
      "resource_id": "06c113bd3edf40eabc552d29a775b9cf",
      "resource_name": "group2",
      "resource_provider": "iam",
      "resource_type": "groups",
      "trigger_type": "resource"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
