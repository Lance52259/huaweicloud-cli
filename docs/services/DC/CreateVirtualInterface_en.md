# CreateVirtualInterface

This API is used to create a virtual interface.

- Service: DC (DC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/dcaas/virtual-interfaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --virtual_interface.bandwidth
    required    integer    body    Specifies the virtual interface bandwidth.
  --virtual_interface.route_mode
    required    string    body    Specifies the routing mode, which can be **static** or **bgp**.
  --virtual_interface.type
    required    string    body    Specifies the type of the virtual interface. The value is **private**.
  --virtual_interface.vlan
    required    integer    body    Specifies the customer VLAN to be connected. If you select a hosted connection, the VLAN must be the same as that of the hosted connection.
  --virtual_interface.address_family
    optional    string    body    Specifies the address family type of the virtual interface, which can be **IPv4** or **IPv6**.
  --virtual_interface.bgp_asn
    optional    integer    body    Specifies the ASN of the BGP peer on the customer side.
  --virtual_interface.bgp_md5
    optional    string    body    Specifies the MD5 password of the BGP peer.
  --virtual_interface.description
    optional    string    body    Provides supplementary information about the virtual interface.
  --virtual_interface.direct_connect_id
    optional    string    body    Specifies the ID of the connection associated with the virtual interface. When creating a virtual interface, you need to specify **direct_connect_id** or **lag_id**. This parameter is mandatory when LAG is not supported at the site.
  --virtual_interface.enable_bfd
    optional    boolean    body    Specifies whether to enable Bidirectional Forwarding Detection (BFD). The value can be **true** or **false**. [(This is a reserved parameter and is not supported currently.)](tag:dt)
  --virtual_interface.enable_nqa
    optional    boolean    body    Specifies whether to enable NQA. The value can be **true** or **false**. [(This is a reserved parameter and is not supported currently.)](tag:dt)
  --virtual_interface.enterprise_project_id
    optional    string    body    Specifies the ID of the enterprise project that the resource belongs to.
  --virtual_interface.gateway_id
    optional    string    body    If **service_type** is set to **GDGW**, this parameter is required. **gateway_id** indicates the ID of the global DC gateway.
  --virtual_interface.lag_id
    optional    string    body    Specifies the ID of the LAG associated with the virtual interface.
  --virtual_interface.local_gateway_v4_ip
    optional    string    body    Specifies the IPv4 interface address of the gateway used on the cloud. This parameter is mandatory if **address_family** is set to an IPv4 address.
  --virtual_interface.local_gateway_v6_ip
    optional    string    body    Specifies the IPv6 interface address of the gateway used on the cloud. This parameter is mandatory if **address_family** is set to an IPv6 address.
  --virtual_interface.name
    optional    string    body    Specifies the virtual interface name.
  --virtual_interface.priority
    optional    string    body    Specifies the priority of a virtual interface. The value can be normal or low. If the priorities are the same, the virtual interfaces work in load balancing mode. If the priorities are different, the virtual interfaces work in active/standby pairs. Outbound traffic is preferentially forwarded to the normal virtual interface with a higher priority. This option is only supported by virtual interfaces that use BGP routing.
  --virtual_interface.remote_ep_group.[N]
    optional    array<string>    body    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center.
  --virtual_interface.remote_gateway_v4_ip
    optional    string    body    Specifies the IPv4 interface address of the gateway on the on-premises network. This parameter is mandatory if **address_family** is set to an IPv4 address.
  --virtual_interface.remote_gateway_v6_ip
    optional    string    body    Specifies the IPv6 interface address of the gateway on the on-premises network. This parameter is mandatory if **address_family** is set to an IPv6 address.
  --virtual_interface.resource_tenant_id
    optional    string    body    Specifies the project ID of another tenant, which is used to create virtual interfaces across tenants.
  --virtual_interface.service_ep_group.[N]
    optional    array<string>    body    Specifies the subnets that access Internet services through a direct connection.
  --virtual_interface.service_type
    optional    string    body    Specifies the gateway type, which can be **VGW**, **GDGW**, or **LGW**.
  --virtual_interface.tags.[N].key
    optional    string    body    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --virtual_interface.tags.[N].value
    optional    string    body    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  --virtual_interface.vgw_id
    optional    string    body    Specifies the ID of the virtual gateway connected by the virtual interface.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC CreateVirtualInterface --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC CreateVirtualInterface --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "virtual_interface": {
      "address_family": "value",
      "bandwidth": 1,
      "bgp_asn": 1,
      "bgp_md5": "value",
      "description": "value",
      "direct_connect_id": "value",
      "enable_bfd": true,
      "enable_nqa": true,
      "enterprise_project_id": "value",
      "gateway_id": "value",
      "lag_id": "value",
      "local_gateway_v4_ip": "value",
      "local_gateway_v6_ip": "value",
      "name": "value",
      "priority": "value",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_v4_ip": "value",
      "remote_gateway_v6_ip": "value",
      "resource_tenant_id": "value",
      "route_mode": "value",
      "service_ep_group": [
        {}
      ],
      "service_type": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "type": "value",
      "vgw_id": "value",
      "vlan": 1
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
hcloud DC CreateVirtualInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "request_id": "5633df7af874576d819a481c76673236",
  "virtual_interface": {
    "admin_state_up": true,
    "bandwidth": 2,
    "create_time": "2022-08-19T11:28:06.000Z",
    "description": "mytest",
    "device_id": "18.9.215.131",
    "direct_connect_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
    "enable_bfd": false,
    "enable_nqa": false,
    "enterprise_project_id": "0",
    "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
    "ies_id": null,
    "lag_id": null,
    "lgw_id": null,
    "local_gateway_v4_ip": "1.1.1.1/30",
    "local_gateway_v6_ip": null,
    "name": "vif-0819",
    "priority": "normal",
    "rate_limit": false,
    "reason": null,
    "remote_gateway_v4_ip": "1.1.1.2/30",
    "remote_gateway_v6_ip": null,
    "route_limit": 50,
    "service_type": "VGW",
    "status": "ACTIVE",
    "tenant_id": "0605768a3300d5762f82c01180692873",
    "type": "private",
    "update_time": "2022-08-19T11:28:06.000Z",
    "vgw_id": "8a47064a-f34c-4f94-b7fe-cac456c9b37b",
    "vif_peers": [
      {
        "address_family": "ipv4",
        "bgp_asn": null,
        "bgp_md5": null,
        "bgp_route_limit": 100,
        "bgp_status": null,
        "description": "",
        "device_id": "18.9.215.131",
        "enable_bfd": false,
        "enable_nqa": false,
        "id": "c768eb52-12a8-4859-9b43-81194643040c",
        "local_gateway_ip": "1.1.1.1/30",
        "name": "vif-0819",
        "receive_route_num": -1,
        "remote_ep_group": [
          "1.1.2.0/30"
        ],
        "remote_gateway_ip": "1.1.1.2/30",
        "route_mode": "static",
        "service_ep_group": null,
        "status": "ACTIVE",
        "tenant_id": "0605768a3300d5762f82c01180692873",
        "vif_id": "0d0fdf63-f2c4-491c-8866-d504796189be"
      }
    ],
    "vlan": 332
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
