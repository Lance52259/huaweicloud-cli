# ListAccountAssignmentsForPrincipal

检索与用户或用户组关联的账号列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/account-assignments-for-principals`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --principal_id
    required    string    query    IAM Identity Center 身份主体的全局唯一标识符（ID）
  --principal_type
    required    string    query    IAM Identity Center 身份主体类型.
  --account_id
    optional    string    query    指定账户的唯一身份标识
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
```

## 请求示例

1. 执行 `hcloud IdentityCenter ListAccountAssignmentsForPrincipal --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListAccountAssignmentsForPrincipal --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "account_id": "value",
    "limit": 1,
    "marker": "value",
    "principal_id": "value",
    "principal_type": "value"
  }
}
```

```bash
hcloud IdentityCenter ListAccountAssignmentsForPrincipal --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_assignments": [
    {
      "account_id": "8c1eef3a241945f69c3d3a6b0252e783",
      "permission_set_id": "ps-389b8cf93d6aa3ad",
      "principal_id": "4b969bc6-e8ed-47ce-b62b-936319e2bcb1",
      "principal_type": "USER"
    },
    {
      "account_id": "8c1eef3a241945f69c3d3a6b0252e783",
      "permission_set_id": "ps-e0edd386c8e95a4c",
      "principal_id": "4b969bc6-e8ed-47ce-b62b-936319e2bcb1",
      "principal_type": "USER"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": null
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
