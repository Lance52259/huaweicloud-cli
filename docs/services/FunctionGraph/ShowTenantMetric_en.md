# ShowTenantMetric

This API is used to query metrics of all function flows.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/workflow-statistic`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    optional    string    query    Timestamp of the end time, precise to milliseconds.
  --metric_type
    optional    string    query    Indicator type, when it is empty or not within the value range, all indicators will be queried.totalCount.Value range:Number of calls; errorCount Number of errors; AverageDuration running time; Running number; RejectCount rejects the number.
  --period
    optional    string    query    Time period, in minutes.
  --start_time
    optional    string    query    Timestamp of the start time, precise to milliseconds.
```

## Examples

1. Run `hcloud FunctionGraph ShowTenantMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ShowTenantMetric --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "metric_type": "value",
    "period": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud FunctionGraph ShowTenantMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  count.[N].timestamp
    integer    Timestamp.
  count.[N].value
    number    Value.
  duration.[N].timestamp
    integer    Timestamp.
  duration.[N].value
    number    Value.
  fail_count.[N].timestamp
    integer    Timestamp.
  fail_count.[N].value
    number    Value.
  running_count.[N].timestamp
    integer    Timestamp.
  running_count.[N].value
    number    Value.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
