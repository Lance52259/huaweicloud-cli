# ShowApisDashboard

This API is used to query API dashboard data details.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/statistic/apis-dashboards`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --end_time
    required    integer    query    End time (13-digit timestamp).
  --start_time
    required    integer    query    Start time (13-digit timestamp).
  --time_unit
    required    string    query    Time unit.
  --instance_id
    optional    string    query    Cluster ID.
  --limit
    optional    integer    query    limit.
  --offset
    optional    integer    query    offset.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowApisDashboard --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowApisDashboard --skeleton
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
    "instance_id": "value",
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "time_unit": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowApisDashboard --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  dashboards.[N].log_time
    integer    Log time. The value is a 13-digit timestamp.
  dashboards.[N].call_num
    integer    Number of calls
  dashboards.[N].success_num
    integer    Number of successful calls (data is obtained)
  dashboards.[N].fail_num
    integer    Number of failed calls (fails to obtain data)
  dashboards.[N].legal_num
    integer    Number of legal calls (verification succeeds)
  dashboards.[N].illegal_num
    integer    Number of illegal calls (fails to pass authentication)
  dashboards.[N].cost_time_avg
    number    Average request duration
  dashboards.[N].success_cost_time_avg
    number    Average duration of successful requests
  dashboards.[N].fail_cost_time_avg
    number    Average duration of failed requests
  dashboards.[N].success_rate
    number    Rate of successful calls
  dashboards.[N].fail_rate
    number    Rate of failed calls
  dashboards.[N].legal_rate
    number    Rate of legal calls
  dashboards.[N].illegal_rate
    number    Rate of illegal calls
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dashboards": [
    {
      "call_num": 0,
      "cost_time_avg": 0,
      "fail_cost_time_avg": 0,
      "fail_num": 0,
      "fail_rate": 0,
      "illegal_num": 0,
      "illegal_rate": 0,
      "legal_num": 0,
      "legal_rate": 0,
      "log_time": 1629403200000,
      "success_cost_time_avg": 0,
      "success_num": 0,
      "success_rate": 0
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
