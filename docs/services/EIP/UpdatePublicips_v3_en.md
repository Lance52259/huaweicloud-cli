# UpdatePublicips

Update the EIP

- Service: EIP (EIP)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/eip/publicips/{{publicip_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --publicip_id
    required    string    path    EIP ID
  --publicip.alias
    optional    string    body    Specifies the name of the public IP address.
  --publicip.associate_instance_id
    optional    string    body    Specifies the ID of the instance to which the port belongs, for example, RDS instance ID.
    Constraint: If neither associate_instance_type nor associate_instance_id is empty, the instance is bound.
    Constraints: If the values of associate_instance_type and associate_instance_id are null, the instance is unbound. If you call APIs through APIE, enter the null value in text mode. For details, see Unbinding a Request Instance.
    Constraint: The instance bound to the dual-stack public IP address cannot be modified.
  --publicip.associate_instance_type
    optional    string    body    Specifies the type of the instance to which the port belongs.
    Value range: PORT, NATGW, VPN, ELB, null
    Constraint: If neither associate_instance_type nor associate_instance_id is empty, the instance is bound.
    Constraints: If the values of associate_instance_type and associate_instance_id are null, the instance is unbound. If you call APIs through APIE, enter the null value in text mode. For details, see Unbinding a Request Instance.
    Constraint: The instance bound to the dual-stack public IP address cannot be modified.
  --publicip.description
    optional    string    body    Function description: public IP address description
    Value range: a string of 0 to 256 characters. The special characters < > are not supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP UpdatePublicips/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP UpdatePublicips/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "publicip": {
      "alias": "string",
      "associate_instance_id": "string",
      "associate_instance_type": "PORT",
      "description": "description test"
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
hcloud EIP UpdatePublicips/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Function description: project ID
  publicip.ip_version
    integer    Function description: IP version information
    Value range: 4 indicates that the public IP address is the public IP address. 6 indicates that the public IP address is public_ipv6_address.
  publicip.public_ip_address
    string    Specifies the EIP or IPv6 port address.
  publicip.public_ipv6_address
    string    Function description: This field is not available for IPv4 and is used for IPv6.
  publicip.status
    string    Specifies the EIP status.
    Value range：FREEZED，BIND_ERROR，BINDING，PENDING_DELETE， PENDING_CREATE，NOTIFYING，NOTIFY_DELETE，PENDING_UPDATE， DOWN ，ACTIVE，ELB，VPN，ERROR。
  publicip.description
    string    Specifies the description of an elastic public IP address.
    Constraints: Users identify resources in customized mode, and the system does not sense the resource.
  publicip.public_border_group
    string    Function description: resources at the central site or edge site
    Value range: center and edge site name
    Constraint: The publicip can be bound to only resources with the same field.
  publicip.created_at
    string    Specifies the UTC time when a resource is created.
    Format: yyyy-MM-ddTHH:mm:ssZ
  publicip.updated_at
    string    Function description: UTC time for updating resources.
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
    Constraint: Order information is available only for yearly/monthly packages. This field is left empty for per-demand resources.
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
    See the publiccip_pool APIs for the dedicated pool.
  publicip.alias
    string    Specifies the EIP name.
  publicip.associate_mode
    string    This parameter is not displayed by default. After the passthrough mode is enabled, the ID of the passthrough mode is displayed
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "publicip": {
    "alias": "abcd",
    "associate_instance_id": null,
    "associate_instance_type": null,
    "bandwidth": {
      "billing_info": "xxxx:xxxx:xxxx",
      "charge_mode": "bandwidth",
      "id": "80549ae1-cf7a-4f39-a45f-bdb8e194a1f4",
      "name": "bandwidth-bd25-test",
      "share_type": "WHOLE",
      "size": 7
    },
    "billing_info": null,
    "created_at": "2020-06-18T14:05:32Z",
    "description": "test!!!!",
    "enterprise_project_id": "0",
    "id": "b0c42aa6-3d1d-4b39-9188-35ee6aa8d6f7",
    "ip_version": 4,
    "lock_status": null,
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "public_border_group": "center",
    "public_ip_address": "xx.xx.xx.xx",
    "public_ipv6_address": null,
    "publicip_pool_id": "160576782980d5762f9ec014dd2f1148",
    "publicip_pool_name": "5_mobile",
    "status": "DOWN",
    "type": "EIP",
    "updated_at": "2020-06-18T14:05:32Z",
    "vnic": null
  },
  "request_id": "ead9f912bd1191e3d5f0037141098d91"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
