# ListEnterpriseProjects

Query the quota unit list. Quota units can be displayed on multiple pages and sorted.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.2/enterprise-projects?start=0&limit=10"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|270 times/minute|
|Throughput|20 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.2/enterprise-projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 1 to 1000.
  --name
    optional    string    query    Quota unit name.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --vdc_id
    optional    string    query    VDC ID to which the project belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListEnterpriseProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListEnterpriseProjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "name": "value",
    "start": 1,
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListEnterpriseProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enterprise_projects": [
    {
      "create_at": 1619164655233,
      "description": null,
      "domain_id": "48f67fbd359742d4a2a79a3eb23ff448",
      "domain_name": "domain-1",
      "end_time": 0,
      "id": "9e0197aa-2375-4981-80fd-9f71e9d5d829",
      "name": "ep-1",
      "owner_id": null,
      "owner_name": null,
      "start_time": 0,
      "status": "NORMAL",
      "type": "DEFAULT",
      "vdc_id": "f8d82832-eee1-4ea8-afb7-5cba2d28e99e",
      "vdc_name": "czz-1"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
