# CollectRemediationExecutionStatusesSummary

列举合规规则修正最新记录。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-execution-statuses/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --policy_assignment_id
    required    string    path    规则ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --resource_keys.[N].resource_id
    required    string    body    资源ID。
  --resource_keys.[N].resource_provider
    required    string    body    云服务名称，为兼容部分合规结果中云服务名称为空的场景，可为空字符串。
  --resource_keys.[N].resource_type
    required    string    body    资源类型，为兼容部分合规结果中资源类型为空的场景，可为空字符串。
```

## 请求示例

1. 执行 `hcloud Config CollectRemediationExecutionStatusesSummary --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CollectRemediationExecutionStatusesSummary --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "resource_keys": [
      {
        "resource_id": "value",
        "resource_provider": "value",
        "resource_type": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

```bash
hcloud Config CollectRemediationExecutionStatusesSummary --cli-profile=profileName --cli-jsonInput=request.json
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
    "next_marker": null
  },
  "value": [
    {
      "invocation_time": "2024-01-17T09:39:19Z",
      "message": "Execution success.",
      "resource_key": {
        "resource_id": "resource_id1",
        "resource_provider": "resource_provider1",
        "resource_type": "resource_type1"
      },
      "state": "SUCCEEDED"
    },
    {
      "invocation_time": "2024-01-17T09:41:20Z",
      "message": "You do not have the permission to invoke functionGraph.",
      "resource_key": {
        "resource_id": "resource_id1",
        "resource_provider": "resource_provider2",
        "resource_type": "resource_type2"
      },
      "state": "FAILED"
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
### 错误响应示例（HTTP 404）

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
