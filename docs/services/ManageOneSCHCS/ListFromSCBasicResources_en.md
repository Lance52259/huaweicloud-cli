# ListFromSCBasicResources

Query the resource list.

The following is an example of curl invoking:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:XXXX" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/resource-lifecycle/v3.0/records/basic-resource?resource_type=ecs
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/resource-lifecycle/v3.0/records/basic-resource`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates a language information.
  --resource_type
    required    string    query    resource type.
  --application_id
    optional    string    query    application id.
  --cloud_infra_id
    optional    string    query    Indicates the resource pool ID.The ID can contain a maximum of 64 characters.
  --enterprise_project_id
    optional    string    query    enterprise project id.
  --limit
    optional    integer    query    Indicates number of records on a page, The maximum value is 100.
  --region_id
    optional    string    query    region id.
  --resource_id
    optional    string    query    resource id.
  --resource_name
    optional    string    query    resource name.
  --resource_status
    optional    string    query    Indicates the resource status.
  --start
    optional    integer    query    Indicates the start position for the pagination query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListFromSCBasicResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListFromSCBasicResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "application_id": "value",
    "cloud_infra_id": "value",
    "enterprise_project_id": "value",
    "limit": 1,
    "region_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_status": "value",
    "resource_type": "value",
    "start": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListFromSCBasicResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "application_name_list": [
        "xx",
        "xxx"
      ],
      "enterprise_project_id": "",
      "enterprise_project_name": "",
      "region_id": "",
      "resource_id": "",
      "resource_name": "",
      "resource_type": "",
      "vdc_name": ""
    }
  ],
  "total": 10
}
```

## Common Error Codes

No built-in error code data for this service.
