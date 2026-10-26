# ListVDCRoles

Query roles.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://accessip:port/rest/vdc/v3.0/roles"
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
- Request: `GET /rest/vdc/v3.0/roles`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --display_name
    optional    string    query    Display name.The display name can contain 1 to 128 characters.
  --limit
    optional    string    query    Maximum number of records that can be displayed on each page. The default value is 1000.
  --sort_dir
    optional    string    query    Sorting direction.The value can be asc or desc. The default value is asc.
  --sort_key
    optional    string    query    Sorting criterion.The default value is ID.
  --start
    optional    string    query    Indicates the start position for pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --tenant_id
    optional    string    query    For a VDC user, this parameter indicates the ID of the tenant or VDC to which the VDC user belongs. For an agent administrator, this parameter indicates the ID of a tenant or VDC maintained by the agent administrator. For operation administrators and other users, this parameter is not required.
  --tenant_name
    optional    string    query    Indicates the tenant name, which can contain 1 to 64 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVDCRoles --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVDCRoles --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "display_name": "value",
    "limit": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "tenant_id": "value",
    "tenant_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVDCRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "roles": [
    {
      "catalog": null,
      "description": "xxx",
      "display_name": "xxx",
      "flag": null,
      "id": "1c335bfbe8db42b7bc14ba684c8c07c8",
      "is_default": "false",
      "name": "xxx",
      "policy": null,
      "role_type": "1",
      "status": "available",
      "tenant_name": "xxx",
      "third_roles": [],
      "vdc_id": "3712227b-070c-4ca1-b5ba-20ef6011490a"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
