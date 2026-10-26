# ShowTrend

This API is used to obtain the trend graph.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/metric/trend`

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
  --start_time
    optional    string    body    Start time.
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
    optional    string    body    Group.
  --view_config.latest
    optional    string    body    Whether to display only the latest data.
  --view_config.metric_set
    optional    string    body    Name of the metric set corresponding to the view.
  --view_config.order_by
    optional    string    body    Sorting order.
  --view_config.span
    optional    boolean    body    Span.
  --view_config.span_field
    optional    string    body    Attribute of the span field.
  --view_config.table_direction
    optional    string    body    Direction of the table heading. Options: H (default): horizontal. V: vertical.
  --view_config.title
    optional    string    body    Title to be displayed.
  --view_config.view_type
    optional    string    body    View type.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowTrend --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowTrend --skeleton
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
      "latest": "value",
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
hcloud APM ShowTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  latest_data_Time
    integer    Last date and time.
  line_list
    array    Trend graph data list.
  line_list.data_type
    string    Date.
  line_list.point_list
    array    Data point set.
  line_list.point_list.time
    integer    Time.
  line_list.point_list.value
    object    Value.
  line_list.precision
    integer    Percentage.
  line_list.title
    string    Title.
  line_list.unit
    string    Unit.
  line_list.visible
    boolean    Visible or not.
```

## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
