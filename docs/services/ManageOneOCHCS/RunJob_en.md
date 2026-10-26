# RunJob

Perform an operation for a job.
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
- Request: `PUT /rest/moautoops/v1/jobs/{{jobId}}/action/{{jobAction}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --jobAction
    required    string    path    Indicates the job action. The value can be:
    * execute-now  (Execute)
    * start (Start)
    * stop (Stop)
  --jobId
    required    string    path    Indicates the job ID.The maximum length is 64 characters.
  --eventDetail
    optional    string    body    Event instance details. The value is in JSONString format and is used to map to job input parameters.
  --eventInstanceId
    optional    string    body    Event instance ID.
  --eventType
    optional    string    body    Triggering event type. The value contains a maximum of 128 characters. The options are as follows:
    * alarm: alarm
  --regionIds.[N]
    optional    array<string>    body    Region ID set. Set this parameter to the resId parameter values of regions in the CMDB. The value contains a maximum of 5000 characters.
  --remark
    optional    string    body    Indicates the remark.The maximum length is 128 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS RunJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RunJob --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "eventDetail": "value",
    "eventInstanceId": "value",
    "eventType": "value",
    "regionIds": [
      {}
    ],
    "remark": "value"
  },
  "path": {
    "jobAction": "value",
    "jobId": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "0",
  "detail": {
    "jobHisId": "14837",
    "jobId": "5097676E5AB14F64A6BD1AA1510297D3"
  },
  "message": null,
  "status": "200"
}
```

## Common Error Codes

No built-in error code data for this service.
