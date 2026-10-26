# ListPeriodTasks

Query the periodic task list.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /services/care/periodHcTasks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --pageNo
    optional    integer    query    Page number. The default value is 1.
  --pageSize
    optional    integer    query    Page size. The default value is 20.
  --sceneType
    optional    string    query    Scenario.
  --taskName
    optional    string    query    Task name.
  --taskSource
    optional    string    query    Task source.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListPeriodTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListPeriodTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "pageNo": 1,
    "pageSize": 1,
    "sceneType": "value",
    "taskName": "value",
    "taskSource": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListPeriodTasks --cli-profile=profileName --cli-jsonInput=request.json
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
  "taskList": [
    {
      "creator": "OC_Admin",
      "emailFlag": 0,
      "isSnapshot": 0,
      "itemNoPassFraction": "0/1",
      "itempassrate": "100%",
      "nodepassrate": "100%",
      "progress": "100",
      "rowid": "112",
      "status": "checked",
      "supportSceneId": "realTimed_check",
      "taskId": "113",
      "taskName": "55555555",
      "taskStatusEn": "*******",
      "taskStatusFlag": "FINISH",
      "taskStatusZh": "*******",
      "taskTypeEn": "*******",
      "taskTypeFlag": "3",
      "taskTypeZh": "*******",
      "taskingId": "112",
      "taskperiod": "1725975904742–1725975950100"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
