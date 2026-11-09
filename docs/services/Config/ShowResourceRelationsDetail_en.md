# ShowResourceRelationsDetail

This API is used to query the relationship between a resource and other resources by the resource ID. The relationship direction can be **in** or **out**. An IAM user needs to have the **rms:resources:getRelation** permissions to call this API. Resource relationships depend on enabling resource recorder.

- Service: Config (Config)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/all-resources/{{resource_id}}/relations`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --resource_id
    required    string    path    Specifies the resource ID.
  --direction
    required    string    query    Specifies the direction of a resource relationship.
  --limit
    optional    integer    query    Specifies the maximum number of records to return.
  --marker
    optional    string    query    Specifies the pagination parameter. You can use the marker value returned in the previous request as the number of the first page of records to return in this request.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Config ShowResourceRelationsDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Config ShowResourceRelationsDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value",
    "resource_id": "value"
  },
  "query": {
    "direction": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Config ShowResourceRelationsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  relations.[N].relation_type
    string    Specifies the relationship type.
  relations.[N].from_resource_type
    string    Specifies the type of the source resource.
  relations.[N].to_resource_type
    string    Specifies the type of the destination resource.
  relations.[N].from_resource_id
    string    Specifies the source resource ID.
  relations.[N].to_resource_id
    string    Specifies the destination resource ID.
  page_info.current_count
    integer    Specifies the resource quantity on the current page.
  page_info.next_marker
    string    Specifies the marker value of the next page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 5,
    "next_marker": null
  },
  "relations": [
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isAttachedTo",
      "to_resource_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
      "to_resource_type": "evs.volumes"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "contains",
      "to_resource_id": "3813d6d3-ef88-47b1-b343-cdf6390c6dcb",
      "to_resource_type": "vpc.publicips"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isAssociatedWith",
      "to_resource_id": "8cca3002-00af-4812-a853-b7a6fbee06a4",
      "to_resource_type": "vpc.securityGroups"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isAttachedTo",
      "to_resource_id": "f4a107eb-4c6d-4dc8-88d8-de337923956f",
      "to_resource_type": "evs.volumes"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isContainedIn",
      "to_resource_id": "ff13d70d-17e5-4ec8-945a-c874e0db99d3",
      "to_resource_type": "vpc.vpcs"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
