# ShowMonitorItemViewConfig

查询监控项配置信息。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/view/config/get-monitor-item-view-config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --collector_id
    required    integer    query    采集器id。
  --env_id
    required    integer    query    环境id。
```

## 请求示例

```bash
hcloud APM ShowMonitorItemViewConfig --cli-profile=profileName --x-business-id=1 --collector_id=1 --env_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  title
    string    标题。
  collector_name
    string    采集器名称。
  view_row_list.[N].view_list.[N].collector_name
    string    采集器名称。
  view_row_list.[N].view_list.[N].metric_set
    string    视图对应的指标集的名称。
  view_row_list.[N].view_list.[N].title
    string    图标所需展示的标题。
  view_row_list.[N].view_list.[N].table_direction
    string    表格的方向，H：默认，表头横向，V：表头纵向。
  view_row_list.[N].view_list.[N].group_by
    string    分组规则。
  view_row_list.[N].view_list.[N].filter
    string    过滤列表模型。
  view_row_list.[N].view_list.[N].field_item_list.[N].function
    string    表达式。
  view_row_list.[N].view_list.[N].field_item_list.[N].as
    string    作为。
  view_row_list.[N].view_list.[N].field_item_list.[N].default_value
    string    默认值。
  view_row_list.[N].view_list.[N].field_item_list.[N].trace
    boolean    是否是trace。
  view_row_list.[N].view_list.[N].field_item_list.[N].precision
    integer    百分比。
  view_row_list.[N].view_list.[N].field_item_list.[N].unit
    string    单位。
  view_row_list.[N].view_list.[N].field_item_list.[N].visible
    boolean    是否可见。
  view_row_list.[N].view_list.[N].span
    boolean    span信息。
  view_row_list.[N].view_list.[N].span_field
    string    span字段属性。
  view_row_list.[N].view_list.[N].order_by
    string    排序规则。
  view_row_list.[N].view_list.[N].latest
    boolean    是否只展示最近一笔数据。
  view_row_list.[N].view_list.[N].view_type
    string    视图类型。
  view_row_list.[N].title
    string    标题。
  style
    string    类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collector_name": "Url",
  "style": "tab",
  "title": "Url",
  "view_row_list": [
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "调用次数",
              "default_value": null,
              "function": "SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "平均响应时间(ms)",
              "default_value": null,
              "function": "SUM(totalTime)/SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "错误数",
              "default_value": null,
              "function": "SUM(errorCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "最大并发",
              "default_value": null,
              "function": "MAX(concurrentMax)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "最慢调用(ms)",
              "default_value": null,
              "function": "MAX(maxTime)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "0ms-10ms",
              "default_value": null,
              "function": "SUM(range1)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "10ms-100ms",
              "default_value": null,
              "function": "SUM(range2)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "100ms-500ms",
              "default_value": null,
              "function": "SUM(range3)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "500ms-1s",
              "default_value": null,
              "function": "SUM(range4)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "1s-10s",
              "default_value": null,
              "function": "SUM(range5)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            },
            {
              "as": "10s-n",
              "default_value": null,
              "function": "SUM(range6)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": false
            }
          ],
          "filter": "",
          "group_by": "url,method",
          "latest": null,
          "metric_set": "url",
          "order_by": null,
          "span": true,
          "span_field": "source",
          "table_direction": null,
          "title": "接口维度汇总",
          "view_type": "sumtable"
        }
      ]
    },
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "个数",
              "default_value": null,
              "function": "SUM(count)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "最近url",
              "default_value": null,
              "function": "LAST(url)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            }
          ],
          "filter": "",
          "group_by": "code",
          "latest": null,
          "metric_set": "statuscode",
          "order_by": null,
          "span": true,
          "span_field": "code",
          "table_direction": null,
          "title": "状态码维度汇总",
          "view_type": "sumtable"
        }
      ]
    },
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "调用次数",
              "default_value": null,
              "function": "SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "平均响应时间(ms)",
              "default_value": null,
              "function": "SUM(totalTime)/SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "错误数",
              "default_value": null,
              "function": "SUM(errorCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            }
          ],
          "filter": "",
          "group_by": "clusterId",
          "latest": null,
          "metric_set": "user",
          "order_by": null,
          "span": null,
          "span_field": null,
          "table_direction": null,
          "title": "集群维度汇总",
          "view_type": "sumtable"
        }
      ]
    },
    {
      "title": "",
      "view_list": [
        {
          "collector_name": "Url",
          "field_item_list": [
            {
              "as": "总请求数",
              "default_value": null,
              "function": "SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "平均响应时间(ms)",
              "default_value": null,
              "function": "SUM(totalTime)/SUM(invokeCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            },
            {
              "as": "错误次数",
              "default_value": null,
              "function": "SUM(errorCount)",
              "precision": null,
              "trace": null,
              "unit": null,
              "visible": true
            }
          ],
          "filter": "",
          "group_by": "",
          "latest": null,
          "metric_set": "total",
          "order_by": null,
          "span": null,
          "span_field": null,
          "table_direction": null,
          "title": "总览",
          "view_type": "trend"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
