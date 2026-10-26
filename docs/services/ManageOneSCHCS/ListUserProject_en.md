# ListUserProject

This API is used to query resource spaces associated with a user. If a resource space is associated with multiple regions, the region_id, region_name, and region_status fields have no values. In this case, replace the interface address with /rest/vdc/v3.1/users/{user_id}/projects.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/users/02a360946d0c432ead6af207d4221813/projects?start=0&limit=10&rel_projects=true" 
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|300 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/users/{{user_id}}/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    User ID. A string of 1 to 36 characters.
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 10.
  --name
    optional    string    query    Name used for fuzzy search. The value is a string of 1 to 64 characters.
  --project_id
    optional    string    query    Indicates the resource space ID, which can contain 1 to 36 characters.
  --rel_projects
    optional    boolean    query    Indicates the relationship between a user and a resource space.
  --sort_dir
    optional    string    query    Sorting direction .The value can be desc or asc (default).
  --sort_key
    optional    string    query    Sorting criterion.The value can be name (default).
  --start
    optional    string    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --tenant_id
    optional    string    query    Indicates the VDC ID that contains 1 to 36 characters.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListUserProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListUserProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "user_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "project_id": "value",
    "rel_projects": true,
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value",
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListUserProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "description": "",
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": false,
      "id": "badbeb7e028f4de398ae5a1c157a8f4e",
      "level": 1,
      "name": "gwvdc0903",
      "region_id": "",
      "region_name": null,
      "region_status": "",
      "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
      "tenant_name": "gwvdc0903"
    },
    {
      "description": "",
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": true,
      "id": "45c290a4407b4aa8b07a3dbcc6548288",
      "level": 1,
      "name": "project2",
      "region_id": "fm-test",
      "region_name": {
        "en_us": "fm-test",
        "zh_cn": "fm-162_166_7_193"
      },
      "region_status": "normal",
      "tenant_id": "d97e5e2b-be4e-4328-ae9a-28e06c2c1b0f",
      "tenant_name": "gwvdc0903"
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
