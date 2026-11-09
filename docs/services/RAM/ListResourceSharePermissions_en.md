# ListResourceSharePermissions

This API is used to get the details of RAM managed permissions associated with a resource share.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/resource-shares/{{resource_share_id}}/associated-permissions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --resource_share_id
    required    string    path    ID of the resource share.
  --limit
    optional    integer    query    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    query    Page marker.
  --permission_name
    optional    string    query    Name of the RAM managed permission.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM ListResourceSharePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM ListResourceSharePermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "resource_share_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "permission_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM ListResourceSharePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  associated_permissions.[N].permission_id
    string    Permission ID.
  associated_permissions.[N].permission_name
    string    Name of the RAM managed permission.
  associated_permissions.[N].resource_type
    string    Resource type to which the permission applies.
  associated_permissions.[N].status
    string    Status of the permission.
  associated_permissions.[N].created_at
    string    Time when the permission was created.
  associated_permissions.[N].updated_at
    string    Time when the permission was last updated.
  page_info.previous_marker
    string    Marker of the previous page.
  page_info.next_marker
    string    Marker of the next page.
  page_info.current_count
    integer    Number of pages.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "associated_permissions": [
    {
      "created_at": "2022-09-19T02:12:30.736Z",
      "permission_id": "string",
      "permission_name": "string",
      "resource_type": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:12:30.736Z"
    }
  ],
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
