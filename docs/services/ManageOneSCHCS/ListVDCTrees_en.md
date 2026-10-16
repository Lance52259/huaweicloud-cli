# ListVDCTrees

Query the structure of a specified VDC. The result contains the upper-level VDC tree and lower-level VDC tree.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/trees"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|150 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/trees`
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
hcloud ManageOneSCHCS ListVDCTrees --cli-profile=profileName --vdc_id=value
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
      "description": "xxx",
      "domain_id": "ab883c26af094f489b8b1133ce67cab7",
      "domain_name": "xxx",
      "ecs_used": 0,
      "enabled": true,
      "evs_used": 0,
      "extra": "",
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "ldap_id": null,
      "level": 1,
      "mfa_status": false,
      "name": "xxx",
      "project_count": 0,
      "tag": "vdc",
      "top_vdc_id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "upper_vdc_id": "0",
      "upper_vdc_name": null,
      "utc_create_at": null
    }
  ],
  "uppers": [
    {
      "create_at": 1687826502000,
      "create_user_id": "510c437e123a4c4e9e0195194d1309a0",
      "create_user_name": null,
      "description": "xxx",
      "domain_id": "ab883c26af094f489b8b1133ce67cab7",
      "domain_name": "xxx",
      "ecs_used": 0,
      "enabled": true,
      "evs_used": 0,
      "extra": "",
      "id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "ldap_id": null,
      "level": 1,
      "mfa_status": false,
      "name": "xxx",
      "project_count": 0,
      "tag": "vdc",
      "top_vdc_id": "10937e31-d3dd-44ea-8717-395daa0f1ee4",
      "upper_vdc_id": "0",
      "upper_vdc_name": null,
      "utc_create_at": null
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
