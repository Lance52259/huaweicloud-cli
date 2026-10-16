# ShowVpnAccessPolicy

This API is used to query a VPN access policy.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies/{{policy_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    Specifies the ID of a VPN access policy.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
```

## Examples

```bash
hcloud VPN ShowVpnAccessPolicy --cli-profile=profileName --project_id=value --policy_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_policy
    string    Specifies the access policy request body of vpn.
  access_policy.created_at
    string    Specifies the creation time.
  access_policy.description
    string    Specifies access policy description.
  access_policy.dest_ip_cidrs
    array    Specifies the destination CIDR block list.
  access_policy.id
    string    Specifies the ID of an access policy.
  access_policy.name
    string    Specifies the name of an access policy.
  access_policy.type
    string    Access policy type
  access_policy.updated_at
    string    Specifies the update time.
  access_policy.user_group_id
    string    Specifies the ID of the associated user group.
  access_policy.user_group_name
    string    Specifies the name of the associated user group.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_policy": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "description": "string",
    "dest_ip_cidrs": [
      "string"
    ],
    "id": "string",
    "name": "string",
    "type": "string",
    "updated_at": "2023-02-08T02:39:50.032Z",
    "user_group_id": "string",
    "user_group_name": "string"
  },
  "request_id": "string"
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
