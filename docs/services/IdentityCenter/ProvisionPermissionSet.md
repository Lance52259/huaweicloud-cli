# ProvisionPermissionSet

将指定权限集预分配给指定账户。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`POST /v1/instances/{{instance_id}}/permission-sets/{{permission_set_id}}/provision`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --permission_set_id
    required    string    path    权限集的全局唯一标识符（ID）
  --target_type
    required    string    body    创建绑定的实体类型
  --target_id
    optional    string    body    账号ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter ProvisionPermissionSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ProvisionPermissionSet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "target_id": "string",
    "target_type": "ACCOUNT"
  },
  "path": {
    "instance_id": "value",
    "permission_set_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter ProvisionPermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permission_set_provisioning_status
    string    包含权限集授权状态详细信息的对象
  permission_set_provisioning_status.account_id
    string    指定账户的唯一身份标识.
  permission_set_provisioning_status.created_date
    string    权限集创建日期
  permission_set_provisioning_status.failure_reason
    string    失败原因
  permission_set_provisioning_status.permission_set_id
    string    权限集唯一标识
  permission_set_provisioning_status.request_id
    string    请求唯一标识
  permission_set_provisioning_status.status
    string    权限集授权状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_set_provisioning_status": {
    "account_id": "5146d03d8aaaaaaaaaaaabbae60620a5",
    "created_date": "1677175760379",
    "failure_reason": "",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "request_id": "a1177591c8c7c49238e60563d34cad92",
    "status": "SUCCEEDED"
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
