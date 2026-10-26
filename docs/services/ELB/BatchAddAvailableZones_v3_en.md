# BatchAddAvailableZones

This API is used to deploy a load balancer in additional AZs.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}/availability-zone/batch-add`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer_id
    required    string    path    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --availability_zone_list.[N]
    required    array<string>    body    **Definition**: Specifies new AZs where the load balancer will be deployed. 
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB BatchAddAvailableZones/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchAddAvailableZones/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "availability_zone_list": [
      {}
    ]
  },
  "path": {
    "loadbalancer_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB BatchAddAvailableZones/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancer.id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  loadbalancer.description
    string    **Definition**: Provides supplementary information about the load balancer.
    
    **Range**: N/A
  loadbalancer.provisioning_status
    string    **Definition**: Specifies the provisioning status of the load balancer.
    
    **Range**:
    - **ACTIVE**: in use
    - **PENDING_DELETE**: deleting
  loadbalancer.admin_state_up
    boolean    **Definition**: Specifies whether the load balancer is enabled.
    
    **Range**:
    - **true**: enabled
    - **false**: disabled
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  loadbalancer.provider
    string    **Definition**: Specifies the provider of the load balancer. The value is fixed to **vlb**. 
    
    **Range**: N/A
  loadbalancer.pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  loadbalancer.listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  loadbalancer.operating_status
    string    **Definition**: Specifies the operating status of the load balancer.
    
    **Range**:
    - **ONLINE**: The load balancer is online.
    - **FROZEN**: The load balancer is frozen.
  loadbalancer.name
    string    **Definition**: Specifies the load balancer name.
    
    **Range**: N/A
  loadbalancer.project_id
    string    **Definition**: Specifies the ID of the project where the load balancer is used.
    
    **Range**: N/A
  loadbalancer.vip_subnet_cidr_id
    string    **Definition**: Specifies the ID of the IPv4 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    
    **Range**: N/A
  loadbalancer.vip_address
    string    **Definition**: Specifies the private IPv4 address of the load balancer.
    
    **Range**: N/A
  loadbalancer.vip_port_id
    string    **Definition**: Specifies the ID of the port bound to the private IPv4 address of the load balancer.
    [When you create a load balancer, the system automatically creates a port and associates it with a security group. However, the security group will not take effect.
    ](tag:dt,hcso_dt)
    
    **Range**: N/A
  loadbalancer.tags.[N].key
    string    **Definition**: Specifies the tag key.
    
    **Range**: N/A
  loadbalancer.tags.[N].value
    string    **Definition**: Specifies the tag value.
    
    **Range**: N/A
  loadbalancer.created_at
    string    **Definition**: Specifies the time when the load balancer was created.
    
    **Range**:
    The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
  loadbalancer.updated_at
    string    **Definition**: Specifies the time when the load balancer was updated.
    
    **Range**:
    The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
  loadbalancer.guaranteed
    boolean    **Definition**: Specifies whether the load balancer is a dedicated load balancer.
    
    **Range**:
    - **false**: The load balancer is a shared load balancer.
    - **true**: The load balancer is a dedicated load balancer.
  loadbalancer.vpc_id
    string    **Definition**: Specifies the ID of the VPC where the load balancer is located.
    
    **Range**: N/A
  loadbalancer.eips.[N].eip_id
    string    **Definition**: Specifies the EIP ID.
    
    **Range**: N/A
  loadbalancer.eips.[N].eip_address
    string    **Definition**: Specifies the EIP.
    
    **Range**: N/A
  loadbalancer.eips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancer.ipv6_vip_address
    string    **Definition**: Specifies the IPv6 address of the load balancer.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  loadbalancer.ipv6_vip_virsubnet_id
    string    **Definition**: Specifies the ID of the IPv6 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  loadbalancer.ipv6_vip_port_id
    string    **Definition**: Specifies the ID of the port bound to the IPv6 address of the load balancer. 
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  loadbalancer.availability_zone_list.[N]
    array<string>    **Definition**: Specifies the list of AZs where the load balancers are created.
    
    **Range**: N/A
  loadbalancer.enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  loadbalancer.billing_info
    string    **Definition**: Provides resource billing information.
    
    **Range**:
    - If the value is left blank, the resource is billed on a pay-per-use basis.
    [- If the value is not left blank, the resource is billed on a yearly/monthly basis. The value must be in the format of *order_id:product_id:region_id:project_id*. For example, CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f.](tag:hws)
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  loadbalancer.l4_flavor_id
    string    **Definition**: Specifies the ID of a flavor at Layer 4. 
    If the current load balancer is an elastic flavor instance, this parameter defines the maximum elastic flavor at Layer 4.
    
    **Range**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,fcs)
  loadbalancer.l4_scale_flavor_id
    string    **Definition**: Specifies the ID of an elastic flavor at Layer 4.
    
    **Range**: N/A
    
    > This parameter has been discarded. Do not use it.
  loadbalancer.l7_flavor_id
    string    **Definition**: Specifies the ID of a flavor at Layer 7. 
    If the current load balancer is an elastic flavor instance, this parameter defines the maximum elastic flavor at Layer 7.
    
    **Range**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  loadbalancer.l7_scale_flavor_id
    string    **Definition**: Specifies the ID of an elastic flavor at Layer 7.
    
    **Range**: N/A
    
    > This parameter has been discarded. Do not use it.
  loadbalancer.gw_flavor_id
    string    **Definition**: Specifies the flavor ID of the gateway load balancer.
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  loadbalancer.loadbalancer_type
    string    **Definition**: Specifies the load balancer type.
    
    **Range**:
    - **gateway**: gateway load balancers
    - **null**: other types of load balancers
    
    This parameter is unsupported. Please do not use it.
  loadbalancer.publicips.[N].publicip_id
    string    **Definition**: Specifies the EIP ID.
    
    **Range**: N/A
  loadbalancer.publicips.[N].publicip_address
    string    **Definition**: Specifies the EIP.
    
    **Range**: N/A
  loadbalancer.publicips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 address
    - **6**: IPv6 address
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancer.global_eips.[N].global_eip_id
    string    **Definition**: Specifies the ID of the global EIP.
    
    **Range**: N/A
  loadbalancer.global_eips.[N].global_eip_address
    string    **Definition**: Specifies the global EIP.
    
    **Range**: N/A
  loadbalancer.global_eips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancer.elb_virsubnet_ids.[N]
    array<string>    **Definition**: Specifies the network IDs of subnets on the downstream plane.
    
    **Range**: N/A
  loadbalancer.elb_virsubnet_type
    string    **Definition**: Specifies the type of the subnet on the downstream plane.
    
    **Range**:
    - **ipv4**: IPv4 subnets
    - **dualstack**: subnets that support IPv4/IPv6 dual stack
  loadbalancer.ip_target_enable
    boolean    **Definition**: Specifies whether to add backend servers that are not in the load balancer's VPC.
    [If you set it to **true**, you can associate servers in a VPC connected through a VPC peering connection, in a VPC connected through a cloud connection, or in an on-premises data center at the other end of a Direct Connect or VPN connection, by using server IP addresses.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [If you set it to **true**, you can associate servers in a VPC connected through a VPC peering connection, in a VPC connected through a cloud connection, or in an on-premises data center at the other end of a Direct Connect or VPN connection, by using server IP addresses.](tag:srg,fcs)
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  loadbalancer.frozen_scene
    string    **Definition**: Specifies the scenario where the load balancer is frozen.
    If there are multiple scenarios, separate them with commas (,).
    
    **Range**:
    [- **POLICE**: The load balancer is frozen due to security reasons.](tag:hws)
    - **ILLEGAL**: The load balancer is frozen due to violation of laws and regulations.
    - **VERIFY**: Your account has not completed real-name authentication.
    - **PARTNER**: The load balancer is frozen by the partner.
    - **ARREAR**: The load balancer is frozen due to arrears.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42,dt,hcso_dt,ocb,hws_ocb)
  loadbalancer.deletion_protection_enable
    boolean    **Definition**: Specifies whether to enable deletion protection. This parameter is returned only when the deletion protection is enabled in the current region.
    
    **Range**:
    - **false**: This option will be disabled.
    - **true**: This option will be enabled.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  loadbalancer.autoscaling.enable
    boolean    **Definition**: Specifies whether to enable elastic scaling for the load balancer.
    
    **Range**:
    + **true**: This option will be enabled.
    - **false**: This option will be disabled.
  loadbalancer.autoscaling.min_l7_flavor_id
    string    **Definition**: Specifies the ID of the minimum elastic flavor at Layer 7. 
    
    **Range**: N/A
  loadbalancer.public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancer.charge_mode
    string    **Definition**: Specifies the charge mode of the load balancer.
    
    **Range**:
    + **flavor**: billed by the fixed flavor you select. 
    + **lcu**: billed by how many LCUs you have used.
    - Null: If it is a shared load balancer, it is free. If it is a dedicated load balancer, it will be billed by the fixed flavor you select.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancer.service_lb_mode
    string    **Definition**: Specifies load balancer mode.
    
    **Range**:
    - **lb**: Cross-tenant access is not supported.
    - **ep**: Cross-tenant access is supported.
    
    This parameter is unsupported. Please do not use it.
  loadbalancer.instance_type
    string    **Definition**: Specifies the internal service to which the load balancer belongs.
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  loadbalancer.instance_id
    string    **Definition**: Specifies the ID of the instance with which the load balancer is associated.
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  loadbalancer.proxy_protocol_extensions.[N].vip_address
    string    **Definition**: Specifies the IPv4 address.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancer.proxy_protocol_extensions.[N].ipv6_vip_address
    string    **Definition**: Specifies the IPv6 address.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancer.proxy_protocol_extensions.[N].extension.ep_id
    string    **Definition**: Specifies the VPC endpoint ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancer.proxy_protocol_extensions.[N].extension.ep_service_id
    string    **Definition**: Specifies the VPC endpoint service ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancer.waf_failure_action
    string    **Definition**: Specifies traffic distribution policies when the WAF is faulty.
    
    **Range**: **discard** indicates traffic will not be distributed. **forward** indicates traffic will be distributed to the default backend servers.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
  loadbalancer.protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    - **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
  loadbalancer.protection_reason
    string    **Definition**: Specifies why modification protection is enabled. 
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
  loadbalancer.log_group_id
    string    **Definition**: Specifies the ID of the log group that is associated with the load balancer.
    
    **Range**: N/A
  loadbalancer.log_topic_id
    string    **Definition**: Specifies the ID of the log topic that is associated with the load balancer.
    
    **Range**: N/A
  loadbalancer.custom_qos_limit.l4.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections at Layer 4.
    
    **Range**: N/A
  loadbalancer.custom_qos_limit.l4.cps
    integer    **Definition**: Specifies the maximum number of new connections at Layer 4.
    
    **Range**: N/A
  loadbalancer.custom_qos_limit.l7.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections at Layer 7.
    
    **Range**: N/A
  loadbalancer.custom_qos_limit.l7.cps
    integer    **Definition**: Specifies the maximum number of new connections at Layer 7.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  loadbalancer_id
    string    **Definition**: Specifies the load balancer ID. [(This parameter is returned when the billing mode of the load balancer is yearly/monthly.)](tag:hws)
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  order_id
    string    **Definition**: Specifies the order ID. [(This parameter is returned when the billing mode of the load balancer is yearly/monthly.)](tag:hws)
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "autoscaling": {
      "enable": false,
      "min_l7_flavor_id": ""
    },
    "availability_zone_list": [
      "az1",
      "az2",
      "az3"
    ],
    "billing_info": null,
    "created_at": "2021-07-26T02:46:31Z",
    "description": "",
    "eips": [
      {
        "eip_address": "97.97.2.171",
        "eip_id": "0c07e04d-e2f9-41ad-b934-f58a65b6734d",
        "ip_version": 4
      }
    ],
    "elb_virsubnet_ids": [
      "7f817f9c-8731-4002-9e47-18cb8d431787"
    ],
    "elb_virsubnet_type": "dualstack",
    "enterprise_project_id": "0",
    "frozen_scene": null,
    "guaranteed": true,
    "id": "9b663cd9-61e4-483d-b91f-92fc337fecec",
    "ip_target_enable": false,
    "ipv6_vip_address": null,
    "ipv6_vip_port_id": null,
    "ipv6_vip_virsubnet_id": null,
    "l4_flavor_id": "636ba721-935a-4ca5-a685-8076ce0e4148",
    "l4_scale_flavor_id": null,
    "l7_flavor_id": null,
    "l7_scale_flavor_id": null,
    "listeners": [],
    "name": "elb-reset",
    "operating_status": "ONLINE",
    "pools": [],
    "project_id": "060576782980d5762f9ec014dd2f1148",
    "protection_reason": "",
    "protection_status": "nonProtection",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "public_border_group": "center",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "97.97.2.171",
        "publicip_id": "0c07e04d-e2f9-41ad-b934-f58a65b6734d"
      }
    ],
    "tags": [],
    "updated_at": "2021-07-26T02:46:59Z",
    "vip_address": null,
    "vip_port_id": null,
    "vip_subnet_cidr_id": null,
    "vpc_id": "59cb11ef-f185-49ba-92af-0539e8ff9734"
  },
  "request_id": "6c63d0ac-7beb-451d-a3e0-a066beaea316"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
