# GetGroupId

根据显示名或外部身份源ID，以精确匹配的方式查询用户组ID。显示名和外部身份源ID两种查询方式二选一，不支持同时传入。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenterStore（IdentityCenterStore）
- 接口版本：v1
- 请求方式：`POST /v1/identity-stores/{{identity_store_id}}/groups/retrieve-group-id`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --identity_store_id
    required    string    path    身份源的全局唯一标识符（ID）
  --alternate_identifier
    required    string    body    备用标识符
  --alternate_identifier.external_id
    optional    string    body    外部身份提供商颁发给此资源的标识符
  --alternate_identifier.external_id.id
    optional    string    body    外部身份提供商颁发给此资源的标识符
  --alternate_identifier.external_id.issuer
    optional    string    body    外部标识符的颁发者
  --alternate_identifier.unique_attribute
    optional    string    body    对特定实体唯一的实体属性
  --alternate_identifier.unique_attribute.attribute_path
    optional    string    body    属性路径
  --alternate_identifier.unique_attribute.attribute_value
    optional    string    body    属性的值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterStore GetGroupId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterStore GetGroupId --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alternate_identifier": {
      "external_id": {
        "id": "string",
        "issuer": "string"
      },
      "unique_attribute": {
        "attribute_path": "string",
        "attribute_value": "string"
      }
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
hcloud IdentityCenterStore GetGroupId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  group_id
    string    身份源中IdentityCenter用户组的全局唯一标识符（ID）
  identity_store_id
    string    身份源的全局唯一标识符（ID）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "group_id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "identity_store_id": "d-a00aaaa33f"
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
