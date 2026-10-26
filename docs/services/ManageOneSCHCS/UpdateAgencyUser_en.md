# UpdateAgencyUser

Modify agent administrator.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X PUT -d "{json}" "https://ip:port/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23"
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
- Request: `PUT /rest/vdc/v3.0/agencies/users/{{user_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --acls.[N]
    optional    array<string>    body    Indicates the ID of a login IP address control policy.This parameter has been discarded. For details about how to set user access policies, see "Operations and Maintenance" > "User Guide" > "Operation Management" > "Security Policies" > "Managing Access Policies" in the ManageOne product documentation.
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
  --user.access_mode
    optional    string    body    Access type. The value can be 0, 1, or 2. 0 indicates Console access or programmatic access. 1 indicates Console access. 2 indicates Programmatic access.
  --user.agency_description
    optional    string    body    Agent description.
  --user.agency_display_name
    optional    string    body    Agent alias.
  --user.areacode
    optional    string    body    International area code. A string of at most 10 digits.
  --user.auth_type
    optional    string    body    user type. The value can be '0','1','2','4','5','6'.Value '0' indicates Local Authentication,value '1' indicates SAML Authentication, value '2' indicates LDAP Authentication, value '5' indicates CAS Authentication, value '6' indicates OAuth Authentication.
  --user.description
    optional    string    body    Description information. A string of 1 to 255 characters that cannot contain angle brackets (<>).
  --user.display_name
    optional    string    body    The alias of Username. The value cannot contain angle brackets (<>).Enter a value containing 0 to 128 characters.
  --user.email
    optional    string    body    email.A string of 0 to 64 characters.
  --user.enabled
    optional    string    body    User status. The value can be true (default) or false. False indicates that the user is in the suspended state and not allowed to log in.
  --user.is_encrypt
    optional    boolean    body    Whether encrypt the password. The value can be true or false (default). Value ture indicates that the password is encrypted.
  --user.ldap_id
    optional    string    body    Identity provider ID. This parameter is mandatory when third_type is not 0.
  --user.mfa_status
    optional    string    body    Two-factor authentication status.
  --user.phone
    optional    string    body    Mobile number, which can contain up to 32 digits. If you want to use a Chinese mobile number, the value must contain 11 digits.
  --user.trust_all_domain_id
    optional    boolean    body    Delegate to all 1 levels of VDC, the default is false.  This property is only used for agent administrator.
  --user.trust_domain_id_list.[N]
    optional    array<string>    body    List of IDs of delegated tenants. A maximum of 150 IDs are supported at a time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS UpdateAgencyUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS UpdateAgencyUser --skeleton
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
      "access_mode": "value",
      "agency_description": "value",
      "agency_display_name": "value",
      "areacode": "value",
      "auth_type": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "is_encrypt": true,
      "ldap_id": "value",
      "mfa_status": "value",
      "phone": "value",
      "trust_all_domain_id": true,
      "trust_domain_id_list": [
        {}
      ]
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
hcloud ManageOneSCHCS UpdateAgencyUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
        "description": "ASFasdfsdhsdfasdgxxx",
        "domain_id": "7637e739bd734729b31408120a3c21ea",
        "domain_name": "xxx",
        "id": "7637e739bd734729b31408120a3c21ea",
        "name": "xxx"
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
