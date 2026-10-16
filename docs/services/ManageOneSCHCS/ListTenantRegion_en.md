# ListTenantRegion

Querying Regions and Resource Pools Supported by a VDC.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://accessip:port/rest/vdc/v3.1/vdcs/{vdc_id}/regions"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|240 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/regions`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID, A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --region_id
    optional    string    query    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).
```

## Examples

```bash
hcloud ManageOneSCHCS ListTenantRegion --cli-profile=profileName --vdc_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "region_num": 1,
  "regions": [
    {
      "action": null,
      "cloud_infras": [
        {
          "available_zones": [
            {
              "az_id": "fsp168.type2",
              "cloud_infra_id": "NFVI_cn-region-5",
              "extend_param": "",
              "name": "fsp168.type2",
              "quotas": [],
              "status": "normal",
              "type": "xxxx"
            }
          ],
          "cloud_infra_id": "NFVI_cn-region-5",
          "name": "OpenStack_cn-region-5",
          "quotas": [],
          "status": "normal",
          "type": "NFVI"
        }
      ],
      "name": "{\"zh_cn\":\"cn - region - 5 \",\" en_us  \":\" cn - region - 5  \"}",
      "region_id": "cn-region-5",
      "status": "normal",
      "type": "private_cloud"
    }
  ],
  "vdc_id": "dbd716e0-fadd-4852-9a3d-5c307a709727"
}
```

## Common Error Codes

No built-in error code data for this service.
