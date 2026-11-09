# BatchListMfaDevicesForUser

查询指定用户的MFA设备列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/users/retrieve-mfa-devices`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --user_list.[N].identity_store_id
    required    string    body    身份源的全局唯一标识符（ID）
  --user_list.[N].user_id
    required    string    body    用户唯一标识符（ID）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "user_list": [
      {
        "identity_store_id": "string",
        "user_id": "string"
      }
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  user_mfa_devices_entry_list.[N].mfa_devices.[N].device_id
    string    MFA设备唯一标识符（ID）
  user_mfa_devices_entry_list.[N].mfa_devices.[N].device_name
    string    MFA设备名称
  user_mfa_devices_entry_list.[N].mfa_devices.[N].display_name
    string    MFA设备显示名称
  user_mfa_devices_entry_list.[N].mfa_devices.[N].mfa_type
    string    MFA类型
  user_mfa_devices_entry_list.[N].mfa_devices.[N].registered_date
    integer    注册时间
  user_mfa_devices_entry_list.[N].user
    string    用户信息
  user_mfa_devices_entry_list.[N].user.identity_store_id
    string    身份源的全局唯一标识符（ID）
  user_mfa_devices_entry_list.[N].user.user_id
    string    用户唯一标识符（ID）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "user_mfa_devices_entry_list": [
    {
      "mfa_devices": [
        {
          "device_id": "m-fd4e4981d8",
          "device_name": "MFA1",
          "display_name": "MFA1",
          "mfa_type": "TOTP",
          "registered_date": 1753862382307
        }
      ],
      "user": {
        "identity_store_id": "d-a23adaabca",
        "user_id": "201dca3f-965b-4311-8830-dc7953aecdcc"
      }
    }
  ]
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
