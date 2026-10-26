# UpdateUser

Update user.
This API has been discarded. It can be replaced by PUT /rest/vdc/v3.2/users/{user_id}.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/users/2ab7110a69b24b91861264b62ab36e23"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `PUT /rest/vdc/v3.0/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --acls.[N]
    optional    array<string>    body    Indicates the ID of a login IP address control policy. This parameter has been discarded. For details about how to set user access policies, see "Operations and Maintenance" > "User Guide" > "Operation Management" > "Security Policies" > "Managing Access Policies" in the ManageOne product documentation.
  --limit_access
    optional    string    body    Indicates whether to limit the access time. This parameter has been discarded. For details about how to set user access policies, see "Operations and Maintenance" > "User Guide" > "Operation Management" > "Security Policies" > "Managing Access Policies" in the ManageOne product documentation.
  --lock_period
    optional    string    body    Indicates the maximum interval between two logins of a user. If the interval of two logins of a user exceeds the maximum interval, the user will be disabled. This parameter has been discarded. For details about how to set a login authentication policy, see "Operations and Maintenance" > "User Guide" > "Operation Management" > "Security Policies" > "Setting a Login Authentication Policy" in the ManageOne product documentation.
  --login_config.end_date
    optional    string    body    Indicates the end date in format of YYYY-MM-DD (for example, 2017-11-07). This parameter is mandatory when loginConfig is selected.
  --login_config.end_time
    optional    string    body    Indicates the end time in UTC format (for example, HH:MM:SS). This parameter is mandatory when loginConfig is selected. The value ranges from 00:00:00 to 23:59:59, for example, 12:05:00.
  --login_config.start_date
    optional    string    body    Indicates the start date in format of YYYY-MM-DD (for example, 2017-11-07). This parameter is mandatory when loginConfig is selected.
  --login_config.start_time
    optional    string    body    Indicates the start time in UTC format (for example, HH:MM:SS). This parameter is mandatory when loginConfig is selected. The value ranges from 00:00:00 to 23:59:59, for example, 12:05:00.
  --user.areacode
    optional    string    body    International area code. A string of at most 10 digits.
  --user.description
    optional    string    body    Description information. A string of 1 to 255 characters that cannot contain angle brackets (<>).
  --user.display_name
    optional    string    body    The alias of Username. The value cannot contain angle brackets (<>).Enter a value containing 0 to 128 characters.
  --user.email
    optional    string    body    email.A string of 0 to 64 characters.
  --user.enabled
    optional    string    body    User status. The value can be true (default) or false. False indicates that the user is in the suspended state and not allowed to log in.
  --user.phone
    optional    string    body    Mobile number, which can contain up to 32 digits. If you want to use a Chinese mobile number, the value must contain 11 digits.
  --user.roles.[N]
    optional    array<string>    body    User role list. Only the non-level 1 VDC administrator under a VDC has the permission to change roles and cannot be invoked by machine-machine accounts.
  --user.vdc_id
    optional    string    body    ID of the VDC to which the user belongs. Only the non-level 1 VDC administrator under a VDC has the permission to change the VDC to which it belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "acls": [
      {}
    ],
    "limit_access": "value",
    "lock_period": "value",
    "login_config": {
      "end_date": "value",
      "end_time": "value",
      "start_date": "value",
      "start_time": "value"
    },
    "user": {
      "areacode": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "phone": "value",
      "roles": [
        {}
      ],
      "vdc_id": "value"
    }
  },
  "path": {
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS UpdateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
    "description": "xxxx",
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
