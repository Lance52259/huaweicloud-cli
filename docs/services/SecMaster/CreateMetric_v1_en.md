# CreateMetric

This API is used to create a metric.
The format for reporting indicators is as follows:
`csb_sa_metric_track_soc_flow_yyyy.MM.dd_ttl180
{
  "name": "soc_flow", //Metric name.
  "data_type": "STATISTICS", //Metric type.
  "report_period": 86400, //Reporting period, in seconds.
  "report_time": 1662368225038,
  "data": { //Reported based on the definition of each subsystem.
      "msg_id": "7ffe0474-5254-4783-bb1d-c014a8c791fe-soc",
      "project_id": "9391876dbccb44319e09ecc617481c93",
        "domain_id": "dfaf9864b95c448797b5dc0f00709a55",          
        "resource_id": "xxxx",
        "resource_type": "xxxx",
        "workspace_id": "988ca0eb-b81e-4c24-9a85-d83ece4525ee",
        "flow": 123456789, //Long, aggregated based on project_id.
         "flow_type": 0/1, //0: number of message events, 1: data traffic.
         "flow_unit": "byte"//Default value: an empty string, indicating the number of messages or incidents. ----> The number of messages or incidents corresponding to SOC. This field is an empty string. ""
  }
}`

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/metrics`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --cache_ttl
    required    integer    body    Cache lifecycle, in seconds.
  --data_type
    required    string    body    Data type. Currently, only statistics metrics can be created.
  --metric_type
    required    string    body    Indicator type. Currently, only log indicators can be created.
  --name
    required    string    body    Metric name.
  --compound_expression
    optional    string    body    If **metric_type** is set to **DERIVED**, enter the expression of a compound metric.
  --derived_metrics.[N].date_end
    optional    string    body    Date math expression of the relative end time for the metric query range.
  --derived_metrics.[N].date_format
    optional    string    body    Time format. The options are **epoch_millis**, **epoch_second**, and **yyyy-MM-dd'T'HH:mm:ss.SSSZ**.
  --derived_metrics.[N].date_start
    optional    string    body    Date math expression of the relative start time for the metric query range.
  --derived_metrics.[N].max_query_range
    optional    integer    body    Maximum query range supported by the metric, in days.
  --derived_metrics.[N].metric_dimension
    optional    integer    body    Result dimension of the derived metric. **0**: single number; **2**: chart or table; and **3+**: multi-label chart.
  --derived_metrics.[N].query_function
    optional    string    body    -
  --derived_metrics.[N].query_type
    optional    string    body    Method for obtaining metric results. The options are **cbsl**, **api**, **dsl**, and **sql**.
  --effective_column
    optional    string    body    Effective column. If this parameter is specified, the specified column is used as the metric data result.
  --id
    optional    string    body    Metric ID.
  --is_built_in
    optional    boolean    body    Whether the metric is a system metric.
  --max_query_range
    optional    integer    body    Maximum search range supported by the metric, in days. For compound metrics, the value is the minimum value in the **derived_metrics** list.
  --metric_dimension
    optional    integer    body    Metric result dimension. **0**: single number; **2**: chart or table; and **3+**: multi-label chart. If **metric_type** is set to **DERIVED**, this parameter is mandatory. If **metric_type** is set to **COMPOUND**, this parameter must be fixed at 0. In other cases, this parameter is optional.
  --metric_expand_dim.functions.[N]
    optional    array<string>    body    Dimension expansion method. Enter the built-in method on the metric data plane. The value of **index** starts from 1.
  --metric_expand_dim.labels.[N]
    optional    array<string>    body    Dimension expansion label.
  --metric_format.[N].data
    optional    string    body    Data format.
  --metric_format.[N].data_param.{*}
    optional    string    body    Data parameters.
  --metric_format.[N].display
    optional    string    body    Display format.
  --metric_format.[N].display_param.{*}
    optional    string    body    Display parameters.
  --report_period
    optional    integer    body    Reporting period, which is mandatory for tracking metrics. The unit is second.
  --version
    optional    string    body    SecMaster edition.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateMetric/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateMetric/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cache_ttl": 10,
    "compound_expression": "($1+$3)/$2",
    "data_type": "STATISTICS",
    "derived_metrics": [
      {
        "date_end": "now-5d",
        "date_format": "yyyy-MM-dd'T'HH:mm:ss.SSSZ",
        "date_start": "now-7d",
        "max_query_range": 5,
        "metric_dimension": 0,
        "query_function": "{\"dataspace_id\":\"3939573a-12a0-436f-b0e5-ab2872a1fde9\",\"pipe_id\":\"9db9d8a6-d9e6-4b32-990e-40f0afe4655d\",\"query\":\"* | select ack_pps, device_type as type\",\"sort\":\"desc\",\"from\":1663203171317,\"to\":1663204071317}",
        "query_type": "cbsl"
      }
    ],
    "effective_column": "0:2",
    "id": "aaba0b018234425a80001db96b82568a",
    "is_built_in": true,
    "max_query_range": 5,
    "metric_dimension": 0,
    "metric_expand_dim": {
      "functions": [
        {}
      ],
      "labels": [
        {}
      ]
    },
    "metric_format": [
      {
        "data": "string",
        "data_param": {
          "{*}": "value"
        },
        "display": "string",
        "display_param": {
          "{*}": "value"
        }
      }
    ],
    "metric_type": "LOGGING",
    "name": "TOP5",
    "report_period": 0,
    "version": "23.9.0"
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateMetric/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Metric name.
  id
    string    Metric ID.
  metric_type
    string    Indicator type. Currently, only log indicators can be created.
  data_type
    string    Data type. Currently, only statistics metrics can be created.
  metric_dimension
    integer    Metric result dimension. **0**: single number; **2**: chart or table; and **3+**: multi-label chart. If **metric_type** is set to **DERIVED**, this parameter is mandatory. If **metric_type** is set to **COMPOUND**, this parameter must be fixed at 0. In other cases, this parameter is optional.
  cache_ttl
    integer    Cache lifecycle, in seconds.
  report_period
    integer    Reporting period, which is mandatory for tracking metrics. The unit is second.
  is_built_in
    boolean    Whether the metric is a system metric.
  effective_column
    string    Effective column. If this parameter is specified, the specified column is used as the metric data result.
  max_query_range
    integer    Maximum search range supported by the metric, in days. For compound metrics, the value is the minimum value in the **derived_metrics** list.
  derived_metrics.[N].metric_dimension
    integer    Result dimension of the derived metric. **0**: single number; **2**: chart or table; and **3+**: multi-label chart.
  derived_metrics.[N].max_query_range
    integer    Maximum query range supported by the metric, in days.
  derived_metrics.[N].date_start
    string    Date math expression of the relative start time for the metric query range.
  derived_metrics.[N].date_end
    string    Date math expression of the relative end time for the metric query range.
  derived_metrics.[N].date_format
    string    Time format. The options are **epoch_millis**, **epoch_second**, and **yyyy-MM-dd'T'HH:mm:ss.SSSZ**.
  derived_metrics.[N].query_type
    string    Method for obtaining metric results. The options are **cbsl**, **api**, **dsl**, and **sql**.
  derived_metrics.[N].query_function
    string    -
  compound_expression
    string    If **metric_type** is set to **DERIVED**, enter the expression of a compound metric.
  metric_format.[N].data
    string    Data format.
  metric_format.[N].display
    string    Display format.
  metric_format.[N].display_param.{*}
    string    Display parameters.
  metric_format.[N].data_param.{*}
    string    Data parameters.
  metric_expand_dim.labels.[N]
    array<string>    Dimension expansion label.
  metric_expand_dim.functions.[N]
    array<string>    Dimension expansion method. Enter the built-in method on the metric data plane. The value of **index** starts from 1.
  version
    string    SecMaster edition.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cache_ttl": 10,
  "data_type": "STATISTICS",
  "derived_metrics": [],
  "id": "b1f1e000-59d0-4030-bfb7-c4bff9c5ddb4",
  "is_built_in": false,
  "max_query_range": 5,
  "metric_dimension": 0,
  "metric_format": [],
  "metric_type": "LOGGING",
  "name": "name",
  "report_period": 0
}
```
### Error response example (HTTP 400)

```json
{
  "code": "SecMaster.20040001",
  "message": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
