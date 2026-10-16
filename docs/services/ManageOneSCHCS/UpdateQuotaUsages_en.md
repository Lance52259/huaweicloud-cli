# UpdateQuotaUsages

Update the VDC quota usage. Maximum support for modifying 1000 quota indicators.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://accessip:port/rest/vdc/v3.0/quotas/regions/{region_id}"
``` 

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/quotas/regions/{{region_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --region_id
    required    string    path    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).
  --quotas.project_id
    required    string    body    Project ID that contains 1 to 128 characters.
  --quotas.enterprise_project_id
    optional    string    body    Enterprise Project ID that contains 1 to 128 characters.
  --quotas.usages.[N].available_zone
    optional    string    body    available zone ID that contains 0 to 128 characters.
  --quotas.usages.[N].cloud_infra_id
    optional    string    body    cloud infrastructure ID that contains 0 to 128 characters.
  --quotas.usages.[N].region_id
    optional    string    body    region ID that contains 0 to 128 characters.
  --quotas.usages.[N].resources.[N].reserved
    optional    number    body    reserved quotas.
  --quotas.usages.[N].resources.[N].resource
    optional    string    body    resource ID.
  --quotas.usages.[N].resources.[N].used
    optional    number    body    used quotas.
  --quotas.usages.[N].service_id
    optional    string    body    service ID.
  --quotas.user_id
    optional    string    body    user ID that contains 0 to 36 characters.
```

## Examples

1. Run `hcloud ManageOneSCHCS UpdateQuotaUsages --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateQuotaUsages --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "quotas": {
      "enterprise_project_id": "value",
      "project_id": "value",
      "usages": [
        {
          "available_zone": "value",
          "cloud_infra_id": "value",
          "region_id": "value",
          "resources": [
            {
              "reserved": 1,
              "resource": "value",
              "used": 1
            }
          ],
          "service_id": "value"
        }
      ],
      "user_id": "value"
    }
  },
  "path": {
    "region_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS UpdateQuotaUsages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
