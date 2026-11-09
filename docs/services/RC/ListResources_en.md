# ListResources

Return resources of a specific resource type under the current tenant. The current user must have the resourcecenter::listResourceByType permission. For example, to query ECS cloud servers, the corresponding RC resource type is ecs.cloudservers, where provider is ecs and type is cloudservers.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/provider/{{provider}}/type/{{type}}/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --provider
    required    string    path    Cloud service name
  --type
    required    string    path    Resource type name
  --ep_id
    optional    string    query    Enterprise project ID
  --group_id
    optional    string    query    resource group id
  --limit
    optional    integer    query    Maximum number of items to return
  --marker
    optional    string    query    Pagination parameter, use the marker returned in the previous request as input to get the current page
  --region_id
    optional    string    query    Region ID
  --sort_key
    optional    array    query    sort key list, only createdAt and updatedAt are supported
  --sort_value
    optional    array    query    sort key list, only asc and desc are supported
  --tag
    optional    object    query    Tag
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RC ListResources --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RC ListResources --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "provider": "value",
    "type": "value"
  },
  "query": {
    "ep_id": "value",
    "group_id": "value",
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "sort_key": [
      "value1"
    ],
    "sort_value": [
      "value1"
    ],
    "tag": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RC ListResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resources.[N]
    array<string>    Resource list
  page_info.current_count
    integer    Number of resources on the current page
  page_info.next_marker
    string    Marker for the next page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": null
  },
  "resources": [
    {
      "checksum": "89ca775e88e04b2c200ccbf9e219ad0d7da42e3f446e5c953d443288134eec41",
      "created": "2020-02-21T08:41:05Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "7ffd8564-d88a-4bc9-ab51-d8b79a57d0e6",
      "name": "vpc-489c",
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "project_name": "cn-north-7",
      "properties": {
        "cidr": "192.168.0.0/16",
        "status": "OK"
      },
      "provider": "vpc",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-7",
      "tags": {
        "use": "test"
      },
      "type": "vpcs",
      "updated": "2020-02-21T08:41:05Z"
    },
    {
      "checksum": "db2aad42804951c03a724b7501da9b6b4c14d319dd319d76bb7c658f256a37b0",
      "created": "2020-02-24T08:43:05Z",
      "ep_id": "0",
      "ep_name": "default",
      "id": "b63b33b7-f48c-4048-995b-0445d124a445",
      "name": "VPC_TEST3_20200224163856",
      "project_id": "059b5e0a2500d5552fa1c00adada8c06",
      "project_name": "cn-north-7",
      "properties": {
        "cidr": "192.168.0.0/16",
        "status": "OK"
      },
      "provider": "vpc",
      "provisioning_state": "Succeeded",
      "region_id": "cn-north-7",
      "tags": {
        "use": "test1"
      },
      "type": "vpcs",
      "updated": "2020-08-11T11:55:08Z"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
