# CreateUser

在指定的身份源中创建一个IAM身份中心用户。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --display_name
    required    string    body    用户的显示名称
  --emails.[N].primary
    required    boolean    body    一个布尔值，表示这是否是用户的主电子邮箱
  --emails.[N].type
    required    string    body    表示电子邮箱类型的字符串
  --emails.[N].value
    required    string    body    包含电子邮箱地址的字符串
  --name.family_name
    required    string    body    用户的姓氏
  --name.given_name
    required    string    body    用户的名字
  --password_mode
    required    string    body    初始化密码方式，一次性密码/邮箱
  --user_name
    required    string    body    用户名，用于标识用户的唯一字符串
  --addresses.[N].country
    optional    string    body    国家/地区
  --addresses.[N].formatted
    optional    string    body    包含要显示的地址的格式化版本的字符串
  --addresses.[N].locality
    optional    string    body    地址位置
  --addresses.[N].postal_code
    optional    string    body    邮政编码
  --addresses.[N].primary
    optional    boolean    body    一个布尔值，表示这是否是用户的主地址
  --addresses.[N].region
    optional    string    body    区域
  --addresses.[N].street_address
    optional    string    body    街道
  --addresses.[N].type
    optional    string    body    表示地址类型的字符串
  --emails.[N].verification_status
    optional    string    body    电子邮箱地址的验证状态
  --enterprise.cost_center
    optional    string    body    成本中心
  --enterprise.department
    optional    string    body    部门
  --enterprise.division
    optional    string    body    分部
  --enterprise.employee_number
    optional    string    body    员工编号
  --enterprise.manager.value
    optional    string    body    Manager信息
  --enterprise.organization
    optional    string    body    组织
  --locale
    optional    string    body    用户的地理区域或位置信息
  --name.formatted
    optional    string    body    包含要显示的名称的格式化版本的字符串display.
  --name.honorific_prefix
    optional    string    body    用户的尊称前缀
  --name.honorific_suffix
    optional    string    body    用户的尊称后缀
  --name.middle_name
    optional    string    body    用户的中间名
  --nickname
    optional    string    body    用户昵称
  --phone_numbers.[N].primary
    optional    boolean    body    一个布尔值，表示这是否是用户的主电话号码
  --phone_numbers.[N].type
    optional    string    body    表示电话号码类型的字符串
  --phone_numbers.[N].value
    optional    string    body    包含电话号码的字符串
  --preferred_language
    optional    string    body    用户语言首选项
  --profile_url
    optional    string    body    与用户关联的URL
  --timezone
    optional    string    body    用户时区
  --title
    optional    string    body    用户头衔
  --user_type
    optional    string    body    用户类型
```

## 请求示例

1. 执行 `hcloud IdentityCenterStore CreateUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore CreateUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "addresses": [
      {
        "country": "value",
        "formatted": "value",
        "locality": "value",
        "postal_code": "value",
        "primary": true,
        "region": "value",
        "street_address": "value",
        "type": "value"
      }
    ],
    "display_name": "value",
    "emails": [
      {
        "primary": true,
        "type": "value",
        "value": "value",
        "verification_status": "value"
      }
    ],
    "enterprise": {
      "cost_center": "value",
      "department": "value",
      "division": "value",
      "employee_number": "value",
      "manager": {
        "value": "value"
      },
      "organization": "value"
    },
    "locale": "value",
    "name": {
      "family_name": "value",
      "formatted": "value",
      "given_name": "value",
      "honorific_prefix": "value",
      "honorific_suffix": "value",
      "middle_name": "value"
    },
    "nickname": "value",
    "password_mode": "value",
    "phone_numbers": [
      {
        "primary": true,
        "type": "value",
        "value": "value"
      }
    ],
    "preferred_language": "value",
    "profile_url": "value",
    "timezone": "value",
    "title": "value",
    "user_name": "value",
    "user_type": "value"
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

```bash
hcloud IdentityCenterStore CreateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "identity_store_id": "d-a00aaaa33f",
  "password": "one-time-password-123",
  "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
