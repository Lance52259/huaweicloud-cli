# ListPeriodSubTasks

Query the subtask list of a periodic task.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /services/care/periodHcSubTasks/{{periodTaskId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --periodTaskId
    required    string    path    Periodic task ID.
  --endTime
    optional    integer    query    Task end timestamp.
  --pageNo
    optional    integer    query    Page number. The default value is 1.
  --pageSize
    optional    integer    query    Page size. The default value is 1000.
  --startTime
    optional    integer    query    Task start timestamp.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListPeriodSubTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListPeriodSubTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "periodTaskId": "value"
  },
  "query": {
    "endTime": 1,
    "pageNo": 1,
    "pageSize": 1,
    "startTime": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListPeriodSubTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": 0,
  "resultDesc": [
    "success",
    "success"
  ],
  "tasklist": [
    {
      "creator": "bss_admin",
      "endTime": "16945095716501",
      "rowid": "67",
      "startTime": "1694509571348",
      "supportSceneId": "realTimed_check",
      "taskId": "67",
      "taskName": "periodic task 1234_20240909153002",
      "taskStatusFlag": "FINISH",
      "taskType": "*******",
      "taskTypeFlag": "3",
      "taskingId": "54",
      "taskperiod": "2024-09-09 15:30–2024-09-09 15:32"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
