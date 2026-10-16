# ShowDomainPasswordPolicy

该接口可以用于查询账号密码策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`GET /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/password-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    待查询的账号ID，获取方式请参见：[获取账号、IAM用户、项目、用户组、委托的名称和ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
```

## 请求示例

```bash
hcloud IAM ShowDomainPasswordPolicy/v3 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  password_policy.maximum_consecutive_identical_chars
    integer    同一字符连续出现的最大次数。
  password_policy.maximum_password_length
    integer    密码最大字符数。
  password_policy.minimum_password_age
    integer    密码最短使用时间（分钟）。
  password_policy.minimum_password_length
    integer    密码最小字符数。
  password_policy.number_of_recent_passwords_disallowed
    integer    密码不能与历史密码重复次数。
  password_policy.password_not_username_or_invert
    boolean    密码是否可以是用户名或用户名的反序。
  password_policy.password_requirements
    string    设置密码必须包含的字符要求。
  password_policy.password_validity_period
    integer    密码有效期（天）。
  password_policy.password_char_combination
    integer    至少包含字符种类的个数，取值区间[2,4]。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "password_policy": {
    "maximum_consecutive_identical_chars": 3,
    "maximum_password_length": 32,
    "minimum_password_age": 20,
    "minimum_password_length": 6,
    "number_of_recent_passwords_disallowed": 2,
    "password_char_combination": 2,
    "password_not_username_or_invert": false,
    "password_requirements": "A password must contain at least two of the following: uppercase letters, lowercase letters, digits, and special characters.",
    "password_validity_period": 60
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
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
