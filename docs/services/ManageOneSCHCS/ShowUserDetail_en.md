# ShowUserDetail

Query user details. 
This API has been discarded. It can be replaced by GET /rest/vdc/v3.2/users/{user_id}.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/users/2ab7110a69b24b91861264b62ab36e23"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|100 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/users/{{user_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    User ID. The value is a string of 1 to 36 characters.
  --domain_name
    optional    string    query    Domain name.
  --type
    optional    string    query    user_id indicates the user ID when type=id and the username when type=name.The value can be name or id (default).
```

## Examples

```bash
hcloud ManageOneSCHCS ShowUserDetail --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "federation_regions": [],
  "limit_access": "true",
  "lock_period": null,
  "login_config": {
    "end_date": "",
    "end_time": "23:59:59",
    "start_date": "",
    "start_time": "00:00:00"
  },
  "user": {
    "access_mode": "1",
    "areacode": null,
    "description": null,
    "display_name": "q",
    "domain_id": "15bcc80d3b3a45c9ac03e48744ad05b5",
    "domain_name": "xxxxx",
    "email": "",
    "enabled": "true",
    "groups": [
      {
        "description": "SecurityAdministrators",
        "domain_id": "6ff2a386c4d44a1693a3475704ce1009",
        "id": "085b911199e740dcb26ad9a72330fa39",
        "name": "SecurityAdministrators",
        "role_id": "AuthSecurityAdministrators",
        "role_name": null,
        "vdc_id": "e8a876e3-6758-40f2-9f3e-084af5079aa1",
        "vdc_name": "mo_bss_admin"
      }
    ],
    "id": "78832b84225240be891c6847e094e7d3",
    "ldap_id": null,
    "ldap_name": null,
    "level": "1",
    "login_at": null,
    "name": "12121",
    "phone": "",
    "preseted": false,
    "projects": [
      {
        "description": "",
        "iam_project_name": "cn-global-137_211",
        "id": "62959875960d4b05ba16980f9d270424",
        "name": "cn-global-137_211",
        "region_id": "cn-global-137"
      }
    ],
    "resource_tenant_id": null,
    "roles": [
      {
        "description": "role_role_view_para_desc_content_vdcServiceManager_value",
        "display_name": "VDC Admin",
        "id": "00000000-0000-0000-0000-000000000001",
        "name": "vdcServiceManager",
        "user_role_type": null
      }
    ],
    "second_verify": "false",
    "sm_tag": "all",
    "tag": "vdc",
    "top_vdc_id": "184a5991-3b70-4d35-b29b-a1b8478345f4",
    "user_type": "0",
    "vdc_id": "184a5991-3b70-4d35-b29b-a1b8478345f4"
  },
  "whiteList": []
}
```

## Common Error Codes

No built-in error code data for this service.
