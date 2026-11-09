# ListVpnServersByProject

This API is used to query information about all servers of a tenant.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud VPN ListVpnServersByProject --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vpn_servers.[N].id
    string    Specifies a server ID.
  vpn_servers.[N].p2c_vgw_id
    string    Specifies the ID of a P2C VPN gateway.
  vpn_servers.[N].client_cidr
    string    Specifies a client CIDR block.
  vpn_servers.[N].local_subnets.[N]
    array<string>    Specifies the local CIDR block list.
  vpn_servers.[N].client_auth_type
    string    Specifies the client authentication mode.
  vpn_servers.[N].tunnel_protocol
    string    Specifies a tunnel protocol.
  vpn_servers.[N].server_certificate.id
    string    Specifies a certificate ID, which is certificate_id in CCM. After the certificate is deleted from CCM, the certificate ID is empty.
  vpn_servers.[N].server_certificate.name
    string    Specifies a certificate name.
  vpn_servers.[N].server_certificate.issuer
    string    Specifies an issuer.
  vpn_servers.[N].server_certificate.subject
    string    Specifies the body.
  vpn_servers.[N].server_certificate.serial_number
    string    Specifies a serial number.
  vpn_servers.[N].server_certificate.expiration_time
    string    Specifies the expiration time.
  vpn_servers.[N].server_certificate.signature_algorithm
    string    Specifies the signature algorithm of the client CA certificate.
  vpn_servers.[N].server_certificate.source
    string    Certificate source.
  vpn_servers.[N].client_ca_certificates.[N].id
    string    ID
  vpn_servers.[N].client_ca_certificates.[N].name
    string    Specifies a certificate name.
  vpn_servers.[N].client_ca_certificates.[N].issuer
    string    Specifies an issuer.
  vpn_servers.[N].client_ca_certificates.[N].subject
    string    Specifies the body.
  vpn_servers.[N].client_ca_certificates.[N].serial_number
    string    Specifies a serial number.
  vpn_servers.[N].client_ca_certificates.[N].expiration_time
    string    Specifies the expiration time.
  vpn_servers.[N].client_ca_certificates.[N].signature_algorithm
    string    Specifies the signature algorithm of the client CA certificate.
  vpn_servers.[N].client_ca_certificates.[N].created_at
    string    Specifies the creation time.
  vpn_servers.[N].client_ca_certificates.[N].updated_at
    string    Specifies the update time.
  vpn_servers.[N].ssl_options.protocol
    string    Specifies a protocol.
  vpn_servers.[N].ssl_options.port
    integer    Specifies a port.
  vpn_servers.[N].ssl_options.encryption_algorithm
    string    Specifies an encryption algorithm.
  vpn_servers.[N].ssl_options.authentication_algorithm
    string    Specifies an authentication algorithm.
  vpn_servers.[N].ssl_options.is_compressed
    boolean    Specifies whether compression is enabled.
  vpn_servers.[N].dns_servers.[N]
    array<string>    Specifies the DNS servers.
  vpn_servers.[N].idp_name
    string    Identity Provider Name.
  vpn_servers.[N].status
    string    Specifies the server status.
  vpn_servers.[N].created_at
    string    Specifies the creation time.
  vpn_servers.[N].updated_at
    string    Specifies the update time.
  total_count
    integer    Indicates the total number of resources.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  page_info.current_count
    integer    Specifies the number of resources in the list.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0,
  "vpn_servers": [
    {
      "client_auth_type": "string",
      "client_ca_certificates": [
        {
          "created_at": "2023-02-08T02:39:50.032Z",
          "expiration_time": "2023-02-08T02:39:50.032Z",
          "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
          "issuer": "xxxxx",
          "name": "client_ca_8sux3d",
          "serial_number": "5316xxxxxxxxxxxxx6819",
          "signature_algorithm": "SHA256",
          "subject": "C = CN, O = Huawei, CN = XXX",
          "updated_at": "2023-02-08T02:39:50.032Z"
        }
      ],
      "client_cidr": "172.16.0.1/24",
      "created_at": "2023-02-08T02:39:50.032Z",
      "dns_servers": [
        "172.16.1.1",
        "172.16.1.2"
      ],
      "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "idp_name": "string",
      "local_subnets": [
        "172.16.0.0/24",
        "172.16.1.0/24"
      ],
      "p2c_vgw_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "server_certificate": {
        "expiration_time": "2023-02-08T02:39:50.032Z",
        "id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
        "issuer": "xxxxx",
        "name": "vgw_server_certificate1",
        "serial_number": "5316xxxxxxxxxxxxx6819",
        "signature_algorithm": "SHA256",
        "source": "SERVICE_SIGN",
        "subject": "C = CN, O = Huawei, CN = XXX"
      },
      "ssl_options": {
        "authentication_algorithm": "SHA256",
        "encryption_algorithm": "AES-128-GCM",
        "is_compressed": false,
        "port": 443,
        "protocol": "UDP"
      },
      "status": "active",
      "tunnel_protocol": "SSL",
      "updated_at": "2023-02-08T02:39:50.032Z"
    }
  ]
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
