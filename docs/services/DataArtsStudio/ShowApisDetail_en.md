# ShowApisDetail

This API is used to query API statistics details.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/statistic/apis-detail/{{api_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --api_id
    required    string    path    API ID.
  --end_time
    required    integer    query    End time (13-digit timestamp).
  --start_time
    required    integer    query    Start time (13-digit timestamp).
  --time_unit
    required    string    query    Time unit.
  --instance_id
    optional    string    query    Cluster ID.
```

## Examples

1. Run `hcloud DataArtsStudio ShowApisDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowApisDetail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "api_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": 1,
    "instance_id": "value",
    "start_time": 1,
    "time_unit": "value"
  }
}
```

```bash
hcloud DataArtsStudio ShowApisDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Statistics object ID
  name
    string    Statistics object name
  call_num
    integer    Number of calls
  success_num
    integer    Number of successful calls (data is obtained)
  fail_num
    integer    Number of failed calls (fails to obtain data)
  legal_num
    integer    Number of legal calls (verification succeeds)
  illegal_num
    integer    Number of illegal calls (fails to pass authentication)
  cost_time_avg
    number    Average request duration
  success_cost_time_avg
    number    Average duration of successful requests
  fail_cost_time_avg
    number    Average duration of failed requests
  success_rate
    number    Rate of successful calls
  fail_rate
    number    Rate of failed calls
  legal_rate
    number    Rate of legal calls
  illegal_rate
    number    Rate of illegal calls
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "call_num": 0,
  "cost_time_avg": 0,
  "fail_cost_time_avg": 0,
  "fail_num": 0,
  "fail_rate": 0,
  "id": "3423634676234236674",
  "illegal_num": 0,
  "illegal_rate": 0,
  "legal_num": 0,
  "legal_rate": 0,
  "name": "Statistical Object Name",
  "success_cost_time_avg": 0,
  "success_num": 0,
  "success_rate": 0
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
