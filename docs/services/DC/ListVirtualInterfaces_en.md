# ListVirtualInterfaces

This API is used to query all virtual interfaces of a tenant.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/virtual-interfaces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --direct_connect_id
    optional    array    query    Specifies the connection ID for querying connections.
  --enterprise_project_id
    optional    array    query    Specifies the enterprise project ID for querying instances.
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --id
    optional    array    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
  --status
    optional    array    query    Specifies the status by which instances are filtered.
  --vgw_id
    optional    array    query    Specifies the virtual gateway ID for querying virtual gateways.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListVirtualInterfaces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListVirtualInterfaces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "direct_connect_id": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ],
    "status": [
      "value1"
    ],
    "vgw_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListVirtualInterfaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  virtual_interfaces.[N].id
    string    Specifies the virtual interface ID.
  virtual_interfaces.[N].name
    string    Specifies the virtual interface name.
  virtual_interfaces.[N].admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  virtual_interfaces.[N].bandwidth
    integer    Specifies the virtual interface bandwidth.
  virtual_interfaces.[N].create_time
    string    Specifies the time when the virtual interface was created. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  virtual_interfaces.[N].update_time
    string    Specifies when the virtual interface was modified. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  virtual_interfaces.[N].description
    string    Provides supplementary information about the virtual interface.
  virtual_interfaces.[N].direct_connect_id
    string    Specifies the connection ID.
  virtual_interfaces.[N].service_type
    string    Specifies the gateway type, which can be **VGW**, **GDGW**, or **LGW**.
  virtual_interfaces.[N].status
    string    Specifies the operating status, which can be **ACTIVE**, **DOWN**, **BUILD**, **ERROR**, **PENDING_CREATE**, **PENDING_UPDATE**, **PENDING_DELETE**, **DELETED**, **AUTHORIZATION**, or **REJECTED**.
  virtual_interfaces.[N].tenant_id
    string    Specifies the project ID.
  virtual_interfaces.[N].type
    string    Specifies the type of the virtual interface. The value is **private**.
  virtual_interfaces.[N].vgw_id
    string    Specifies the virtual gateway ID.
  virtual_interfaces.[N].vlan
    integer    Specifies the VLAN for connecting to the user gateway. The value ranges from **0** to **3999**.
  virtual_interfaces.[N].route_limit
    integer    Specifies the remote subnet route configurations of the virtual interface.
  virtual_interfaces.[N].enable_nqa
    boolean    Specifies whether to enable NQA. The value can be **true** or **false**.
  virtual_interfaces.[N].enable_bfd
    boolean    Specifies whether to enable Bidirectional Forwarding Detection (BFD). The value can be **true** or **false**.
  virtual_interfaces.[N].lag_id
    string    Specifies the ID of the LAG associated with the virtual interface.
  virtual_interfaces.[N].device_id
    string    Specifies the ID of the device that the virtual interface belongs to.
  virtual_interfaces.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that the virtual interface belongs to.
  virtual_interfaces.[N].tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  virtual_interfaces.[N].tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  virtual_interfaces.[N].local_gateway_v4_ip
    string    Specifies the IPv4 interface address of the gateway used on the cloud. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].remote_gateway_v4_ip
    string    Specifies the IPv4 interface address of the gateway used on premises. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].ies_id
    string    Specifies the ID of a CloudPond site. [(This parameter is not supported currently.)](tag:dt)
  virtual_interfaces.[N].reason
    string    Displays error information if the status of a line is **Error**.
  virtual_interfaces.[N].rate_limit
    boolean    Specifies whether rate limiting is enabled on a virtual interface.
  virtual_interfaces.[N].address_family
    string    Specifies the address family of the virtual interface, which can be **IPv4** or **IPv6**. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].local_gateway_v6_ip
    string    Specifies the IPv6 interface address of the gateway used on the cloud. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].remote_gateway_v6_ip
    string    Specifies the IPv6 interface address of the gateway used on premises. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].lgw_id
    string    Specifies the ID of the local gateway that is used in CloudPond scenarios. [(This parameter is not supported currently.)](tag:dt)
  virtual_interfaces.[N].gateway_id
    string    Specifies the ID of the gateway associated with the virtual interface.
  virtual_interfaces.[N].remote_ep_group.[N]
    array<string>    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].service_ep_group.[N]
    array<string>    Specifies the list of public network addresses that can be accessed by the on-premises data center. This field is required in the APIs of public network connections. This parameter has been migrated to the **vifpeer** parameter list and will be discarded later.
  virtual_interfaces.[N].bgp_route_limit
    integer    Specifies the BGP route configuration.
  virtual_interfaces.[N].priority
    string    Specifies the priority of a virtual interface. The value can be **normal** or **low**.
    
    If the priorities are the same, the virtual interfaces work in load balancing mode. If the priorities are different, the virtual interfaces work in active/standby pairs. Outbound traffic is preferentially forwarded to the normal virtual interface with a higher priority.
    
    This option is only supported by virtual interfaces that use BGP routing.
  virtual_interfaces.[N].vif_peers.[N].id
    string    Specifies the resource ID.
  virtual_interfaces.[N].vif_peers.[N].tenant_id
    string    Specifies the ID of the project that the virtual interface peer belongs to.
  virtual_interfaces.[N].vif_peers.[N].name
    string    Specifies the name of the virtual interface peer.
  virtual_interfaces.[N].vif_peers.[N].description
    string    Provides supplementary information about the virtual interface peer.
  virtual_interfaces.[N].vif_peers.[N].address_family
    string    Specifies the address family type of the virtual interface, which can be **IPv4** or **IPv6**.
  virtual_interfaces.[N].vif_peers.[N].local_gateway_ip
    string    Specifies the address of the virtual interface peer used on the cloud.
  virtual_interfaces.[N].vif_peers.[N].remote_gateway_ip
    string    Specifies the address of the virtual interface peer used in the on-premises data center.
  virtual_interfaces.[N].vif_peers.[N].route_mode
    string    Specifies the routing mode, which can be **static** or **bgp**.
  virtual_interfaces.[N].vif_peers.[N].bgp_asn
    integer    Specifies the ASN of the BGP peer.
  virtual_interfaces.[N].vif_peers.[N].bgp_md5
    string    Specifies the MD5 password of the BGP peer.
  virtual_interfaces.[N].vif_peers.[N].remote_ep_group.[N]
    array<string>    Specifies the remote subnet list, which records the CIDR blocks used in the on-premises data center.
  virtual_interfaces.[N].vif_peers.[N].service_ep_group.[N]
    array<string>    Specifies the list of public network addresses that can be accessed by the on-premises data center. This field is required in the APIs of public network connections.
  virtual_interfaces.[N].vif_peers.[N].device_id
    string    Specifies the ID of the device that the virtual interface peer belongs to.
  virtual_interfaces.[N].vif_peers.[N].bgp_route_limit
    integer    Specifies the BGP route configuration.
  virtual_interfaces.[N].vif_peers.[N].bgp_status
    string    Specifies the BGP protocol status of the virtual interface peer. If the virtual interface peer uses static routing, the status is **null**.
  virtual_interfaces.[N].vif_peers.[N].status
    string    Specifies the status of the virtual interface peer.
  virtual_interfaces.[N].vif_peers.[N].vif_id
    string    Specifies the ID of the virtual interface corresponding to the virtual interface peer.
  virtual_interfaces.[N].vif_peers.[N].receive_route_num
    integer    Specifies the number of received BGP routes if BGP routing is used.
    
    If static routing is used, this parameter is meaningless and the value is **-1**.
    
    Note: If this parameter cannot be obtained, contact customer service to migrate your ports.
  virtual_interfaces.[N].vif_peers.[N].enable_nqa
    boolean    Specifies whether to enable NQA. The value can be **true** or **false**.
  virtual_interfaces.[N].vif_peers.[N].enable_bfd
    boolean    Specifies whether to enable BFD. The value can be **true** or **false**.
  virtual_interfaces.[N].extend_attribute.ha_type
    string    Specifies the availability detection type of the virtual interface. The value can be:
    - **nqa**: network quality analysis
    - **bfd**: bidirectional forwarding detection
  virtual_interfaces.[N].extend_attribute.ha_mode
    string    Specifies the availability detection mode of the virtual interface. The value can be:
    - **auto_single**: automatic single-hop BFD
    - **auto_multi**: automatic multi-hop BFD
    - **static_single**: static single-hop BFD
    - **static_multi**: static multi-hop BFD
    - **enhance_nqa**: enhanced NQA
  virtual_interfaces.[N].extend_attribute.detect_multiplier
    integer    Specifies the number of detection retries.
  virtual_interfaces.[N].extend_attribute.min_rx_interval
    integer    Specifies how often the system receives detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  virtual_interfaces.[N].extend_attribute.min_tx_interval
    integer    Specifies how often the system sends detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  virtual_interfaces.[N].extend_attribute.remote_disclaim
    integer    Specifies the remote identifier of the static BFD session.
  virtual_interfaces.[N].extend_attribute.local_disclaim
    integer    Specifies the local identifier of the static BFD session.
  virtual_interfaces.[N].extend_attribute.ipv6_remote_disclaim
    integer    Specifies the remote identifier of the static IPv6 BFD session.
  virtual_interfaces.[N].extend_attribute.ipv6_local_disclaim
    integer    Specifies the local identifier of the static IPv6 BFD session.
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "5633df7af874576d819a481c76673236",
  "virtual_interfaces": [
    {
      "address_family": "ipv4",
      "admin_state_up": true,
      "bandwidth": 2,
      "bgp_route_limit": 100,
      "create_time": "2022-08-19T11:28:06.000Z",
      "description": "mytest",
      "direct_connect_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
      "enable_bfd": false,
      "enable_nqa": false,
      "enterprise_project_id": "0",
      "gateway_id": null,
      "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
      "ies_id": null,
      "lgw_id": null,
      "local_gateway_v4_ip": "1.1.1.1/30",
      "local_gateway_v6_ip": null,
      "name": "vif-0819",
      "priority": "normal",
      "rate_limit": false,
      "reason": null,
      "remote_ep_group": [
        "1.1.2.0/30"
      ],
      "remote_gateway_v4_ip": "1.1.1.2/30",
      "remote_gateway_v6_ip": null,
      "route_limit": 50,
      "service_ep_group": [],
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
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
