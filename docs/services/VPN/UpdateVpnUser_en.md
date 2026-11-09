# UpdateVpnUser

This API is used to modify a VPN user.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/users/{{user_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --user_id
    required    string    path    Specifies a user ID.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --user
    required    string    body    Specifies the vpn user.
  --user.description
    optional    string    body    Specifies the user description.
  --user.static_ip
    optional    string    body    Static client IP address. The value disable indicates that the client IP address is randomly allocated.
  --user.user_group_id
    optional    string    body    Specifies the ID of the user group to which a user belongs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN UpdateVpnUser --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateVpnUser --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "user": {
      "description": "string",
      "static_ip": "string",
      "user_group_id": "string"
    }
  },
  "path": {
    "project_id": "value",
    "user_id": "value",
    "vpn_server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN UpdateVpnUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user.id
    string    Specifies a user ID.
  user.name
    string    Specifies a username.
  user.description
    string    Specifies the user description.
  user.user_group_id
    string    Specifies the ID of the user group to which a user belongs.
  user.user_group_name
    string    Specifies the name of the user group to which a user belongs.
  user.created_at
    string    Specifies the creation time.
  user.updated_at
    string    Specifies the update time.
  user.static_ip
    string    Specifies the static ip address.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "user": {
    "created_at": "2023-02-08T02:39:50.032Z",
    "description": "string",
    "id": "string",
    "name": "string",
    "static_ip": "string",
    "updated_at": "2023-02-08T02:39:50.032Z",
    "user_group_id": "string",
    "user_group_name": "string"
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
