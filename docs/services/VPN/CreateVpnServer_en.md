# CreateVpnServer

This API is used to create a VPN server.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/p2c-vpn-gateways/{{p2c_vgw_id}}/vpn-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Client-Token
    optional    string    header    Specifies an idempotence identifier.
  --p2c_vgw_id
    required    string    path    Specifies the ID of a P2C VPN gateway instance.
  --vpn_server
    required    string    body    Specifies the vpn server.
  --vpn_server.client_cidr
    required    string    body    Specifies a client CIDR block.
  --vpn_server.local_subnets.[N]
    required    array<string>    body    Specifies a local CIDR block list. At least one local CIDR block must be specified.
  --vpn_server.client_auth_type
    optional    string    body    Specifies the client authentication mode.
  --vpn_server.client_ca_certificates.[N].content
    optional    string    body    Specifies the certificate content.
  --vpn_server.client_ca_certificates.[N].name
    optional    string    body    Specifies a certificate name.
  --vpn_server.dns_servers.[N]
    optional    array<string>    body    DNS server list. A maximum of two DNS servers are supported.
  --vpn_server.idp_name
    optional    string    body    Identity Provider Name.
  --vpn_server.server_certificate.id
    optional    string    body    Specifies a certificate ID, which is certificate_id in CCM. This parameter is mandatory when the server certificate source is CCM.
  --vpn_server.server_certificate.source
    optional    string    body    Certificate source
  --vpn_server.ssl_options.encryption_algorithm
    optional    string    body    Specifies an encryption algorithm.
  --vpn_server.ssl_options.is_compressed
    optional    boolean    body    Specifies whether compression is enabled.
  --vpn_server.ssl_options.port
    optional    integer    body    Specifies a port.
  --vpn_server.ssl_options.protocol
    optional    string    body    Specifies a protocol.
  --vpn_server.tunnel_protocol
    optional    string    body    Specifies a tunnel protocol.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN CreateVpnServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN CreateVpnServer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vpn_server": {
      "client_auth_type": "CERT",
      "client_ca_certificates": [
        {
          "content": "-----BEGIN CERTIFICATE-----\nXXXXXXXXXXXXXXXXXXXXXXXXXXX\n-----END CERTIFICATE-----",
          "name": "client_ca_8sux3d"
        }
      ],
      "client_cidr": "172.16.0.1/24",
      "dns_servers": [
        {}
      ],
      "idp_name": "string",
      "local_subnets": [
        {}
      ],
      "server_certificate": {
        "id": "scsxxx9545502xxx",
        "source": "CCM"
      },
      "ssl_options": {
        "encryption_algorithm": "AES-128-GCM",
        "is_compressed": false,
        "port": 443,
        "protocol": "TCP"
      },
      "tunnel_protocol": "SSL"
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
hcloud VPN CreateVpnServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  vpn_server.id
    string    Specifies the ID of a VPN server.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "string",
  "vpn_server": {
    "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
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
