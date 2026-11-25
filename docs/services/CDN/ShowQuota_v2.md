# ShowQuota

查询当前用户域名、刷新文件、刷新目录和预热的配额

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/quota`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud CDN ShowQuota/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  quotas.[N].quota_limit
    integer    **参数解释：**
    配额上限。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  quotas.[N].type
    string    配额类型。取值意义：
    - file_refresh：文件级别刷新配额
    - dir_refresh：目录级别刷新配额
    - preheat：预热配额
    - domain：加速域名配额
    - ip_filter：IP黑白名单配额
    - browser_cache_rule：浏览器缓存规则配额
    - http_response_header：HTTP响应头配额
    - referer：REFERER防盗链配额
    - flexible_origin：高级回源配额
    - flexible_origin_match_value：高级回源匹配内容配额
    - cache_rule：缓存规则配额
    - custom_cache_key：自定义CACHE KEY配额
    - custom_cache_key_match_value：自定义CACHE KEY匹配内容配额
    - rule：规则引擎配额
    - edge_function：函数阶段配额
    - origin_request_url_rewrite：回源URL改写配额
    - origin_request_header：回源请求头配额
    - request_url_rewrite：请求URL改写配额
    - access_area_filter：区域访问控制配额
    - request_limit_rules：请求限速配置配额
    - rule_client_ip：请求限速客户端IP配置配额
    - user_agent：UA配额
  quotas.[N].used
    integer    **参数解释：**
    已使用配额数。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
  quotas.[N].user_domain_id
    string    **参数解释：**
    域名所属用户的domain_id。
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "quota_limit": 2000,
      "type": "file_refresh",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 2000,
      "type": "dir_refresh",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 1000,
      "type": "preheat",
      "used": 0,
      "user_domain_id": "0b672************************ae0"
    },
    {
      "quota_limit": 100,
      "type": "domain",
      "used": 4,
      "user_domain_id": "0b672************************ae0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
