# ListUsersByVDC

Query the user collection of a specified VDC.
This interface supports precise user search by email, which has security risks.
In ManageOne later than 8.5.0, a  account (the value of user_type is 4) is returned by default.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/13f43194-2f54-472f-b03f-aacbd98f9cb4/users"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|180 times/minute|
|Throughput|30 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --email
    optional    string    query    Indicates the Email address used for exact search. The value is a string of 1 to 64 characters.
  --enabled
    optional    string    query    Indicates the Enabled field used for exact search. The value can be true or false.
  --has_email
    optional    string    query    Indicates the field for sorting email addresses. The value can be true or false or can be left blank.
  --has_phone
    optional    string    query    Indicates the field for sorting mobile numbers. The value can be true or false or can be left blank.
  --inherit
    optional    string    query    Indicates whether to query information about all users.
  --level
    optional    string    query    Indicates the VDC level list. By default, all VDC levels in the visibility scope are queried. The VDC levels are used  with the VDC roles.
  --limit
    optional    string    query    Maximum number of items displayed on each page.The value ranges from 0 to 100.
  --name
    optional    string    query    Indicates the name or alias for fuzzy search. The value can contain 1 to 128 characters.
  --query_string
    optional    string    query    Query the user list by role name, user name, or VDC name.
  --role_tag
    optional    string    query    Indicates the IAM role name list. By default, all roles in the visibility scope are queried.
  --roles
    optional    string    query    Indicates the role ID list. By default, all roles in the visibility scope are queried.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default) or create_at.
  --start
    optional    string    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --type
    optional    string    query    Discarded.
  --user_type
    optional    string    query    Query the user list by user type. 0 indicates local authentication. 1 indicates SAML authentication. 2 indicates LDAP authentication. 4 indicates machine user. 5 indicates CAS authentication. 6 indicates OAuth authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListUsersByVDC --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListUsersByVDC --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "email": "value",
    "enabled": "value",
    "has_email": "value",
    "has_phone": "value",
    "inherit": "value",
    "level": "value",
    "limit": "value",
    "name": "value",
    "query_string": "value",
    "role_tag": "value",
    "roles": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "type": "value",
    "user_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListUsersByVDC --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "users": [
    {
      "areacode": "",
      "description": "",
      "domain_id": "213ba5f9668147c8af871cea784022f9",
      "domain_name": "a000001",
      "email": "",
      "enabled": "true",
      "id": "f5cf142a99db4d8bb1628821361496d4",
      "login_at": "2019-08-18 16:27:33.000000",
      "name": "fdsgdsg43453534",
      "phone": "",
      "resource_tenant_id": null,
      "roles": [
        {
          "display_name": "VDC Admin",
          "id": "00000000-0000-0000-0000-000000000001",
          "name": "vdcServiceManager"
        }
      ],
      "vdc_id": "jk34u9tj34t9834ut9434t34",
      "vdc_name": "vdc_123"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
