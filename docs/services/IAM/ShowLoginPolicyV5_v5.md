# ShowLoginPolicyV5

该接口可以用于查询账号登录策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/login-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud IAM ShowLoginPolicyV5/v5 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "login_policy": {
    "allow_address_netmasks": [
      {
        "address_netmask": "192.168.0.1/24",
        "description": "description"
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "description",
        "ip_range": "0.0.0.0-255.255.255.255"
      }
    ],
    "custom_info_for_login": "info",
    "lockout_duration": 15,
    "login_failed_times": 5,
    "period_with_login_failures": 15,
    "session_timeout": 60,
    "show_recent_login_info": false,
    "user_validity_period": 0
  }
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
