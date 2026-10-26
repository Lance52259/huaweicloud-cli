# ListJobs

Query jobs.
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
- Request: `POST /rest/moautoops/v1/jobs/query`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --alarmGroupId
    optional    string    body    Alarm group ID. The value contains a maximum of 128 characters.
  --alarmId
    optional    string    body    Alarm ID. The value contains a maximum of 128 characters.
  --ciInstanceId
    optional    string    body    Indicates the Resource Instance ID.The maximum length is 36 characters.
  --ciType
    optional    string    body    Indicates the Resource type.The maximum length is 64 characters.
  --executeMode
    optional    string    body    Indicates the execution mode.The options are as follows:
    * manual (manual execution)
    * once   (one-time execution)
    * repeat (periodical execution)
    * event   (event-triggered execution)
  --executor
    optional    string    body    Indicates the executor.The maximum length is 64 characters.
  --lastExecuteStatus
    optional    string    body    Indicates the job status.The options are as follows:
    * success (Successful)
    * failed (Failed)
    * partial_success (Partially successful)
    * executing (Executing)
    * timeout (Timeout)
    * stop (Execution terminated)
  --lastExecuteTimeBefore
    optional    integer    body    Indicates to query the task executed before the time.
  --lastExecuteTimeRange
    optional    string    body    Indicates to query the latest tasks.The options are as follows:
    * lastWeek
    * lastMouth
    * lastThreeMouth
  --lastExecuteTimeSince
    optional    integer    body    Indicates to query the task executed after the time.
  --limit
    optional    integer    body    Indicates the quantity.The maximum value is 1000.
  --name
    optional    string    body    Indicates the job name.The maximum length is 256 characters.
  --offset
    optional    integer    body    Indicates the offset.
  --operationName
    optional    string    body    Indicates the operation name.The maximum length is 256 characters.
  --sort
    optional    string    body    Indicates the field for sorting.The fields are as follows:
    * lastExecuteTime
    * name
    * updateTime
  --startingStatus
    optional    string    body    Indicates the startup status.The options are as follows:
    * on (Start)
    * off (Stop)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarmGroupId": "value",
    "alarmId": "value",
    "ciInstanceId": "value",
    "ciType": "value",
    "executeMode": "value",
    "executor": "value",
    "lastExecuteStatus": "value",
    "lastExecuteTimeBefore": 1,
    "lastExecuteTimeRange": "value",
    "lastExecuteTimeSince": 1,
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operationName": "value",
    "sort": "value",
    "startingStatus": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "createType": "custom",
      "executeMode": "manual",
      "executor": "admin",
      "frequency": null,
      "fretime": 0,
      "id": "5076D003447E4220ABFF0A95AE0D6DF0",
      "jobType": "operation",
      "lastExecuteStatus": null,
      "lastExecuteTime": "0",
      "name": "111",
      "operationId": "65662EDD6F084A44A2A27AE103F063CC",
      "operationName": "shell",
      "sameParams": true,
      "startTime": 0,
      "startingStatus": "on",
      "supportDownload": false,
      "supportHtml": false,
      "updateTime": 1583998067770,
      "version": 0
    }
  ],
  "total": 20
}
```

## Common Error Codes

No built-in error code data for this service.
