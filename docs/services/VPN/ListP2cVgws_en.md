# ListP2cVgws

This API is used to query the P2C VPN gateway list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
hcloud VPN ListP2cVgws --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  p2c_vpn_gateways
    array    Specifies gateway information.
  p2c_vpn_gateways.admin_state_up
    boolean    Indicates whether a P2C VPN gateway is frozen.
  p2c_vpn_gateways.applied_at
    string    Specifies the apply time.
  p2c_vpn_gateways.availability_zone_ids
    array    Specifies the list of AZs.
  p2c_vpn_gateways.connect_subnet
    string    Specifies the ID of the VPC subnet used by a P2C VPN gateway
  p2c_vpn_gateways.created_at
    string    Specifies the creation time.
  p2c_vpn_gateways.current_connection_number
    integer    Specifies the number of current client connections.
  p2c_vpn_gateways.eip
    string    Specifies the eip info.
  p2c_vpn_gateways.eip.bandwidth_billing_info
    string    Specifies bandwidth order information.
  p2c_vpn_gateways.eip.bandwidth_id
    string    Specifies the bandwidth ID.
  p2c_vpn_gateways.eip.bandwidth_name
    string    Specifies the bandwidth name.
  p2c_vpn_gateways.eip.bandwidth_size
    integer    Specifies the bandwidth, in Mbit/s. If **flavor** is set to **Professional1**, the value cannot be greater than 300.
  p2c_vpn_gateways.eip.charge_mode
    string    Specifies whether the billing is based on traffic or bandwidth.
     Specifies whether the EIP is billed by traffic or fixed bandwidth.
  p2c_vpn_gateways.eip.id
    string    Specifies an EIP ID.
  p2c_vpn_gateways.eip.ip_address
    string    Specifies a public IPv4 address.
  p2c_vpn_gateways.eip.ip_billing_info
    string    Specifies the EIP order information.
    This parameter is available only for yearly/monthly EIPs.
  p2c_vpn_gateways.eip.ip_version
    integer    Specifies the EIP version.
     The value can only be **4**.
  p2c_vpn_gateways.eip.share_type
    string    Specifies a bandwidth type.
     **WHOLE** indicates shared bandwidth. **PER** indicates exclusive bandwidth.
  p2c_vpn_gateways.eip.type
    string    Specifies the EIP type.
     The value can be **5_bgp** (dynamic BGP) or **5_sbgp** (static BGP).
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai1: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp and 5_sbgp
     CN-Hong Kong: 5_bgp
     AP-Bangkok: 5_bgp
     AP-Singapore: 5_bgp
     AF-Johannesburg: 5_bgp
     CN Southwest-Guiyang1: 5_bgp and 5_sbgp
     CN North-Beijing4: 5_bgp and 5_sbgp
     LA-Santiago: 5_bgp
     LA-Sao Paulo1: 5_bgp
     LA-Mexico City1: 5_bgp
     LA-Buenos Aires1: 5_bgp
     LA-Lima1: 5_bgp
     LA-Santiago2: 5_bgp
    The configured value must be supported by the system.
  p2c_vpn_gateways.enterprise_project_id
    string    Specifies the ID of an enterprise project.
  p2c_vpn_gateways.flavor
    string    Specifies the specification of a P2C VPN gateway.
  p2c_vpn_gateways.frozen_effect
    integer    Indicates whether a P2C VPN gateway can be deleted after being frozen. Value 0 indicates that the P2C VPN gateway is not frozen. Value 1 indicates that the P2C VPN gateway can be deleted after being frozen. Value 2 indicates that the P2C VPN gateway cannot be deleted after being frozen.
  p2c_vpn_gateways.id
    string    Specifies the ID of a P2C VPN gateway.
  p2c_vpn_gateways.max_connection_number
    integer    Specifies the maximum number of concurrent client connections.
  p2c_vpn_gateways.name
    string    Specifies the name of a P2C VPN gateway.
  p2c_vpn_gateways.order_id
    string    Specifies an order ID.
  p2c_vpn_gateways.status
    string    Specifies the status of a P2C VPN gateway.
  p2c_vpn_gateways.tags
    array    Specifies a tag.
  p2c_vpn_gateways.tags.key
    string    Specifies a tag key.
  p2c_vpn_gateways.tags.value
    string    Specifies a tag value.
  p2c_vpn_gateways.updated_at
    string    Specifies the update time.
  p2c_vpn_gateways.upgrade_info
    string    Specifies the upgrade information.
  p2c_vpn_gateways.version
    string    Specifies the VPN gateway version.
  p2c_vpn_gateways.vpc_id
    string    Specifies the ID of the VPC to which a P2C VPN gateway connects.
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  request_id
    string    Specifies a request ID.
  total_count
    integer    Indicates the total number of resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "p2c_vpn_gateways": [
    {
      "admin_state_up": true,
      "applied_at": "string",
      "availability_zone_ids": [
        "string"
      ],
      "connect_subnet": "string",
      "created_at": "string",
      "current_connection_number": 0,
      "eip": {
        "bandwidth_billing_info": "string",
        "bandwidth_id": "cff40e5e-4473-4b1e-95f2-7366077bf097",
        "bandwidth_name": "string",
        "bandwidth_size": 0,
        "charge_mode": "traffic",
        "id": "f1469b4a-df0b-4a98-a538-bb7de91cf493",
        "ip_address": "192.168.9.8",
        "ip_billing_info": "billinginfo",
        "ip_version": 0,
        "share_type": "PER",
        "type": "5_telcom"
      },
      "enterprise_project_id": "string",
      "flavor": "string",
      "frozen_effect": 0,
      "id": "string",
      "max_connection_number": 0,
      "name": "string",
      "order_id": "string",
      "status": "string",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string",
      "upgrade_info": "ready",
      "version": "string",
      "vpc_id": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0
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
