# ListPublicips

Query the EIP list

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/publicips`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alias
    optional    array<string>    query    Filter by alias
  --alias_like
    optional    string    query    Fuzzy search by alias
  --allow_share_bandwidth_type_any
    optional    array<string>    query    Specifies the shared bandwidth type. The EIP list is filtered based on any shared bandwidth type.
    You can specify multiple bandwidth types. Use commas (,) to separate different bandwidth types.
  --associate_instance_id
    optional    array<string>    query    Filter by associate_instance_id
  --associate_instance_type
    optional    array<string>    query    Filter by associate_instance_type
     Value range：PORT、NATGW、ELB、VPN、ELBV1
  --bandwidth.charge_mode
    optional    array<string>    query    Filter by charge_mode
  --bandwidth.id
    optional    array<string>    query    Filter by ID
  --bandwidth.name
    optional    array<string>    query    Filter by name
  --bandwidth.name_like
    optional    array<string>    query    Fuzzy filtering by name
  --bandwidth.share_type
    optional    array<string>    query    Filter by share_type
  --bandwidth.size
    optional    array<integer>    query    Filter by size
  --billing_info
    optional    array<string>    query    Filter by billing_info
  --billing_mode
    optional    string    query    Filter by order mode, 
     Value range：YEARLY_MONTHLY、PAY_PER_USE
  --description
    optional    array<string>    query    Filter by description
  --enterprise_project_id
    optional    array<string>    query    Filter by enterprise_project_id
  --fields
    optional    array<string>    query    display in the form "fields=id&fields=owner&..."
     Supported fields：id/project_id/ip_version/type/public_ip_address/public_ipv6_address/network_type/status/description/created_at/updated_at/vnic/bandwidth/associate_instance_type/associate_instance_id/lock_status/billing_info/tags/enterprise_project_id/allow_share_bandwidth_types/public_border_group/alias/publicip_pool_name/publicip_pool_id
  --id
    optional    array<string>    query    Filter by ID
  --ip_version
    optional    array<integer>    query    Filter by ip_version
     Value range：4、6
  --limit
    optional    integer    query    Number of returned items on each pageValue range: 0 to [2000]. 2000 is the difference item of the site. The specific value is determined by the site.
  --marker
    optional    string    query    ID of the resource at the start of the page query. If the value is empty, the resource at the first page is queried
  --network_type
    optional    array<string>    query    Filter by network_type
     Value range：5_telcom、5_union、5_bgp、5_sbgp、5_ipv6、5_graybgp
  --offset
    optional    integer    query    Start resource sequence number of the page-based query
  --public_border_group
    optional    array<string>    query    Filter by public_border_group
  --public_ip_address
    optional    array<string>    query    Filter by public_ip_address
  --public_ip_address_like
    optional    string    query    Filter by public_ip_address and fuzzy search
  --public_ipv6_address
    optional    array<string>    query    Filter by public_ipv6_address
  --public_ipv6_address_like
    optional    string    query    Filter by public_ipv6_address and fuzzy search
  --publicip_pool_name
    optional    array<string>    query    Filter by publicip_pool_name
     Value range：5_telcom、5_union、5_bgp、5_sbgp、5_ipv6、5_graybgp and pool name
  --sort_dir
    optional    string    query    Sort direction
     Value range：asc、desc
  --sort_key
    optional    string    query    Sort in the form "sort_key=id"
     Supported field：id/public_ip_address/public_ipv6_address/ip_version/created_at/updated_at/public_border_group
  --status
    optional    array<string>    query    Filter by status
     Value range：FREEZED、DOWN、ACTIVE、ERROR
  --type
    optional    array<string>    query    Filter by type
     Value range：EIP、DUALSTACK、DUALSTACK_SUBNET
     EIP: EIP 
     DUALSTACK: dual-stack IPv6 
     DUALSTACK_SUBNET: Dual-stack subnet
  --vnic.device_id
    optional    array<string>    query    Filter by device_id
  --vnic.device_owner
    optional    array<string>    query    Filter by device_owner
  --vnic.device_owner_prefixlike
    optional    string    query    Fuzzy search based on device_owner_prefixlike
  --vnic.instance_id
    optional    array<string>    query    Filter by instance_id
  --vnic.instance_type
    optional    array<string>    query    Filter by instance_type
  --vnic.port_id
    optional    array<string>    query    Filter by port_id
  --vnic.private_ip_address
    optional    array<string>    query    Filter by private_ip_address
  --vnic.private_ip_address_like
    optional    string    query    Fuzzy search by private_ip_address
  --vnic.vpc_id
    optional    array<string>    query    Filter by vpc_id
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListPublicips/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListPublicips/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alias": [
      "value1"
    ],
    "alias_like": "value",
    "allow_share_bandwidth_type_any": [
      "value1"
    ],
    "associate_instance_id": [
      "value1"
    ],
    "associate_instance_type": [
      "value1"
    ],
    "bandwidth.charge_mode": [
      "value1"
    ],
    "bandwidth.id": [
      "value1"
    ],
    "bandwidth.name": [
      "value1"
    ],
    "bandwidth.name_like": [
      "value1"
    ],
    "bandwidth.share_type": [
      "value1"
    ],
    "bandwidth.size": [
      "value1"
    ],
    "billing_info": [
      "value1"
    ],
    "billing_mode": "value",
    "description": [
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
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "network_type": [
      "value1"
    ],
    "offset": 1,
    "public_border_group": [
      "value1"
    ],
    "public_ip_address": [
      "value1"
    ],
    "public_ip_address_like": "value",
    "public_ipv6_address": [
      "value1"
    ],
    "public_ipv6_address_like": "value",
    "publicip_pool_name": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "status": [
      "value1"
    ],
    "type": [
      "value1"
    ],
    "vnic.device_id": [
      "value1"
    ],
    "vnic.device_owner": [
      "value1"
    ],
    "vnic.device_owner_prefixlike": "value",
    "vnic.instance_id": [
      "value1"
    ],
    "vnic.instance_type": [
      "value1"
    ],
    "vnic.port_id": [
      "value1"
    ],
    "vnic.private_ip_address": [
      "value1"
    ],
    "vnic.private_ip_address_like": "value",
    "vnic.vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListPublicips/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    ID of the request.
  publicips.[N].id
    string    Function description: Unique identifier of an elastic public IP address.
  publicips.[N].project_id
    string    function description: project ID
  publicips.[N].ip_version
    integer    Function description: IP version information
    Value range: 4 indicates that the public IP address is public_ip_address; 6 indicates that the public IP address is public_ipv6_address."
  publicips.[N].public_ip_address
    string    Specifies the EIP or IPv6 port address.
  publicips.[N].public_ipv6_address
    string    Function description: This field is not available for IPv4 and is used for IPv6.
  publicips.[N].network_type
    string    Discarded. The function is inherited by publicip_pool_name and is not displayed by default. Specifies the network type of the EIP.
  publicips.[N].status
    string    Specifies the EIP status.
    Value range：FREEZED，BIND_ERROR，BINDING，PENDING_DELETE， PENDING_CREATE，NOTIFYING，NOTIFY_DELETE，PENDING_UPDATE， DOWN ，ACTIVE，ELB，VPN，ERROR。
  publicips.[N].description
    string    Specifies the description of an elastic public IP address.
    Constraint: Users identify resources in customized mode, and the system is unaware of them.
  publicips.[N].public_border_group
    string    Function description: indicates the resources at the central site or edge site.
    Value range: center, edge site name
    Constraint: The publicip can be bound to only resources with the same field.
  publicips.[N].created_at
    string    Specifies the UTC time when a resource is created.
    Format: yyyy-MM-ddTHH:mm:ssZ
  publicips.[N].updated_at
    string    Function description: Resource update UTC time
    Format: yyyy-MM-ddTHH:mm:ssZ
  publicips.[N].type
    string    Specifies the EIP type.
  publicips.[N].vnic.private_ip_address
    string    function description: private IP address
  publicips.[N].vnic.device_id
    string    Function description: ID of the device to which the port belongs.
    Constraints: The system automatically maintains the configuration and update.
  publicips.[N].vnic.device_owner
    string    Function description: device
    Value range: valid device, for example, network:dhcp, network:VIP_PORT, network:router_interface_distributed, and network:router_centralized_snat
    Constraints: The system automatically maintains the configuration and update.
  publicips.[N].vnic.vpc_id
    string    Specifies the VPC ID.
  publicips.[N].vnic.port_id
    string    indicates the port ID.
  publicips.[N].vnic.port_profile
    string    port profile information
  publicips.[N].vnic.mac
    string    Function description: port MAC address
    Constraint: The value is allocated by the system.
  publicips.[N].vnic.vtep
    string    VTEP IP address
  publicips.[N].vnic.vni
    string    function description: VXLAN ID
  publicips.[N].vnic.instance_id
    string    Specifies the ID of the instance to which the port belongs, for example, RDS instance ID.
    Constraints: The system automatically maintains the configuration and update.
  publicips.[N].vnic.instance_type
    string    Specifies the type of the instance to which the port belongs, for example, RDS.
    Constraints: This parameter cannot be set or updated. It is automatically maintained by the system.
  publicips.[N].bandwidth.id
    string    bandwidth ID
  publicips.[N].bandwidth.size
    integer    Function description: Bandwidth size
    Value range: 5 Mbit/s to 2000 Mbit/s by default
  publicips.[N].bandwidth.share_type
    string    Function description: indicates whether the bandwidth is shared.
    Value range: PER, WHOLE.
      PER: exclusive bandwidth
      WHOLE: shared bandwidth
    Constraints: IPv6 does not support the bandwidth of the WHOLE type.
  publicips.[N].bandwidth.charge_mode
    string    Function description: charging by traffic or bandwidth
    Value range:
    bandwidth: charging by bandwidth
    traffic: charging by traffic
    95peak_plus: charging by enhanced 95
  publicips.[N].bandwidth.name
    string    Specifies the bandwidth name.
    Value range: 1 to 64 characters, including digits, letters, Chinese characters, underscores (_), hyphens (-), and dots (.).
  publicips.[N].bandwidth.billing_info
    string    Function description: bill information. If billinginfo is not empty, the bandwidth is a yearly/monthly bandwidth.
  publicips.[N].enterprise_project_id
    string    Specifies the ID of an enterprise project. The maximum length is 36 bytes, in UUID format with hyphens (-), or the string "0". When creating an EIP, bind the EIP to an enterprise project ID.
  publicips.[N].billing_info
    string    Function description: public IP address order information
    Constraint: Order information is available only for yearly/monthly packages. This field is left empty for on-demand resources.
  publicips.[N].lock_status
    string    Function description: This command is used to record the frozen status of the public IP address.
    Restrictions: metadata type, indicating arrears freezing and public security freezing
    Value range: police, locked
  publicips.[N].associate_instance_type
    string    Specifies the type of the instance bound to the public IP address.
    Value range: PORT, NATGW, ELB, ELBV1, VPN, null
  publicips.[N].associate_instance_id
    string    Specifies the ID of the instance bound to the public IP address.
  publicips.[N].publicip_pool_id
    string    Specifies the ID of the network to which the public IP address belongs. Network ID corresponding to publicip_pool_name
  publicips.[N].publicip_pool_name
    string    Specifies the network type of the EIP, including the public pool type, for example, 5_bgp/5_sbgp... and the dedicated pool purchased by the user.
    For details about the dedicated pool, see publiccip_pool APIs.
  publicips.[N].alias
    string    Specifies the EIP name.
  publicips.[N].profile.local_network_port
    string    port_id of the 5_xxx network (for example, 5_bgp) to which the public IP address is attached
  publicips.[N].profile.standalone
    boolean    Indicates whether the public IP address is created with the VM. true: independent creation; false: Create the VM together with the VM
  publicips.[N].profile.notify_status
    string    The cloud service identifies the progress of creating a public IP address. This parameter is used internally by the EIP service.
  publicips.[N].profile.create_time
    string    Public IP address creation time
  publicips.[N].profile.fake_network_type
    boolean    This field indicates whether the BGP type of the EIP is a real static SGP. * 1. If the value is true, the eIP can switch the bgp type. * 2. If the value is false, the eip cannot switch the bgp type.
  publicips.[N].profile.create_source
    string    Identifies the resource type with which the IP address is purchased.
  publicips.[N].profile.ecs_id
    string    ID of the ECS purchased together with the public IP address
  publicips.[N].profile.lock_status
    string    Public IP address locking status, eg:"POLICE,LOCKED". POLICE: Freeze the public security; LOCKED: normal freezing; Common frozen subdivision status: ARREAR-arrears; DELETE: deleteable
  publicips.[N].profile.freezed_status
    string    The public IP address is frozen.
  publicips.[N].profile.bandwith_info.bandwidth_name
    string    - Function Description: Bandwidth Name
  publicips.[N].profile.bandwith_info.bandwidth_number
    integer    - Function Description: Bandwidth Size
  publicips.[N].profile.bandwith_info.bandwidth_type
    string    - Function Description: Bandwidth Type
  publicips.[N].profile.bandwith_info.bandwidth_id
    string    - Function Description: Specifies the bandwidth ID.
  publicips.[N].fake_network_type
    boolean    The value is not displayed by default. This field is used only to indicate whether the BGP type of the EIP is a real static SBGP. * 1. If the value is true, the eIP can switch the bgp type. * 2. If the value is false, the eip cannot switch the bgp type.
  publicips.[N].tags.[N]
    array<string>    The user label is not displayed by default.
  publicips.[N].associate_instance_metadata
    string    This parameter is not displayed by default. Record the higher-level ownership of the instance. For example, if the value of associate_instance_type is PORT, this field records the device_id and device_owner information of the PORT. Only limited scene records.
  publicips.[N].associate_mode
    string    The value is not displayed by default. After the pass-through mode is enabled, the pass-through mode is displayed
  publicips.[N].allow_share_bandwidth_types.[N]
    array<string>    Function description: Indicates the list of shared bandwidth types that the public IP address can be added to. If the list is empty, the list is
    The public IP address cannot be added to any shared bandwidth.
    Constraint: The public IP address can be added only to the shared bandwidth of the bandwidth type.
  publicips.[N].cascade_delete_by_instance
    boolean    This parameter is not displayed by default. Indicates whether the eIP can be deleted synchronously with the instance.
  page_info.previous_marker
    string    indicates the marker value of the previous page when the page is turned.
  page_info.next_marker
    string    indicates the marker value of the next page when the page is turned.
  page_info.current_count
    integer    total number of data on the current page
  total_count
    integer    Total number of public IP addresses
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "0490aeae-ab8f-4764-b012-45645e9c0aa9",
    "previous_marker": "0490aeae-ab8f-4764-b012-45645e9c0aa9"
  },
  "publicips": [
    {
      "alias": null,
      "allow_share_bandwidth_types": [
        "share"
      ],
      "associate_instance_id": "78aa6d7f-7111-434e-9a93-0dc6fdacff63",
      "associate_instance_type": "NATGW",
      "bandwidth": {
        "billing_info": "xxxx:xxxx:xxxx:xxxx",
        "charge_mode": "bandwidth",
        "id": "80549ae1-cf7a-4f39-a45f-bdb8e194a1f4",
        "name": "bandwidth-bd25-test",
        "share_type": "WHOLE",
        "size": 7
      },
      "billing_info": "",
      "created_at": "2020-02-19T08:12:51Z",
      "description": "",
      "enterprise_project_id": "0",
      "id": "0490aeae-ab8f-4764-b012-45645e9c0aa9",
      "ip_version": 4,
      "lock_status": "",
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "public_border_group": "center",
      "public_ip_address": "xx.xx.xx.xx",
      "public_ipv6_address": null,
      "publicip_pool_id": null,
      "publicip_pool_name": "5_mobile",
      "status": "ACTIVE",
      "type": "EIP",
      "updated_at": "2020-06-04T03:12:16Z",
      "vnic": {
        "device_id": "78aa6d7f-7111-434e-9a93-0dc6fdacff63",
        "device_owner": "network:nat_gateway",
        "instance_id": "",
        "instance_type": "",
        "mac": "fa:16:3e:83:6b:0a",
        "port_id": "9315fe52-9711-4f86-8b52-3592689564b2",
        "port_profile": null,
        "private_ip_address": "xx.xx.xx.xx",
        "vni": null,
        "vpc_id": "a26c231a-cf6f-48d3-83db-1e261d0e235a",
        "vtep": null
      }
    }
  ],
  "request_id": "c4962d006b34af3c2343de7f88ef65e3",
  "total_count": 100
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
