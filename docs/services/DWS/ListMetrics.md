# ListMetrics

查询集群使用的指标列表。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/dms/metrics`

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
    大于0，最大1000。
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
  --order_by
    optional    string    query    **参数解释**：
    排序字段，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    create_time：按创建时间排序。
    **默认取值**：
    不涉及。
  --sort_by
    optional    string    query    **参数解释**：
    正序还是倒序，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    asc：正序。
    desc：倒序。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort_by": "value"
  }
}
```

```bash
hcloud DWS ListMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    **参数解释**：
    响应码。
    **取值范围**：
    不涉及。
  msg
    string    **参数解释**：
    响应信息。
    **取值范围**：
    不涉及。
  data.[N].scope
    string    **参数解释**：
    指标名称。
    **取值范围**：
    不涉及。
  data.[N].fields.[N].column_name
    string    **参数解释**：
    指标表对应字段名称。
    **取值范围**：
    不涉及。
  data.[N].fields.[N].column_type
    string    **参数解释**：
    指标表对应字段类型。
    **取值范围**：
    - bigint：大范围的整数，别名为INT8。
    - int：常用的整数，别名为INT4。
    - varchar：变长字符串。
    - text：变长字符串。
    - numeric：任意精度型。
    - double precision：双精度浮点数，不精准。
  data.[N].metric_name
    string    **参数解释**：
    作用域。
    **取值范围**：
    不涉及。
  data.[N].collect_rate
    integer    **参数解释**：
    采集速率。
    **取值范围**：
    不涉及。
  data.[N].collect_range.[N]
    array<string>    **参数解释**：
    采集时间范围。
    **取值范围**：
    不涉及。
  data.[N].create_time
    string    **参数解释**：
    创建时间。
    **取值范围**：
    毫秒时间戳格式的字符串。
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
  "code": 0,
  "count": 1,
  "data": [
    {
      "collect_range": [],
      "collect_rate": 7200,
      "create_time": "1720250000000",
      "fields": [
        {
          "column_name": "db_name",
          "column_type": "text"
        },
        {
          "column_name": "schema_name",
          "column_type": "text"
        },
        {
          "column_name": "table_name",
          "column_type": "text"
        },
        {
          "column_name": "table_owner",
          "column_type": "text"
        },
        {
          "column_name": "table_size",
          "column_type": "bigint"
        },
        {
          "column_name": "dirty_page_rate",
          "column_type": "double precision"
        }
      ],
      "metric_name": "TableDirtyPageRate",
      "scope": "CN,ANY"
    }
  ],
  "msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
