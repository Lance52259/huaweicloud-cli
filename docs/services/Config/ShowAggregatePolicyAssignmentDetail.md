# ShowAggregatePolicyAssignmentDetail

返回指定聚合合规规则详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-assignment/detail`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --account_id
    required    string    body    租户ID
  --aggregator_id
    required    string    body    资源聚合器ID
  --policy_assignment_id
    required    string    body    合规规则ID
```

## 请求示例

1. 执行 `hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_id": "value",
    "aggregator_id": "value",
    "policy_assignment_id": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregator_name": "aggregator",
  "created": "2023-04-03T06:40:12.846Z",
  "created_by": "customer",
  "description": "指定一个标签，不具有此标签的资源，视为“不合规”",
  "id": "64104fff86952b3af614cabb",
  "name": "required-tag-check",
  "period": null,
  "policy_assignment_type": "builtin",
  "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": null,
    "resource_type": null,
    "tag_key": null,
    "tag_value": null
  },
  "state": "Enabled",
  "tags": [
    {
      "key": "tagkey",
      "value": "tagValue"
    }
  ],
  "updated": "2023-04-03T06:40:12.846Z"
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
