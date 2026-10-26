# ListVDCProjects

This API is used to query resource spaces in a specific VDC. If a resource space is associated with multiple regions, the region_id, region_name, and region_status fields have no values. In this case, replace the interface address with /rest/vdc/v3.1/vdcs/{vdc_id}/projects.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs/113f4394-2f54-472f-b03f-aacbd98f9cb4/projects"
```

|SLA Item|Definition|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|600 times/minute|
|Throughput|80 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/vdc/v3.0/vdcs/{{vdc_id}}/projects`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --vdc_id
    required    string    path    VDC ID,A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --limit
    optional    string    query    Maximum number of items displayed on each page. The value ranges from 0 to 1000.
  --name
    optional    string    query    Name used for fuzzy search. The name is a string of 1 to 64 characters that contain digits, letters, and underscores (_).
  --region_id
    optional    string    query    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).
  --sort_dir
    optional    string    query    Sort direction, value range asc, desc.
  --sort_key
    optional    string    query    Sorting field. The value can only be name.
  --start
    optional    string    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVDCProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVDCProjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "vdc_id": "value"
  },
  "query": {
    "limit": "value",
    "name": "value",
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVDCProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "projects": [
    {
      "domain_id": "40f25e72939646838a1b62846d564b9b",
      "enabled": false,
      "id": "badbeb7e028f4de398ae5a1c157a8f4e",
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
