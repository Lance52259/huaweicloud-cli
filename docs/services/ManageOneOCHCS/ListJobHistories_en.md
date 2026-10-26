# ListJobHistories

Querying historical jobs.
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
- Request: `POST /rest/moautoops/v1/job-histories`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --eventInstanceId
    optional    string    body    Event instance ID.
  --eventType
    optional    string    body    Triggering event type. The value contains a maximum of 128 characters. The options are as follows:
    * alarm: alarm
  --executeMode
    optional    string    body    Indicates the execution mode.The options are as follows:
    * manual (manual execution)
    * once   (one-time execution)
    * repeat (periodical execution)
  --executeStatus
    optional    string    body    Indicates the job status.The options are as follows:
    * success (Successful)
    * failed (Failed)
    * partial_success (Partially successful)
    * executing (Executing)
    * timeout (Timeout)
    * stop (Execution terminated)
  --executor
    optional    string    body    Indicates the executor.The maximum length is 64 characters.
  --jobId
    optional    string    body    Indicates the job ID.The maximum length is 64 characters.
  --jobType
    optional    string    body    Indicates the job type.The options are as follows:
    *  operation
    *  workflow
  --limit
    optional    integer    body    Indicates the quantity.The maximum value is 1000.
  --name
    optional    string    body    Indicates the job name.The maximum length is 256 characters.
  --offset
    optional    integer    body    Indicates the offset.
  --operationId
    optional    string    body    Indicates the operation ID.The maximum length is 64 characters.
  --operationName
    optional    string    body    Indicates the operation name.The maximum length is 256 characters.
  --remark
    optional    string    body    Indicates the remark.The maximum length is 128 characters.
  --sort
    optional    string    body    Indicates the field for sorting.The maximum length is 64 characters, the beginning of '-' indicates descending sorting. The options are as follows
    *  startTime 
    *  endTime
    *  costTime 
    *  name
  --startTimeBefore
    optional    integer    body    Indicates to query the task executed before the time, time format is timestamp.
  --startTimeSince
    optional    integer    body    Indicates to query the task executed after the time, time format is timestamp.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ListJobHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListJobHistories --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eventInstanceId": "value",
    "eventType": "value",
    "executeMode": "value",
    "executeStatus": "value",
    "executor": "value",
    "jobId": "value",
    "jobType": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operationId": "value",
    "operationName": "value",
    "remark": "value",
    "sort": "value",
    "startTimeBefore": 1,
    "startTimeSince": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ListJobHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobHistories": [
    {
      "costTime": 49680,
      "endTime": "1584321121439",
      "executeMode": "manual",
      "executingCount": 0,
      "executor": "admin",
      "failCode": null,
      "failedCount": 0,
      "id": "4020",
      "jobId": "2A1E226F35B74007A8083F961C61B2BB",
      "jobName": "test_20200316091111",
      "jobStatus": "success",
      "jobType": "workflow",
      "name": "test_20200316091111",
      "operationId": "mo_1034",
      "operationName": "test_20200316091111",
      "remark": null,
      "startTime": "1584321071759",
      "successCount": 0,
      "supportDownload": true,
      "supportHtml": false,
      "waitingCount": 0
    }
  ],
  "total": 1231
}
```

## Common Error Codes

No built-in error code data for this service.
