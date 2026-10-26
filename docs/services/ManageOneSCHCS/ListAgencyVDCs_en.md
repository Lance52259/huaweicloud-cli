# ListAgencyVDCs

Agent administrator query the authorised relation vdc collection of a specified tenant.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/agencies/2ab7110a69b24b91861264b62ab36e23/vdcs?start=0&limit=10"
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
- Request: `GET /rest/vdc/v3.0/agencies/{{user_id}}/vdcs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    User ID. The value is a string of 1 to 36 characters.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 100. The default value is 20.
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field. The value can be name.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAgencyVDCs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAgencyVDCs --skeleton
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
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAgencyVDCs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "vdcs": [
    {
      "create_at": "2018-07-12 14:21:53",
      "description": "1",
      "domain_id": "971eddb2e671429eb2593ea81499a9b3",
      "enabled": "1",
      "id": "f9557ce9-4cbb-4bfd-9b4e-34dd5d5eaa7f",
      "level": "1",
      "modify_at": "2018-07-12 14:21:53",
      "name": "cgmvdc07122",
      "upper_vdc_id": 0
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
