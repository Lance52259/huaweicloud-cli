# ListResourcesBoundToTags

Query the list of resources bound to tags.
```
curl -i -k -H "Content-Type: application/json" -H "Accept:application/json"  -H "x-auth-token:XXXXX" -X POST "https://{endpoint}/rest/tag/v3.0/tags/resources/action"  -d '{ "tags": [{ "key": "xxxx", "value": "XXXX"}],"tags_any": [{ "key": "XXXX","value": "XXXX" }], "region_id": "XXXX","resource_id": "XXXX","resource_name": "XXXX","project_id": "XXXX","resource_type": "XXXX","limit": "10","start": "0","action": "count" }'

```
|SLA Item|Definition|
|-----|-----|
|Request success rate| >= 99.9%|
|Availability|Tier1|
|Data consistency|They are finally consistent. Inconsistency duration is less than 1 minute.|
|Throughput|60 times/minute|
|Throughput|10 times/second|
|TP50 request latency|1500 ms|
|TP99.9 request latency|3000 ms|


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/tag/v3.0/tags/resources/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    required    string    body    Indicates the operation type. Value filter indicates the pagination query. Value count indicates that the total number of data records is queried.Value accurate_query indicates the accurate query.
  --project_id
    required    string    body    Indicates the ID of the project to which the resource instance belongs. The value can contain a maximum of 36 characters.
  --cloud_infra_id
    optional    string    body    Indicates the ID of the resource pool where the resource instance resides. The value can contain a maximum of 36 characters.
  --limit
    optional    string    body    Indicates the maximum number of items displayed on each page. The value can only be a non-negative integer.
  --region_id
    optional    string    body    Indicates the ID of the region where the resource instance resides. The value can contain a maximum of 36 characters.
  --resource_id
    optional    string    body    Indicates the resource ID. The value can contain a maximum of 36 characters.
  --resource_name
    optional    string    body    Indicates the resource name. The default value is a hyphen (-). The value can contain a maximum of 256 characters.
  --resource_type
    optional    string    body    Indicates the resource type, that is, the cloud service ID. The value can contain a maximum of 32 characters.
  --start
    optional    string    body    Indicates the maximum number of data records displayed on each page. The value must be a non-negative integer.
  --tags.[N].id
    optional    string    body    Indicates the tag ID. The value can contain a maximum of 36 characters.
  --tags.[N].key
    optional    string    body    Indicates the tag key, which can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. The value cannot start with two consecutive underscores (_).
  --tags.[N].value
    optional    string    body    Indicates the tag value, which can contain a maximum of 43 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
  --tags_any.[N].id
    optional    string    body    Indicates the tag ID. The value can contain a maximum of 36 characters.
  --tags_any.[N].key
    optional    string    body    Indicates the tag key, which can contain a maximum of 36 characters. Only letters, digits, underscores (_), and hyphens (-) are allowed. The value cannot start with two consecutive underscores (_).
  --tags_any.[N].value
    optional    string    body    Indicates the tag value, which can contain a maximum of 43 characters. Only letters, digits, underscores (_), periods (.), and hyphens (-) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListResourcesBoundToTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListResourcesBoundToTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "value",
    "cloud_infra_id": "value",
    "limit": "value",
    "project_id": "value",
    "region_id": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "start": "value",
    "tags": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ],
    "tags_any": [
      {
        "id": "value",
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListResourcesBoundToTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resources": [
    {
      "cloud_infra_id": "xxxx",
      "project_id": "xxxx",
      "region_id": "xxxx",
      "resource_id": "xxxx",
      "resource_name": "xxxx",
      "resource_type": "xxxx",
      "tags": [
        {
          "key": "xxx",
          "operate_time": "yyyy-MM-dd HH:mm:ss",
          "value": "xxx"
        }
      ]
    }
  ],
  "total": 0
}
```

## Common Error Codes

No built-in error code data for this service.
