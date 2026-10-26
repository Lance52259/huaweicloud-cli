# CreateUser

Create user. The users can be the operation administrator,agent administrator(create VDC user use POST /rest/vdc/v3.2/vdcs/{vdc_id}/users).

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.0/users"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|6000 ms|
|TP99.9 request latency|8000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vdc/v3.0/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user.name
    required    string    body    Username. Only letters (case-insensitive), digits, and special characters @._-\ are allowed. The value cannot start with op_svc, paas_op, or a slash (\) and cannot end with a slash (\). The value cannot be admin, power_user, or guest. The value of this parameter can contain 4 to 32 characters.
  --user.roles.[N]
    required    array<string>    body    User role list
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
  --tags.[N].key
    optional    string    body    tag key
  --tags.[N].value
    optional    string    body    tag value
  --tenant_id
    optional    string    body    Indicates the ID of the tenant that the user belongs to. For a VDC user, this parameter indicates a VDC ID. For an operation administrator, this parameter indicates the domain_id value of the operation administrator. For an agent administrator, this parameter can be ignored. The value can contain 1 to 36 characters.
  --user.areacode
    optional    string    body    International area code. A string of at most 10 digits.
  --user.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets (<>).
  --user.display_name
    optional    string    body    The alias of Username. The value cannot contain angle brackets (<>).Enter a value containing 0 to 128 characters.
  --user.email
    optional    string    body    email.Conforming to email format.The value is a string of 0 to 64 characters.
  --user.enabled
    optional    string    body    User status. The value can be true (default) or false. False indicates that the user is in the suspended state and not allowed to log in.
  --user.group_id
    optional    string    body    group ID
  --user.is_encrypt
    optional    boolean    body    Whether encrypt the password. The value can be true or false (default). Value true indicates that the password is encrypted.
  --user.ldap_id
    optional    string    body    ldap ID
  --user.password
    optional    string    body    Password. A string of 8 to 32 characters that contain special characters (except < and >) and two types of uppercase letters, lowercase letters, and digits. The password cannot contain the username or the username spelled backwards.
  --user.phone
    optional    string    body    Mobile number, which can contain up to 32 digits. If you want to use a Chinese mobile number, the value must contain 11 digits.
  --user.preseted
    optional    boolean    body    Whether this is a preset user. The value can be true or false (default). Value true indicates that this is a preset user.
  --user.projects.[N]
    optional    array<string>    body    Indicates the list of resource spaces associated with a user.
  --user.random_pwd_flag
    optional    string    body    Random password. The value can be false (default) or true. True indicates that the user use random password.
  --user.source
    optional    string    body    Source the user belongs to. The value can be AUTH, IAM, or SC (default).
  --user.trust_all_domain_id
    optional    boolean    body    Delegate to all 1 levels of VDC, the default is false.  This property is only used for agent administrator.
  --user.trust_domain_id_list.[N]
    optional    array<string>    body    List of IDs of delegated tenants. A maximum of 150 IDs are supported at a time. This property is only used for agent administrator.
  --user.user_type
    optional    string    body    user type. The value can be '0','1','2','4','5','6'.Value '0' indicates Local Authentication,value '1' indicates SAML Authentication, value '2' indicates LDAP Authentication, value '4' indicates machine user, value '5' indicates CAS Authentication, value '6' indicates OAuth Authentication.
  --user.vrm_user_id
    optional    string    body    vrm user ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateUser --skeleton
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
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tenant_id": "value",
    "user": {
      "areacode": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": "value",
      "group_id": "value",
      "is_encrypt": true,
      "ldap_id": "value",
      "name": "value",
      "password": "value",
      "phone": "value",
      "preseted": true,
      "projects": [
        {}
      ],
      "random_pwd_flag": "value",
      "roles": [
        {}
      ],
      "source": "value",
      "trust_all_domain_id": true,
      "trust_domain_id_list": [
        {}
      ],
      "user_type": "value",
      "vrm_user_id": "value"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user": {
    "id": "11449da66aeb467b988c610667858f68"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
