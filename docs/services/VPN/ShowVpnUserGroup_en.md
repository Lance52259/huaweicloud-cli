# ShowVpnUserGroup

This API is used to query a VPN user group.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/groups/{{group_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Specifies a user group ID.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
```

## Examples

```bash
hcloud VPN ShowVpnUserGroup --cli-profile=profileName --project_id=value --group_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies a request ID.
  user_group
    string    Specifies the user group.
  user_group.created_at
    string    Specifies the creation time.
  user_group.description
    string    Specifies the user group description.
  user_group.id
    string    Specifies a user group ID.
  user_group.name
    string    Specifies a user group name.
  user_group.type
    string    Specifies the user group type.
  user_group.updated_at
    string    Specifies the update time.
  user_group.user_number
    integer    Specifies the number of users.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "user_group": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "description": "string",
    "id": "string",
    "name": "string",
    "type": "string",
    "updated_at": "2023-02-08T02:39:50.032Z",
    "user_number": 0
  }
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
