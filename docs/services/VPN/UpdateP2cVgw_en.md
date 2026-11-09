# UpdateP2cVgw

This API is used to update a P2C VPN gateway with a specified ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `PUT /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --p2c_vgw_id
    required    string    path    Specifies the ID of a P2C VPN gateway instance.
  --p2c_vpn_gateway
    required    string    body    Specifies the p2c vpn gateway.
  --p2c_vpn_gateway.eip_id
    optional    string    body    Specifies an EIP ID. This EIP will be bound to a P2C VPN gateway. Before binding a new EIP, you need to unbind the current EIP.
  --p2c_vpn_gateway.name
    optional    string    body    Specifies the name of a P2C VPN gateway. The value is a string of 1 to 64 characters, including letters, digits, and underscores (_).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN UpdateP2cVgw --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN UpdateP2cVgw --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "p2c_vpn_gateway": {
      "eip_id": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
      "name": "string"
    }
  },
  "path": {
    "p2c_vgw_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN UpdateP2cVgw --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  p2c_vpn_gateway
    string    Specifies the p2c vpn gateway.
  p2c_vpn_gateway.id
    string    Specifies the ID of a P2C VPN gateway.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "p2c_vpn_gateway": {
    "id": "string"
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
