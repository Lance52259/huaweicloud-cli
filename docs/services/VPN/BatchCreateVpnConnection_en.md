# BatchCreateVpnConnection

Create one or two VPN connections at the same time.

- Service: VPN (VPN)
- API Version: v5
- Request: `POST /v5/{{project_id}}/vpn-connections/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_connections.[N].cgw_id
    required    string    body    Specifies the customer gateway ID.
  --vpn_connections.[N].vgw_id
    required    string    body    Specifies the VPN gateway ID.
  --vpn_connections.[N].vgw_ip
    required    string    body    VGW IP
  --vpn_connections.[N].enable_health_check
    optional    boolean    body    Specifies whether to enable health check.
  --vpn_connections.[N].enable_hub
    optional    boolean    body    Specifies whether to enable hub.
  --vpn_connections.[N].enable_nqa
    optional    boolean    body    Specifies whether to enable NQA.
  --vpn_connections.[N].ha_role
    optional    string    body    Specifies the HA role of a VPN connection.
  --vpn_connections.[N].ikepolicy
    optional    string    body    Specifies the ike policy.
  --vpn_connections.[N].ikepolicy.authentication_algorithm
    optional    string    body    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  --vpn_connections.[N].ikepolicy.authentication_method
    optional    string    body    Specifies the authentication method used during IKE negotiation.
  --vpn_connections.[N].ikepolicy.dh_group
    optional    string    body    Specifies a DH group.
  --vpn_connections.[N].ikepolicy.dpd
    optional    string    body    Specifies the dpd.
  --vpn_connections.[N].ikepolicy.dpd.interval
    optional    integer    body    Specifies the DPD idle timeout period.
  --vpn_connections.[N].ikepolicy.dpd.msg
    optional    string    body    Specifies the DPD packet format.
  --vpn_connections.[N].ikepolicy.dpd.timeout
    optional    integer    body    Specifies the interval for retransmitting DPD packets.
  --vpn_connections.[N].ikepolicy.encryption_algorithm
    optional    string    body    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security.
  --vpn_connections.[N].ikepolicy.ike_version
    optional    string    body    Specifies the IKE version.
  --vpn_connections.[N].ikepolicy.lifetime_seconds
    optional    integer    body    Specifies the SA lifetime. IKE SAs are automatically updated when their lifetime expires.
  --vpn_connections.[N].ikepolicy.local_id
    optional    string    body    Specifies the local ID.
  --vpn_connections.[N].ikepolicy.local_id_type
    optional    string    body    Specifies the local ID type.
  --vpn_connections.[N].ikepolicy.peer_id
    optional    string    body    Specifies the customer ID.
  --vpn_connections.[N].ikepolicy.peer_id_type
    optional    string    body    Specifies the customer ID type.
  --vpn_connections.[N].ikepolicy.phase1_negotiation_mode
    optional    string    body    Specifies the negotiation mode. This field is available when the IKE version is v1.
  --vpn_connections.[N].ipsecpolicy
    optional    string    body    Specifies the ipsec policy.
  --vpn_connections.[N].ipsecpolicy.authentication_algorithm
    optional    string    body    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  --vpn_connections.[N].ipsecpolicy.encapsulation_mode
    optional    string    body    Specifies the encapsulation mode. Currently
  --vpn_connections.[N].ipsecpolicy.encryption_algorithm
    optional    string    body    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security
  --vpn_connections.[N].ipsecpolicy.lifetime_seconds
    optional    integer    body    Specifies the lifetime of a tunnel established over an IPsec connection.
  --vpn_connections.[N].ipsecpolicy.pfs
    optional    string    body    Specifies the DH group used by PFS.
  --vpn_connections.[N].ipsecpolicy.transform_protocol
    optional    string    body    Specifies the transport mode.
  --vpn_connections.[N].name
    optional    string    body    Specifies the VPN connection name.
  --vpn_connections.[N].peer_subnets.[N]
    optional    array<string>    body    Specifies a customer subnet.
  --vpn_connections.[N].peer_subnets_v6.[N]
    optional    array<string>    body    Specifies the customer ipv6 subnet.
  --vpn_connections.[N].policy_rules.[N].destination.[N]
    optional    array<string>    body    Specifies a destination CIDR block.
  --vpn_connections.[N].policy_rules.[N].rule_index
    optional    integer    body    Specifies a rule ID.
  --vpn_connections.[N].policy_rules.[N].source
    optional    string    body    Specifies a source CIDR block.
  --vpn_connections.[N].policy_rules_v6.[N].destination.[N]
    optional    array<string>    body    Specifies a destination CIDR block.
  --vpn_connections.[N].policy_rules_v6.[N].rule_index
    optional    integer    body    Specifies a rule ID.
  --vpn_connections.[N].policy_rules_v6.[N].source
    optional    string    body    Specifies a source CIDR block.
  --vpn_connections.[N].psk
    optional    string    body    A pre-shared key must contain at least three types of the following: uppercase letters, lowercase letters, digits, and special characters (~!@#$%^()-_+={ },./:;).
  --vpn_connections.[N].style
    optional    string    body    Specifies the connection type.
    The value range is [policy, static, bgp].
    policy: policy-based mode
    static: static routing mode
    bgp: BGP routing mode
  --vpn_connections.[N].tags.[N].key
    optional    string    body    Specifies a tag key.
  --vpn_connections.[N].tags.[N].value
    optional    string    body    Specifies a tag value.
  --vpn_connections.[N].tunnel_local_address
    optional    string    body    Specifies the local tunnel interface address.
  --vpn_connections.[N].tunnel_peer_address
    optional    string    body    Specifies the peer tunnel interface address.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN BatchCreateVpnConnection --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN BatchCreateVpnConnection --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vpn_connections": [
      {
        "cgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
        "enable_health_check": true,
        "enable_hub": true,
        "enable_nqa": true,
        "ha_role": "master",
        "ikepolicy": {
          "authentication_algorithm": "sha1",
          "authentication_method": "pre-share",
          "dh_group": "group15",
          "dpd": {
            "interval": 0,
            "msg": "seq-hash-notify",
            "timeout": 0
          },
          "encryption_algorithm": "aes-128",
          "ike_version": "v1",
          "lifetime_seconds": 86400,
          "local_id": "string",
          "local_id_type": "ip",
          "peer_id": "string",
          "peer_id_type": "ip",
          "phase1_negotiation_mode": "main"
        },
        "ipsecpolicy": {
          "authentication_algorithm": "sha1",
          "encapsulation_mode": "tunnel",
          "encryption_algorithm": "3des",
          "lifetime_seconds": 3600,
          "pfs": "string",
          "transform_protocol": "esp"
        },
        "name": "vpn-8245",
        "peer_subnets": [
          {}
        ],
        "peer_subnets_v6": [
          {}
        ],
        "policy_rules": [
          {
            "destination": [
              {}
            ],
            "rule_index": 0,
            "source": "string"
          }
        ],
        "policy_rules_v6": [
          {
            "destination": [
              {}
            ],
            "rule_index": 0,
            "source": "string"
          }
        ],
        "psk": "123asd!@#",
        "style": "policy",
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "tunnel_local_address": "169.254.43.1/30",
        "tunnel_peer_address": "169.254.43.2/30",
        "vgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
        "vgw_ip": "2cc906a2-20a1-490d-9a10-9e9970c470aa"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN BatchCreateVpnConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  vpn_connections.[N].id
    string    Specifies a VPN connection ID.
  vpn_connections.[N].name
    string    Specifies a VPN connection name.
  vpn_connections.[N].vgw_id
    string    Specifies a VPN gateway ID.
  vpn_connections.[N].vgw_ip
    string    VGW IP
  vpn_connections.[N].style
    string    Specifies the connection type.
    The value range is [POLICY, STATIC, BGP].
    POLICY: policy-based mode
    STATIC: static routing mode
    BGP: BGP routing mode
  vpn_connections.[N].cgw_id
    string    Specifies a customer gateway ID.
  vpn_connections.[N].peer_subnets.[N]
    array<string>    Specifies a customer CIDR block.
  vpn_connections.[N].tunnel_local_address
    string    Specifies the local tunnel interface address.
  vpn_connections.[N].tunnel_peer_address
    string    Specifies the peer tunnel interface address.
  vpn_connections.[N].enable_nqa
    boolean    Specifies whether to enable NQA.
  vpn_connections.[N].enable_hub
    boolean    Specifies whether to enable hub.
  vpn_connections.[N].enable_health_check
    boolean    Specifies whether to enable health check.
  vpn_connections.[N].policy_rules.[N].rule_index
    integer    Specifies a rule ID.
  vpn_connections.[N].policy_rules.[N].source
    string    Specifies a source CIDR block.
  vpn_connections.[N].policy_rules.[N].destination.[N]
    array<string>    Specifies a destination CIDR block.
  vpn_connections.[N].ikepolicy
    string    Specifies the ike policy.
  vpn_connections.[N].ikepolicy.ike_version
    string    Specifies the IKE version.
  vpn_connections.[N].ikepolicy.phase1_negotiation_mode
    string    Specifies the negotiation mode. This field is available when the IKE version is v1.
  vpn_connections.[N].ikepolicy.authentication_algorithm
    string    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  vpn_connections.[N].ikepolicy.encryption_algorithm
    string    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security.
  vpn_connections.[N].ikepolicy.dh_group
    string    Specifies a DH group.
  vpn_connections.[N].ikepolicy.authentication_method
    string    Specifies the authentication method used during IKE negotiation.
  vpn_connections.[N].ikepolicy.lifetime_seconds
    integer    Specifies the SA lifetime. IKE SAs are automatically updated when their lifetime expires.
  vpn_connections.[N].ikepolicy.local_id_type
    string    Specifies the local ID type.
  vpn_connections.[N].ikepolicy.local_id
    string    Specifies the local ID.
  vpn_connections.[N].ikepolicy.peer_id_type
    string    Specifies the customer ID type.
  vpn_connections.[N].ikepolicy.peer_id
    string    Specifies the customer ID.
  vpn_connections.[N].ikepolicy.dpd
    string    Specifies the dpd.
  vpn_connections.[N].ikepolicy.dpd.interval
    integer    Specifies the DPD idle timeout period.
  vpn_connections.[N].ikepolicy.dpd.timeout
    integer    Specifies the interval for retransmitting DPD packets.
  vpn_connections.[N].ikepolicy.dpd.msg
    string    Specifies the DPD packet format.
  vpn_connections.[N].ipsecpolicy
    string    Specifies the ipsec policy.
  vpn_connections.[N].ipsecpolicy.authentication_algorithm
    string    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  vpn_connections.[N].ipsecpolicy.encryption_algorithm
    string    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security
  vpn_connections.[N].ipsecpolicy.pfs
    string    Specifies the DH group used by PFS.
  vpn_connections.[N].ipsecpolicy.transform_protocol
    string    Specifies the transport mode.
  vpn_connections.[N].ipsecpolicy.lifetime_seconds
    integer    Specifies the lifetime of a tunnel established over an IPsec connection.
  vpn_connections.[N].ipsecpolicy.encapsulation_mode
    string    Specifies the encapsulation mode. Currently
  vpn_connections.[N].created_at
    string    Specifies the creation time.
  vpn_connections.[N].updated_at
    string    Specifies the update time.
  vpn_connections.[N].enterprise_project_id
    string    Specifies an enterprise project ID.
  vpn_connections.[N].ha_role
    string    Specifies the HA role of a VPN connection.
  vpn_connections.[N].tags.[N].key
    string    Specifies a tag key.
  vpn_connections.[N].tags.[N].value
    string    Specifies a tag value.
  vpn_connections.[N].peer_subnets_v6.[N]
    array<string>    Specifies the customer ipv6 subnet.
  vpn_connections.[N].policy_rules_v6.[N].rule_index
    integer    Specifies a rule ID.
  vpn_connections.[N].policy_rules_v6.[N].source
    string    Specifies a source CIDR block.
  vpn_connections.[N].policy_rules_v6.[N].destination.[N]
    array<string>    Specifies a destination CIDR block.
  request_id
    string    Specifies a request ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "string",
  "vpn_connections": [
    {
      "cgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
      "created_at": "string",
      "enable_health_check": true,
      "enable_hub": true,
      "enable_nqa": true,
      "enterprise_project_id": "string",
      "ha_role": "string",
      "id": "f73b39c6-e64c-4a5d-b71b-a3b7b964f068",
      "ikepolicy": {
        "authentication_algorithm": "sha1",
        "authentication_method": "pre-share",
        "dh_group": "group15",
        "dpd": {
          "interval": 0,
          "msg": "seq-hash-notify",
          "timeout": 0
        },
        "encryption_algorithm": "aes-128",
        "ike_version": "v1",
        "lifetime_seconds": 86400,
        "local_id": "string",
        "local_id_type": "ip",
        "peer_id": "string",
        "peer_id_type": "ip",
        "phase1_negotiation_mode": "main"
      },
      "ipsecpolicy": {
        "authentication_algorithm": "sha1",
        "encapsulation_mode": "tunnel",
        "encryption_algorithm": "3des",
        "lifetime_seconds": 3600,
        "pfs": "string",
        "transform_protocol": "esp"
      },
      "name": "string",
      "peer_subnets": [
        "192.168.52.0/24",
        "192.168.82.0/24"
      ],
      "peer_subnets_v6": [
        "string"
      ],
      "policy_rules": [
        {
          "destination": [
            "string"
          ],
          "rule_index": 0,
          "source": "string"
        }
      ],
      "policy_rules_v6": [
        {
          "destination": [
            "string"
          ],
          "rule_index": 0,
          "source": "string"
        }
      ],
      "style": "policy",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "tunnel_local_address": "169.254.43.1/30",
      "tunnel_peer_address": "169.254.43.2/30",
      "updated_at": "string",
      "vgw_id": "377a58e0-b184-4e92-a2d3-804d9fc73cb4",
      "vgw_ip": "2cc906a2-20a1-490d-9a10-9e9970c470aa"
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
