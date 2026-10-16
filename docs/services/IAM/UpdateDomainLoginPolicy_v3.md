# UpdateDomainLoginPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号登录策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/login-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --login_policy.account_validity_period
    optional    integer    body    账号在该值设置的有效期内未使用，则被停用。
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

1. 执行 `hcloud IAM UpdateDomainLoginPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateDomainLoginPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "login_policy": {
      "account_validity_period": 1,
      "custom_info_for_login": "value",
      "lockout_duration": 1,
      "login_failed_times": 1,
      "period_with_login_failures": 1,
      "session_timeout": 1,
      "show_recent_login_info": true
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainLoginPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "login_policy": {
    "account_validity_period": 99,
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
