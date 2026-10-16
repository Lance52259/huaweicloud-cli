# ShowManagedAccountTemplate

查询组织里某个纳管账号的模板信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-accounts/{{managed_account_id}}/blueprint`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --managed_account_id
    required    string    path    纳管账号ID。
```

## 请求示例

```bash
hcloud RGC ShowManagedAccountTemplate --cli-profile=profileName --managed_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_id": "string",
  "account_name": "string",
  "blueprint_product_id": "string",
  "blueprint_product_impl_detail": "jsonString",
  "blueprint_product_impl_type": "string",
  "blueprint_product_name": "string",
  "blueprint_product_version": "string",
  "blueprint_status": "string",
  "manage_account_id": "string"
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
