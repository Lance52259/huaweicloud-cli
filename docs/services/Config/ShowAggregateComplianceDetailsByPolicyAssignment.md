# ShowAggregateComplianceDetailsByPolicyAssignment

返回指定聚合合规规则的评估结果详情。包含评估了哪些资源，以及每个资源是否符合规则。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-states/compliance-details`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_id": "string",
    "aggregator_id": "string",
    "compliance_state": "NonCompliant",
    "policy_assignment_name": "string",
    "resource_id": "string",
    "resource_name": "string"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowAggregateComplianceDetailsByPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_states.[N].domain_id
    string    用户ID
  policy_states.[N].region_id
    string    资源区域ID
  policy_states.[N].resource_id
    string    资源ID
  policy_states.[N].resource_name
    string    资源名称
  policy_states.[N].resource_provider
    string    云服务名称
  policy_states.[N].resource_type
    string    资源类型
  policy_states.[N].trigger_type
    string    触发器类型，可选值：resource, period
  policy_states.[N].compliance_state
    string    合规状态
  policy_states.[N].policy_assignment_id
    string    规则ID
  policy_states.[N].policy_assignment_name
    string    规则名称
  policy_states.[N].policy_definition_id
    string    策略ID
  policy_states.[N].evaluation_time
    string    合规状态评估时间
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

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
