# ListVpnUserGroups

This API is used to query the VPN user group list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud VPN ListVpnUserGroups --cli-profile=profileName --project_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user_groups.[N].id
    string    Specifies a user group ID.
  user_groups.[N].name
    string    Specifies a user group name.
  user_groups.[N].description
    string    Specifies the user group description.
  user_groups.[N].type
    string    Specifies the user group type.
  user_groups.[N].user_number
    integer    Specifies the number of users.
  user_groups.[N].created_at
    string    Specifies the creation time.
  user_groups.[N].updated_at
    string    Specifies the update time.
  total_count
    integer    Indicates the total number of resources.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  page_info.current_count
    integer    Specifies the number of resources in the list.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0,
  "user_groups": [
    {
      "created_at": "2023-02-08T02:39:50.032Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "type": "string",
      "updated_at": "2023-02-08T02:39:50.032Z",
      "user_number": 0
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
### Error response example (HTTP 401)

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
