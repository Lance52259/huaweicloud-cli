# UpdateDomainLoginPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号登录策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/login-policy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --login_policy.account_validity_period
    optional    integer    body    账号在该值设置的有效期内未使用，则被停用。
  --login_policy.allow_sms_login
    optional    boolean    body    允许账号短信登录。取值范围true或false。
  --login_policy.custom_info_for_login
    optional    string    body    登录提示信息。
  --login_policy.lockout_duration
    optional    integer    body    帐号锁定时长（分钟），取值范围[15,30]。
  --login_policy.login_failed_times
    optional    integer    body    限定时间内登录失败次数，取值范围[3,10]。
  --login_policy.period_with_login_failures
    optional    integer    body    限定时间长度（分钟），取值范围[15,60]。
  --login_policy.session_timeout
    optional    integer    body    登录会话失效时间，取值范围[15,1440]。
  --login_policy.show_recent_login_info
    optional    boolean    body    显示最近一次的登录信息。取值范围true或false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdateDomainLoginPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateDomainLoginPolicy/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "login_policy": {
      "account_validity_period": 0,
      "allow_sms_login": true,
      "custom_info_for_login": "string",
      "lockout_duration": 0,
      "login_failed_times": 0,
      "period_with_login_failures": 15,
      "session_timeout": 0,
      "show_recent_login_info": true
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdateDomainLoginPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  login_policy.account_validity_period
    integer    账号在该值设置的有效期内未使用，则被停用。
  login_policy.custom_info_for_login
    string    登录提示信息。
  login_policy.lockout_duration
    integer    帐号锁定时长（分钟）。
  login_policy.login_failed_times
    integer    限定时间内登录失败次数。
  login_policy.period_with_login_failures
    integer    限定时间长度（分钟）。
  login_policy.session_timeout
    integer    登录会话失效时间。
  login_policy.show_recent_login_info
    boolean    是否显示最近一次的登录信息。
  login_policy.allow_sms_login
    boolean    是否允许账号短信登录。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "login_policy": {
    "account_validity_period": 99,
    "allow_sms_login": true,
    "custom_info_for_login": "",
    "lockout_duration": 15,
    "login_failed_times": 3,
    "period_with_login_failures": 15,
    "session_timeout": 16,
    "show_recent_login_info": true
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IAM.0072",
  "error_msg": "'%(key)s' is a required property."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
