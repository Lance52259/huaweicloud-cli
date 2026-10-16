# ListVpnUsers

This API is used to query the VPN user list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/users`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
hcloud VPN ListVpnUsers --cli-profile=profileName --project_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  request_id
    string    Specifies a request ID.
  total_count
    integer    Indicates the total number of resources.
  users
    array    Specifies the user list information.
  users.created_at
    string    Specifies the creation time.
  users.description
    string    Specifies the user description.
  users.id
    string    Specifies a user ID.
  users.name
    string    Specifies a username.
  users.static_ip
    string    Specifies the static ip address.
  users.updated_at
    string    Specifies the update time.
  users.user_group_id
    string    Specifies the ID of the user group to which a user belongs.
  users.user_group_name
    string    Specifies the name of the user group to which a user belongs.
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
  "users": [
    {
      "created_at": "2023-02-08T02:39:50.032Z",
      "description": "string",
      "id": "string",
      "name": "string",
      "static_ip": "string",
      "updated_at": "2023-02-08T02:39:50.032Z",
      "user_group_id": "string",
      "user_group_name": "string"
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
