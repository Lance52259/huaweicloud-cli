# UpdatePasswordPolicy

更新自定义密码策略。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`PUT /v1/identity-stores/{{identity_store_id}}/password-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --password_policy.max_password_age
    optional    integer    body    密码有效期
  --password_policy.minimum_password_length
    optional    integer    body    最小密码长度
  --password_policy.password_reuse_prevention
    optional    integer    body    密码重复使用次数，默认只支持1
  --password_policy.require_lowercase_characters
    optional    boolean    body    是否要求小写字母
  --password_policy.require_numbers
    optional    boolean    body    是否要求数字
  --password_policy.require_symbols
    optional    boolean    body    是否要求特殊字符
  --password_policy.require_uppercase_characters
    optional    boolean    body    是否要求大写字母
```

## 请求示例

1. 执行 `hcloud IdentityCenterStore UpdatePasswordPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore UpdatePasswordPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "password_policy": {
      "max_password_age": 1,
      "minimum_password_length": 1,
      "password_reuse_prevention": 1,
      "require_lowercase_characters": true,
      "require_numbers": true,
      "require_symbols": true,
      "require_uppercase_characters": true
    }
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore UpdatePasswordPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
