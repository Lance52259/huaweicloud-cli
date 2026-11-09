# ListPermissionVersions

This API is used to get all versions of permissions.

- Service: RAM (RAM)
- API Version: v1
- Request: `GET /v1/permissions/{{permission_id}}/versions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) for temporary security credentials. This parameter is mandatory when you make an API call using temporary security credentials.
  --permission_id
    required    string    path    ID of the RAM managed permission.
  --limit
    optional    integer    query    Maximum number of entries that can be displayed on a page.
  --marker
    optional    string    query    Page marker.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RAM ListPermissionVersions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RAM ListPermissionVersions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "permission_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RAM ListPermissionVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N].id
    string    Permission ID.
  permissions.[N].name
    string    Permission name.
  permissions.[N].resource_type
    string    Resource type to which the permission applies.
  permissions.[N].is_resource_type_default
    boolean    Whether the permission is the default permission for the resource type.
  permissions.[N].created_at
    string    Time when the permission was created.
  permissions.[N].updated_at
    string    Time when the permission was last updated.
  permissions.[N].permission_urn
    string    URN for the permission.
  permissions.[N].permission_type
    string    Permission type, either RAM managed or custom permission.
  permissions.[N].default_version
    boolean    Whether the current version is the default version.
  permissions.[N].version
    integer    Version of the permission.
  permissions.[N].status
    string    Status of the permission.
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
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "permissions": [
    {
      "created_at": "2022-09-19T02:02:18.155Z",
      "default_version": false,
      "id": "string",
      "is_resource_type_default": true,
      "name": "string",
      "permission_type": "string",
      "permission_urn": "string",
      "resource_type": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:02:18.155Z",
      "version": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
