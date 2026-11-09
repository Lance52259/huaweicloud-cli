# DescribeUsers

批量查询指定用户详情。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/users/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --user_ids.[N]
    required    array<string>    body    用户唯一标识符（ID）列表
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterStore DescribeUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore DescribeUsers --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "user_ids": [
      {}
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterStore DescribeUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  users.[N].addresses.[N].country
    string    国家/地区
  users.[N].addresses.[N].formatted
    string    包含要显示的地址的格式化版本的字符串
  users.[N].addresses.[N].locality
    string    地址位置
  users.[N].addresses.[N].postal_code
    string    邮政编码
  users.[N].addresses.[N].primary
    boolean    一个布尔值，表示这是否是用户的主地址
  users.[N].addresses.[N].region
    string    区域
  users.[N].addresses.[N].street_address
    string    街道
  users.[N].addresses.[N].type
    string    表示地址类型的字符串
  users.[N].display_name
    string    用户的显示名称
  users.[N].emails.[N].primary
    boolean    一个布尔值，表示这是否是用户的主电子邮箱
  users.[N].emails.[N].type
    string    表示电子邮箱类型的字符串
  users.[N].emails.[N].value
    string    包含电子邮箱地址的字符串
  users.[N].emails.[N].verification_status
    string    电子邮箱地址的验证状态
  users.[N].external_id
    string    外部身份源分配给此资源的标识符
  users.[N].external_ids.[N].id
    string    外部身份提供商颁发给此资源的标识符
  users.[N].external_ids.[N].issuer
    string    外部标识符的颁发者
  users.[N].identity_store_id
    string    身份源的全局唯一标识符（ID）
  users.[N].locale
    string    用户的地理区域或位置信息
  users.[N].name
    string    包含用户姓名信息的对象
  users.[N].name.family_name
    string    用户的姓氏
  users.[N].name.formatted
    string    包含要显示的名称的格式化版本的字符串display.
  users.[N].name.given_name
    string    用户的名字
  users.[N].name.honorific_prefix
    string    用户的尊称前缀
  users.[N].name.honorific_suffix
    string    用户的尊称后缀
  users.[N].name.middle_name
    string    用户的中间名
  users.[N].nickname
    string    用户昵称
  users.[N].phone_numbers.[N].primary
    boolean    一个布尔值，表示这是否是用户的主电话号码
  users.[N].phone_numbers.[N].type
    string    表示电话号码类型的字符串
  users.[N].phone_numbers.[N].value
    string    包含电话号码的字符串
  users.[N].preferred_language
    string    用户语言首选项
  users.[N].profile_url
    string    与用户关联的URL
  users.[N].timezone
    string    用户时区
  users.[N].title
    string    用户头衔
  users.[N].user_id
    string    身份源中IdentityCenter用户的全局唯一标识符（ID）
  users.[N].user_name
    string    用户名，用于标识用户的唯一字符串
  users.[N].user_type
    string    用户类型
  users.[N].created_at
    integer    创建用户时的时间戳
  users.[N].created_by
    string    创建者
  users.[N].updated_at
    integer    更新用户时的时间戳
  users.[N].updated_by
    string    更新者
  users.[N].email_verified
    boolean    一个布尔值，表示用户主的电子邮箱是否验证
  users.[N].enabled
    boolean    一个布尔值，表示用户是否启用
  users.[N].enterprise
    string    包含用户工作相关信息的对象
  users.[N].enterprise.cost_center
    string    成本中心
  users.[N].enterprise.department
    string    部门
  users.[N].enterprise.division
    string    分部
  users.[N].enterprise.employee_number
    string    员工编号
  users.[N].enterprise.manager
    string    经理
  users.[N].enterprise.manager.value
    string    Manager信息
  users.[N].enterprise.organization
    string    组织
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "users": [
    {
      "addresses": [
        {
          "country": "country",
          "formatted": "formatted",
          "locality": "locality",
          "postal_code": "postalCode",
          "primary": false,
          "region": "region",
          "street_address": "streetAddress",
          "type": "work"
        }
      ],
      "created_at": 1753794283870,
      "created_by": "SCIM/87905e14-e3ab-43dd-8a48-xxxx",
      "display_name": "displayNamexxx",
      "email_verified": false,
      "emails": [
        {
          "primary": true,
          "type": "work",
          "value": "xx@xx.com",
          "verification_status": "NOT_VERIFIED"
        }
      ],
      "enabled": true,
      "enterprise": {
        "department": "department",
        "employee_number": "employeeNumber"
      },
      "external_id": "nickName",
      "external_ids": [
        {
          "id": "nickName"
        }
      ],
      "identity_store_id": "d-a23adaabca",
      "name": {
        "family_name": "familyNamedhf",
        "formatted": "givenNameupdategfgdhf familyNamedhf",
        "given_name": "givenNameupdategfgdhf"
      },
      "phone_numbers": [
        {
          "primary": true,
          "type": "work",
          "value": "100845277237"
        }
      ],
      "title": "title",
      "updated_at": 1753794283878,
      "updated_by": "SCIM/87905e14-e3ab-43dd-8a48-xxx",
      "user_id": "c59a3e4f-2cb2-4649-9874-38xxxx",
      "user_name": "your name"
    }
  ]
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
