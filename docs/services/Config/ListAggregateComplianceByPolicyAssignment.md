# ListAggregateComplianceByPolicyAssignment

查询合规和不合规规则的列表，其中包含合规和不合规规则的资源数量。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-assignments/compliance`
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
  --filter.account_id
    optional    string    body    源帐号ID。
  --filter.compliance_state
    optional    string    body    合规结果。
  --filter.policy_assignment_name
    optional    string    body    合规规则名称
```

## 请求示例

1. 执行 `hcloud Config ListAggregateComplianceByPolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListAggregateComplianceByPolicyAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "aggregator_id": "value",
    "filter": {
      "account_id": "value",
      "compliance_state": "value",
      "policy_assignment_name": "value"
    }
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
hcloud Config ListAggregateComplianceByPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregate_policy_assignments": [
    {
      "account_id": "789d4ac10eda4d9b8e090f5c2b1e4459",
      "account_name": "demo1",
      "compliance": {
        "compliance_state": "Compliant",
        "resource_details": {
          "compliant_count": 18,
          "non_compliant_count": 0
        }
      },
      "policy_assignment_id": "62bdbe5913c6836025b1e3af",
      "policy_assignment_name": "volumes-encrypted-check"
    },
    {
      "account_id": "83240c3f2ec1465aaa0124c87810ce65",
      "account_name": "demo1",
      "compliance": {
        "compliance_state": "NonCompliant",
        "resource_details": {
          "compliant_count": 28,
          "non_compliant_count": 2
        }
      },
      "policy_assignment_id": "631ea13f57e0427679a1794d",
      "policy_assignment_name": "cts-lts-enable"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "CAESIDdjYTM0NDc4MzBiZDQ5YzliNjMwYTk5NjgwZWFmOTBmGgQ-0aw3"
  }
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
