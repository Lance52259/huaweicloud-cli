# ListVgws

This API is used to query the VPN gateway list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-gateways`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies an enterprise project ID.
  --vgw_id
    optional    string    query    Specifies a VPN gateway ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN ListVgws --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ListVgws --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "vgw_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN ListVgws --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies a request ID.
  vpn_gateways
    array    Specifies gateway information.
  vpn_gateways.access_private_ip_1
    string    Specifies private IP address 1 of a private VPN gateway. Set this parameter if a private VPN gateway needs to use specified IP addresses. In active/standby gateway mode, the specified IP address is the active IP address. In active-active gateway mode, the specified IP address is active IP address 1.
  vpn_gateways.access_private_ip_2
    string    Specifies private IP address 2 of a private VPN gateway. Set this parameter if a private VPN gateway needs to use specified IP addresses. In active/standby gateway mode, the specified IP address is the standby IP address. In active-active gateway mode, the specified IP address is active IP address 2.
  vpn_gateways.access_subnet_id
    string    Specifies the ID of the subnet in the access VPC used by the VPN gateway.
  vpn_gateways.access_vpc_id
    string    Specifies the ID of the access VPC used by the VPN gateway. When this parameter is not set, the value of **vpc_id** is used by default.
  vpn_gateways.applied_at
    string    Specifies the apply time.
  vpn_gateways.attachment_type
    string    Specifies the association mode.
  vpn_gateways.availability_zone_ids
    array    Specifies the AZ list.
  vpn_gateways.bgp_asn
    integer    Specifies the BGP AS number.
  vpn_gateways.certificate_id
    string    Specifies the ID of certificate.
  vpn_gateways.connect_subnet
    string    Specifies the ID of the VPC subnet used by the VPN gateway.
  vpn_gateways.connection_number
    integer    Specifies the maximum number of VPN connections that can be created.
  vpn_gateways.created_at
    string    Specifies the creation time.
  vpn_gateways.eip1
    string    Specifies dual-active VPN gateway indicates the use of the first EIP, while the active/standby mode gateway indicates the primary EIP.
  vpn_gateways.eip1.bandwidth_billing_info
    string    Specifies the bandwidth order information.
  vpn_gateways.eip1.bandwidth_id
    string    Specifies the bandwidth ID.
  vpn_gateways.eip1.bandwidth_name
    string    Specifies the bandwidth name.
  vpn_gateways.eip1.bandwidth_size
    integer    Specifies the bandwidth
  vpn_gateways.eip1.charge_mode
    string    Specifies whether the billing is based on traffic or bandwidth.
     Value range:
     **bandwidth**: billed by bandwidth
     **traffic**: billed by traffic
     **95peak_plus**: billed by 95th percentile bandwidth (enhanced)
  vpn_gateways.eip1.id
    string    Specifies an EIP ID.
  vpn_gateways.eip1.ip_address
    string    Specifies a public IPv4 address.
  vpn_gateways.eip1.ip_billing_info
    string    Specifies the EIP order information.
    This parameter is available only for yearly/monthly EIPs.
  vpn_gateways.eip1.ip_version
    integer    Specifies the EIP version.
     The value can only be **4**.
  vpn_gateways.eip1.share_type
    string    Specifies a bandwidth type.
     **WHOLE** indicates shared bandwidth. **PER** indicates exclusive bandwidth.
  vpn_gateways.eip1.type
    string    Specifies the EIP type.
     The value can be **5_bgp** (dynamic BGP) or **5_sbgp** (static BGP).
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai1: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp and 5_sbgp
     China-Hong Kong: 5_bgp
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
  vpn_gateways.eip2
    string    Specifies dual-active VPN gateway indicates the use of the first EIP, while the active/standby mode gateway indicates the utilized EIP.
  vpn_gateways.eip2.bandwidth_billing_info
    string    Specifies the bandwidth order information.
  vpn_gateways.eip2.bandwidth_id
    string    Specifies the bandwidth ID.
  vpn_gateways.eip2.bandwidth_name
    string    Specifies the bandwidth name.
  vpn_gateways.eip2.bandwidth_size
    integer    Specifies the bandwidth
  vpn_gateways.eip2.charge_mode
    string    Specifies whether the billing is based on traffic or bandwidth.
     Value range:
     **bandwidth**: billed by bandwidth
     **traffic**: billed by traffic
     **95peak_plus**: billed by 95th percentile bandwidth (enhanced)
  vpn_gateways.eip2.id
    string    Specifies an EIP ID.
  vpn_gateways.eip2.ip_address
    string    Specifies a public IPv4 address.
  vpn_gateways.eip2.ip_billing_info
    string    Specifies the EIP order information.
    This parameter is available only for yearly/monthly EIPs.
  vpn_gateways.eip2.ip_version
    integer    Specifies the EIP version.
     The value can only be **4**.
  vpn_gateways.eip2.share_type
    string    Specifies a bandwidth type.
     **WHOLE** indicates shared bandwidth. **PER** indicates exclusive bandwidth.
  vpn_gateways.eip2.type
    string    Specifies the EIP type.
     The value can be **5_bgp** (dynamic BGP) or **5_sbgp** (static BGP).
     CN South-Guangzhou: 5_bgp and 5_sbgp
     CN East-Shanghai1: 5_bgp and 5_sbgp
     CN East-Shanghai2: 5_bgp and 5_sbgp
     CN North-Beijing1: 5_bgp and 5_sbgp
     China-Hong Kong: 5_bgp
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
  vpn_gateways.enterprise_project_id
    string    Specifies an enterprise project ID.
  vpn_gateways.er_attachment_id
    string    Specifies the ID of the enterprise router associated with the VPN gateway.
  vpn_gateways.er_id
    string    Specifies the ID of the enterprise router instance to which the VPN gateway connects.
  vpn_gateways.flavor
    string    Specifies the specification of the VPN gateway.
  vpn_gateways.ha_mode
    string    Specifies the HA mode.
  vpn_gateways.id
    string    Specifies a VPN gateway ID.
  vpn_gateways.ip_version
    string    Specifies the ip protocol version of the VPN gateway
  vpn_gateways.local_subnets
    array    Specifies the local subnet.
  vpn_gateways.local_subnets_v6
    array    Specifies the local ipv6 subnet.
  vpn_gateways.name
    string    Specifies a VPN gateway name.
  vpn_gateways.network_type
    string    Specifies the network type of the VPN gateway. The default value is **public**.
  vpn_gateways.policy_template
    string    Specifies the policy template.
  vpn_gateways.policy_template.ike_policy
    string    Specifies the ike policy.
  vpn_gateways.policy_template.ike_policy.authentication_algorithm
    string    Specifies the authentication algorithm.
  vpn_gateways.policy_template.ike_policy.dh_group
    string    Specifies a DH group.
  vpn_gateways.policy_template.ike_policy.encryption_algorithm
    string    Specifies the encryption algorithm.
  vpn_gateways.policy_template.ike_policy.lifetime_seconds
    integer    Specifies the SA lifetime. IKE SAs are automatically updated when their lifetime expires.
  vpn_gateways.policy_template.ipsec_policy
    string    Specifies the ipsec policy.
  vpn_gateways.policy_template.ipsec_policy.authentication_algorithm
    string    Specifies the authentication algorithm.
  vpn_gateways.policy_template.ipsec_policy.encryption_algorithm
    string    Specifies the encryption algorithm.
  vpn_gateways.policy_template.ipsec_policy.lifetime_seconds
    integer    Specifies the lifetime of a tunnel established over an IPsec connection.
  vpn_gateways.policy_template.ipsec_policy.pfs
    string    Specifies a DH group.
  vpn_gateways.public_border_group
    string    Specifies the public border group.
  vpn_gateways.status
    string    Specifies the VPN gateway status.
  vpn_gateways.supported_features
    array    Specifies the feature to which a gateway can supported
  vpn_gateways.supported_flavors
    array    Specifies the specification to which a gateway can be upgraded.
  vpn_gateways.tags
    array    Specifies a tag.
  vpn_gateways.tags.key
    string    Specifies a tag key.
  vpn_gateways.tags.value
    string    Specifies a tag value.
  vpn_gateways.updated_at
    string    Specifies the update time.
  vpn_gateways.upgrade_info
    string    Specifies the upgrade information.
  vpn_gateways.used_connection_group
    integer    Specifies the number of VPN connection groups in use.
  vpn_gateways.used_connection_number
    integer    Specifies the number of VPN connections in use.
  vpn_gateways.vpc_id
    string    Specifies the ID of the VPC to which the VPN gateway connects.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vpn_gateways": [
    {
      "access_private_ip_1": "string",
      "access_private_ip_2": "string",
      "access_subnet_id": "string",
      "access_vpc_id": "string",
      "applied_at": "string",
      "attachment_type": "vpc",
      "availability_zone_ids": [
        "string"
      ],
      "bgp_asn": 0,
      "certificate_id": "string",
      "connect_subnet": "string",
      "connection_number": 0,
      "created_at": "string",
      "eip1": {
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
      "eip2": {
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
      "er_attachment_id": "string",
      "er_id": "string",
      "flavor": "string",
      "ha_mode": "string",
      "id": "string",
      "ip_version": "ipv4",
      "local_subnets": [
        "string"
      ],
      "local_subnets_v6": [
        "string"
      ],
      "name": "string",
      "network_type": "public",
      "policy_template": {
        "ike_policy": {
          "authentication_algorithm": "string",
          "dh_group": "group15",
          "encryption_algorithm": "aes-128",
          "lifetime_seconds": 86400
        },
        "ipsec_policy": {
          "authentication_algorithm": "string",
          "encryption_algorithm": "aes-128",
          "lifetime_seconds": 3600,
          "pfs": "group15"
        }
      },
      "public_border_group": "string",
      "status": "string",
      "supported_features": [
        "string"
      ],
      "supported_flavors": [
        "string"
      ],
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "updated_at": "string",
      "upgrade_info": "ready",
      "used_connection_group": 0,
      "used_connection_number": 0,
      "vpc_id": "string"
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
