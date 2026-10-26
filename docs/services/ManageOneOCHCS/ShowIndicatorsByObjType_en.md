# ShowIndicatorsByObjType

Obtain a monitoring indicator supported by a monitored object type.

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99.9%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration <1 min|
  |Throughput|80 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/performance/v1/mgr-svc/obj-types/{{obj-type-id}}/indicators`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --obj-type-id
    required    integer    path    Indicates the ID of the monitored object type.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowIndicatorsByObjType --cli-profile=profileName --obj-type-id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "indicator_ids": [
      281479271743489,
      281479271743490,
      281479271743491,
      281479271743492,
      281479271809025,
      281479271809026
    ]
  },
  "error_code": 0,
  "error_msg": "Successful.",
  "status_code": 200
}
```

## Common Error Codes

No built-in error code data for this service.
