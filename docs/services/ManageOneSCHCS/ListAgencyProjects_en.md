# ListAgencyProjects

Agent administrator query the project collection of a specified tenant.
This API has been discarded. It can be replaced by GET /rest/vdc/v3.1/agencies/projects.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/agencies/projects?start=0&limit=10&domain_id=xxx"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|240 times/minute|
|Throughput|30 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/agencies/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    query    Domain ID that contains 1 to 36 characters.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 1000. The default value is 20.The value ranges from 1 to 2147483647 during parameter verification.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field. The value can be name.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAgencyProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAgencyProjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "domain_id": "value",
    "limit": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAgencyProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "description": "first",
      "display_name": "xxx",
      "domain_id": "06f9793e5cea464a8d67b71cbc1241c4",
      "enabled": true,
      "id": "010faa49f7de4286a225e9e941d72510",
      "name": "gwproject1510829583",
      "region_id": "cn-global-1",
      "region_name": {
        "en_us": "cn-global-1",
        "zh_cn": "cn-global-1"
      },
      "region_status": "normal",
      "tenant_id": "8b12291f-f503-4340-b587-75ef82170153",
      "tenant_name": "gwtenant1110580136"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
