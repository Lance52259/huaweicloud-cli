# BatchListMfaDevicesForUser

查询指定用户的MFA设备列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/users/retrieve-mfa-devices`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "user_list": [
      {
        "identity_store_id": "value",
        "user_id": "value"
      }
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore BatchListMfaDevicesForUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
