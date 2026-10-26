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
