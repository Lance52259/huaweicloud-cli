# ShowAppResourceLimit

租户可通过该接口获取允许创建的应用数量上限，每个租户允许创建的租户数量不能超过配置的被允许创建的应用数量。其中租户ID就是用户的账号ID。

- 云服务：DocZip（DocZip）
- 接口版本：v1
- 请求方式：`GET /v1/tenants/resource/limit`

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
  --type
    optional    integer    query    **参数解释**：
    查询类型。
    **约束限制**：
    不涉及。
    **取值范围**：
      1：获取当前允许创建的应用数量。
    **默认取值**：
    1。
```

## 请求示例

```bash
hcloud DocZip ShowAppResourceLimit --cli-profile=profileName --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  allowed_resource_number
    integer    **参数解释**：
    允许创建的应用数量。
    **取值范围**：
    - 0：不支持创建。
    - 大于0：允许创建的应用数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"allowed_resource_number\": 10\n}"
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
