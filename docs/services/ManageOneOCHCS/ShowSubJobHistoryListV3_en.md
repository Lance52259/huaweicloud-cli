# ShowSubJobHistoryListV3

Viewing all sub historical job in a historical job.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/job-histories`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --jobHistoryId
    required    string    path    Indicates the historical job ID.Digits,The maximum length is 19.
  --limit
    optional    integer    query    single page data volume, max number is 1000, the default value is 10.
  --offset
    optional    integer    query    offset, default offset is 0.
  --sortBy
    optional    string    query    Indicates the field for sorting, default sort column is 'start_time'. The options are as follows(name is job history name):
    *  start_time 
    *  end_time
    *  cost_time 
    *  name
  --sortOrder
    optional    string    query    Indicates the sort order, default order is descending. The value can be:
    * desc(descending)
    * asc (ascending)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowSubJobHistoryListV3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryListV3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "jobHistoryId": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sortBy": "value",
    "sortOrder": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryListV3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobHistories": [
    {
      "costTime": 5616,
      "endTime": "1584171929285",
      "executeEnvironment": "agent",
      "executeMode": "manual",
      "executingCount": 0,
      "executor": "admin",
      "failCode": null,
      "failDetail": null,
      "failedCount": 1,
      "graphContent": null,
      "id": "4011",
      "inputParams": [
        {
          "datatype": null,
          "fileName": null,
          "hide": false,
          "mandatory": false,
          "paramDesc": null,
          "paramId": "6056",
          "paramName": "user",
          "paramSeq": 0,
          "paramType": "text",
          "paramValue": "dbuser",
          "paramValueExt": [],
          "validateRule": null
        }
      ],
      "jobId": null,
      "jobName": "shell",
      "jobStatus": "failed",
      "jobType": "operation",
      "name": "shell20200314154523",
      "operationId": "FFFF116056654CFEB2496AFEC21D1B28",
      "operationName": "shell",
      "outputParams": [],
      "remark": null,
      "scriptContent": "eeee",
      "scriptLanguage": "shell",
      "startTime": "1584171923669",
      "successCount": 0,
      "taskInfos": [],
      "waitingCount": 0
    },
    {
      "costTime": 5616,
      "endTime": "1584171929285",
      "executeEnvironment": "agent",
      "executeMode": "manual",
      "executingCount": 0,
      "executor": "admin",
      "failCode": null,
      "failDetail": null,
      "failedCount": 1,
      "graphContent": null,
      "id": "4012",
      "inputParams": [
        {
          "datatype": null,
          "fileName": null,
          "hide": false,
          "mandatory": false,
          "paramDesc": null,
          "paramId": "6056",
          "paramName": "user",
          "paramSeq": 0,
          "paramType": "text",
          "paramValue": "dbuser",
          "paramValueExt": [],
          "validateRule": null
        }
      ],
      "jobId": null,
      "jobName": "shell",
      "jobStatus": "failed",
      "jobType": "operation",
      "name": "shell20200314154523",
      "operationId": "FFFF116056654CFEB2496AFEC21D1B28",
      "operationName": "shell",
      "outputParams": [],
      "remark": null,
      "scriptContent": "eeee",
      "scriptLanguage": "shell",
      "startTime": "1584171923669",
      "successCount": 0,
      "taskInfos": [],
      "waitingCount": 0
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
