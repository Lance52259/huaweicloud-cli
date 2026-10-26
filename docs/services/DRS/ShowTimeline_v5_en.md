# ShowTimeline

This API is used to display the timeline information about operations such as the creation time, start time, retry, and reset of the current task by specifying different task IDs.

- Service: DRS (DRS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/jobs/{{job_id}}/timelines`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    required    string    header    Request language type.
  --job_id
    required    string    path    Task ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The default value is 10. The value ranges from 1 to 1000.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0. Default value: **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DRS ShowTimeline/v5 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DRS ShowTimeline/v5 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DRS ShowTimeline/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number.
  timelines.[N].name
    string    Timeline name.
  timelines.[N].status
    string    Status.
    Values: **success** and **failed**
  timelines.[N].operation_time
    string    Operation time.
  timelines.[N].user_name
    string    Username.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "timelines": [
    {
      "name": "CONFIG_SPEED",
      "operation_time": "2024-12-19T03:44:36Z",
      "status": "success",
      "user_name": "user_name1"
    },
    {
      "name": "CREATE_JOB",
      "operation_time": "2024-12-19T03:39:18Z",
      "status": "success",
      "user_name": "user_name1"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
