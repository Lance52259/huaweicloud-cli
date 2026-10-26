# ShowPublicip

Queries details about an EIP

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/publicips/{{publicip_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    EIP ID
  --fields
    optional    array<string>    query    displayed in the form"fields=id&fields=owner&..."
     Supported field：id/project_id/ip_version/type/public_ip_address/public_ipv6_address/network_type/status/description/created_at/updated_at/vnic/bandwidth/associate_instance_type/associate_instance_id/lock_status/billing_info/tags/enterprise_project_id/publicip_pool_name/allow_share_bandwidth_types/alias/publicip_pool_id/public_border_group
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ShowPublicip/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ShowPublicip/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "publicip_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ShowPublicip/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    ID of the request.
  publicip.id
    string    Function description: Unique identifier of an elastic public IP address.
  publicip.project_id
    string    function description: project ID
  publicip.ip_version
    integer    Function description: IP version information
    Value range: 4 indicates that the public IP address is public_ip_address; 6 indicates that the public IP address is public_ipv6_address."
  publicip.public_ip_address
    string    Specifies the EIP or IPv6 port address.
  publicip.public_ipv6_address
    string    Function description: This field is not available for IPv4 and is used for IPv6.
  publicip.network_type
    string    Discarded. The function is inherited by publicip_pool_name and is not displayed by default. Specifies the network type of the EIP.
  publicip.status
    string    Specifies the EIP status.
    Value range：FREEZED，BIND_ERROR，BINDING，PENDING_DELETE， PENDING_CREATE，NOTIFYING，NOTIFY_DELETE，PENDING_UPDATE， DOWN ，ACTIVE，ELB，VPN，ERROR。
  publicip.description
    string    Specifies the description of an elastic public IP address.
    Constraint: Users identify resources in customized mode, and the system is unaware of them.
  publicip.public_border_group
    string    Function description: indicates the resources at the central site or edge site.
    Value range: center, edge site name
    Constraint: The publicip can be bound to only resources with the same field.
  publicip.created_at
    string    Specifies the UTC time when a resource is created.
    Format: yyyy-MM-ddTHH:mm:ssZ
  publicip.updated_at
    string    Function description: Resource update UTC time
    Format: yyyy-MM-ddTHH:mm:ssZ
  publicip.type
    string    Specifies the EIP type.
  publicip.vnic.private_ip_address
    string    function description: private IP address
  publicip.vnic.device_id
    string    Function description: ID of the device to which the port belongs.
    Constraints: The system automatically maintains the configuration and update.
  publicip.vnic.device_owner
    string    Function description: device
    Value range: valid device, for example, network:dhcp, network:VIP_PORT, network:router_interface_distributed, and network:router_centralized_snat
    Constraints: The system automatically maintains the configuration and update.
  publicip.vnic.vpc_id
    string    Specifies the VPC ID.
  publicip.vnic.port_id
    string    indicates the port ID.
  publicip.vnic.port_profile
    string    port profile information
  publicip.vnic.mac
    string    Function description: port MAC address
    Constraint: The value is allocated by the system.
  publicip.vnic.vtep
    string    VTEP IP address
  publicip.vnic.vni
    string    function description: VXLAN ID
  publicip.vnic.instance_id
    string    Specifies the ID of the instance to which the port belongs, for example, RDS instance ID.
    Constraints: The system automatically maintains the configuration and update.
  publicip.vnic.instance_type
    string    Specifies the type of the instance to which the port belongs, for example, RDS.
    Constraints: This parameter cannot be set or updated. It is automatically maintained by the system.
  publicip.bandwidth.id
    string    bandwidth ID
  publicip.bandwidth.size
    integer    Function description: Bandwidth size
    Value range: 5 Mbit/s to 2000 Mbit/s by default
  publicip.bandwidth.share_type
    string    Function description: indicates whether the bandwidth is shared.
    Value range: PER, WHOLE.
      PER: exclusive bandwidth
      WHOLE: shared bandwidth
    Constraints: IPv6 does not support the bandwidth of the WHOLE type.
  publicip.bandwidth.charge_mode
    string    Function description: charging by traffic or bandwidth
    Value range:
    bandwidth: charging by bandwidth
    traffic: charging by traffic
    95peak_plus: charging by enhanced 95
  publicip.bandwidth.name
    string    Specifies the bandwidth name.
    Value range: 1 to 64 characters, including digits, letters, Chinese characters, underscores (_), hyphens (-), and dots (.).
  publicip.bandwidth.billing_info
    string    Function description: bill information. If billinginfo is not empty, the bandwidth is a yearly/monthly bandwidth.
  publicip.enterprise_project_id
    string    Specifies the ID of an enterprise project. The maximum length is 36 bytes, in UUID format with hyphens (-), or the string "0". When creating an EIP, bind the EIP to an enterprise project ID.
  publicip.billing_info
    string    Function description: public IP address order information
    Constraint: Order information is available only for yearly/monthly packages. This field is left empty for on-demand resources.
  publicip.lock_status
    string    Function description: This command is used to record the frozen status of the public IP address.
    Restrictions: metadata type, indicating arrears freezing and public security freezing
    Value range: police, locked
  publicip.associate_instance_type
    string    Specifies the type of the instance bound to the public IP address.
    Value range: PORT, NATGW, ELB, ELBV1, VPN, null
  publicip.associate_instance_id
    string    Specifies the ID of the instance bound to the public IP address.
  publicip.publicip_pool_id
    string    Specifies the ID of the network to which the public IP address belongs. Network ID corresponding to publicip_pool_name
  publicip.publicip_pool_name
    string    Specifies the network type of the EIP, including the public pool type, for example, 5_bgp/5_sbgp... and the dedicated pool purchased by the user.
    For details about the dedicated pool, see publiccip_pool APIs.
  publicip.alias
    string    Specifies the EIP name.
  publicip.profile.local_network_port
    string    port_id of the 5_xxx network (for example, 5_bgp) to which the public IP address is attached
  publicip.profile.standalone
    boolean    Indicates whether the public IP address is created with the VM. true: independent creation; false: Create the VM together with the VM
  publicip.profile.notify_status
    string    The cloud service identifies the progress of creating a public IP address. This parameter is used internally by the EIP service.
  publicip.profile.create_time
    string    Public IP address creation time
  publicip.profile.fake_network_type
    boolean    This field indicates whether the BGP type of the EIP is a real static SGP. * 1. If the value is true, the eIP can switch the bgp type. * 2. If the value is false, the eip cannot switch the bgp type.
  publicip.profile.create_source
    string    Identifies the resource type with which the IP address is purchased.
  publicip.profile.ecs_id
    string    ID of the ECS purchased together with the public IP address
  publicip.profile.lock_status
    string    Public IP address locking status, eg:"POLICE,LOCKED". POLICE: Freeze the public security; LOCKED: normal freezing; Common frozen subdivision status: ARREAR-arrears; DELETE: deleteable
  publicip.profile.freezed_status
    string    The public IP address is frozen.
  publicip.profile.bandwith_info.bandwidth_name
    string    - Function Description: Bandwidth Name
  publicip.profile.bandwith_info.bandwidth_number
    integer    - Function Description: Bandwidth Size
  publicip.profile.bandwith_info.bandwidth_type
    string    - Function Description: Bandwidth Type
  publicip.profile.bandwith_info.bandwidth_id
    string    - Function Description: Specifies the bandwidth ID.
  publicip.fake_network_type
    boolean    The value is not displayed by default. This field is used only to indicate whether the BGP type of the EIP is a real static SBGP. * 1. If the value is true, the eIP can switch the bgp type. * 2. If the value is false, the eip cannot switch the bgp type.
  publicip.tags.[N]
    array<string>    The user label is not displayed by default.
  publicip.associate_instance_metadata
    string    This parameter is not displayed by default. Record the higher-level ownership of the instance. For example, if the value of associate_instance_type is PORT, this field records the device_id and device_owner information of the PORT. Only limited scene records.
  publicip.associate_mode
    string    The value is not displayed by default. After the pass-through mode is enabled, the pass-through mode is displayed
  publicip.allow_share_bandwidth_types.[N]
    array<string>    Function description: Indicates the list of shared bandwidth types that the public IP address can be added to. If the list is empty, the list is
    The public IP address cannot be added to any shared bandwidth.
    Constraint: The public IP address can be added only to the shared bandwidth of the bandwidth type.
  publicip.cascade_delete_by_instance
    boolean    This parameter is not displayed by default. Indicates whether the eIP can be deleted synchronously with the instance.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip": {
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
    "request_id": "c4962d006b34af3c2343de7f88ef65e3",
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
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
