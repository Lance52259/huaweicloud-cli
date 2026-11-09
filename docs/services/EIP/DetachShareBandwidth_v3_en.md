# DetachShareBandwidth

Removing an EIP from a Shared Bandwidth

- Service: EIP (EIP)
- API Version: v3
- Request: `POST /v3/{{project_id}}/eip/publicips/{{publicip_id}}/detach-share-bandwidth`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    EIP ID
  --publicip.bandwidth.charge_mode
    optional    string    body    - Function Description: Bandwidth charging mode
  --publicip.bandwidth.name
    optional    string    body    - Function Description: Bandwidth Name
  --publicip.bandwidth.size
    optional    integer    body    - Function Description: Bandwidth Size
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP DetachShareBandwidth/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP DetachShareBandwidth/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "publicip": {
      "bandwidth": {
        "charge_mode": "bandwidth",
        "name": "bandwidth-test",
        "size": "5"
      }
    }
  },
  "path": {
    "project_id": "value",
    "publicip_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP DetachShareBandwidth/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  publicip.id
    string    - Function Description: the unique ID of an EIP.
  publicip.project_id
    string    - Function Description: Project ID
  publicip.ip_version
    integer    - Function Description: EIP version number
    - Value range: 4、6
      - 4: indicates that the public IP address is public_ip_address.
      - 6: indicates that the public IP address is public_ipv6_address.
  publicip.public_ip_address
    string    - Function Description: EIP4 address
  publicip.public_ipv6_address
    string    - Function Description: IPv6 address
  publicip.status
    string    - Function Description: EIP status
    - Value range: FREEZED，DOWN，ACTIVE，ERROR。
      - FREEZED Indicates that the EIP is frozen.
      - DOWN Indicates that the EIP is not bound to any instance.
      - ACTIVE Indicates that the EIP is bound to an instance and is in use.
      - ERROR Indicates that the EIP status is abnormal.
  publicip.description
    string    - Function Description: Description of the EIP.
    - Constraints: Users identify resources in user-defined mode, and the system is unaware of the identification.
  publicip.created_at
    string    - Function Description: Specifies the time when the EIP is created.
    - Constraints: UTC time format (2018-12-25T10:07:24Z)
  publicip.updated_at
    string    - Function Description: Latest EIP update time
    - Constraints: UTC time format (2018-12-25T10:09:20Z)
  publicip.type
    string    - Function Description: Specifies the EIP type.
    - Value range: EIP, DUALSTACK
  publicip.vnic.private_ip_address
    string    - Function Description: Internal IP address of the port.
  publicip.vnic.device_id
    string    - Function Description: Indicates the device ID of the port.
    - Constraints: If a port exists, the value of associate_instance_id is the same as that of associate_instance_id, which is the instance ID.
  publicip.vnic.device_owner
    string    - Function Description: device_owner of the port
    - Constraints: If a port exists, both this field and associate_instance_type can distinguish the instance type.
  publicip.vnic.vtep
    string    - Function Description: VTEP IP
  publicip.vnic.vni
    string    - Function Description: VXLAN ID
  publicip.vnic.vpc_id
    string    - Function Description: Specifies the ID of the VPC to which the port belongs.
  publicip.vnic.port_id
    string    - Function Description: Unique ID of a port.
  publicip.vnic.port_profile
    string    - Function Description: Port profile information
  publicip.vnic.mac
    string    - Function Description: Indicates the MAC address of the port.
  publicip.vnic.instance_id
    string    - Function Description: Indicates the user of the port, which is different from the owner of the device_id. Example: vip
                            The device_owner of the port is vip, but the actual user of the port may be a VM or another.
  publicip.vnic.instance_type
    string    - Function Description: Indicates the port user. This parameter is used together with instance_id.
  publicip.bandwidth.id
    string    - Function Description: Bandwidth ID
  publicip.bandwidth.size
    integer    - Function Description: Bandwidth Size
  publicip.bandwidth.share_type
    string    - Function Description: Type,
     WHOLE indicates the shared bandwidth, and PER indicates the exclusive bandwidth.
  publicip.bandwidth.charge_mode
    string    - Function Description: Bandwidth charging mode
  publicip.bandwidth.name
    string    - Function Description: Bandwidth Name
  publicip.bandwidth.billing_info
    string    - Function Description: Bandwidth order information
  publicip.enterprise_project_id
    string    - Function Description: Enterprise project ID of the EIP.
  publicip.billing_info
    string    - Function Description: EIP order information
    - Constraints: Order information is available only for yearly/monthly resources. This field is empty for pay-per-use resources.
  publicip.lock_status
    string    - Function Description: Recording the current freezing status of the EIP
    - Constraints: Metadata type, indicating whether to freeze due to arrears or public security.
  publicip.associate_instance_type
    string    - Function Description: Specifies the type of the instance bound to the EIP.
    - Value range: PORT,NATGW,ELB,ELBV1,VPN
  publicip.associate_instance_id
    string    - Function Description: ID of the instance bound to the EIP
  publicip.publicip_pool_id
    string    - Function Description: Indicates the ID of the network to which the EIP belongs. Specifies the network ID corresponding to publicip_pool_name.
  publicip.publicip_pool_name
    string    - Function Description: Specifies the network type of the EIP,
    Includes the public pool type, such as 5_bgp/5_sbgp..., and the dedicated pool purchased by the user. For details about the dedicated pool, see the related APIs of publcip_pool.
  publicip.alias
    string    - Function Description: EIP Alias
  publicip.public_border_group
    string    - Function Description: Center or edge. Central center and edge AZ names
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip": {
    "alias": null,
    "associate_instance_id": null,
    "associate_instance_type": null,
    "bandwidth": {
      "billing_info": "",
      "charge_mode": "bandwidth",
      "id": "c7cd5c85-491f-4423-a691-7c74d28c4fc1",
      "name": "bandwidth-test",
      "share_type": "PER",
      "size": 5
    },
    "billing_info": null,
    "created_at": "2020-07-10T10:10:18Z",
    "description": "",
    "enterprise_project_id": "0",
    "id": "1175ec9b-852d-4769-bf33-35c5be432cfe",
    "ip_version": 4,
    "lock_status": null,
    "project_id": "8d53f081ea24444aa95e2bfa942ef6ee",
    "public_border_group": null,
    "public_ip_address": "10.246.165.44",
    "public_ipv6_address": null,
    "publicip_pool_id": null,
    "publicip_pool_name": "5_bgp",
    "status": "ACTIVE",
    "type": "EIP",
    "updated_at": "2020-07-11T05:03:25Z",
    "vnic": {
      "device_id": "cc03e7f7-b820-4a2e-b243-8022daabf0cf",
      "device_owner": "compute:br-iaas-odin1a",
      "instance_id": "",
      "instance_type": "",
      "mac": "fa:16:3e:7a:5f:db",
      "port_id": "fb68a8e1-b93e-4100-8735-6d6b0a6a0eb5",
      "port_profile": "",
      "private_ip_address": "192.168.3.222",
      "vni": "435405",
      "vpc_id": "ac17491b-0769-4d96-b883-6d6295f6afad",
      "vtep": "18.8.152.158"
    }
  },
  "request_id": "db4b975a79d1da86dda3d02054f11e16"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
