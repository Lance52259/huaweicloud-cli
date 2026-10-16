# ShowRawTable

获取原始数据表格。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/metric/raw-table`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --end_time
    required    string    body    结束时间。
  --env_id
    required    integer    body    环境id。
  --page
    required    integer    body    当前页码。
  --page_size
    required    integer    body    每页数据总数。
  --start_time
    required    string    body    开始时间。
  --view_config.collector_name
    required    string    body    采集器名称。
  --view_config.field_item_list.[N].function
    required    string    body    表达式。
  --view_config.filter
    required    string    body    过滤列表模型。
  --view_config.group_by
    required    string    body    分组规则。
  --view_config.metric_set
    required    string    body    视图对应的指标集的名称。
  --view_config.span
    required    boolean    body    跨度。
  --view_config.span_field
    required    string    body    跨度字段。
  --view_config.table_direction
    required    string    body    表格的方向，H：默认，表头横向，V：表头纵向。
  --view_config.title
    required    string    body    图标所需展示的标题。
  --instance_id
    optional    integer    body    实例id。
  --last_row_id
    optional    string    body    上一次扫描的数据ID。
  --monitor_item_id
    optional    integer    body    监控项id。
  --order_by
    optional    string    body    排序。
  --search_word
    optional    string    body    搜索关键字。
  --view_config.field_item_list.[N].as
    optional    string    body    作为。
  --view_config.field_item_list.[N].default_value
    optional    string    body    默认值。
  --view_config.field_item_list.[N].precision
    optional    integer    body    百分比。
  --view_config.field_item_list.[N].trace
    optional    boolean    body    是否是trace。
  --view_config.field_item_list.[N].unit
    optional    string    body    单位。
  --view_config.field_item_list.[N].visible
    optional    boolean    body    是否可见。
  --view_config.latest
    optional    boolean    body    是否只展示最近一笔数据。
  --view_config.order_by
    optional    string    body    排序规则。
  --view_config.view_type
    optional    string    body    视图类型。
```

## 请求示例

1. 执行 `hcloud APM ShowRawTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowRawTable --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "env_id": 1,
    "instance_id": 1,
    "last_row_id": "value",
    "monitor_item_id": 1,
    "order_by": "value",
    "page": 1,
    "page_size": 1,
    "search_word": "value",
    "start_time": "value",
    "view_config": {
      "collector_name": "value",
      "field_item_list": [
        {
          "as": "value",
          "default_value": "value",
          "function": "value",
          "precision": 1,
          "trace": true,
          "unit": "value",
          "visible": true
        }
      ],
      "filter": "value",
      "group_by": "value",
      "latest": true,
      "metric_set": "value",
      "order_by": "value",
      "span": true,
      "span_field": "value",
      "table_direction": "value",
      "title": "value",
      "view_type": "value"
    }
  }
}
```

```bash
hcloud APM ShowRawTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  row_list.[N].cell_list.[N].data_type
    string    数据类型。
  row_list.[N].cell_list.[N].function
    string    函数。
  row_list.[N].cell_list.[N].trace
    boolean    是否调用链。
  row_list.[N].cell_list.[N].span
    boolean    是否是span信息，如果是就跳到调用链搜索页面。
  row_list.[N].cell_list.[N].span_field
    string    span字段。
  row_list.[N].cell_list.[N].precision
    integer    小数点位数。
  row_list.[N].cell_list.[N].text
    string    文本信息。
  row_list.[N].cell_list.[N].unit
    string    单位。
  row_list.[N].cell_list.[N].visible
    boolean    是否可见。
  row_list.[N].filter
    string    将group by的字段拼接成过滤字符串，用于后续点网格点击使用。
  row_list.[N].header
    boolean    是否是header信息。
  row_list.[N].tx_id
    integer    Url跟踪id。
  latest_data_Time
    string    最近一笔数据的时间。
  table_direction
    string    表格的方向，H：默认，表头横向，V：表头纵向。
  result_id
    string    上次请求id。
  real_start_time
    integer    实际开始的时间，主要用于下一次调用，特别是分页调用的时候传的参数。
  real_end_time
    integer    实际结束的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "latest_data_Time": "2022-11-03 08:41:00",
  "real_end_time": 1667436600000,
  "real_start_time": 1667435400000,
  "result_id": null,
  "row_list": [
    {
      "cell_list": [
        {
          "data_type": "STRING",
          "function": null,
          "precision": null,
          "span": null,
          "span_field": null,
          "text": "time",
          "trace": null,
          "unit": null,
          "visible": true
        },
        {
          "data_type": "CLOB",
          "function": null,
          "precision": null,
          "span": null,
          "span_field": null,
          "text": "异常堆栈",
          "trace": null,
          "unit": null,
          "visible": true
        }
      ],
      "filter": null,
      "header": true,
      "tx_id": null
    },
    {
      "cell_list": [
        {
          "data_type": null,
          "function": null,
          "precision": null,
          "span": null,
          "span_field": null,
          "text": "2022-11-03 08:41:00",
          "trace": null,
          "unit": null,
          "visible": true
        },
        {
          "data_type": null,
          "function": null,
          "precision": null,
          "span": null,
          "span_field": null,
          "text": "6-973f4c1c78928bcf67d67dfaccc9d3a09f3cef97b2de70bd11f103a1af449b94",
          "trace": null,
          "unit": null,
          "visible": true
        }
      ],
      "filter": null,
      "header": null,
      "tx_id": null
    }
  ],
  "table_direction": "H"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
