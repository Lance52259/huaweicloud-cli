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

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneOCHCS RunJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS RunJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneOCHCS RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
