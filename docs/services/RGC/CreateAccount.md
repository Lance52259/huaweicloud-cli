# CreateAccount

在组织里的某个注册OU下创建账号。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/managed-organization/managed-accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud RGC CreateAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RGC CreateAccount --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "account_email": "value",
    "account_name": "value",
    "blueprint": {
      "blueprint_product_id": "value",
      "blueprint_product_version": "value",
      "is_blueprint_has_multi_account_resource": true,
      "variables": "value"
    },
    "identity_store_email": "value",
    "identity_store_user_name": "value",
    "parent_organizational_unit_id": "value",
    "parent_organizational_unit_name": "value",
    "phone": "value"
  }
}
```

```bash
hcloud RGC CreateAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
