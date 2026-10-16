# DescribeUsers

批量查询指定用户详情。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/users/batch-query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --user_ids.[N]
    required    array<string>    body    用户唯一标识符（ID）列表
```

## 请求示例

1. 执行 `hcloud IdentityCenterStore DescribeUsers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore DescribeUsers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud IdentityCenterStore DescribeUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
