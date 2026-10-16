# UpdatePasswordPolicyV5

该接口可以用于修改账号密码策略。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`PUT /v5/password-policy`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IAM UpdatePasswordPolicyV5/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAM UpdatePasswordPolicyV5/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "allow_user_to_change_password": true,
    "maximum_consecutive_identical_chars": 1,
    "minimum_password_age": 1,
    "minimum_password_length": 1,
    "password_char_combination": 1,
    "password_not_username_or_invert": true,
    "password_reuse_prevention": 1,
    "password_validity_period": 1
  }
}
```

```bash
hcloud IAM UpdatePasswordPolicyV5/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
