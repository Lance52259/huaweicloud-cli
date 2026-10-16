# CreateMfaDevice

该接口可以用于创建MFA设备。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`POST /v3.0/OS-MFA/virtual-mfa-devices`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --virtual_mfa_device.name
    required    string    body    设备名称。 最小长度：1 最大长度：64
  --virtual_mfa_device.user_id
    required    string    body    创建MFA设备的IAM用户ID。
```

## 请求示例

```bash
hcloud IAM CreateMfaDevice/v3 --cli-profile=profileName --virtual_mfa_device.name=value --virtual_mfa_device.user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "IAM.0005",
  "error_msg": "Conflict occurred when attempting to store %(type)s - %(details)s."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
