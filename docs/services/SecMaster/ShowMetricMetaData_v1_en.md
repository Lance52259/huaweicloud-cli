# ShowMetricMetaData

This API is used to obtain metric metadata.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/soc/metrics/{{metric_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metric_id
    required    string    path    Metrics ID.
  --workspace_id
    required    string    path    **Definition**
    Workspace ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud SecMaster ShowMetricMetaData/v1 --cli-profile=profileName --project_id=value --metric_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  metric_id
    string    Metric ID.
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
