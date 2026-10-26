# ListResourceRecords

Track the full life cycle of resources and query the tenant resource change history.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/resource-lifecycle/v3.0/records/resource/{resource_id}?project_id={project_id}&limit={limit}&start={start}
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/resource-lifecycle/v3.0/records/resource/{{resource_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --resource_id
    required    string    path    Indicates the resource ID. The ID can contain a maximum of 64 characters.
  --limit
    required    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --project_id
    required    string    query    Indicates the Resource Set ID. The ID can contain a maximum of 36 characters.
  --start
    required    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000. The default value is 0.
  --cloud_infra_id
    optional    string    query    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --region_id
    optional    string    query    region id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListResourceRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListResourceRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "resource_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "project_id": "value",
    "region_id": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListResourceRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "cloud_infra_id": "2k9dj28oo2182adk12ldld234r44h877",
      "operate_time": "2017-07-27 10:11:52",
      "operate_type": "apply",
      "operator_id": "vdcuser008",
      "operator_name": "vdcuser008",
      "order_id": "2k9dj28oo2182adk12ldld234r44h89f",
      "resource_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "resource_name": "resourceName",
      "resource_orgin": "moorderservice",
      "resource_owner": "vdcuser008",
      "resource_specification": {
        "CPU": "4",
        "memory": "8"
      }
    },
    {
      "cloud_infra_id": "2k9dj28oo2182adk12ldld234r44h877",
      "operate_time": "2017-07-27 11:11:52",
      "operate_type": "apply",
      "operator_id": "vdcuser009",
      "operator_name": "vdcuser009",
      "order_id": "2k9dj28oo2182adk12ldld234r44h89g",
      "resource_id": "64f74bf0-486c-4bfb-9f4a-71992addfcf2",
      "resource_name": "resourceName2",
      "resource_orgin": "moorderservice",
      "resource_owner": "vdcuser009",
      "resource_specification": {
        "CPU": "4",
        "memory": "8"
      }
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
