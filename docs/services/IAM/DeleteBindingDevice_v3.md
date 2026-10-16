# DeleteBindingDevice

该接口可以用于解绑MFA设备

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-MFA/mfa-devices/unbind`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --authentication_code
    required    string    body    管理员为IAM用户解绑MFA设备：填写6位任意验证码，不做校验。IAM用户为自己解绑MFA设备：填写虚拟MFA验证码。
  --serial_number
    required    string    body    MFA设备序列号。
  --user_id
    required    string    body    待解绑MFA设备的IAM用户ID。
```

## 请求示例

```bash
hcloud IAM DeleteBindingDevice/v3 --cli-profile=profileName --authentication_code=value --serial_number=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 409）

```json
{
  "error_code": "IAM.0005",
  "error_msg": "Conflict occurred when attempting to store %(type)s - %(details)s."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
