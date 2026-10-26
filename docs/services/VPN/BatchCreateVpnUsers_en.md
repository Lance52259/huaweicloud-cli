# BatchCreateVpnUsers

Creating P2C VPN users in batches

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/users/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Specifies an idempotence identifier.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --users.[N].name
    required    string    body    Specifies the user name.
  --users.[N].password
    required    string    body    Specifies the user password.
  --users.[N].description
    optional    string    body    Specifies the user description. The value is a string of 0 to 64 characters, including letters, digits, and underscores.
  --users.[N].static_ip
    optional    string    body    Specifies the static ip address.
  --users.[N].user_group_name
    optional    string    body    Specifies the user group ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN BatchCreateVpnUsers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN BatchCreateVpnUsers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "users": [
      {
        "description": "value",
        "name": "value",
        "password": "value",
        "static_ip": "value",
        "user_group_name": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vpn_server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN BatchCreateVpnUsers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  invalid_users
    array    Specifies the iist of abnormal users.
  invalid_users.cause
    string    Specifies the failure cause
  invalid_users.description
    string    Specifies the user description. The value is a string of 0 to 64 characters, including letters, digits, and underscores.
  invalid_users.name
    string    Specifies the user name.
  invalid_users.static_ip
    string    Specifies the static ip address.
  invalid_users.user_group_name
    string    Specifies the user group name.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "invalid_users": [
    {
      "cause": "string",
      "description": "string",
      "name": "string",
      "static_ip": "string",
      "user_group_name": "string"
    }
  ],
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
