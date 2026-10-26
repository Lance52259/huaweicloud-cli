# ListAgencyUsers

Query the agent administrator list.
This interface supports precise user search by email, which has security risks.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/agencies/users"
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
- Request: `GET /rest/vdc/v3.0/agencies/users`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_domain_id
    optional    string    query    Indicates the ID of the maintained tenant, which can contain 1 to 36 characters.
  --email
    optional    string    query    Indicates the Email address used for exact search. The value is a string of 0 to 64 characters.
  --enabled
    optional    string    query    Indicates the Enabled field used for exact search. The value can be true or false.
  --limit
    optional    string    query    Maximum number of items displayed on each page.The value ranges from 0 to 100. The default value is 10.
  --name
    optional    string    query    Name used for fuzzy search. The value is a string of 1 to 128 characters.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default) or create_at.
  --start
    optional    string    query    Start page of the pagination query.The value ranges from 0 to 2147483647. The default value is 0.
  --user_type
    optional    string    query    User type. The value can be '0','1','2','5','6'. Value '0' indicates Local Authentication, value '1' indicates SAML Authentication, value '2' indicates LDAP Authentication, value '5' indicates CAS Authentication, value '6' indicates OAuth Authentication.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAgencyUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAgencyUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "agency_domain_id": "value",
    "email": "value",
    "enabled": "value",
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
hcloud ManageOneSCHCS ListAgencyUsers --cli-profile=profileName --cli-jsonInput=request.json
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
      "areacode": "000",
      "createAt": "2018-02-26 02:06:08.0",
      "description": "sss",
      "display_name": null,
      "domain_id": "9d0c6e0e71cb4fcd91d939f7f956b3c5",
      "domain_name": "audn_4fadf731-bae8-479c-8f34-71f",
      "email": "",
      "enabled": true,
      "id": "9f99d81af8a243d19c48db7de4e90232",
      "name": "aaa111Test",
      "phone": "",
      "resource_tenant_id": null,
      "roles": [
        {
          "display_name": "Agency Admin",
          "id": "00000000-0000-0000-0000-000000000004",
          "name": "agencyManager"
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
