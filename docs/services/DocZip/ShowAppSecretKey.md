# ShowAppSecretKey

租户可通过该接口获取应用密钥。租户可通过application_id和应用密钥完成租户认证。其中租户ID就是用户的账号ID。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`GET /v1/tenants/application/secret-key/{{application_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --tenant_id
    required    string    header    **参数解释**：
    租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-50]个字符。
    **默认取值**：
    不涉及。
  --application_id
    required    string    path    **参数解释**：
    应用ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    [1-256]个字符。
    **默认取值**：
    不涉及。
```

## 请求示例

```bash
hcloud DocZip ShowAppSecretKey --cli-profile=profileName --tenant_id=value --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  key
    string    **参数解释**：
    应用请求密钥。
    **取值范围**：
    [1-512]字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"key\": \"+BQjCe2ThrLmKrv9BFrS1UJpfgKR7iF69oMVpGTvqokitIXDWjRu1RDmQAAAAAgAAAAAAAAAAAAAAAQAAAAm7LYNcFIaZ7UtaBseUmJAFrXWFgeesNUFNlZg5AAAAAAEAAAEAAAAAAAAAPJCtkmhv4Pugldosdch2yd6UscupWDL1bucHnqvP9AWDZPtgJuBwZA9tRD5LgwaUQp81OUovv0aOhz8LGIkwk2M4jnNRaU9udj7E5wJH46AtXV4fiEbsGBmkCyJF\"\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
