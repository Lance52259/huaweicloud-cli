# ListPolicyStatesByAssignmentId

根据规则ID查询所有的合规结果

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states`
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
  --compliance_state
    optional    string    query    合规状态
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --resource_id
    optional    string    query    资源ID
  --resource_name
    optional    string    query    资源名称
```

## 请求示例

1. 执行 `hcloud Config ListPolicyStatesByAssignmentId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListPolicyStatesByAssignmentId --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  },
  "query": {
    "compliance_state": "value",
    "limit": 1,
    "marker": "value",
    "resource_id": "value",
    "resource_name": "value"
  }
}
```

```bash
hcloud Config ListPolicyStatesByAssignmentId --cli-profile=profileName --cli-jsonInput=request.json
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
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "compliance_state": "NonCompliant",
      "domain_id": "059b5c937100d3e40ff0c00a7675a0a0",
      "evaluation_time": 1605776482523,
      "id": "5fb63462251974211b3e55ac",
      "policy_assignment_id": "5fb618a726a24c53767fa049",
      "policy_assignment_name": "policy-assignment-test1",
      "policy_definition_id": "5fa265c0aa1e6afc05a0ff07",
      "region_id": "cn-north-4",
      "resource_id": "010d95bd-87cd-4f22-ac00-db7fba7d927e",
      "resource_name": "ecs-cc-image-test1",
      "resource_provider": "ecs",
      "resource_type": "cloudservers"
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
