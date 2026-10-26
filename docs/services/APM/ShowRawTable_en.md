# ShowRawTable

This API is used to obtain the raw data table.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/view/metric/raw-table`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --end_time
    required    string    body    End time.
  --env_id
    required    integer    body    Environment ID.
  --page
    required    integer    body    Current page number.
  --page_size
    required    integer    body    Number of data records on each page.
  --start_time
    required    string    body    Start time.
  --view_config.collector_name
    required    string    body    Collector name.
  --view_config.filter
    required    string    body    Filter list model.
  --view_config.metric_set
    required    string    body    Name of the metric set corresponding to the view.
  --view_config.span
    required    boolean    body    Span.
  --view_config.span_field
    required    string    body    Span field.
  --view_config.title
    required    string    body    Title to be displayed.
  --view_config.view_type
    required    string    body    View type.
  --instance_id
    optional    integer    body    Instance ID.
  --lastRowId
    optional    string    body    ID of the data scanned last time.
  --monitor_item_id
    optional    integer    body    Monitoring item ID.
  --order_by
    optional    string    body    Sorting order.
  --search_word
    optional    string    body    Search keyword.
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
  --view_config.group_by
    optional    string    body    Grouping rule.
  --view_config.latest
    optional    boolean    body    Whether to display only the latest data.
  --view_config.order_by
    optional    string    body    Sorting rule.
  --view_config.table_direction
    optional    string    body    Direction of the table heading. Options: H (default): horizontal. V: vertical.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ShowRawTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ShowRawTable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "env_id": 1,
    "instance_id": 1,
    "lastRowId": "value",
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ShowRawTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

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
          "text": "Error Stack",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
