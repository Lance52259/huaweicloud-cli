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
      "address_family": "string",
      "bandwidth": 0,
      "bgp_asn": 65000,
      "bgp_md5": "string",
      "description": "string",
      "direct_connect_id": "string",
      "enable_bfd": true,
      "enable_nqa": true,
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "gateway_id": "string",
      "lag_id": "string",
      "local_gateway_v4_ip": "string",
      "local_gateway_v6_ip": "string",
      "name": "string",
      "priority": "normal",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_v4_ip": "string",
      "remote_gateway_v6_ip": "string",
      "resource_tenant_id": "string",
      "route_mode": "static",
      "service_ep_group": [
        {}
      ],
      "service_type": "VGW",
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "type": "private",
      "vgw_id": "string",
      "vlan": 0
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

Successful response (HTTP 201) fields:

```text
  request_id
    string    Specifies the request ID.
  virtual_interface.id
    string    Specifies the virtual interface ID.
  virtual_interface.name
    string    Specifies the virtual interface name.
  virtual_interface.admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  virtual_interface.bandwidth
    integer    Specifies the virtual interface bandwidth.
  virtual_interface.create_time
    string    Specifies the time when the virtual interface was created. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  virtual_interface.update_time
    string    Specifies when the virtual interface was modified. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  virtual_interface.description
    string    Provides supplementary information about the virtual interface.
  virtual_interface.direct_connect_id
    string    Specifies the connection ID.
  virtual_interface.service_type
    string    Specifies the gateway type, which can be **VGW**, **GDGW**, or **LGW**.
  virtual_interface.status
    string    Specifies the operating status, which can be **ACTIVE**, **DOWN**, **BUILD**, **ERROR**, **PENDING_CREATE**, **PENDING_UPDATE**, **PENDING_DELETE**, **DELETED**, **AUTHORIZATION**, or **REJECTED**.
  virtual_interface.tenant_id
    string    Specifies the project ID.
  virtual_interface.type
    string    Specifies the type of the virtual interface. The value is **private**.
  virtual_interface.vgw_id
    string    Specifies the virtual gateway ID.
  virtual_interface.vlan
    integer    Specifies the VLAN for connecting to the user gateway. The value ranges from **0** to **3999**.
  virtual_interface.route_limit
    integer    Specifies the remote subnet route configurations of the virtual interface.
  virtual_interface.enable_nqa
    boolean    Specifies whether to enable NQA. The value can be **true** or **false**.
  virtual_interface.enable_bfd
    boolean    Specifies whether to enable Bidirectional Forwarding Detection (BFD). The value can be **true** or **false**.
  virtual_interface.lag_id
    string    Specifies the ID of the LAG associated with the virtual interface.
  virtual_interface.device_id
    string    Specifies the ID of the device that the virtual interface belongs to.
  virtual_interface.enterprise_project_id
    string    Specifies the ID of the enterprise project that the virtual interface belongs to.
  virtual_interface.tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  virtual_interface.tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  virtual_interface.local_gateway_v4_ip
    string    Specifies the IPv4 interface address of the gateway used on the cloud. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.remote_gateway_v4_ip
    string    Specifies the IPv4 interface address of the gateway used on premises. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.ies_id
    string    Specifies the ID of a CloudPond site. [(This parameter is not supported currently.)](tag:dt)
  virtual_interface.reason
    string    Displays error information if the status of a line is **Error**.
  virtual_interface.rate_limit
    boolean    Specifies whether rate limiting is enabled on a virtual interface.
  virtual_interface.address_family
    string    Specifies the address family of the virtual interface, which can be **IPv4** or **IPv6**. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.local_gateway_v6_ip
    string    Specifies the IPv6 interface address of the gateway used on the cloud. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.remote_gateway_v6_ip
    string    Specifies the IPv6 interface address of the gateway used on premises. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.lgw_id
    string    Specifies the ID of the local gateway that is used in CloudPond scenarios. [(This parameter is not supported currently.)](tag:dt)
  virtual_interface.gateway_id
    string    Specifies the ID of the gateway associated with the virtual interface.
  virtual_interface.remote_ep_group.[N]
    array<string>    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.service_ep_group.[N]
    array<string>    Specifies the list of public network addresses that can be accessed by the on-premises data center. This field is required in the APIs of public network connections. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interface.bgp_route_limit
    integer    Specifies the BGP route configuration.
  virtual_interface.priority
    string    Specifies the priority of a virtual interface. The value can be **normal** or **low**.
    
    If the priorities are the same, the virtual interfaces work in load balancing mode. If the priorities are different, the virtual interfaces work in active/standby pairs. Outbound traffic is preferentially forwarded to the normal virtual interface with a higher priority.
    
    This option is only supported by virtual interfaces that use BGP routing.
  virtual_interface.vif_peers.[N].id
    string    Specifies the resource ID.
  virtual_interface.vif_peers.[N].tenant_id
    string    Specifies the ID of the project that the virtual interface peer belongs to.
  virtual_interface.vif_peers.[N].name
    string    Specifies the name of the virtual interface peer.
  virtual_interface.vif_peers.[N].description
    string    Provides supplementary information about the virtual interface peer.
  virtual_interface.vif_peers.[N].address_family
    string    Specifies the address family type of the virtual interface, which can be **IPv4** or **IPv6**.
  virtual_interface.vif_peers.[N].local_gateway_ip
    string    Specifies the address of the virtual interface peer used on the cloud.
  virtual_interface.vif_peers.[N].remote_gateway_ip
    string    Specifies the address of the virtual interface peer used in the on-premises data center.
  virtual_interface.vif_peers.[N].route_mode
    string    Specifies the routing mode, which can be **static** or **bgp**.
  virtual_interface.vif_peers.[N].bgp_asn
    integer    Specifies the ASN of the BGP peer.
  virtual_interface.vif_peers.[N].bgp_md5
    string    Specifies the MD5 password of the BGP peer.
  virtual_interface.vif_peers.[N].remote_ep_group.[N]
    array<string>    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center.
  virtual_interface.vif_peers.[N].service_ep_group.[N]
    array<string>    Specifies the list of public network addresses that can be accessed by the on-premises data center. This field is required in the APIs of public network connections.
  virtual_interface.vif_peers.[N].device_id
    string    Specifies the ID of the device that the virtual interface peer belongs to.
  virtual_interface.vif_peers.[N].bgp_route_limit
    integer    Specifies the BGP route configuration.
  virtual_interface.vif_peers.[N].bgp_status
    string    Specifies the BGP protocol status of the virtual interface peer. If the virtual interface peer uses static routing, the status is **null**.
  virtual_interface.vif_peers.[N].status
    string    Specifies the status of the virtual interface peer.
  virtual_interface.vif_peers.[N].vif_id
    string    Specifies the ID of the virtual interface corresponding to the virtual interface peer.
  virtual_interface.vif_peers.[N].receive_route_num
    integer    Specifies the number of received BGP routes if BGP routing is used.
    
    If static routing is used, this parameter is meaningless and the value is **-1**.
    
    Note: If this parameter cannot be obtained, contact customer service to migrate your ports.
  virtual_interface.vif_peers.[N].enable_nqa
    boolean    Specifies whether to enable NQA. The value can be **true** or **false**.
  virtual_interface.vif_peers.[N].enable_bfd
    boolean    Specifies whether to enable BFD. The value can be **true** or **false**.
  virtual_interface.extend_attribute.ha_type
    string    Specifies the availability detection type of the virtual interface. The value can be:
    - **nqa**: network quality analysis
    - **bfd**: bidirectional forwarding detection
  virtual_interface.extend_attribute.ha_mode
    string    Specifies the availability detection mode of the virtual interface. The value can be:
    - **auto_single**: automatic single-hop BFD
    - **auto_multi**: automatic multi-hop BFD
    - **static_single**: static single-hop BFD
    - **static_multi**: static multi-hop BFD
    - **enhance_nqa**: enhanced NQA
  virtual_interface.extend_attribute.detect_multiplier
    integer    Specifies the number of detection retries.
  virtual_interface.extend_attribute.min_rx_interval
    integer    Specifies how often the system receives detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  virtual_interface.extend_attribute.min_tx_interval
    integer    Specifies how often the system sends detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  virtual_interface.extend_attribute.remote_disclaim
    integer    Specifies the remote identifier of the static BFD session.
  virtual_interface.extend_attribute.local_disclaim
    integer    Specifies the local identifier of the static BFD session.
  virtual_interface.extend_attribute.ipv6_remote_disclaim
    integer    Specifies the remote identifier of the static IPv6 BFD session.
  virtual_interface.extend_attribute.ipv6_local_disclaim
    integer    Specifies the local identifier of the static IPv6 BFD session.
```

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
