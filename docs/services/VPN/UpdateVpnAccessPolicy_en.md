# UpdateVpnAccessPolicy

This API is used to modify a VPN access policy.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies/{{policy_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy_id
    required    string    path    Specifies the ID of a VPN access policy.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --access_policy
    required    string    body    Specifies the access policy request body of vpn.
  --access_policy.description
    optional    string    body    Specifies access policy description.
  --access_policy.dest_ip_cidrs.[N]
    optional    array<string>    body    Specifies a destination CIDR block. At least one CIDR block must be specified.
  --access_policy.name
    optional    string    body    Specifies the name of an access policy.
  --access_policy.user_group_id
    optional    string    body    Specifies the ID of the associated user group.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN UpdateVpnAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateVpnAccessPolicy --skeleton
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
    "policy_id": "value",
    "project_id": "value",
    "vpn_server_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN UpdateVpnAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_policy.id
    string    Specifies the ID of an access policy.
  access_policy.name
    string    Specifies the name of an access policy.
  access_policy.type
    string    Access policy type
  access_policy.user_group_id
    string    Specifies the ID of the associated user group.
  access_policy.user_group_name
    string    Specifies the name of the associated user group.
  access_policy.description
    string    Specifies access policy description.
  access_policy.dest_ip_cidrs.[N]
    array<string>    Specifies the destination CIDR block list.
  access_policy.created_at
    string    Specifies the creation time.
  access_policy.updated_at
    string    Specifies the update time.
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
