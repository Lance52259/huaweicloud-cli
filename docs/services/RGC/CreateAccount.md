# CreateAccount

在组织里的某个注册OU下创建账号。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/managed-organization/managed-accounts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_name
    required    string    body    纳管账号名。
  --parent_organizational_unit_id
    required    string    body    父注册OU ID。
  --parent_organizational_unit_name
    required    string    body    父注册OU名称。
  --account_email
    optional    string    body    纳管账号邮箱。
  --blueprint.blueprint_product_id
    optional    string    body    模板ID。
  --blueprint.blueprint_product_version
    optional    string    body    模板版本。
  --blueprint.is_blueprint_has_multi_account_resource
    optional    boolean    body    模板是否包含多账号资源。
  --blueprint.variables
    optional    string    body    模板部署参数。
  --identity_store_email
    optional    string    body    Identity Center邮箱。
  --identity_store_user_name
    optional    string    body    Identity Center用户名。
  --phone
    optional    string    body    手机号码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RGC CreateAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RGC CreateAccount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_email": "string",
    "account_name": "string",
    "blueprint": {
      "blueprint_product_id": "string",
      "blueprint_product_version": "string",
      "is_blueprint_has_multi_account_resource": true,
      "variables": "string"
    },
    "identity_store_email": "string",
    "identity_store_user_name": "string",
    "parent_organizational_unit_id": "string",
    "parent_organizational_unit_name": "string",
    "phone": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RGC CreateAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  operation_id
    string    创建账号、纳管账号、注册OU的操作ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "operation_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
