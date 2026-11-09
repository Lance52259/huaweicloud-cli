# UpdateLoginPolicyV5

该接口可以用于修改账号登录策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/login-policy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdateLoginPolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateLoginPolicyV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allow_address_netmasks": [
      {
        "address_netmask": "string",
        "description": "string"
      }
    ],
    "allow_ip_ranges": [
      {
        "description": "string",
        "ip_range": "string"
      }
    ],
    "custom_info_for_login": "string",
    "lockout_duration": 0,
    "login_failed_times": 0,
    "period_with_login_failures": 0,
    "session_timeout": 0,
    "show_recent_login_info": true,
    "user_validity_period": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdateLoginPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  login_policy.user_validity_period
    integer    如果IAM用户在该值设置的有效期（天）内未登录，则被停用，不适用于根用户。
  login_policy.custom_info_for_login
    string    登录提示信息。
  login_policy.lockout_duration
    integer    IAM用户登录锁定时长（分钟）。
  login_policy.login_failed_times
    integer    限定时间内登录失败次数。
  login_policy.period_with_login_failures
    integer    限定时间长度（分钟）。
  login_policy.session_timeout
    integer    登录会话失效时间。
  login_policy.show_recent_login_info
    boolean    是否显示最近一次的登录信息。
  login_policy.allow_address_netmasks.[N].address_netmask
    string    IP地址或网段，例如"192.168.0.1/24"。
  login_policy.allow_address_netmasks.[N].description
    string    描述信息，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
  login_policy.allow_ip_ranges.[N].ip_range
    string    IP地址区间，例如"0.0.0.0-255.255.255.255"。
  login_policy.allow_ip_ranges.[N].description
    string    描述信息，不能包含特定字符"@"、"#"、"%"、"&"、"<"、">"、"\\"、"$"、"^"和"*"的字符串。
```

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
