# ListSubMetrics

This API is used to obtain the metrics related to event subscription monitoring.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/metrics/sub`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --start_time
    required    integer    query    Start time for obtaining the metric data.
  --subscription_id
    required    string    query    ID of the event subscription.
  --end_time
    optional    integer    query    End time for obtaining the metric data.
  --filter
    optional    string    query    Statistics mode of the metric data.
  --period
    optional    integer    query    Statistical period of the metric data, in minutes.
  --provider_type
    optional    string    query    Type of the event target or event channel.
  --target_id
    optional    string    query    ID of the event target.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListSubMetrics --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListSubMetrics --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "filter": "value",
    "period": 1,
    "provider_type": "value",
    "start_time": 1,
    "subscription_id": "value",
    "target_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListSubMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  result.[N].fail_num
    integer    Number of failures.
  result.[N].retry_success_num
    integer    Number of successful retries.
  result.[N].retry_fail_num
    integer    Number of failed retries.
  result.[N].retry_times
    integer    Number of retries.
  result.[N].timestamp
    integer    Timestamp.
  result.[N].num
    integer    Number of calls.
  result.[N].success_num
    integer    Number of successful calls.
  result.[N].process_time
    integer    Processing time.
  result.[N].invoke_time
    integer    Time when the API is called.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "fail_num": 0,
      "invoke_time": 0,
      "num": 0,
      "process_time": 0,
      "retry_fail_num": 0,
      "retry_success_num": 0,
      "retry_times": 0,
      "success_num": 0,
      "timestamp": 0
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
