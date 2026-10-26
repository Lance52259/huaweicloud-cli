# ListSystemUsers

Querying the Operation Administrator List. 
This interface supports precise user search by email, which has security risks.
In ManageOne later than 8.5.0, a  account (the value of user_type is 4) is returned by default.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/system/users"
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
- Request: `GET /rest/vdc/v3.0/system/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --email
    optional    string    query    Indicates the Email address used for exact search. The value is a string of 1 to 64 characters.
  --enabled
    optional    string    query    Indicates the Enabled field used for exact search. The value can be true or false.
  --has_email
    optional    string    query    Email address filtering field. If the value is true, the list of operation administrators who have email addresses is queried. If the value is false, the list of operation administrators who do not have email addresses is queried.
  --has_phone
    optional    string    query    Phone number filtering field. If the value is true, the list of operation administrators who have phone numbers is queried. If the value is false, the list of operation administrators who do not have phone numbers is queried.
  --limit
    optional    string    query    Maximum number of items displayed on each page.The value ranges from 0 to 100. The default value is 10.
  --name
    optional    string    query    Indicates the name or alias for fuzzy search. The value can contain 1 to 128 characters.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default) or create_at.
  --start
    optional    string    query    Start page of the pagination query.The value ranges from 0 to 2147483647. The default value is 0.
  --user_type
    optional    string    query    User authentication type. 0 indicates local authentication. 1 indicates SAML authentication. 2 indicates LDAP authentication. 4 indicates machine user. 5 indicates CAS authentication. 6 indicates OAuth authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListSystemUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListSystemUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "email": "value",
    "enabled": "value",
    "has_email": "value",
    "has_phone": "value",
    "limit": "value",
    "name": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "user_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListSystemUsers --cli-profile=profileName --cli-jsonInput=request.json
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
      "areacode": null,
      "create_at": "2023-06-25 07:59:18.000000",
      "description": null,
      "display_name": "fsdfsd",
      "domain_id": "6ff2a386c4d44a1693a3475704ce1009",
      "domain_name": "mo_bss_admin",
      "email": null,
      "enabled": "true",
      "id": "ff68328f6e754d818ec9260bc6d7f887",
      "name": "admin_test",
      "phone": null,
      "resource_tenant_id": null,
      "roles": [
        {
          "description": null,
          "display_name": "Operation Admin",
          "id": "6ff2a386c4d44a1693a3475704ce1009",
          "name": "mo_bss_admin",
          "user_role_type": "1"
        }
      ],
      "user_type": "0",
      "vdc_id": null
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
