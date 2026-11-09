# UpdateLoadBalancer

This API is used to update a load balancer.

- Service: ELB (ELB)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/elb/loadbalancers/{{loadbalancer_id}}`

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
  --loadbalancer.admin_state_up
    optional    boolean    body    **Definition**: Specifies whether the load balancer is enabled.
    
    **Range**:
    - **true**: enabled
    - **false**: disabled
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  --loadbalancer.autoscaling.enable
    optional    boolean    body    **Definition**: Specifies whether to enable elastic scaling for the load balancer.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
    
    **Default value**: N/A
  --loadbalancer.autoscaling.min_l7_flavor_id
    optional    string    body    **Definition**: Specifies the ID of the minimum elastic flavor at Layer 7. 
    
    **Constraints**: This parameter cannot be left blank if there are Layer 7 listeners.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.charge_mode
    optional    string    body    **Definition**: Specifies the charge mode of the load balancer.
    
    **Constraints**: N/A
    
    **Range**:
    + **flavor**: billed by the fixed flavor you select. 
    
    **Default value**: N/A
  --loadbalancer.deletion_protection_enable
    optional    boolean    body    **Definition**: Specifies whether to enable deletion protection.
    
    **Constraints**: Disable deletion protection or removal protection for your resources before deregistering your account.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --loadbalancer.description
    optional    string    body    **Definition**: Provides supplementary information about the load balancer.
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 255 Unicode characters, including letters and more. It can be left blank.
    
    **Default value**: N/A
  --loadbalancer.elb_virsubnet_ids.[N]
    optional    array<string>    body    **Definition**: Specifies the network IDs of subnets on the downstream plane.
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    
    **Constraints**:
    - If the IDs of the subnets bound to the load balancer are specified in **elb_virsubnet_ids**, the subnets will still be bound to the load balancer.
    - If the IDs of the subnets bound to the load balancer are not specified in **elb_virsubnet_ids**, the subnets will be unbound from the load balancers. Do not unbind the subnets that have been used by the load balancer. Otherwise, an error will be returned.
    - If the IDs of the subnets are specified in **elb_virsubnet_ids**, but not on the downstream plane, a new load balancer will be bound to the downstream plane.
    - All subnets specified by **elb_virsubnet_ids** must be in the VPC where the load balancer works.
    - Edge subnets are not supported.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.gw_flavor_id
    optional    string    body    **Definition**: Specifies the flavor ID of the gateway load balancer.
    
    **Constraints**:
    - This parameter is used only for gateway load balancers. Network and application load balancers do not support this parameter.
    - **gw_flavor_id** must be specified when you create a gateway load balancer.
    - This parameter cannot be left blank when you create or update a gateway load balancer.
    - If the flavor type is **gwlb**, the load balancer uses the fixed flavors and will be billed by the flavor you select.
    - If the flavor type is **gwlb_elastic_max**, the load balancer uses the elastic flavors and will be billed by how many LCUs you use.
  --loadbalancer.ip_target_enable
    optional    boolean    body    **Definition**: Specifies whether to add backend servers that are not in the load balancer's VPC.
    [If you set it to **true**, you can associate servers in a VPC connected through a VPC peering connection, in a VPC connected through a cloud connection, or in an on-premises data center at the other end of a Direct Connect or VPN connection, by using server IP addresses.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [If you set it to **true**, you can associate servers in a VPC connected through a VPC peering connection, in a VPC connected through a cloud connection, or in an on-premises data center at the other end of a Direct Connect or VPN connection, by using server IP addresses.](tag:srg,fcs)
    
    **Constraints**:
    - This function cannot be disabled once it is enabled.
    - If you want to enable **IP as a Backend** for a load balancer in a shared VPC, ensure that a VPC peering connection has been created to connect the VPCs. Otherwise, the communication will fail.
    [- This function is supported only by dedicated load balancers.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt)
    - This function is not supported by gateway load balancers.
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
    
    **Default value**: N/A
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --loadbalancer.ipv6_bandwidth.id
    optional    string    body    **Definition**: Specifies the ID of the shared bandwidth.
  --loadbalancer.ipv6_vip_address
    optional    string    body    **Definition**: Specifies the IPv6 address of the load balancer.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  --loadbalancer.ipv6_vip_port_id
    optional    string    body    **Definition**: Specifies an existing IPv6 port when modifying a load balancer.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.ipv6_vip_virsubnet_id
    optional    string    body    **Definition**: Specifies the ID of the IPv6 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    Updating **ipv6_vip_virsubnet_id** changes the IPv6 subnet where the load balancer is located, and new IPv6 addresses will be assigned to the load balancer. However, the IPv4 subnet will not change.
    
    **Constraints**:
    + The subnet specified by **ipv6_vip_virsubnet_id** must be in the VPC specified by **vpc_id**, and this subnet must support IPv6.
    + This parameter can be updated only when **guaranteed** is set to **true**.
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
    > If this parameter is set to **null**, the IPv6 addresses will be unbound from the load balancer. Do not specify this parameter if no IPv6 subnet needs to be changed.
  --loadbalancer.l4_flavor_id
    optional    string    body    **Definition**: Specifies the ID of a flavor at Layer 4.
    You can query parameter **id** in the response by calling the API (GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L4).
    
    **Constraints**:
    - This parameter can be updated only when **guaranteed** is set to **true**.
    - If you change the flavor, you can select a higher or lower one. If you select a lower one, part of persistent connections will be interrupted.
    - If **autoscaling.enable** is set to **true**, changes to this parameter will not take effect.
    - If the flavor type is **L4**, the load balancer uses the fixed flavors and will be billed by the flavor you select.
    - If the flavor type is **L4_elastic_max**, the load balancer uses the elastic flavors and will be billed by how many LCUs you use.
    - This parameter is not supported by gateway load balancers.
    
    [The value can only be **l4_flavor.elb.shared**.](tag:hcso_dt)
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  --loadbalancer.l7_flavor_id
    optional    string    body    **Definition**: Specifies the ID of a flavor at Layer 7.
    You can query parameter **id** in the response by calling the API (GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L7).
    
    **Constraints**:
    - This parameter can be updated only when **guaranteed** is set to **true**.
    - If you change the flavor, you can select a higher or lower one. If you select a lower one, part of persistent connections will be interrupted.
    - If **autoscaling.enable** is set to **true**, changes to this parameter will not take effect.
    - If the flavor type is **L7**, the load balancer uses the fixed flavors and will be billed by the flavor you select.
    - If the flavor type is **L7_elastic_max**, the load balancer uses the elastic flavors and will be billed by how many LCUs you use.
    - This parameter is not supported by gateway load balancers.
    
    [The value can only be **l7_flavor.elb.shared**.](tag:hcso_dt)
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  --loadbalancer.name
    optional    string    body    **Definition**: Specifies the load balancer name.
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 255 Unicode characters, including letters and more. It can be left blank.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.auto_pay
    optional    boolean    body    **Definition**: Specifies whether the payment will be automatically deducted from your account balance when an order is submitted.
    
    **Constraints**: If you use the automatic payment mode, only your account balance can be used. If you want to use a voucher, do not use the automatic payment mode, and select the voucher for the payment in the Billing Center.
    
    **Range**:
    - **true**: The order will be automatically paid.
    - **false**: The order will not be automatically paid.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.change_mode
    optional    string    body    **Definition**: Specifies the flavor change type. 
    
    **Constraints**: N/A
    
    **Range**:
    - **immediate**: The flavor change is applied immediately.
    - **delay**: The flavor change is applied after the current subscription period ends.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.cloud_service_console_url
    optional    string    body    **Definition**: Specifies the console URL of the cloud service to be displayed. After an order is paid, the URL is embedded on the page indicating a successful payment.
    This parameter is required only for the console and is invisible in the API reference.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.period_num
    optional    integer    body    **Definition**: Specifies the number of subscription periods. The value varies with the operation policy.
    
    **Constraints**: This parameter takes effect only when **change_mode** is set to **delay**.
    
    **Range**:
    - The value ranges from 1 to 9, if **period_type** is set to **month**.
    - The value ranges from 1 to 3, if **period_type** is set to **year**.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.period_type
    optional    string    body    **Definition**: Specifies the subscription period type.
    
    **Constraints**: This parameter takes effect only when **change_mode** is set to **delay**.
    
    **Range**:
    - **month**: monthly subscription
    - **year**: yearly subscription
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.promotion_info
    optional    string    body    **Definition**: Specifies the promotion information.
    This parameter is transparently transmitted by the cloud service to the subscription API on the console. This parameter is invisible in the API reference.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.protection_reason
    optional    string    body    **Definition**: Specifies why modification protection is enabled. 
    
    **Constraints**: This parameter is valid only when **protection_status** is set to **consoleProtection**.
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
    
    **Default value**: N/A
  --loadbalancer.protection_status
    optional    string    body    **Definition**: Specifies the protection status.
    
    **Constraints**: N/A
    
    **Range**:
    - **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: N/A
  --loadbalancer.proxy_protocol_extensions.[N].extension.ep_id
    optional    string    body    **Definition**: Specifies the VPC endpoint ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.proxy_protocol_extensions.[N].extension.ep_service_id
    optional    string    body    **Definition**: Specifies the VPC endpoint service ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.proxy_protocol_extensions.[N].ipv6_vip_address
    optional    string    body    **Definition**: Specifies the IPv6 address.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.proxy_protocol_extensions.[N].vip_address
    optional    string    body    **Definition**: Specifies the IPv4 address.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.vip_address
    optional    string    body    **Definition**: Specifies the private IPv4 address of the load balancer.
    
    **Constraints**: The IP address must be from the IPv4 subnet where the load balancer resides and should not be occupied by other services.
    
    **Range**: The IP address must be in [0-255].[0-255].[0-255].[0-255] format, for example, 192.168.1.1.
    
    **Default value**: N/A
    
    Note: This parameter can be updated only when **guaranteed** is set to **true**.
  --loadbalancer.vip_port_id
    optional    string    body    **Definition**: Specifies an existing IPv4 port when modifying a load balancer.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.vip_subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the IPv4 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    You can query parameter **neutron_subnet_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    Updating **vip_subnet_cidr_id** changes the IPv4 subnet where the load balancer is located, and new IPv4 addresses will be assigned to the load balancer. However, the IPv6 subnet will not change.
    
    **Constraints**:
    - If **vip_address** is also specified, the IP address specified by **vip_address** must be in the subnet specified by **vip_subnet_cidr_id**.
    - The subnet specified by **vip_subnet_cidr_id** must be in the VPC specified by **vpc_id**.
    + This parameter can be updated only when **guaranteed** is set to **true**.
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
    
    > If this parameter is set to **null**, the IPv4 addresses will be unbound from the load balancer. Do not specify this parameter if no IPv4 subnet needs to be changed.
  --loadbalancer.waf_failure_action
    optional    string    body    **Definition**: Specifies traffic distributing policies when the WAF is faulty.
    
    **Constraints**: This parameter takes effect only when WAF is enabled for the load balancer.
    
    **Range**: **discard** indicates traffic will not be distributed. **forward** indicates traffic will be distributed to the default backend servers.
    
    **Default value**: **forward**
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB UpdateLoadBalancer/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB UpdateLoadBalancer/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "loadbalancer": {
      "admin_state_up": true,
      "autoscaling": {
        "enable": true,
        "min_l7_flavor_id": "string"
      },
      "charge_mode": "string",
      "deletion_protection_enable": true,
      "description": "string",
      "elb_virsubnet_ids": [
        {}
      ],
      "gw_flavor_id": "string",
      "ip_target_enable": true,
      "ipv6_bandwidth": {
        "id": "string"
      },
      "ipv6_vip_address": "string",
      "ipv6_vip_port_id": "string",
      "ipv6_vip_virsubnet_id": "string",
      "l4_flavor_id": "string",
      "l7_flavor_id": "string",
      "name": "string",
      "prepaid_options": {
        "auto_pay": true,
        "change_mode": "immediate",
        "cloud_service_console_url": "string",
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      },
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "proxy_protocol_extensions": [
        {
          "extension": {
            "ep_id": "string",
            "ep_service_id": "string"
          },
          "ipv6_vip_address": "string",
          "vip_address": "string"
        }
      ],
      "vip_address": "string",
      "vip_port_id": "string",
      "vip_subnet_cidr_id": "string",
      "waf_failure_action": "discard"
    }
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
hcloud ELB UpdateLoadBalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  loadbalancer_id
    string    **Definition**: Specifies the load balancer ID. [(This parameter is returned when the billing mode of the load balancer is yearly/monthly.)](tag:hws)
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  order_id
    string    **Definition**: Specifies the order ID. [(This parameter is returned when the billing mode of the load balancer is yearly/monthly.)](tag:hws)
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "availability_zone_list": [
      "AZ1",
      "AZ2",
      "dc3"
    ],
    "billing_info": null,
    "created_at": "2019-04-20T03:10:37Z",
    "deletion_protection_enable": false,
    "description": "loadbalancer",
    "eips": [],
    "enterprise_project_id": "0",
    "guaranteed": true,
    "id": "2e073bf8-edfe-4e51-a699-d915b0b8af89",
    "ipv6_vip_address": null,
    "ipv6_vip_port_id": null,
    "ipv6_vip_virsubnet_id": null,
    "l4_flavor_id": null,
    "l4_scale_flavor_id": null,
    "l7_flavor_id": null,
    "l7_scale_flavor_id": null,
    "listeners": [
      {
        "id": "41937176-bf64-4b58-8e0d-9ff2d0d32c54"
      },
      {
        "id": "abc6ac93-ad0e-4765-bd5a-eec632efde56"
      },
      {
        "id": "b9d8ba97-6d60-467d-838d-f3550b54c22a"
      },
      {
        "id": "fd797ebd-263d-4b18-96e9-e9188d36c69e"
      }
    ],
    "name": "loadbalancer-update",
    "operating_status": "ONLINE",
    "pools": [
      {
        "id": "0aabcaa8-c35c-4ddc-a60c-9032d0ac0b80"
      },
      {
        "id": "165d9092-396e-4a8d-b398-067496a447d2"
      }
    ],
    "project_id": "b2782e6708b8475c993e6064bc456bf8",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "public_border_group": "center",
    "tags": [],
    "updated_at": "2019-05-24T02:11:58Z",
    "vip_address": null,
    "vip_port_id": null,
    "vip_subnet_cidr_id": null,
    "vpc_id": "2037c5bb-e04b-4de2-9300-9051af18e417"
  },
  "request_id": "010dad1e-32a3-4405-ab83-62a1fc5f8722"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
