# ShowAgencyUser

Query agent administrator details.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23"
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
- Request: `GET /rest/vdc/v3.0/agencies/users/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. The value is a string of 1 to 36 characters.
```

## Examples

```bash
hcloud ManageOneSCHCS ShowAgencyUser --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit_access": "true",
  "lock_period": null,
  "login_config": {
    "end_date": "",
    "end_time": "23:59:59",
    "start_date": "",
    "start_time": "00:00:00"
  },
  "user": {
    "areacode": null,
    "createAt": null,
    "description": "test222222",
    "display_name": "ffffff",
    "domain_id": "94b23ad2667b425d8898dfc2275f0b45",
    "domain_name": "audn_0b7b2658-0323-4980-88c1-25e",
    "email": "",
    "enabled": "true",
    "id": "a08884c2ad054743ab3d1b6c7e32d16e",
    "level": null,
    "name": "xxx",
    "phone": "",
    "resource_tenant_id": "",
    "roles": [
      {
        "description": "role_role_view_para_desc_content_agencyMananger_value",
        "display_name": "Agency Admin",
        "id": "00000000-0000-0000-0000-000000000004",
        "name": "agencyManager",
        "user_role_type": null
      }
    ],
    "trust_vdc_list": [
      {
        "agency_id": "8c327638bd1c4a06a2a7bcb718381a4d",
        "agency_name": "aN_3b3d1250-2b24-4477-ba8d-f9488",
        "crs_account": [
          {
            "agency_name": "xxxxx",
            "id": "xxx"
          },
          {
            "agency_name": "yyyyy",
            "id": "yyy"
          }
        ],
        "description": "ASFasdfsdhsdfasdgxxx",
        "domain_id": "7637e739bd734729b31408120a3c21ea",
        "domain_name": "xxx",
        "id": "7637e739bd734729b31408120a3c21ea",
        "manager": "xxx",
        "name": "xxx",
        "third_type": null
      }
    ],
    "user_type": "0",
    "vdc_id": null
  },
  "whiteList": []
}
```

## Common Error Codes

No built-in error code data for this service.
