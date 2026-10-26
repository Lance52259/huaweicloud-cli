# ShowSumTable

This API is used to obtain summary table data.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/metric/sum-table`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --end_time
    optional    string    body    End time.
  --env_id
    optional    integer    body    Environment ID.
  --instance_id
    optional    integer    body    Instance ID.
  --monitor_item_id
    optional    integer    body    Monitoring item ID.
  --order_by
    optional    string    body    Sorting rule.
  --page
    optional    integer    body    Current page number.
  --page_size
    optional    integer    body    Number of data records on each page.
  --request_id
    optional    string    body    ID of the last request.
  --search_word
    optional    string    body    Search keyword.
  --start_time
    optional    string    body    Start time.
  --strategy
    optional    string    body    Policy.
  --view_config.collector_name
    optional    string    body    Collector name.
  --view_config.field_item_list.[N].as
    optional    string    body    As.
  --view_config.field_item_list.[N].default_value
    optional    string    body    Default value.
  --view_config.field_item_list.[N].function
    optional    string    body    Expression.
  --view_config.field_item_list.[N].precision
    optional    integer    body    Percentage.
  --view_config.field_item_list.[N].trace
    optional    boolean    body    Trace or not.
  --view_config.field_item_list.[N].unit
    optional    string    body    Unit.
  --view_config.field_item_list.[N].visible
    optional    boolean    body    Visible or not.
  --view_config.filter
    optional    string    body    Filter list model.
  --view_config.group_by
    optional    string    body    Grouping rule.
  --view_config.latest
    optional    boolean    body    Whether to display only the latest data.
  --view_config.metric_set
    optional    string    body    Name of the metric set corresponding to the view.
  --view_config.order_by
    optional    string    body    Sorting rule.
  --view_config.span
    optional    boolean    body    Span.
  --view_config.span_field
    optional    string    body    Span field.
  --view_config.table_direction
    optional    string    body    Direction of the table heading. Options: H (default): horizontal. V: vertical.
  --view_config.title
    optional    string    body    Title to be displayed.
  --view_config.view_type
    optional    string    body    View type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowSumTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowSumTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "env_id": 1,
    "instance_id": 1,
    "monitor_item_id": 1,
    "order_by": "value",
    "page": 1,
    "page_size": 1,
    "request_id": "value",
    "search_word": "value",
    "start_time": "value",
    "strategy": "value",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowSumTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  latest_data_Time
    integer    Time when the latest data record was generated.
  notice_msg
    string    Prompt message.
  real_end_time
    integer    Actual end time.
  real_start_time
    integer    Actual start time.
  result_id
    string    Result ID, which is contained in the pagination query result.
  row_list
    array    Data row list.
  row_list.cell_list
    array    Data unit set.
  row_list.cell_list.data_type
    string    Data type.
  row_list.cell_list.function
    string    Function.
  row_list.cell_list.precision
    integer    Number of decimal places.
  row_list.cell_list.span
    boolean    Whether the information is related to spans. If yes, you will be redirected to the trace search page.
  row_list.cell_list.span_field
    string    Span field.
  row_list.cell_list.text
    string    Text information.
  row_list.cell_list.trace
    boolean    Trace or not.
  row_list.cell_list.unit
    string    Unit.
  row_list.cell_list.visible
    boolean    Visible or not.
  row_list.filter
    string    "Group by" fields concatenated for subsequent query.
  row_list.header
    boolean    Whether the information is about the header.
  row_list.tx_id
    integer    URL trace ID.
  table_direction
    string    Direction of the table heading. Options: H (default): horizontal. V: vertical.
  total_count
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
