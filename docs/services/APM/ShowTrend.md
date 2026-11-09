# ShowTrend

获取趋势图。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/metric/trend`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --x-business-id
    required    integer    header    应用id。
  --end_time
    required    string    body    结束时间。
  --env_id
    required    integer    body    环境id。
  --start_time
    required    string    body    开始时间。
  --view_config.collector_name
    required    string    body    采集器名称。
  --view_config.field_item_list.[N].function
    required    string    body    表达式。
  --view_config.metric_set
    required    string    body    视图对应的指标集名称。
  --instance_id
    optional    integer    body    实例id。
  --monitor_item_id
    optional    integer    body    监控项id。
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
  --view_config.filter
    optional    string    body    过滤列表模型。
  --view_config.group_by
    optional    string    body    分组。
  --view_config.latest
    optional    string    body    是否只展示最近一笔数据。
  --view_config.order_by
    optional    string    body    排序。
  --view_config.span
    optional    boolean    body    跨度。
  --view_config.span_field
    optional    string    body    span字段属性。
  --view_config.table_direction
    optional    string    body    表格的方向，H：默认，表头横向，V：表头纵向。
  --view_config.title
    optional    string    body    图标所需展示的标题。
  --view_config.view_type
    optional    string    body    视图类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APM ShowTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowTrend --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "string",
    "env_id": 0,
    "instance_id": 0,
    "monitor_item_id": 0,
    "start_time": "string",
    "view_config": {
      "collector_name": "string",
      "field_item_list": [
        {
          "as": "string",
          "default_value": "string",
          "function": "string",
          "precision": 0,
          "trace": true,
          "unit": "string",
          "visible": true
        }
      ],
      "filter": "string",
      "group_by": "string",
      "latest": "string",
      "metric_set": "string",
      "order_by": "string",
      "span": true,
      "span_field": "string",
      "table_direction": "H",
      "title": "string",
      "view_type": "trend"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM ShowTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  line_list.[N].point_list.[N].time
    integer    时间。
  line_list.[N].point_list.[N].value
    object    值。
  line_list.[N].title
    string    标题。
  line_list.[N].unit
    string    单位。
  line_list.[N].precision
    integer    百分比。
  line_list.[N].data_type
    string    日期类型。
  line_list.[N].visible
    boolean    是否可见。
  latest_data_Time
    integer    最后日期时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "latest_data_Time": 0,
  "line_list": [
    {
      "data_type": "string",
      "point_list": [
        {
          "time": 0,
          "value": {}
        }
      ],
      "precision": 0,
      "title": "string",
      "unit": "string",
      "visible": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
