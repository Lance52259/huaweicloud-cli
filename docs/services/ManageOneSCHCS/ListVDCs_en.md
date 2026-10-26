# ListVDCs

Query the VDC list by region. You can also query the lower-level VDC list by page or ranking.

call the sample for curl:
```
curl -i -H "Accept: application/json" -H "x-auth-token: ******" -X GET "https://ip:port/rest/vdc/v3.0/vdcs?start=0&limit=10"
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
- Request: `GET /rest/vdc/v3.0/vdcs`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --az_id
    optional    string    query    Availability zone ID that contains 1 to 128 characters.
  --contain_manager
    optional    boolean    query    Contain manager or not.
  --domain_id
    optional    string    query    Domain ID,the ID contains 1 to 64 characters.
  --end_time
    optional    string    query    End time for query. The time format example is 2017-12-20 08:34:26.
  --is_domain
    optional    string    query    Indicates Whether the tenant. 1 is true. 0 is false.
  --level
    optional    integer    query    VDC level,The value ranges from 1 to 5.
  --limit
    optional    integer    query    Maximum number of items displayed on each page. The value ranges from 0 to 1000.
  --name
    optional    string    query    Indicates the VDC name, which can contain 0 to 128 characters.
  --query_name
    optional    string    query    Indicates the name of the filtering field.
  --query_value
    optional    string    query    Indicates the value of the filtering field.
  --region_id
    optional    string    query    Region ID. A string of 1 to 32 characters that contain digits, letters, and hyphens (-).
  --sort_dir
    optional    string    query    Sorting direction. The value can be asc or desc.
  --sort_key
    optional    string    query    Sorting field. The value can be create_at or name.
  --start
    optional    integer    query    Start page of the pagination query. The value ranges from 0 to 2147483647. The default value is 0.
  --start_time
    optional    string    query    Start time for query. The time format example is 2017-12-20 08:34:26.
  --tag
    optional    string    query    Tenant type.
  --upper_vdc_id
    optional    string    query    Upper-level VDC ID. A string of 1 to 36 characters that contain lowercase letters, digits, and hyphens (-).
  --used
    optional    boolean    query    Indicates whether to query the ECS/EVS usage.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListVDCs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListVDCs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "az_id": "value",
    "contain_manager": true,
    "domain_id": "value",
    "end_time": "value",
    "is_domain": "value",
    "level": 1,
    "limit": 1,
    "name": "value",
    "query_name": "value",
    "query_value": "value",
    "region_id": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": 1,
    "start_time": "value",
    "tag": "value",
    "upper_vdc_id": "value",
    "used": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListVDCs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 67,
  "vdcs": [
    {
      "az_id": null,
      "create_at": 1704704087000,
      "create_user_id": "17f9a5d6f5834b6488a8dd96978340e2",
      "create_user_name": "bss_admin",
      "description": null,
      "domain_id": "3017a9fca36a4077b62125d0378da6a6",
      "domain_name": "domain_th",
      "ecs_used": 0,
      "enabled": true,
      "enterprise_id": null,
      "enterprise_project_id": null,
      "evs_used": 0,
      "extra": "{\"manager\":\"\",\"phone\":\"\",\"email\":\"\"}",
      "id": "c5fc2d57-fc6f-47ae-96cc-fed856314e98",
      "idp_name": null,
      "ldap_id": null,
      "level": 1,
      "name": "domain_th",
      "project_count": 0,
      "region_id": null,
      "tag": "vdc",
      "third_id": null,
      "third_type": "0",
      "top_vdc_id": "c5fc2d57-fc6f-47ae-96cc-fed856314e98",
      "upper_vdc_id": "0",
      "upper_vdc_name": null,
      "utc_create_at": "2024-01-08 08:54:47.0"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
