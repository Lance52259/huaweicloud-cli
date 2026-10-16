# CreateVirtualMfaDeviceV5

该接口可以用于创建MFA设备。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`POST /v5/virtual-mfa-devices`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
