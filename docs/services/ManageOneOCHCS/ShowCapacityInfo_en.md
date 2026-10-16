# ShowCapacityInfo

Obtains cloud service capacity information at a specified logical level.

      |SLA Item|Definition|
      |-----|-----|
      |Request success rate|≥ 99.9%|
      |Availability|Tier 1|
      |Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
      |Throughput|1200 times/minute|
      |TP50 request latency|500 ms|
      |TP99.9 request latency|2000 ms|

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/capacity/v1/capbase/cloudservice/resource-capacity`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --index
    required    string    query    Specifies the cloud service index
  --locationType
    required    string    query    Location Type
  --locationId
    optional    string    query    Location ID. If this parameter is not transferred, all location at the current level are queried.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowCapacityInfo --cli-profile=profileName --index=value --locationType=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": 200,
  "data": [
    {
      "locationId": "locationId",
      "locationName": "locationName",
      "metrics": [
        {
          "metricName": "metric1",
          "physicalLeft": "50 TB",
          "physicalRatio": "50 %",
          "physicalTotal": "100 TB",
          "physicalUsed": "50 TB"
        }
      ]
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
