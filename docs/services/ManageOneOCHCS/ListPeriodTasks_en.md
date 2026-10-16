# ListPeriodTasks

Query the periodic task list.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /services/care/periodHcTasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneOCHCS ListPeriodTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListPeriodTasks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneOCHCS ListPeriodTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
