# ListAccountAssignments

列出与指定账户以及指定权限集关联的用户或用户组。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/account-assignments`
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
  --account_id
    required    string    query    The identifier of the account from which to list the assignments.
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
  --permission_set_id
    optional    string    query    The identifier of the permission set from which to list assignments.
```

## 请求示例

1. 执行 `hcloud IdentityCenter ListAccountAssignments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListAccountAssignments --skeleton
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
    "permission_set_id": "value"
  }
}
```

```bash
hcloud IdentityCenter ListAccountAssignments --cli-profile=profileName --cli-jsonInput=request.json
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
      "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
      "permission_set_id": "ps-8603aaaaaaaa14bd",
      "principal_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
      "principal_type": "USER"
    }
  ],
  "page_info": {
    "current_count": 1,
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
