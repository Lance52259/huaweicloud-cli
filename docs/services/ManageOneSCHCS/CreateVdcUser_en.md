# CreateVdcUser

Creating a VDC User.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X POST -d "{json}" "https://ip:port/rest/vdc/v3.2/vdcs/{vdc_id}/users"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|2500 ms|
|TP99.9 request latency|5000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/vdc/v3.2/vdcs/{{vdc_id}}/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --user.name
    required    string    body    Username. Only letters (case-insensitive), digits, and special characters @._-\ are allowed. The value cannot start with op_svc, paas_op, or a slash (\) and cannot end with a slash (\). The value cannot be admin, power_user, or guest. The value of this parameter can contain 4 to 32 characters, If the LDAP type of a third-party user is AD, the username can contain a maximum of 20 characters.
  --user.access_mode
    optional    string    body    Access type. The value can be 0, 1, or 2. 0 indicates Console access or programmatic access. 1 indicates Console access. 2 indicates Programmatic access.
  --user.areacode
    optional    string    body    International area code. A string of at most 10 digits.
  --user.auth_type
    optional    string    body    user type. The value can be '0','1','2','4','5','6'.Value '0' indicates Local Authentication,value '1' indicates SAML Authentication, value '2' indicates LDAP Authentication, value '4' indicates machine user, value '5' indicates CAS Authentication, value '6' indicates OAuth Authentication.
  --user.description
    optional    string    body    Description information. A string of 0 to 255 characters that cannot contain angle brackets (<>).
  --user.display_name
    optional    string    body    The alias of Username. The value cannot contain angle brackets (<>).Enter a value containing 0 to 128 characters.
  --user.email
    optional    string    body    email.Conforming to email format.The value is a string of 0 to 64 characters.
  --user.enabled
    optional    boolean    body    User status. The value can be true (default) or false. False indicates that the user is in the suspended state and not allowed to log in.
  --user.is_encrypt
    optional    boolean    body    Whether encrypt the password. The value can be true or false (default). Value true indicates that the password is encrypted.
  --user.ldap_id
    optional    string    body    ldap ID
  --user.password
    optional    string    body    Password. A string of 8 to 32 characters that contain special characters (except < and >) and two types of uppercase letters, lowercase letters, and digits. The password cannot contain the username or the username spelled backwards. When not entering a password, an email address is required.
  --user.phone
    optional    string    body    Mobile number, which can contain up to 32 digits. If you want to use a Chinese mobile number, the value must contain 11 digits.
  --user.preseted
    optional    boolean    body    Whether this is a preset user. The value can be true or false (default). Value true indicates that this is a preset user.
  --user.source
    optional    string    body    Source the user belongs to. The value can be AUTH, IAM, or SC (default).
  --user.tags.[N].key
    optional    string    body    tag key
  --user.tags.[N].value
    optional    string    body    tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateVdcUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateVdcUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user": {
      "access_mode": "value",
      "areacode": "value",
      "auth_type": "value",
      "description": "value",
      "display_name": "value",
      "email": "value",
      "enabled": true,
      "is_encrypt": true,
      "ldap_id": "value",
      "name": "value",
      "password": "value",
      "phone": "value",
      "preseted": true,
      "source": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ]
    }
  },
  "path": {
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateVdcUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user": {
    "access_mode": "0",
    "auth_type": "0",
    "create_at": 1621327410000,
    "description": null,
    "display_name": "",
    "domain_id": "ed089c22886c47d29549513c7c204cd6",
    "domain_name": "domain1",
    "enabled": true,
    "group_count": null,
    "id": "682a21734f2545ff9dbc27921b55e609",
    "ldap_id": null,
    "login_at": 0,
    "name": "vdcuser776",
    "preseted": false,
    "tag": "all",
    "user_type": "tenant",
    "vdc_id": "7ee201a4-a759-4b3a-a9cc-cff7254358fe",
    "vdc_name": "vdcxxx"
  }
}
```

## Common Error Codes

No built-in error code data for this service.
