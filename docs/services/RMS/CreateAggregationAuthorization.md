# CreateAggregationAuthorization

给资源聚合器帐号授予从源帐号收集数据的权限。

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregation-authorization`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --authorized_account_id
    required    string    body    要授权的资源聚合器的帐号ID。
```

## 请求示例

```bash
hcloud RMS CreateAggregationAuthorization --cli-profile=profileName --domain_id=value --authorized_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aggregation_authorization_urn
    string    资源聚合器授权标识符。
  authorized_account_id
    string    授权的资源聚合器的帐号ID。
  created_at
    string    资源聚合器授权的创建时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregation_authorization_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:aggregationAuthorization:fb51a91e798a4beb831c9be365aba4db",
  "authorized_account_id": "3fd23817bd85480e8dc4f520075de348",
  "created_at": "2020-01-18T02:49:12.465Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
