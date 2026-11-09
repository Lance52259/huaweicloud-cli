# ListTenantQuotas

查询配额列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/ga/quotas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID。
```

## 请求示例

```bash
hcloud GA ListTenantQuotas --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.resources.[N].type
    string    配额标识。
  quotas.resources.[N].min
    integer    配额的最小阈值。
  quotas.resources.[N].max
    integer    配额的最大阈值。
  quotas.resources.[N].quota
    integer    配额大小。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1,
        "min": 1,
        "quota": 20,
        "type": "accelerator_per_tenant"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
