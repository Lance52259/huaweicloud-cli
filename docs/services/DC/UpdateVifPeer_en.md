# UpdateVifPeer

This API is used to update a virtual interface peer, for example, its remote subnet, name, and description. This API is available only in regions that support IPv6. To use this API, contact customer service.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/vif-peers/{{vif_peer_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vif_peer_id
    required    string    path    Specifies the virtual interface peer ID.
  --vif_peer.description
    optional    string    body    Provides supplementary information about the virtual interface peer.
  --vif_peer.name
    optional    string    body    Specifies the name of the virtual interface peer.
  --vif_peer.remote_ep_group.[N]
    optional    array<string>    body    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC UpdateVifPeer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateVifPeer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vif_peer": {
      "description": "string",
      "name": "peer-ipv4",
      "remote_ep_group": [
        {}
      ]
    }
  },
  "path": {
    "project_id": "value",
    "vif_peer_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC UpdateVifPeer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  vif_peer.id
    string    Specifies the resource ID.
  vif_peer.tenant_id
    string    Specifies the ID of the project that the virtual interface peer belongs to.
  vif_peer.name
    string    Specifies the name of the virtual interface peer.
  vif_peer.description
    string    Provides supplementary information about the virtual interface peer.
  vif_peer.address_family
    string    Specifies the address family type of the virtual interface, which can be **IPv4** or **IPv6**.
  vif_peer.local_gateway_ip
    string    Specifies the address of the virtual interface peer used on the cloud.
  vif_peer.remote_gateway_ip
    string    Specifies the address of the virtual interface peer used in the on-premises data center.
  vif_peer.route_mode
    string    Specifies the routing mode, which can be **static** or **bgp**.
  vif_peer.bgp_asn
    integer    Specifies the ASN of the BGP peer.
  vif_peer.bgp_md5
    string    Specifies the MD5 password of the BGP peer.
  vif_peer.remote_ep_group.[N]
    array<string>    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center.
  vif_peer.service_ep_group.[N]
    array<string>    Specifies the list of public network addresses that can be accessed by the on-premises data center. This field is required in the APIs of public network connections.
  vif_peer.device_id
    string    Specifies the ID of the device that the virtual interface peer belongs to.
  vif_peer.bgp_route_limit
    integer    Specifies the BGP route configuration.
  vif_peer.bgp_status
    string    Specifies the BGP protocol status of the virtual interface peer. If the virtual interface peer uses static routing, the status is **null**.
  vif_peer.status
    string    Specifies the status of the virtual interface peer.
  vif_peer.vif_id
    string    Specifies the ID of the virtual interface corresponding to the virtual interface peer.
  vif_peer.receive_route_num
    integer    Specifies the number of received BGP routes if BGP routing is used.
    
    If static routing is used, this parameter is meaningless and the value is **-1**.
    
    Note: If this parameter cannot be obtained, contact customer service to migrate your ports.
  vif_peer.enable_nqa
    boolean    Specifies whether to enable NQA. The value can be **true** or **false**.
  vif_peer.enable_bfd
    boolean    Specifies whether to enable BFD. The value can be **true** or **false**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "vif_peer": {
    "address_family": "ipv4",
    "bgp_asn": null,
    "bgp_md5": null,
    "bgp_route_limit": 100,
    "bgp_status": null,
    "description": "mytest",
    "id": "4c95de3e-9f75-4357-9c79-b22498dd71c7",
    "local_gateway_ip": "12.3.4.1/30",
    "name": "vif-0819",
    "receive_route_num": -1,
    "remote_ep_group": [
      "20.1.1.0/24"
    ],
    "remote_gateway_ip": "12.3.4.2/30",
    "route_mode": "static",
    "status": "ACTIVE",
    "tenant_id": "ed28c294165741faaeccab26913122a1",
    "vif_id": "5d6c17bc-0ebe-420b-8734-21f519e9d7ad"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
