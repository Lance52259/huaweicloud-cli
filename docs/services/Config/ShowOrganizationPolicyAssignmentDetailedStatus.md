# ShowOrganizationPolicyAssignmentDetailedStatus

查询组织内每个成员帐号合规规则部署的详细状态。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/organizations/{{organization_id}}/policy-assignment-detailed-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --organization_id
    required    string    path    组织ID。
  --domain_id
    optional    string    query    帐号ID。
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --organization_policy_assignment_id
    optional    string    query    组织合规规则ID
  --organization_policy_assignment_name
    optional    string    query    组织合规规则名称。
  --status
    optional    string    query    成员帐号规则部署状态，区分大小写。
```

## 请求示例

1. 执行 `hcloud Config ShowOrganizationPolicyAssignmentDetailedStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowOrganizationPolicyAssignmentDetailedStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "organization_id": "value"
  },
  "query": {
    "domain_id": "value",
    "limit": 1,
    "marker": "value",
    "organization_policy_assignment_id": "value",
    "organization_policy_assignment_name": "value",
    "status": "value"
  }
}
```

```bash
hcloud Config ShowOrganizationPolicyAssignmentDetailedStatus --cli-profile=profileName --cli-jsonInput=request.json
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
    "next_marker": "CAESIGQwMmI3ZmE5ZDVhNzRlNjM4YzE0MDJkMDg2OGY3MWZkGgTnpS5u"
  },
  "value": [
    {
      "created_at": "2023-01-17T09:38:26.165Z",
      "domain_id": "3fd23817bd85480e8dc4f520075de348",
      "error_code": "null,",
      "error_message": "null,",
      "member_account_policy_assignment_status": "CREATE_SUCCESSFUL",
      "policy_assignment_id": "63c79416e34d812e56d3e2fc",
      "policy_assignment_name": "allowed-images-by-id",
      "updated_at": "2023-01-17T09:38:26.165Z"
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
