# ShowSumTable

获取汇总表格数据。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/view/metric/sum-table`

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
  --page
    required    integer    body    当前页码。
  --page_size
    required    integer    body    每页数据总数。
  --start_time
    required    string    body    起始时间。
  --view_config.collector_name
    required    string    body    采集器名称。
  --view_config.field_item_list.[N].function
    required    string    body    表达式。
  --view_config.metric_set
    required    string    body    视图对应的指标集的名称。
  --instance_id
    optional    integer    body    实例id。
  --monitor_item_id
    optional    integer    body    监控项id。
  --order_by
    optional    string    body    排序规则。
  --request_id
    optional    string    body    上次请求的id。
  --search_word
    optional    string    body    搜索关键字。
  --strategy
    optional    string    body    策略。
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
    optional    string    body    分组规则。
  --view_config.latest
    optional    boolean    body    是否只展示最近一笔数据。
  --view_config.order_by
    optional    string    body    排序规则。
  --view_config.span
    optional    boolean    body    跨度。
  --view_config.span_field
    optional    string    body    跨度字段。
  --view_config.table_direction
    optional    string    body    表格的方向，H：默认，表头横向，V：表头纵向。
  --view_config.title
    optional    string    body    图标所需展示的标题。
  --view_config.view_type
    optional    string    body    视图类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APM ShowSumTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ShowSumTable --skeleton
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
    "order_by": "string",
    "page": 0,
    "page_size": 0,
    "request_id": "string",
    "search_word": "string",
    "start_time": "string",
    "strategy": "string",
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
      "latest": true,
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
hcloud APM ShowSumTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result_id
    string    结果的ID信息，分页查询的时候带过来。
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
    integer    最近一笔数据的时间。
  table_direction
    string    表格的方向，H：默认，表头横向，V：表头纵向。
  real_start_time
    integer    实际开始的时间。
  real_end_time
    integer    实际结束的时间。
  notice_msg
    string    提示信息。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "latest_data_Time": 0,
  "notice_msg": "string",
  "real_end_time": 0,
  "real_start_time": 0,
  "result_id": "string",
  "row_list": [
    {
      "cell_list": [
        {
          "data_type": "string",
          "function": "string",
          "precision": 0,
          "span": true,
          "span_field": "string",
          "text": "string",
          "trace": true,
          "unit": "string",
          "visible": true
        }
      ],
      "filter": "string",
      "header": true,
      "tx_id": 0
    }
  ],
  "table_direction": "H",
  "total_count": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
