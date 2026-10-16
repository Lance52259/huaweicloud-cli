# ListVDCResourceCounts

Querying VDC resource overview.

call the sample for curl:
```
curl -i -H "Accept: application/json"  -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/capacity/113f4394-2f54-472f-b03f-aacbd98f9cb4/statics?inherit=true"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/capacity/{{vdc_id}}/statics`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 64 characters that contain lowercase letters, digits, and hyphens (-).
  --inherit
    required    boolean    query    Whether the resource statistics of the lower-level VDCs are included, true indicates that they are included(Level 1 VDC ID only), false indicates that they are not included.
  --cloud_infra_type
    optional    string    query    Indicates the resource pool type.
```

## Examples

```bash
hcloud ManageOneSCHCS ListVDCResourceCounts --cli-profile=profileName --vdc_id=value --inherit=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "statics": [
    {
      "cloud_infra_type": "FUSION_CLOUD",
      "resources": [
        {
          "resource": "cores",
          "toatl": 20000,
          "used": 0
        },
        {
          "resource": "instances",
          "toatl": 100000,
          "used": 0
        },
        {
          "resource": "ram",
          "toatl": 400000,
          "used": 0
        }
      ],
      "service_id": "ECS"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
