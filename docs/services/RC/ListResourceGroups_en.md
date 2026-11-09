# ListResourceGroups

List resource groups. The current user must have the resourcecenter:group:list permission.

- Service: RC (RC)
- API Version: v1
- Request: `GET /v1/resource-center/groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    query    Maximum number of items to return
  --marker
    optional    string    query    Pagination parameter, use the marker returned in the previous request as input to get the current page
```

## Examples

```bash
hcloud RC ListResourceGroups --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  resource_groups.[N].group_id
    string    uuid
  resource_groups.[N].domain_id
    string    -
  resource_groups.[N].group_name
    string    -
  resource_groups.[N].description
    string    -
  resource_groups.[N].created
    string    -
  resource_groups.[N].updated
    string    -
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
  "resource_groups": [
    {
      "create_time": "2024-01-17T09:39:19Z",
      "description": "My first resource group",
      "domain_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "group_name": "Resource Group Name",
      "update_time": "2024-01-17T09:39:19Z"
    },
    {
      "create_time": "2024-01-17T09:39:19Z",
      "description": "My second resource group",
      "domain_id": "0075ed19-59dd-49be-961d-117bb6fbfd34",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f113",
      "group_name": "Resource Group Name 2",
      "update_time": "2024-01-17T09:39:19Z"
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
