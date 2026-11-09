# CreateVirtualMfaDeviceV5

该接口可以用于创建MFA设备。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/virtual-mfa-devices`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --user_id
    required    string    body    IAM用户ID。
  --virtual_mfa_device_name
    required    string    body    MFA设备名称，长度为1到64个字符，只包含字母、数字、"_"和"-"的字符串。
```

## 请求示例

```bash
hcloud IAM CreateVirtualMfaDeviceV5/v5 --cli-profile=profileName --user_id=value --virtual_mfa_device_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  virtual_mfa_device.serial_number
    string    MFA设备序列号。
  virtual_mfa_device.base32_string_seed
    string    密钥信息，用于第三方生成图片验证码。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "virtual_mfa_device": {
    "base32_string_seed": "seed",
    "serial_number": "iam::accountid:mfa:name"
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
