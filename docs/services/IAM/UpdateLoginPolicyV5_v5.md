# UpdateLoginPolicyV5

该接口可以用于修改账号登录策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/login-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --allow_address_netmasks.[N].address_netmask
    optional    string    body    IP地址或网段，例如"192.168.0.1/24"。
  --allow_address_netmasks.[N].description
    optional    string    body    描述信息，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
  --allow_ip_ranges.[N].description
    optional    string    body    描述信息，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
  --allow_ip_ranges.[N].ip_range
    optional    string    body    IP地址区间，例如"0.0.0.0-255.255.255.255"。
  --custom_info_for_login
    optional    string    body    登录提示信息，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
  --lockout_duration
    optional    integer    body    IAM用户登录锁定时长（分钟），取值范围为[15,1440]。
  --login_failed_times
    optional    integer    body    限定时间内登录失败次数，取值范围为[3,10]。
  --period_with_login_failures
    optional    integer    body    限定时间长度（分钟），取值范围为[15,60]。
  --session_timeout
    optional    integer    body    登录会话失效时间，取值范围为[15,1440]。
  --show_recent_login_info
    optional    boolean    body    是否显示最近一次的登录信息。
  --user_validity_period
    optional    integer    body    如果IAM用户在该值设置的有效期（天）内未登录，则被停用，不适用于根用户，取值范围为[0,240]。
```

## 请求示例

1. 执行 `hcloud IAM UpdateLoginPolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateLoginPolicyV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allow_address_netmasks": [
      {
        "address_netmask": "value",
        "description": "value"
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "value",
        "ip_range": "value"
      }
    ],
    "custom_info_for_login": "value",
    "lockout_duration": 1,
    "login_failed_times": 1,
    "period_with_login_failures": 1,
    "session_timeout": 1,
    "show_recent_login_info": true,
    "user_validity_period": 1
  }
}
```

```bash
hcloud IAM UpdateLoginPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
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
