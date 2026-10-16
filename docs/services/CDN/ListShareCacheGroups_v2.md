# ListShareCacheGroups

查询共享缓存组列表。
- 单租户调用频率：5次/s。

- 云服务：CDN（CDN）
- 接口版本：v2
- 请求方式：`GET /v1.0/cdn/configuration/share-cache-groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    分页查询每页的数量
    **约束限制：**
    不涉及
    **取值范围：**
    1-1000
    **默认取值：**
    10
  --offset
    optional    integer    query    **参数解释：**
    查询偏移量，表示跳过多少个数据开始查询
    **约束限制：**
    不涉及
    **取值范围：**
    0-65535
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud CDN ListShareCacheGroups/v2 --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "share_cache_groups": [
    {
      "create_time": 1000000000000,
      "group_name": "example",
      "id": "example***********************id",
      "primary_domain": "www.example.com",
      "share_cache_records": [
        {
          "domain_name": "www.example.com"
        },
        {
          "domain_name": "www.example.cn.com"
        }
      ]
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
