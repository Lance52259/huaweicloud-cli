# CreateShareCacheGroups

配置共享缓存组，将一个域名设置为主域名，组内其他域名共享该域名的缓存，提高缓存命中率。
- 只有缓存规则中“URL参数”的配置为“忽略参数”或者“不忽略参数”的域名才能加入共享缓存组。
- 每个账号最多配置500个共享缓存组。
- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`POST /v1.0/cdn/configuration/share-cache-groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_name
    optional    string    body    **参数解释：**
    共享缓存组名称
    **约束限制：**
    不涉及
    **取值范围：**
    - 1-128个字符
    - 不支持特殊字符“%”、“&”、“=”、“?”、“$”"、“"”、“<”、“>”
    
    **默认取值：**
    不涉及
  --primary_domain
    optional    string    body    **参数解释：**
    主域名
    **约束限制：**
    只能有一个主域名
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
hcloud CDN CreateShareCacheGroups/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
