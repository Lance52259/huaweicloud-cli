# ShowApisOverview

This API is used to query and collect statistics on user-related overview development metrics.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/statistic/apis-overview`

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
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowApisOverview --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowApisOverview --skeleton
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
    "start_time": 1,
    "time_unit": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowApisOverview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publish_num
    integer    Number of published APIs
  developing_num
    integer    Number of APIs under development
  apply_num
    integer    Number of applications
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_num": 4,
  "call_num": 10,
  "developing_num": 117,
  "fail_num": 1,
  "illegal_num": 0,
  "legal_num": 10,
  "publish_num": 54,
  "success_num": 9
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
