# ShowResourceRelations

Specify a resource ID to query its relations with other resources. The current user must have the resourcecenter::listResourceRelation permission.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/resource-relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --resource_id
    required    string    query    Resource ID
  --limit
    optional    integer    query    Maximum number of items to return
  --marker
    optional    string    query    Pagination parameter, use the marker returned in the previous request as input to get the current page
  --related_resource_id
    optional    string    query    Resource ID
  --related_resource_type
    optional    string    query    Related resource type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RC ShowResourceRelations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RC ShowResourceRelations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "related_resource_id": "value",
    "related_resource_type": "value",
    "resource_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RC ShowResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  relations.[N].resource_id
    string    Resource ID
  relations.[N].resource_type
    string    Resource type
  relations.[N].related_resource_type
    string    Related resource type
  relations.[N].related_resource_id
    string    Related resource ID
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
    "current_count": 3,
    "next_marker": null
  },
  "relations": [
    {
      "related_resource_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
      "related_resource_type": "evs.volumes",
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers"
    },
    {
      "related_resource_id": "3813d6d3-ef88-47b1-b343-cdf6390c6dcb",
      "related_resource_type": "vpc.publicips",
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers"
    },
    {
      "related_resource_id": "8cca3002-00af-4812-a853-b7a6fbee06a4",
      "related_resource_type": "vpc.securityGroups",
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers"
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
### Error response example (HTTP 404)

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
