# CreateVifPeer

This API is used to create an IPv6 peer.Each virtual interface can have two peers: IPv4 and IPv6 peers. When a virtual interface is created, an IPv4 peer is created by default. After a virtual interface peer is created, you can query its settings by viewing the virtual interface details. This API is available only in regions that support IPv6. To use this API, contact customer service.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/vif-peers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vif_peer.address_family
    optional    string    body    Specifies the address family of the virtual interface, which can be **IPv4** or **IPv6**.
  --vif_peer.bgp_asn
    optional    integer    body    Specifies the ASN of the BGP peer.
  --vif_peer.bgp_md5
    optional    string    body    Specifies the MD5 password of the BGP peer.
  --vif_peer.description
    optional    string    body    Provides supplementary information about the virtual interface peer.
  --vif_peer.local_gateway_ip
    optional    string    body    Specifies the cloud-side gateway IP address of the virtual interface peer.
  --vif_peer.name
    optional    string    body    Specifies the name of the virtual interface peer.
  --vif_peer.remote_ep_group.[N]
    optional    array<string>    body    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center.
  --vif_peer.remote_gateway_ip
    optional    string    body    Specifies the customer-side gateway address of the virtual interface peer.
  --vif_peer.route_mode
    optional    string    body    Specifies the routing mode, which can be **static** or **bgp**.
  --vif_peer.vif_id
    optional    string    body    Specifies the ID of the virtual interface corresponding to the virtual interface peer.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC CreateVifPeer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateVifPeer --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "vif_peer": {
      "address_family": "value",
      "bgp_asn": 1,
      "bgp_md5": "value",
      "description": "value",
      "local_gateway_ip": "value",
      "name": "value",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_ip": "value",
      "route_mode": "value",
      "vif_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC CreateVifPeer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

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
      "12.3.4.0/30 172.56.0.0/16"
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
