# ShowVDCTreeDetails

Querying a VDC Tree and Resource Statistics(The response body is extra, quotas field is temporarily unsupported).

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/d865cf69-cddd-42fe-8cbc-022b07ceceaf/trees/details"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|120 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/trees/details`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --contain_manager
    optional    boolean    query    Contain manager or not.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowVDCTreeDetails --cli-profile=profileName --vdc_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "downs": [
    {
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "",
      "ecs_count": 0,
      "evs_count": 0,
      "extra": null,
      "group_count": 0,
      "hwc_group_count": 0,
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "instance_count": null,
      "level": 1,
      "name": "xxx",
      "project_count": 25,
      "project_use_count": 0,
      "quotas": null,
      "region_count": 2,
      "risk_region_count": 0,
      "upper_vdc_id": "0",
      "user_count": 2
    }
  ],
  "uppers": [
    {
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "",
      "ecs_count": 0,
      "evs_count": 0,
      "extra": null,
      "group_count": 0,
      "hwc_group_count": 0,
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "instance_count": null,
      "level": 1,
      "name": "xxx",
      "project_count": 25,
      "project_use_count": 0,
      "quotas": null,
      "region_count": 2,
      "risk_region_count": 0,
      "upper_vdc_id": "0",
      "user_count": 2
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
