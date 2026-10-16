# ListTablesStatistic

该接口用于查询表倾斜或脏页率信息。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/dms/tables/statistic`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    **参数解释**：
    集群ID。获取方法请参见[获取集群ID](dws_02_00068.xml)。
    **约束限制**：
    必须是有效的dws集群ID。
    **取值范围**：
    36位UUID。
    **默认取值**：
    不涉及。
  --limit
    required    integer    query    **参数解释**：
    分页单页大小。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不限制。
  --offset
    required    integer    query    **参数解释**：
    分页偏移量，从0开始，页数减1。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于等于0。
    **默认取值**：
    0
  --rate_type
    required    string    query    **参数解释**：
    查询类型，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    skew：表倾斜率。
    dirtyPage：表脏页率。
    **默认取值**：
    不涉及。
  --filter
    optional    string    query    **参数解释**：
    查询条件，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    值为空字符串或null时表示不过滤。
    db_name：数据库名称。
    schema_name：schema名称。
    table_name：表名。
    table_owner：所属用户。
    **默认取值**：
    不涉及。
  --order_by
    optional    string    query    **参数解释**：
    排序字段，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    值为null或空字符串时表示按默认排序处理。
    table_size：表大小。
    rate：表倾斜率或脏页率。
    **默认取值**：
    不涉及。
  --sort_by
    optional    string    query    **参数解释**：
    正序还是倒序排序，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    ASC：正序。
    DESC：倒序。
    **默认取值**：
    不涉及。
  --value
    optional    string    query    **参数解释**：
    过滤条件的值。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListTablesStatistic --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListTablesStatistic --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "rate_type": "value",
    "sort_by": "value",
    "value": "value"
  }
}
```

```bash
hcloud DWS ListTablesStatistic --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  collect_time
    integer    **参数解释**：
    数据采集时间毫秒级时间戳。
    **取值范围**：
    不涉及。
  data.[N].db_name
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  data.[N].schema_name
    string    **参数解释**：
    模式名称。
    **取值范围**：
    不涉及。
  data.[N].table_name
    string    **参数解释**：
    表名。
    **取值范围**：
    不涉及。
  data.[N].table_owner
    string    **参数解释**：
    所属用户。
    **取值范围**：
    不涉及。
  data.[N].table_size
    string    **参数解释**：
    表大小。
    **取值范围**：
    不涉及。
  data.[N].skew_rate
    number    **参数解释**：
    表倾斜率。
    **取值范围**：
    不涉及。
  data.[N].dirty_page_rate
    number    **参数解释**：
    脏页率。
    **取值范围**：
    不涉及。
  count
    integer    **参数解释**：
    总列表大小。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collect_time": 0,
  "count": 1,
  "data": [
    {
      "db_name": "postgres",
      "dirty_page_rate": 0.77,
      "schema_name": "pmk",
      "skew_rate": null,
      "table_name": "pmk_snapshot_coordinator_stat",
      "table_owner": "Ruby",
      "table_size": "224 KB"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
