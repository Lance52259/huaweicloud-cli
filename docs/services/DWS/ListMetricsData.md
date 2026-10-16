# ListMetricsData

获取指定指标相关采集数据。

- 云服务：DWS（DWS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/clusters/{{cluster_id}}/dms/metrics/{{metric_name}}`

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
  --metric_name
    required    string    path    **参数解释**：
    指标名称。名称可选值请参见[获取自定义指标列表](dws_02_00069.xml)。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --from
    required    integer    query    **参数解释**：
    采集开始时间，13位时间戳。
    **约束限制**：
    不涉及。
    **取值范围**：
    13位时间戳。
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
  --to
    required    integer    query    **参数解释**：
    采集结束时间，13位时间戳。
    **约束限制**：
    开始时间到结束时间最多不超过一天。
    **取值范围**：
    13位时间戳。
    **默认取值**：
    不涉及。
  --order_by
    optional    string    query    **参数解释**：
    排序字段，固定取值。
    **约束限制**：
    不涉及。
    **取值范围**：
    ctime：采集时间。
    **默认取值**：
    不涉及。
  --sort_by
    optional    string    query    **参数解释**：
    描述信息请求。
    **约束限制**：
    正序还是倒序，固定取值。
    **取值范围**：
    asc：正序。
    desc：倒序。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud DWS ListMetricsData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWS ListMetricsData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "metric_name": "value",
    "project_id": "value"
  },
  "query": {
    "from": 1,
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "to": 1
  }
}
```

```bash
hcloud DWS ListMetricsData --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].{*}
    object    指标具体字段名称。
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
  "count": 3,
  "data": [
    {
      "ctime": 1701929836000,
      "db_name": "postgres",
      "dirty_page_rate": 0.8,
      "schema_name": "pmk",
      "table_name": "pmk_meta_data",
      "table_owner": "Ruby",
      "table_size": 40960,
      "virtual_cluster_id": 53
    }
  ],
  "msg": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
