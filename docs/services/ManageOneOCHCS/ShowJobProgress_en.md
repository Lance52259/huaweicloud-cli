# ShowJobProgress

This interface is used to query the alarm operation progress by job-id. For jobs that are completed, if the alarm operation progress is not queried, the related data can be saved for a maximum of 11 minutes. If the alarm operation progress is queried through the non-northbound interface, the job is deleted after the query.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99%|
|Availability|Tier1|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|5 tps|
|Throughput(small)|5 tps|
|Throughput(medium)|5 tps|
|Throughput(large)|5 tps|
|TP50 request delay|100 ms|
|TP99.9 request delay|2000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/fault/v1/operation-jobs/{{job-id}}/progress`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --job-id
    required    string    path    Indicates the job ID. It is allocated by the alarm service when an alarm operation job is submitted, and then returned to the job submitter.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowJobProgress --cli-profile=profileName --job-id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "errMsg": null,
  "extMap": {
    "ignored": [
      "210061",
      "215016",
      "210055",
      "210053"
    ],
    "notExisted": [
      "159986"
    ],
    "successed": [
      "210001",
      "210002"
    ]
  },
  "failedNum": 1,
  "failureIdList": [
    1111
  ],
  "finishNum": 2,
  "totalNum": 2
}
```

## Common Error Codes

No built-in error code data for this service.
