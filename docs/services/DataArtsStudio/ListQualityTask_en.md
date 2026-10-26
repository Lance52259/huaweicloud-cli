# ListQualityTask

This API is used to obtain the list of quality jobs.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/quality/quality-tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    DataArts Studio Workspace ID
  --category_id
    optional    integer    query    Catalog ID
  --creator
    optional    string    query    Creator
  --end_time
    optional    integer    query    End time of the last query period. The value is a 13-digit timestamp accurate to millisecond.
  --limit
    optional    integer    query    Pagination limit. The maximum value is **100**.
  --name
    optional    string    query    name
  --offset
    optional    integer    query    Pagination offset. The minimum value is **0**.
  --schedule_status
    optional    string    query    Scheduling status. The value can be **UNKNOWN** (unknown), **NOT_START** (not started), **SCHEDULING** (scheduling), **FINISH_SUCCESS** (completed properly), **KILL** (manually stopped), or **RUNNING_EXCEPTION** (scheduling failed).
  --start_time
    optional    integer    query    Start time of the last query period. The value is a 13-digit timestamp accurate to millisecond.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListQualityTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListQualityTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category_id": 1,
    "creator": "value",
    "end_time": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "schedule_status": "value",
    "start_time": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListQualityTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total number of quality tasks
  resources.[N].id
    integer    id
  resources.[N].name
    string    name
  resources.[N].category_id
    integer    Catalog ID
  resources.[N].schedule_status
    string    Scheduling status. The value can be **UNKNOWN** (unknown), **NOT_START** (not started), **SCHEDULING** (scheduling), **FINISH_SUCCESS** (completed properly), **KILL** (manually stopped), or **RUNNING_EXCEPTION** (scheduling failed).
  resources.[N].schedule_period
    string    Scheduling period. The value can be **MINUTE**, **HOUR**, **DAY**, or **WEEK**.
  resources.[N].schedule_interval
    string    Scheduling interval. When the scheduling period is minute, hour, or day, a numeric string is returned. When the scheduling period is week, certain days of a week such as **MONDAY,THURSDAY** are returned.
  resources.[N].create_time
    integer    Creation time. The value is a 13-digit timestamp accurate to millisecond.
  resources.[N].last_run_time
    integer    Last running time. The value is a 13-digit timestamp accurate to millisecond.
  resources.[N].creator
    string    Creator
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "resources": [
    {
      "category_id": 1012384968858652700,
      "create_time": 1661413102000,
      "creator": "ei",
      "id": 1012385458115825700,
      "last_run_time": 1661413281000,
      "name": "test",
      "schedule_interval": null,
      "schedule_period": null,
      "schedule_status": "NOT_START"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
