# UpdateShareCacheGroups

更新共享缓存组。
- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`PUT /v1.0/cdn/configuration/share-cache-groups/{{id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --id
    required    string    path    **参数解释：**
    共享缓存组ID，可通过查询共享缓存组列表接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  --share_cache_records.[N].domain_name
    optional    string    body    **参数解释：**
    关联域名
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 请求示例

```bash
hcloud CDN UpdateShareCacheGroups/v2 --cli-profile=profileName --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
