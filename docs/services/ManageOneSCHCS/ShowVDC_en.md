# ShowVDC

Query VDC details by VDC ID.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|300 times/minute|
|Throughput|90 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --is_domain
    optional    string    query    Indicates Whether the tenant. 1 is true. 0 is false.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowVDC --cli-profile=profileName --vdc_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vdc": {
    "cloud_federation_rate": {},
    "cloud_federation_status": false,
    "create_at": 1685376828000,
    "create_user_id": "xxx",
    "create_user_name": "xxx",
    "description": "",
    "domain_id": "xxx",
    "domain_name": "xxx",
    "ecs_used": 0,
    "enabled": true,
    "enterprise_id": null,
    "enterprise_project_id": null,
    "evs_used": 0,
    "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
    "frozen_types": "1,3",
    "id": "ae6cb239f7514d94ab7508c4153c3a70",
    "ldap_id": null,
    "ldap_name": "",
    "level": 0,
    "mfa_status": "0",
    "modify_at": 1685376828000,
    "name": "xxx",
    "process_id": null,
    "project_count": 0,
    "regions": [],
    "resource_status": "4",
    "tag": "vdc",
    "third_type": null,
    "top_vdc_id": "xxx",
    "upper_vdc_id": "-1",
    "upper_vdc_name": null,
    "utc_create_at": null
  }
}
```

## Common Error Codes

No built-in error code data for this service.
