# ListResolverQueryLogConfigs

查询解析器访问日志列表。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/resolver/queryloggingconfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的资源个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~500。
    **默认取值：**
    500
  --marker
    optional    string    query    **参数解释：**
    分页查询的起始资源ID。
    - 查询第一页时，设置为空。
    - 查询下一页时，设置为上一页最后一条资源的ID。
    
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --vpc_id
    optional    string    query    VPC ID。
```

## 请求示例

```bash
hcloud DNS ListResolverQueryLogConfigs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resolver_query_log_configs.[N].id
    string    解析器访问日志的ID，UUID形式的一个资源标识。
  resolver_query_log_configs.[N].lts_group_id
    string    日志组ID。
  resolver_query_log_configs.[N].lts_topic_id
    string    日志流ID。
  resolver_query_log_configs.[N].vpc_ids.[N]
    array<string>    关联的VPC ID列表。
  page_info.next_marker
    string    **参数解释：**
    下一页的页面标识。
    **取值范围：**
    不涉及。
  page_info.previous_marker
    string    **参数解释：**
    上一页的页面标识。
    **取值范围：**
    不涉及。
  page_info.current_count
    integer    **参数解释：**
    页面数量。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "2f9bd47dbdab4d74a02e1484d68401ea",
    "previous_marker": null
  },
  "resolver_query_log_configs": [
    {
      "id": "2f9bd47dbdab4d74a02e1484d68401ea",
      "lts_group_id": "7c89b584-8984-405f-862e-b3bc0d791405",
      "lts_topic_id": "8c8785f6-aad7-41c1-9c88-9c500d2ac435",
      "vpc_ids": [
        "ce84922c-5da5-4d09-89ac-d5f9de878a51"
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
