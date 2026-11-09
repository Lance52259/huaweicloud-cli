# CreateVpnAccessPolicy

This API is used to create a VPN access policy.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies`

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
  --access_policy
    required    string    body    Specifies the access policy request body of vpn.
  --access_policy.dest_ip_cidrs.[N]
    required    array<string>    body    Specifies a destination CIDR block. At least one CIDR block must be specified.
  --access_policy.name
    required    string    body    Specifies the name of an access policy.
  --access_policy.user_group_id
    required    string    body    Specifies the ID of the associated user group.
  --access_policy.description
    optional    string    body    Specifies access policy description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN CreateVpnAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN CreateVpnAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_policy": {
      "description": "string",
      "dest_ip_cidrs": [
        {}
      ],
      "name": "string",
      "user_group_id": "string"
    }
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
hcloud VPN CreateVpnAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  access_policy.id
    string    Specifies the ID of an access policy.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_policy": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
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
