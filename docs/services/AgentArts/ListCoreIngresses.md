# ListCoreIngresses

该接口用于查询Ingress列表，支持按名称模糊匹配和分页查询。
**适用场景：**
查询租户下的所有Ingress列表。
根据Ingress名称进行模糊查询。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/ingresses`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释**：
    每页返回的记录数。
    **默认取值**: 10
  --name
    optional    string    query    **参数解释**：
    Ingress名称，支持模糊匹配，不传时返回所有Ingress。
    **取值范围**：
    以字母开头，长度为 2 - 48 个字符，可包含小写字母、数字和中划线。
  --offset
    optional    integer    query    **参数解释**：
    分页查询偏移量，从1开始。
    **默认取值**: 1
```

## 请求示例

```bash
hcloud AgentArts ListCoreIngresses --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    Ingress总数。
  items.[N].id
    string    **参数解释**:
    Ingress ID。
  items.[N].name
    string    **参数解释**:
    Ingress名称。
  items.[N].description
    string    **参数解释**:
    Ingress描述。
  items.[N].status
    string    **参数解释**:
    Ingress状态。
  items.[N].enable_public_network
    boolean    **参数解释**:
    是否启用公网访问。
  items.[N].public_domain_name
    string    **参数解释**:
    公网域名。
  items.[N].created_at
    string    **参数解释**:
    资源创建时间。
  items.[N].updated_at
    string    **参数解释**:
    资源最后更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_at": "2023-01-01T01:01:01Z",
      "description": "test create policy",
      "enable_public_network": true,
      "id": "a3bad420-33b8-4e26-e99b-bdf67aa8e72b",
      "name": "test-ingress",
      "public_domain_name": "www.public.com",
      "status": "ACTIVE",
      "updated_at": "2023-01-01T01:01:01Z"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03000400",
  "error_msg": "请求参数错误：name字段不能为空"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.03000401",
  "error_msg": "认证令牌已过期，请重新登录"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "coded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "AgentArts.03000403",
  "error_msg": "无权访问该资源"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.03000429",
  "error_msg": "请求过于频繁，请稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.03000500",
  "error_msg": "服务器内部错误，请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
