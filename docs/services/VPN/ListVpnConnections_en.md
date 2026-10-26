# ListVpnConnections

This API is used to query the VPN connection list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/vpn-connection`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --eip_id
    optional    string    query    Eip ID
  --enterprise_project_id.[N]
    optional    array<string>    query    Specifies an enterprise project ID.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
  --vgw_id
    optional    string    query    Specifies a VPN gateway ID.
  --vgw_ip
    optional    string    query    VGW IP
  --vpn_id
    optional    string    query    VPN ID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPN ListVpnConnections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPN ListVpnConnections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "eip_id": "value",
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "vgw_id": "value",
    "vgw_ip": "value",
    "vpn_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPN ListVpnConnections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  request_id
    string    Specifies a request ID.
  total_count
    integer    Specifies the total number of connections of the tenant.
  vpn_connections
    array    Specifies the vpn connections.
  vpn_connections.bgp_peer
    string    Specifies the bgp peer.
  vpn_connections.bgp_peer.num_message_received
    integer    Num Message Received
  vpn_connections.bgp_peer.num_message_sent
    integer    Num Message Sent
  vpn_connections.bgp_peer.num_received_routes
    integer    Num Received Routes
  vpn_connections.bgp_peer.peer_asn
    integer    Peer ASN
  vpn_connections.bgp_peer.peer_ip_address
    string    Peer IP address
  vpn_connections.bgp_peer.state
    string    State
  vpn_connections.bgp_peer.state_duration
    string    State Duration
  vpn_connections.cgw_id
    string    Specifies a customer gateway ID.
  vpn_connections.connection_monitor_id
    string    Specifies a connection monitor ID.
  vpn_connections.created_at
    string    Specifies the creation time.
  vpn_connections.enable_hub
    boolean    Specifies whether to enable hub.
  vpn_connections.enable_nqa
    boolean    Specifies whether to enable NQA.
  vpn_connections.enterprise_project_id
    string    Specifies an enterprise project ID.
  vpn_connections.ha_role
    string    Specifies the HA role of a VPN connection.
  vpn_connections.id
    string    Specifies a VPN connection ID.
  vpn_connections.ikepolicy
    string    Specifies the ike policy.
  vpn_connections.ikepolicy.authentication_algorithm
    string    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  vpn_connections.ikepolicy.authentication_method
    string    Specifies the authentication method used during IKE negotiation.
  vpn_connections.ikepolicy.dh_group
    string    Specifies a DH group.
  vpn_connections.ikepolicy.dpd
    string    Specifies the dpd.
  vpn_connections.ikepolicy.dpd.interval
    integer    Specifies the DPD idle timeout period.
  vpn_connections.ikepolicy.dpd.msg
    string    Specifies the DPD packet format.
  vpn_connections.ikepolicy.dpd.timeout
    integer    Specifies the interval for retransmitting DPD packets.
  vpn_connections.ikepolicy.encryption_algorithm
    string    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security.
  vpn_connections.ikepolicy.ike_version
    string    Specifies the IKE version.
  vpn_connections.ikepolicy.lifetime_seconds
    integer    Specifies the SA lifetime. IKE SAs are automatically updated when their lifetime expires.
  vpn_connections.ikepolicy.local_id
    string    Specifies the local ID.
  vpn_connections.ikepolicy.local_id_type
    string    Specifies the local ID type.
  vpn_connections.ikepolicy.peer_id
    string    Specifies the customer ID.
  vpn_connections.ikepolicy.peer_id_type
    string    Specifies the customer ID type.
  vpn_connections.ikepolicy.phase1_negotiation_mode
    string    Specifies the negotiation mode. This field is available when the IKE version is v1.
  vpn_connections.ipsecpolicy
    string    Specifies the ipsec policy.
  vpn_connections.ipsecpolicy.authentication_algorithm
    string    Specifies the authentication algorithm. Exercise caution when using SHA1 and MD5 algorithms as they have low security.
  vpn_connections.ipsecpolicy.encapsulation_mode
    string    Specifies the encapsulation mode. Currently
  vpn_connections.ipsecpolicy.encryption_algorithm
    string    Specifies the encryption algorithm. Exercise caution when using the 3DES algorithm as it has low security
  vpn_connections.ipsecpolicy.lifetime_seconds
    integer    Specifies the lifetime of a tunnel established over an IPsec connection.
  vpn_connections.ipsecpolicy.pfs
    string    Specifies the DH group used by PFS.
  vpn_connections.ipsecpolicy.transform_protocol
    string    Specifies the transport mode.
  vpn_connections.name
    string    Specifies a VPN connection name.
  vpn_connections.peer_subnets
    array    Specifies a customer CIDR block.
  vpn_connections.peer_subnets_v6
    array    Specifies the customer ipv6 subnet.
  vpn_connections.policy_rules
    array    Specifies policy rules in policy-based mode.
  vpn_connections.policy_rules.destination
    array    Specifies a destination CIDR block.
  vpn_connections.policy_rules.rule_index
    integer    Specifies a rule ID.
  vpn_connections.policy_rules.source
    string    Specifies a source CIDR block.
  vpn_connections.policy_rules_v6
    array    Specifies ipv6 policy rules in policy-based mode.
  vpn_connections.policy_rules_v6.destination
    array    Specifies a destination CIDR block.
  vpn_connections.policy_rules_v6.rule_index
    integer    Specifies a rule ID.
  vpn_connections.policy_rules_v6.source
    string    Specifies a source CIDR block.
  vpn_connections.status
    string    Specifies the VPN connection status.
  vpn_connections.style
    string    Specifies the connection type.
    The value range is [POLICY, STATIC, BGP].
    POLICY: policy-based mode
    STATIC: static routing mode
    BGP: BGP routing mode
  vpn_connections.tags
    array    Specifies a tag.
  vpn_connections.tags.key
    string    Specifies a tag key.
  vpn_connections.tags.value
    string    Specifies a tag value.
  vpn_connections.tunnel_local_address
    string    Specifies the local tunnel interface address.
  vpn_connections.tunnel_peer_address
    string    Specifies the peer tunnel interface address.
  vpn_connections.updated_at
    string    Specifies the update time.
  vpn_connections.vgw_id
    string    Specifies a VPN gateway ID.
  vpn_connections.vgw_ip
    string    VGW IP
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
  "vpn_connections": [
    {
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
