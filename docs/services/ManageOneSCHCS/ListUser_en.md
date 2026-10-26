# ListUser

'Query the user list. Operation administrators can query all users. VDC administrators can query only the users under the specified VDC tree.  Agent administrators can query only the users under the specified VDC tree.'
This interface supports precise user search by email, which has security risks.
In ManageOne later than 8.5.0, a  account (the value of user_type is 4) is returned by default.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/users"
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
- Request: `GET /rest/vdc/v3.0/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --email
    optional    string    query    Email address used for exact search. The value is a string of 1 to 64 characters.
  --enabled
    optional    string    query    Indicates the Enabled field used for exact search. The value can be true or false
  --exact
    optional    boolean    query    exact used for exact search. The value can be true or false (default).
  --except_user_names
    optional    string    query    Filter the user name that is not querying.
  --level
    optional    string    query    Indicates the VDC level list. By default, all VDC levels in the visibility scope are queried. The VDC levels are used with the VDC roles.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 10.
  --name
    optional    string    query    Indicates the name or alias for fuzzy search. The value can contain 1 to 128 characters.
  --query_string
    optional    string    query    Query the user list by role name, user name, or domain name.
  --roles
    optional    string    query    Indicates the role ID. By default, all roles in the visibility scope are queried.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default) or create_at, vdc_name.
  --start
    optional    string    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --tenant_id
    optional    string    query    ID of the tenant to which the user belongs. If the user is a VDC user, this parameter indicates VDCId. If the user is a resource tenant, this parameter indicates tenantId. If the user is an operation administrator, this parameter indicates domainId.Length: 1 to 36 characters.
  --user_type
    optional    string    query    user type. The value can be '0','1','2','4','5','6'. The default value is '0'. Value '0' indicates Local Authentication, value '1' indicates SAML Authentication, value '2' indicates LDAP Authentication, value '4' indicates machine user, value '5' indicates CAS Authentication, value '6' indicates OAuth Authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "email": "value",
    "enabled": "value",
    "exact": true,
    "except_user_names": "value",
    "level": "value",
    "limit": "value",
    "name": "value",
    "query_string": "value",
    "roles": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "tenant_id": "value",
    "user_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListUser --cli-profile=profileName --cli-jsonInput=request.json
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
      "create_at": "2019-06-05 13:18:08.0",
      "description": "",
      "display_name": "VDC Admin",
      "domain_id": "0f1e8fb3c52e46cc8cb3c5b38a58ffa8",
      "domain_name": "mo_bss_admin",
      "email": "",
      "enabled": "true",
      "id": "06b38f8a54f7454d92c7768c627019ab",
      "level": null,
      "login_at": "2019-06-05 13:18:08.0",
      "name": "dadad",
      "phone": "",
      "resource_tenant_id": null,
      "roles": [
        {
          "display_name": "Operation Admin",
          "id": "00000000-0000-0000-0000-000000000000",
          "name": "serviceOperationManager",
          "user_role_type": "0"
        }
      ],
      "tags": [
        {
          "key": "key001",
          "value": "value001"
        }
      ],
      "user_type": "0",
      "vdc_id": null,
      "vdc_name": "xxxxx"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
