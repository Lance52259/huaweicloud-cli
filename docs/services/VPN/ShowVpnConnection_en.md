# ShowVpnConnection

This API is used to query a VPN connection with a specified connection ID.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-connection/{{vpn_connection_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_connection_id
    required    string    path    Specifies a VPN connection ID.
```

## Examples

```bash
hcloud VPN ShowVpnConnection --cli-profile=profileName --project_id=value --vpn_connection_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies a request ID.
  vpn_connection
    string    Specifies the vpn connection.
  vpn_connection.bgp_peer
    string    Specifies the bgp peer.
  vpn_connection.bgp_peer.num_message_received
    integer    Num Message Received
  vpn_connection.bgp_peer.num_message_sent
    integer    Num Message Sent
  vpn_connection.bgp_peer.num_received_routes
    integer    Num Received Routes
  vpn_connection.bgp_peer.peer_asn
    integer    Peer ASN
  vpn_connection.bgp_peer.peer_ip_address
    string    Peer IP address
  vpn_connection.bgp_peer.state
    string    State
  vpn_connection.bgp_peer.state_duration
    string    State Duration
  vpn_connection.cgw_id
    string    Specifies a customer gateway ID.
  vpn_connection.connection_monitor_id
    string    Specifies a connection monitor ID.
  vpn_connection.created_at
    string    Specifies the creation time.
  vpn_connection.enable_hub
    boolean    Specifies whether to enable hub.
  vpn_connection.enable_nqa
    boolean    Specifies whether to enable NQA.
  vpn_connection.enterprise_project_id
    string    Specifies an enterprise project ID.
  vpn_connection.ha_role
    string    Specifies the HA role of a VPN connection.
  vpn_connection.id
    string    Specifies a VPN connection ID.
  vpn_connection.ikepolicy
    string    Specifies the ike policy.
  vpn_connection.ikepolicy.authentication_algorithm
    string    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  vpn_connection.ikepolicy.authentication_method
    string    Specifies the authentication method used during IKE negotiation.
  vpn_connection.ikepolicy.dh_group
    string    Specifies a DH group.
  vpn_connection.ikepolicy.dpd
    string    Specifies the dpd.
  vpn_connection.ikepolicy.dpd.interval
    integer    Specifies the DPD idle timeout period.
  vpn_connection.ikepolicy.dpd.msg
    string    Specifies the DPD packet format.
  vpn_connection.ikepolicy.dpd.timeout
    integer    Specifies the interval for retransmitting DPD packets.
  vpn_connection.ikepolicy.encryption_algorithm
    string    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security.
  vpn_connection.ikepolicy.ike_version
    string    Specifies the IKE version.
  vpn_connection.ikepolicy.lifetime_seconds
    integer    Specifies the SA lifetime. IKE SAs are automatically updated when their lifetime expires.
  vpn_connection.ikepolicy.local_id
    string    Specifies the local ID.
  vpn_connection.ikepolicy.local_id_type
    string    Specifies the local ID type.
  vpn_connection.ikepolicy.peer_id
    string    Specifies the customer ID.
  vpn_connection.ikepolicy.peer_id_type
    string    Specifies the customer ID type.
  vpn_connection.ikepolicy.phase1_negotiation_mode
    string    Specifies the negotiation mode. This field is available when the IKE version is v1.
  vpn_connection.ipsecpolicy
    string    Specifies the ipsec policy.
  vpn_connection.ipsecpolicy.authentication_algorithm
    string    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  vpn_connection.ipsecpolicy.encapsulation_mode
    string    Specifies the encapsulation mode. Currently
  vpn_connection.ipsecpolicy.encryption_algorithm
    string    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security
  vpn_connection.ipsecpolicy.lifetime_seconds
    integer    Specifies the lifetime of a tunnel established over an IPsec connection.
  vpn_connection.ipsecpolicy.pfs
    string    Specifies the DH group used by PFS.
  vpn_connection.ipsecpolicy.transform_protocol
    string    Specifies the transport mode.
  vpn_connection.name
    string    Specifies a VPN connection name.
  vpn_connection.peer_subnets
    array    Specifies a customer CIDR block.
  vpn_connection.peer_subnets_v6
    array    Specifies the customer ipv6 subnet.
  vpn_connection.policy_rules
    array    Specifies policy rules in policy-based mode.
  vpn_connection.policy_rules.destination
    array    Specifies a destination CIDR block.
  vpn_connection.policy_rules.rule_index
    integer    Specifies a rule ID.
  vpn_connection.policy_rules.source
    string    Specifies a source CIDR block.
  vpn_connection.policy_rules_v6
    array    Specifies ipv6 policy rules in policy-based mode.
  vpn_connection.policy_rules_v6.destination
    array    Specifies a destination CIDR block.
  vpn_connection.policy_rules_v6.rule_index
    integer    Specifies a rule ID.
  vpn_connection.policy_rules_v6.source
    string    Specifies a source CIDR block.
  vpn_connection.status
    string    Specifies the VPN connection status.
  vpn_connection.style
    string    Specifies the connection type.
    The value range is [POLICY, STATIC, BGP].
    POLICY: policy-based mode
    STATIC: static routing mode
    BGP: BGP routing mode
  vpn_connection.tags
    array    Specifies a tag.
  vpn_connection.tags.key
    string    Specifies a tag key.
  vpn_connection.tags.value
    string    Specifies a tag value.
  vpn_connection.tunnel_local_address
    string    Specifies the local tunnel interface address.
  vpn_connection.tunnel_peer_address
    string    Specifies the peer tunnel interface address.
  vpn_connection.updated_at
    string    Specifies the update time.
  vpn_connection.vgw_id
    string    Specifies a VPN gateway ID.
  vpn_connection.vgw_ip
    string    VGW IP
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vpn_connection": {
    "bgp_peer": {
      "num_message_received": 0,
      "num_message_sent": 0,
      "num_received_routes": 0,
      "peer_asn": 0,
      "peer_ip_address": "string",
      "state": "string",
      "state_duration": "string"
    },
    "cgw_id": "aee7f7e4-2114-4472-9d8b-bf9cfa283f61",
    "connection_monitor_id": "string",
    "created_at": "string",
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
    "status": "PENDING_CREATE",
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
