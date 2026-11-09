# CreatePermissionSet

在指定的IAM Identity Center实例中创建一个权限集。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`POST /v1/instances/{{instance_id}}/permission-sets`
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
  --name
    required    string    body    权限集名称.
  --description
    optional    string    body    权限集描述.
  --relay_state
    optional    string    body    用于在联合身份验证过程中重定向应用程序中的用户
  --session_duration
    optional    string    body    应用程序用户会话在ISO-8601标准中有效的时间长度
  --tags.[N].key
    optional    string    body    标签的键
  --tags.[N].value
    optional    string    body    标签的值，可以为空字符串，但不能为null
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenter CreatePermissionSet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter CreatePermissionSet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "relay_state": "string",
    "session_duration": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "instance_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenter CreatePermissionSet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permission_set
    string    包含权限集详细信息的对象
  permission_set.created_date
    integer    权限集的创建时间
  permission_set.description
    string    权限集的描述
  permission_set.name
    string    权限集的名称
  permission_set.permission_set_id
    string    权限集的唯一标识
  permission_set.relay_state
    string    用于在联合身份验证过程中重定向应用程序中的用户
  permission_set.session_duration
    string    应用程序用户会话在ISO-8601标准中有效的时间长度
  permission_set.permission_urn
    string    权限集的统一资源名称（URN）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission_set": {
    "created_date": 1677175760379,
    "description": "新建示例权限集",
    "name": "新建权限集",
    "permission_set_id": "ps-8603aaaaaaaa14bd",
    "permission_urn": "IdentityCenter::system:permissionSet:ps-8603aaaaaaaa14bd",
    "relay_state": "",
    "session_duration": "PT1H"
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
