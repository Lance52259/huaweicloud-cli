# UpdateDomainPasswordPolicy

该接口可以用于[管理员](https://support.huaweicloud.com/usermanual-iam/iam_01_0001.html)修改账号密码策略。

该接口可以使用全局区域的Endpoint和其他区域的Endpoint调用。IAM的Endpoint请参见：[地区和终端节点](https://developer.huaweicloud.com/endpoint?IAM)。

- 云服务：IAM（IAM）
- 接口版本：v3
- 请求方式：`PUT /v3.0/OS-SECURITYPOLICY/domains/{{domain_id}}/password-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID，获取方式请参见：[获取账号ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。
  --password_policy.maximum_consecutive_identical_chars
    optional    integer    body    同一字符连续出现的最大次数，取值范围[0,32]。
  --password_policy.minimum_password_age
    optional    integer    body    密码最短使用时间(分钟)，取值范围[0,1440]。
  --password_policy.minimum_password_length
    optional    integer    body    密码最小字符数，取值范围[6,32]。
  --password_policy.number_of_recent_passwords_disallowed
    optional    integer    body    密码不能与历史密码重复次数，取值范围[0,10]。
  --password_policy.password_char_combination
    optional    integer    body    至少包含字符种类的个数，取值区间[2,4]。
  --password_policy.password_not_username_or_invert
    optional    boolean    body    密码是否可以是用户名或用户名的反序。
  --password_policy.password_validity_period
    optional    integer    body    密码有效期（天），取值范围[0,180]，设置0表示关闭该策略。
```

## 请求示例

1. 执行 `hcloud IAM UpdateDomainPasswordPolicy/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdateDomainPasswordPolicy/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "password_policy": {
      "maximum_consecutive_identical_chars": 1,
      "minimum_password_age": 1,
      "minimum_password_length": 1,
      "number_of_recent_passwords_disallowed": 1,
      "password_char_combination": 1,
      "password_not_username_or_invert": true,
      "password_validity_period": 1
    }
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud IAM UpdateDomainPasswordPolicy/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "minimum_password_length": 8,
    "number_of_recent_passwords_disallowed": 2,
    "password_char_combination": 2,
    "password_not_username_or_invert": true,
    "password_requirements": "A password must contain at least two of the following: uppercase letters, lowercase letters, digits, and special characters.",
    "password_validity_period": 60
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
