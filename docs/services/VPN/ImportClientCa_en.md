# ImportClientCa

This API is used to import a client CA certificate.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/client-ca-certificates`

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
  --client_ca_certificate.content
    required    string    body    Specifies the content.
  --client_ca_certificate.name
    optional    string    body    Specifies a certificate name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN ImportClientCa --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ImportClientCa --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "client_ca_certificate": {
      "content": "-----BEGIN CERTIFICATE-----\nXXXXXXXXXXXXXXXXXXXXXXXXXXX\n-----END CERTIFICATE-----",
      "name": "client_ca_8sux3d"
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
hcloud VPN ImportClientCa --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  client_ca_certificate.id
    string    ID
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "client_ca_certificate": {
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
