# ExportVpnConnectionPeerConfiguration

Export the configuration file corresponding to the specified VPN connection

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vpn-connection/{{vpn_connection_id}}/peer-configuration/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_connection_id
    required    string    path    Vpn Connection Id
  --model
    required    string    body    Device Model
  --type
    required    string    body    Device Series
  --vendor
    required    string    body    Device Vendor
  --version
    required    string    body    Device Version
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN ExportVpnConnectionPeerConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ExportVpnConnectionPeerConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "model": "value",
    "type": "value",
    "vendor": "value",
    "version": "value"
  },
  "path": {
    "project_id": "value",
    "vpn_connection_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN ExportVpnConnectionPeerConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  peer_config
    string    The CustomerGateway Configuration
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "peer_config": "string",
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
