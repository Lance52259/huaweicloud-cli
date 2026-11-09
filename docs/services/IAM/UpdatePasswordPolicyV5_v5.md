# UpdatePasswordPolicyV5

该接口可以用于修改账号密码策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/password-policy`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --allow_user_to_change_password
    optional    boolean    body    是否允许IAM用户修改自己的密码，不适用于根用户。
  --maximum_consecutive_identical_chars
    optional    integer    body    同一字符连续出现的最大次数，取值范围为[0,32]。
  --minimum_password_age
    optional    integer    body    密码最短使用时间（分钟），取值范围为[0,1440]。
  --minimum_password_length
    optional    integer    body    密码最小字符数，取值范围为[8,32]。
  --password_char_combination
    optional    integer    body    至少包含字符种类的个数，取值范围为[2,4]。
  --password_not_username_or_invert
    optional    boolean    body    密码是否可以是用户名或用户名的反序。默认值为true，为true时表示密码不可以是用户名或用户名的反序。
  --password_reuse_prevention
    optional    integer    body    密码不能与历史密码重复次数，取值范围为[0,24]。
  --password_validity_period
    optional    integer    body    密码有效期（天），取值范围为[0,180]。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAM UpdatePasswordPolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdatePasswordPolicyV5/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "allow_user_to_change_password": true,
    "maximum_consecutive_identical_chars": 0,
    "minimum_password_age": 0,
    "minimum_password_length": 0,
    "password_char_combination": 0,
    "password_not_username_or_invert": true,
    "password_reuse_prevention": 0,
    "password_validity_period": 0
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAM UpdatePasswordPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  password_policy.password_reuse_prevention
    integer    密码不能与历史密码重复次数。
  password_policy.password_not_username_or_invert
    boolean    密码是否可以是用户名或用户名的反序。默认值为true，为true时表示密码不可以是用户名或用户名的反序。
  password_policy.password_requirements
    string    设置密码必须包含的字符要求。
  password_policy.password_validity_period
    integer    密码有效期（天）。
  password_policy.password_char_combination
    integer    至少包含字符种类的个数。
  password_policy.allow_user_to_change_password
    boolean    是否允许IAM用户修改自己的密码，不适用于根用户。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "password_policy": {
    "allow_user_to_change_password": true,
    "maximum_consecutive_identical_chars": 0,
    "maximum_password_length": 32,
    "minimum_password_age": 0,
    "minimum_password_length": 8,
    "password_char_combination": 2,
    "password_not_username_or_invert": true,
    "password_requirements": "A password must contain at least two of the following: uppercase letters, lowercase letters, digits, and special characters.",
    "password_reuse_prevention": 1,
    "password_validity_period": 180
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
