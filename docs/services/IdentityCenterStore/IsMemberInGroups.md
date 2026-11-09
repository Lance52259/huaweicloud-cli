# IsMemberInGroups

根据用户ID和用户组ID列表，查询用户是否为用户组的成员。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/is-member-in-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --group_ids.[N]
    required    array<string>    body    用户组标识符列表
  --member_id
    required    string    body    包含组成员标识符的对象
  --member_id.user_id
    required    string    body    身份源中IdentityCenter用户的全局唯一标识符（ID）
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterStore IsMemberInGroups --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore IsMemberInGroups --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_ids": [
      {}
    ],
    "member_id": {
      "user_id": "string"
    }
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterStore IsMemberInGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  results.[N].group_id
    string    身份源中IdentityCenter用户组的全局唯一标识符（ID）
  results.[N].member_id
    string    包含组成员标识符的对象
  results.[N].member_id.user_id
    string    身份源中IdentityCenter用户的全局唯一标识符（ID）
  results.[N].membership_exists
    boolean    一个布尔值，表示用户是否在组中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "results": [
    {
      "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
      "member_id": {
        "user_id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
      },
      "membership_exists": true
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
