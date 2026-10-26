# ListAgencyUserRoles

Query roles assigned to agent maintenance relationships of agent administrators.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET  "https://ip:port/rest/vdc/v3.0/agencies/users/2ab7110a69b24b91861264b62ab36e23/roles"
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
- Request: `GET /rest/vdc/v3.0/agencies/users/{{user_id}}/roles`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    User ID. The value is a string of 1 to 36 characters.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 1000. The default value is 20.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --target_ids.[N]
    optional    array<string>    query    Object ID list. The maximum length of the list is 100.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAgencyUserRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAgencyUserRoles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "limit": 1,
    "start": 1,
    "target_ids.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAgencyUserRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "roles": [
    {
      "assign_type": "AgencyDomain",
      "description": "Tenant Administrator (Exclude IAM)",
      "description_cn": "Tenant Administrator (Exclude IAM)",
      "display_name": "Tenant Administrator",
      "domain_id": "4bfcab64f66e404cac043311944e75cd",
      "domain_name": "domainName",
      "id": "fa163e258f6fdf4a0ac2d5b45e3168d1",
      "inherit": true,
      "name": "te_admin",
      "target_id": "4bfcab64f66e404cac043311944e75cd",
      "target_name": "domainName"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
