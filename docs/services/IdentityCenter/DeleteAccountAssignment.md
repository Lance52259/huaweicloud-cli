# DeleteAccountAssignment

使用指定的权限集从指定的账号删除主体的访问权限，主体可为IAM身份中心用户或用户组。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`POST /v1/instances/{{instance_id}}/account-assignments/delete`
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
    required    string    body    权限集唯一标识
  --principal_id
    required    string    body    IAM身份中心中的一个实体身份唯一标识，例如用户或用户组
  --principal_type
    required    string    body    实体类型.
  --target_id
    required    string    body    目标账户身份标识
  --target_type
    required    string    body    目标类型.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter DeleteAccountAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter DeleteAccountAssignment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "permission_set_id": "string",
    "principal_id": "string",
    "principal_type": "USER",
    "target_id": "string",
    "target_type": "ACCOUNT"
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter DeleteAccountAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  account_assignment_deletion_status
    string    描述权限集操作执行状态的对象
  account_assignment_deletion_status.created_date
    integer    创建日期
  account_assignment_deletion_status.failure_reason
    string    失败原因
  account_assignment_deletion_status.permission_set_id
    string    权限集唯一标识
  account_assignment_deletion_status.principal_id
    string    IAM身份中心中的一个实体身份唯一标识，例如用户或用户组
  account_assignment_deletion_status.principal_type
    string    操作的实体类型
  account_assignment_deletion_status.request_id
    string    请求唯一标识
  account_assignment_deletion_status.status
    string    权限集授权状态
  account_assignment_deletion_status.target_id
    string    目标实体的唯一标识
  account_assignment_deletion_status.target_type
    string    实体类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_assignment_deletion_status": {
    "created_date": 0,
    "failure_reason": "string",
    "permission_set_id": "string",
    "principal_id": "string",
    "principal_type": "USER",
    "request_id": "string",
    "status": "IN_PROGRESS",
    "target_id": "string",
    "target_type": "ACCOUNT"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
