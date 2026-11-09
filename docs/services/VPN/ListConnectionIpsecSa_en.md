# ListConnectionIpsecSa

Query the negotiation information of the specified VPN connection network segment based on the connection ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-connection/{{vpn_connection_id}}/ipsec-sa`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_connection_id
    required    string    path    VPN connection ID.
```

## Examples

```bash
hcloud VPN ListConnectionIpsecSa --cli-profile=profileName --project_id=value --vpn_connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  sa_infos.[N].id
    string    ID
  sa_infos.[N].source_ip_cidr
    string    Source IP CIDR
  sa_infos.[N].dest_ip_cidr
    string    Destination IP CIDR
  sa_infos.[N].packets_sent
    number    Packets Sent
  sa_infos.[N].packets_recv
    number    Packets Received
  sa_infos.[N].traffic_sent
    number    Traffic Sent (Byte)
  sa_infos.[N].traffic_recv
    number    Traffic Received (Byte)
  sa_infos.[N].collected_at
    string    Data Collection Time
  request_id
    string    request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "sa_infos": [
    {
      "collected_at": "string",
      "dest_ip_cidr": "string",
      "id": "string",
      "packets_recv": 0,
      "packets_sent": 0,
      "source_ip_cidr": "string",
      "traffic_recv": 0,
      "traffic_sent": 0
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
