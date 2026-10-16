# ShowVDCTreesDetails

Querying a VDC Tree and Resource Statistics.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.1/vdcs/d865cf69-cddd-42fe-8cbc-022b07ceceaf/trees/details"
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
- Request: `GET /rest/vdc/v3.1/vdcs/{{vdc_id}}/trees/details`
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
  --expect
    optional    string    query    Indicates the range to be queried. The value can contain 0 to 256 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowVDCTreesDetails --cli-profile=profileName --vdc_id=value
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
      "create_at": 1689719852000,
      "create_user_id": "fe5c3cde7ac14b99875b5182dfbe4b0a",
      "create_user_name": "mo_bss_admin",
      "description": null,
      "ecs_count": 0,
      "evs_count": 0,
      "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
      "group_count": 0,
      "hwc_group_count": 1,
      "id": "ee8f234a-a8b2-4e58-baa1-6d5426d24b97",
      "instance_count": "0",
      "level": 1,
      "name": "xxxxx",
      "project_count": 2,
      "project_use_count": 0,
      "quotas": "{\"cpu_quota\":-1,\"cpu_used\":0,\"ecs_instance_quota\":-1,\"ecs_instance_used\":0,\"storage_quota\":-1,\"storage_used\":0,\"memory_quota\":-1,\"memory_used\":0}",
      "region_count": 1,
      "risk_region_count": 0,
      "upper_vdc_id": "0",
      "user_count": 7
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
