# ListScheduleRecordTasks

Queries scheduled recording tasks that start and end within a specified time range.

- Service: Live (Live)
- API Version: v1
- Request: `GET /v1/{{project_id}}/schedule/record/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --end_time
    required    integer    query    End time (Unix timestamp) specified in a query. **EndTime** must be later than **StartTime**. The time you set cannot be earlier than 90 days before the current time, and the query time span cannot exceed one week. The start time and end time of the task must be within the query time range.
  --app
    optional    string    query    Application name, which is valid only when **domain** is specified.
  --domain
    optional    string    query    Ingest domain name
  --limit
    optional    integer    query    Number of records on each page, which ranges from 1 to 100 and defaults to **10**.
  --offset
    optional    integer    query    Offset in pagination scenarios, indicating the starting point of a query. The value of **offset** is 0 or greater and defaults to **0**. To query all data, you must increment the value of **limit** with each query.
  --start_time
    optional    integer    query    Start time (Unix timestamp) specified in a query. The time you set cannot be earlier than 90 days before the current time, and the query time span cannot exceed one week.
  --stream
    optional    string    query    Stream name, which is valid only when **domain** and **app** are specified.
  --task_id
    optional    string    query    Recording task ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Live ListScheduleRecordTasks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Live ListScheduleRecordTasks/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app": "value",
    "domain": "value",
    "end_time": 1,
    "limit": 1,
    "offset": 1,
    "start_time": 1,
    "stream": "value",
    "task_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Live ListScheduleRecordTasks/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of elements in the query result
  offset
    integer    Record offset
  limit
    integer    Number of records displayed on the current page
  tasks.[N].domain
    string    Ingest domain name
  tasks.[N].app
    string    Application name
  tasks.[N].stream
    string    Stream name
  tasks.[N].start_time
    integer    Recording task start time, which is a Unix timestamp. If the parameter is left blank, the recording starts immediately. The interval between **EndTime** and **StartTime** cannot exceed 24 hours.
  tasks.[N].end_time
    integer    Recording task end time, which is a Unix timestamp. The time you set must be later than both **StartTime** and the current time, and earlier than the current time plus seven days.
  tasks.[N].template_id
    string    Recording template ID. Recording can start only when the template of this ID exists.
  tasks.[N].stop_time
    integer    Time when a task is stopped. The value is **0** for an ongoing task. If a task is not stopped but the time specified by **end_time** arrives, the task will be automatically stopped.
  tasks.[N].task_id
    string    Recording task ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "offset": 0,
  "tasks": [
    {
      "app": "live",
      "domain": "publish.domain.com",
      "end_time": 1733025600,
      "start_time": 1733018400,
      "stop_time": 1733025600,
      "stream": "huawei",
      "task_id": "4af897a3-e4d7-6fe5-a2c5-7ef48f24e581",
      "template_id": "3af897a4-e4d7-6fe5-a2c5-7ef48f24e58a"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
