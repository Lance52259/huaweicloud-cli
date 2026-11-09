# DescribeUser

根据用户ID，查询对应IAM身份中心用户的详情信息。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`GET /v1/identity-stores/{{identity_store_id}}/users/{{user_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --user_id
    required    string    path    身份源中IdentityCenter用户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterStore DescribeUser --cli-profile=profileName --identity_store_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  addresses.[N].country
    string    国家/地区
  addresses.[N].formatted
    string    包含要显示的地址的格式化版本的字符串
  addresses.[N].locality
    string    地址位置
  addresses.[N].postal_code
    string    邮政编码
  addresses.[N].primary
    boolean    一个布尔值，表示这是否是用户的主地址
  addresses.[N].region
    string    区域
  addresses.[N].street_address
    string    街道
  addresses.[N].type
    string    表示地址类型的字符串
  display_name
    string    用户的显示名称
  emails.[N].primary
    boolean    一个布尔值，表示这是否是用户的主电子邮箱
  emails.[N].type
    string    表示电子邮箱类型的字符串
  emails.[N].value
    string    包含电子邮箱地址的字符串
  emails.[N].verification_status
    string    电子邮箱地址的验证状态
  external_id
    string    外部身份源分配给此资源的标识符
  external_ids.[N].id
    string    外部身份提供商颁发给此资源的标识符
  external_ids.[N].issuer
    string    外部标识符的颁发者
  identity_store_id
    string    身份源的全局唯一标识符（ID）
  locale
    string    用户的地理区域或位置信息
  name
    string    包含用户姓名信息的对象
  name.family_name
    string    用户的姓氏
  name.formatted
    string    包含要显示的名称的格式化版本的字符串display.
  name.given_name
    string    用户的名字
  name.honorific_prefix
    string    用户的尊称前缀
  name.honorific_suffix
    string    用户的尊称后缀
  name.middle_name
    string    用户的中间名
  nickname
    string    用户昵称
  phone_numbers.[N].primary
    boolean    一个布尔值，表示这是否是用户的主电话号码
  phone_numbers.[N].type
    string    表示电话号码类型的字符串
  phone_numbers.[N].value
    string    包含电话号码的字符串
  preferred_language
    string    用户语言首选项
  profile_url
    string    与用户关联的URL
  timezone
    string    用户时区
  title
    string    用户头衔
  user_id
    string    身份源中IdentityCenter用户的全局唯一标识符（ID）
  user_name
    string    用户名，用于标识用户的唯一字符串
  user_type
    string    用户类型
  created_at
    integer    创建用户时的时间戳
  created_by
    string    创建者
  updated_at
    integer    更新用户时的时间戳
  updated_by
    string    更新者
  email_verified
    boolean    一个布尔值，表示用户主的电子邮箱是否验证
  enabled
    boolean    一个布尔值，表示用户是否启用
  enterprise
    string    包含用户工作相关信息的对象
  enterprise.cost_center
    string    成本中心
  enterprise.department
    string    部门
  enterprise.division
    string    分部
  enterprise.employee_number
    string    员工编号
  enterprise.manager
    string    经理
  enterprise.manager.value
    string    Manager信息
  enterprise.organization
    string    组织
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "addresses": null,
  "created_at": 1687184129925,
  "created_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
  "display_name": "用户显示名",
  "email_verified": true,
  "emails": [
    {
      "primary": true,
      "type": "Work",
      "value": "email@example.com"
    }
  ],
  "enabled": true,
  "external_ids": null,
  "identity_store_id": "d-a00aaaa33f",
  "locale": null,
  "name": {
    "family_name": "姓氏",
    "formatted": null,
    "given_name": "名字",
    "honorific_prefix": null,
    "honorific_suffix": null,
    "middle_name": null
  },
  "nickname": null,
  "phone_numbers": null,
  "preferred_language": null,
  "profile_url": null,
  "timezone": null,
  "title": null,
  "updated_at": 1687184129926,
  "updated_by": "5146d03d8aaaaaaaaaaaabbae60620a5",
  "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
  "user_name": "用户名u1",
  "user_type": null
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
