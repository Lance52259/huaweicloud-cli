# UpdatePermissionSet

根据权限集ID，更新指定权限集的属性。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`PUT /v1/instances/{{instance_id}}/permission-sets/{{permission_set_id}}`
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
  --permission_set_id
    required    string    path    权限集的全局唯一标识符（ID）
  --description
    optional    string    body    权限集描述
  --relay_state
    optional    string    body    用于在联合身份验证过程中重定向应用程序中的用户
  --session_duration
    optional    string    body    应用程序用户会话在ISO-8601标准中有效的时间长度
```

## 请求示例

1. 执行 `hcloud IdentityCenter UpdatePermissionSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter UpdatePermissionSet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "relay_state": "value",
    "session_duration": "value"
  },
  "path": {
    "instance_id": "value",
    "permission_set_id": "value"
  }
}
```

```bash
hcloud IdentityCenter UpdatePermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
