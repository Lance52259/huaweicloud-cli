# CreateLoadBalancer

[This API is used to create a dedicated load balancer.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,dt,ctc,cmcc,sbc,hk_sbc)
[This API is used to create a load balancer.](tag:hcso,hk_vdf,srg,fcs,tm,hk_tm,ct)

When you create a load balancer, note the following:

+ Specify **vip_subnet_cidr_id** if you want to bind a private IPv4 address to the load balancer.

+ Specify **publicip** and either **vpc_id** or **vip_subnet_cidr_id** if you want to bind a new IPv4 EIP to the load balancer.

+ Specify **publicip_ids** and either **vpc_id** or **vip_subnet_cidr_id** if you want to bind an existing IPv4 EIP to the load balancer.

+ Specify **ipv6_vip_virsubnet_id** if you want to bind a private IPv6 address to the load balancer.

+ Specify both **ipv6_vip_virsubnet_id** and **ipv6_bandwidth** if you want to bind a public IPv6 address to the load balancer.

+ Specify **l4_flavor_id** if you want to create a network load balancer and **l7_flavor_id** to create an application load balancer. Specify both **l4_flavor_id** and **l7_flavor_id** if you want to create a load balancer that can work at both Layer 4 and Layer 7.

[+ Specify **prepaid_options** if you want to create a yearly/monthly load balancer.](tag:hws)

+ If **prepaid_options** is not specified, pay-per-use load balancers will be created, which are billed by fixed specifications or elastic specifications you have selected for **l4_flavor_id** and **l7_flavor_id** when creating the load balancer.
+ If you want to create a gateway load balancer, note the following:
    + Set **loadbalancer_type** to **gateway** and do not specify **vip_address** and **ipv6_vip_address**. 
    + Specify either **vip_subnet_cidr_id** or **ipv6_subnet_cidr_id**, or both. If they are both specified, they must be the same subnet.
    + You cannot bind an EIP to gateway load balancers. 
    + Specify **gw_flavor_id** if you need a given flavor.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/loadbalancers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --loadbalancer.availability_zone_list.[N]
    required    array<string>    body    **Definition**: Specifies the list of AZs where the load balancers are created.
    You can query the AZs by calling the API (GET https://{ELB_Endpoint}/v3/{project_id}/elb/availability-zones). Select one or more AZs in the same set.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    > If disaster recovery is required, you are advised to select multiple AZs.
  --loadbalancer.admin_state_up
    optional    boolean    body    **Definition**: Specifies whether the load balancer is enabled.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: enabled
    - **false**: disabled
    
    **Default value**: **true**
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  --loadbalancer.autoscaling.enable
    optional    boolean    body    **Definition**: Specifies whether to enable elastic scaling for the load balancer.
    
    **Constraints**: This parameter is not supported by gateway load balancers.
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
  --loadbalancer.autoscaling.min_l7_flavor_id
    optional    string    body    **Definition**: Specifies the ID of the minimum elastic flavor at Layer 7.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.billing_info
    optional    string    body    **Definition**: Provides resource billing information.
    
    **Constraints**: N/A
    
    **Range**:
    - If the value is left blank, the resource is billed on a pay-per-use basis.
    [- If the value is not left blank, the resource is billed on a yearly/monthly basis. The value must be in the format of *order_id:product_id:region_id:project_id*, for example, CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f.](tag:hws)
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  --loadbalancer.charge_mode
    optional    string    body    **Definition**: Specifies the charge mode of the load balancer.
    
    **Constraints**: You are not recommended to specify this parameter. The charge mode will be selected based on the value you have specified for **l4_flavor_id** or **l7_flavor_id**.
    
    **Range**:
    - **flavor**: billed by the fixed flavor you select.
    - **lcu**: billed by how many LCUs you have used.
    
    **Default value**:
    - If this parameter is not specified during the creation of a shared load balancer, **flavor** is selected by default.
    - If you create a dedicated load balancer, this parameter is ignored. The charge mode will be selected based on the value you have specified for **l4_flavor_id** or **l7_flavor_id**.
  --loadbalancer.deletion_protection_enable
    optional    boolean    body    **Definition**: Specifies whether to enable deletion protection for the load balancer.
    
    **Constraints**: Before deleting a load balancer, you need to disable deletion protection first.
    
    **Range**:
    + **false**: This option will not be enabled.
    + **true**: This option will be enabled.
    
    **Default value**: **false**
  --loadbalancer.description
    optional    string    body    **Definition**: Provides supplementary information about the load balancer.
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 255 Unicode characters, including letters and more. It can be left blank.
    
    **Default value**: N/A
  --loadbalancer.elb_virsubnet_ids.[N]
    optional    array<string>    body    **Definition**: (OpenStack Neutron API) Specifies the network IDs of backend subnets where the load balancers work. A load balancer uses IP addresses in the backend subnet to communicate with backend servers (such as in health check and FullNAT scenarios).
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets?vpc_id=xxxx).
    
    **Constraints**:
    - The backend subnet must be in the VPC where the load balancer works.
    - You need to specify a backend subnet for the load balancer and add rules to the security group associated with the backend server to allow access from the backend subnet.
    - If there is more than one subnet, the first subnet in the list will be used to assign IP addresses.
    - If this parameter is not specified, the network IDs will be used based on the following rules:
        - If IPv6 is enabled for a load balancer, the network IDs of subnets specified in **ipv6_vip_virsubnet_id** will be used.
        - If IPv6 is not enabled for a load balancer, the network IDs of subnets specified in **vip_subnet_cidr_id** will be used.
        - If a load balancer only works on the public network, any subnet in the VPC where the load balancer is deployed will be used. The subnet with the most available IP addresses is preferred.
    - A load balancer uses IP addresses in the backend subnet to communicate with backend servers (such as in health check, and FullNAT scenarios). To prevent traffic from being blocked by the security groups associated with backend servers, add security group rules to allow access from the backend subnet of the load balancer to backend servers.
    - In the elastic scaling scenario, the reserved IP addresses may change. It is recommended that you should add security group rules to allow access from the backend subnet of the load balancer instead of only allowing certain IP addresses.
    - You are advised to use a dedicated subnet with sufficient IP addresses for easier O&M.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.enterprise_project_id
    optional    string    body    **Definition**: Specifies the ID of the enterprise project. If no enterprise project ID is specified during resource creation, 0 is returned, indicating that the resource belongs to the default enterprise project.
    
    **Constraints**: The enterprise project ID cannot be **""**, **0**, or an enterprise project ID that does not exist.
    
    **Range**: N/A
    
    **Default value**: **0**
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --loadbalancer.guaranteed
    optional    boolean    body    **Definition**: Specifies whether to create a shared or dedicated load balancer.
    
    Currently, the value can only be **true**. If the value is set to **false**, 400 Bad Request will be returned.
    
    **Range**:
    - **true**: Dedicated load balancers will be created.
    - **false**: Shared load balancers will be created.
    
    **Default value**: **true**
  --loadbalancer.gw_flavor_id
    optional    string    body    Specifies the flavor ID of the gateway load balancer.
    
    **Constraints**:
    - This parameter is used only for gateway load balancers. Network and application load balancers do not support this parameter.
    - **gw_flavor_id** must be specified when you create a gateway load balancer. The value cannot be empty.
    - If the flavor type is **gwlb**, the load balancer uses the fixed flavors and will be billed by the flavor you select.
    - If the flavor type is **gwlb_elastic_max**, the load balancer uses the elastic flavors and will be billed by how many LCUs you use.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.id
    optional    string    body    **Definition**: Specifies the load balancer ID.
    
    **Constraints**: This parameter is unsupported. Please do not use it.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.instance_id
    optional    string    body    **Definition**: Specifies the ID of the instance with which the load balancer is associated.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.instance_type
    optional    string    body    **Definition**: Specifies the internal service to which the load balancer belongs.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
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
    
    **Default value**: **false**
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --loadbalancer.ipv6_bandwidth.id
    optional    string    body    **Definition**: Specifies the ID of the shared bandwidth.
  --loadbalancer.ipv6_vip_address
    optional    string    body    **Definition**: Specifies the IPv6 address used by the load balancer.
    
    **Constraints**:
    - The IPv6 address must be one in the subnet defined by **ipv6_vip_virsubnet_id**.
    - Subnets defined by **elb_virsubnet_ids** must support IPv4/IPv6 dual stack.
    - **ipv6_vip_address** is not supported by gateway load balancers.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  --loadbalancer.ipv6_vip_virsubnet_id
    optional    string    body    **Definition**: Specifies the ID of the IPv6 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    
    **Constraints**:
    - This parameter is mandatory if you need to create a load balancer with a private IPv6 address. You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    - **vpc_id**, **vip_subnet_cidr_id**, and **ipv6_vip_virsubnet_id** cannot be left blank at the same time. The subnet specified by **vip_subnet_cidr_id** and the subnet specified by **ipv6_vip_virsubnet_id** must be in the VPC specified by **vpc_id**.
    - IPv6 must have been enabled for the subnet where the load balancer resides.
    - **vip_subnet_cidr_id** and **ipv6_vip_virsubnet_id** cannot be left blank at the same time when you create gateway load balancers. Their values must be the IPv4 subnet ID and IPv6 network ID of the same subnet.
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  --loadbalancer.l4_flavor_id
    optional    string    body    **Definition**: Specifies the ID of a flavor at Layer 4.
    
    **Constraints**:
    [- You can query parameter **id** in the response by calling the API (GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L4).
    - If neither **l4_flavor_id** nor **l7_flavor_id** is specified, the default flavor is used. The default flavor varies by site.
    - If the flavor type is **L4**, the load balancer uses the fixed flavors and will be billed by the flavor you select.
    - If the flavor type is **L4_elastic_max**, the load balancer uses the elastic flavors and will be billed by how many LCUs you use.](tag:hws,hws_hk,hws_eu,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb)
    - This parameter is not supported by gateway load balancers.
    [- The value can only be **l4_flavor.elb.shared**.](tag:hcso_dt)
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  --loadbalancer.l7_flavor_id
    optional    string    body    **Definition**: Specifies the ID of a flavor at Layer 7.
    
    **Constraints**:
    [- You can query parameter **id** in the response by calling the API (GET https://{ELB_Endpoint}/v3/{project_id}/elb/flavors?type=L7).
    - If neither **l4_flavor_id** nor **l7_flavor_id** is specified, the default flavor is used. The default flavor varies by site.
    - If the flavor type is **L7**, the load balancer uses the fixed flavors and will be billed by the flavor you select.
    - If the flavor type is **L7_elastic_max**, the load balancer uses the elastic flavors and will be billed by how many LCUs you use.](tag:hws,hws_hk,hws_eu,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb)
    - This parameter is not supported by gateway load balancers.
    [- The value can only be **l7_flavor.elb.shared**.](tag:hcso_dt)
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  --loadbalancer.loadbalancer_type
    optional    string    body    **Definition**: Specifies the load balancer type.
    
    **Constraints**: N/A
    
    **Range**:
    - **gateway**: gateway load balancers
    - **null**: other types of load balancers
    
    **Default value**: **null**
  --loadbalancer.name
    optional    string    body    **Definition**: Specifies the load balancer name.
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 255 Unicode characters, including letters and more. It can be left blank.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.auto_pay
    optional    boolean    body    **Definition**: Specifies whether an order is automatically paid using your account balance without manual operations.
    
    **Constraints**: If you use the automatic payment mode, only your account balance can be used. If you want to use a voucher, do not use the automatic payment mode, and select the voucher for the payment in the Billing Center.
    
    **Range**:
    - **true**: The order will be automatically paid.
    - **false**: The order will not be automatically paid.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.auto_renew
    optional    boolean    body    **Definition**: Specifies whether to enable automatic renewal.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Enable automatic renewal.
    - **false** (default): Disable automatic renewal.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.cloud_service_console_url
    optional    string    body    **Definition**: Specifies the console URL of the cloud service to be displayed. After an order is paid, the URL is embedded on the page indicating a successful payment.
    
    **Constraints**: This parameter can be used on the console and is invisible in the API reference.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.period_num
    optional    integer    body    **Definition**: Specifies the number of subscription periods.
    
    **Constraints**: N/A
    
    **Range**:
    - The value ranges from 1 to 9, if **period_type** is set to **month**.
    - The value ranges from 1 to 3, if **period_type** is set to **year**.
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.period_type
    optional    string    body    **Definition**: Specifies the subscription period type.
    
    **Constraints**: N/A
    
    **Range**:
    - **month**: monthly subscription
    - **year**: yearly subscription
    
    **Default value**: N/A
  --loadbalancer.prepaid_options.promotion_info
    optional    string    body    **Definition**: Specifies the promotion information.
    
    **Constraints**: This parameter is transparently transmitted by the cloud service to the subscription API on the console. This parameter is invisible in the API reference.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.project_id
    optional    string    body    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
    
    **Default value**: N/A
    
    > This parameter is invalid. The project ID in the URL is used.
  --loadbalancer.protection_reason
    optional    string    body    **Definition**: Specifies why modification protection is enabled. 
    
    **Constraints**: This parameter is valid only when **protection_status** is set to **consoleProtection**.
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
    
    **Default value**: N/A
  --loadbalancer.protection_status
    optional    string    body    **Definition**: Specifies the protection status. This parameter is used to prevent resources from being modified by accident on the console. If this parameter is set to **consoleProtection**, you cannot modify resource settings on the console.
    
    **Constraints**: You can call APIs to modify resource attributes, such as resource tags. This improves user experience on the console, for example, preventing accidental modification.
    
    **Range**:
    - **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: **nonProtection**
  --loadbalancer.provider
    optional    string    body    **Definition**: Specifies the provider of the load balancer. 
    
    **Constraints**: N/A
    
    **Range**: The value can only be **vlb** and does not need to be specified.
    
    **Default value**: **vlb**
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
  --loadbalancer.publicip.bandwidth.billing_info
    optional    string    body    **Definition**: Provides resource billing information.
    
    [**Constraints**:
    If **billing_info** is left blank, the bandwidth is billed on the pay-per-use basis.](tag:hws)
    [**Constraints**: N/A](tag:hws,hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  --loadbalancer.publicip.bandwidth.charge_mode
    optional    string    body    **Definition**: Specifies how the bandwidth used by the EIP is billed.
    
    **Constraints**: This parameter is mandatory if **id** is set to **null**.
    [Currently, the bandwidth can be billed only by traffic.](tag:hws_eu,g42,hk_g42,dt,hcso_dt)
    
    **Range**:
    - **bandwidth**: billed by bandwidth
    - **traffic**: billed by traffic
    **Default value**: N/A
  --loadbalancer.publicip.bandwidth.id
    optional    string    body    **Definition**: Specifies the ID of the shared bandwidth. An existing shared bandwidth is used.
    
    **Constraints**: The ID must be an existing shared bandwidth ID. There is no need to specify this parameter if the billing mode is yearly/monthly. This parameter will be ignored if it is left blank.
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.publicip.bandwidth.name
    optional    string    body    **Definition**: Specifies the bandwidth name.
    
    **Constraints**:
    
    - This parameter is mandatory if **share_type** is set to **PER**.
    - This parameter will be ignored if the bandwidth reference has a specific ID.
    
    **Range**: The value can contain 1 to 64 characters, including digits, letters, underscores (_), hyphens (-), and periods (.).
    
    **Default value**: N/A
  --loadbalancer.publicip.bandwidth.share_type
    optional    string    body    **Definition**: Specifies the bandwidth type.
    
    **Constraints**:
    - This parameter is mandatory when **id** is set to **null**. It will be ignored if the value of **id** is not **null**.
    - The bandwidth ID must be specified if the bandwidth type is set to **WHOLE**.
    - The bandwidth type cannot be **WHOLE** for IPv6 EIPs.
    
    **Range**:
    - **PER**: dedicated bandwidths
    - **WHOLE**: shared bandwidths
    
    **Default value**: N/A
  --loadbalancer.publicip.bandwidth.size
    optional    integer    body    **Definition**: Specifies the bandwidth size.
    
    **Constraints**:
    - This parameter is mandatory if **id** is set to **null**.
    - The minimum increment for bandwidth adjustment varies by bandwidth range. The details are as follows:
        - The minimum increment is 1 Mbit/s if the bandwidth range is from 0 Mbit/s to 300 Mbit/s.
        - The minimum increment is 50 Mbit/s if the bandwidth range is from 301 Mbit/s to 1,000 Mbit/s.     
        - The minimum increment is 500 Mbit/s if the bandwidth is greater than 1,000 Mbit/s.
    
    **Range**: The default value ranges from 1 Mbit/s to 2,000 Mbit/s, which may vary by region and can be viewed on the management console.
    
    **Default value**: N/A
  --loadbalancer.publicip.billing_info
    optional    string    body    **Definition**: Provides billing information about the EIP.
    
    **Constraints**:
    - If the value is left blank, the resource is billed on a pay-per-use basis.
    [- If the value is not left blank, the resource is billed on a yearly/monthly basis. The value must be in the format of *order_id:product_id:region_id:project_id*.](tag:hws)
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  --loadbalancer.publicip.description
    optional    string    body    **Definition**: Provides supplementary information about the EIP.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer.publicip.ip_version
    optional    integer    body    **Definition**: Specifies the IP address version.
    
    **Constraints**: N/A 
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    **Default value**: **4**
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  --loadbalancer.publicip.network_type
    optional    string    body    **Definition**: Specifies the EIP type. The default value is **5_bgp**. For more information, see the API for assigning an EIP in the *Virtual Private Cloud API Reference*.
    
    [**Constraints**: In the CN South-Shenzhen region, the value can only be **5_gray**.](tag:hws)
    [**Constraints**: The value can only be **5_gray**.](tag:dt)
    
    **Range**: **5_bgp** (dynamic BGP EIPs)
    
    **Default value**: **5_bgp**
  --loadbalancer.publicip_ids.[N]
    optional    array<string>    body    **Definition**: Specifies the IDs of the EIPs bound to the load balancer.
    
    **Constraints**:
    - Only the first EIP in the array will be bound.
    - This parameter is not supported by gateway load balancers.
  --loadbalancer.service_lb_mode
    optional    string    body    **Definition**: Specifies load balancer mode.
    
    **Constraints**: N/A
    
    **Range**:
    - **lb**: Cross-tenant access is not supported.
    - **ep**: Cross-tenant access is supported.
    
    **Default value**: **lb**
    
    This parameter is unsupported. Please do not use it.
  --loadbalancer.tags.[N].key
    optional    string    body    **Definition**: Specifies the tag key.
    
    **Range**: N/A
  --loadbalancer.tags.[N].value
    optional    string    body    **Definition**: Specifies the tag value.
    
    **Range**: N/A
  --loadbalancer.vip_address
    optional    string    body    **Definition**: Specifies the private IPv4 address of the load balancer. The IP address must be from the IPv4 subnet where the load balancer resides and should not be used by other services.
    
    **Constraints**:
    - **vip_subnet_cidr_id** is also required if **vip_address** is specified.
    - If only **vip_subnet_cidr_id** is specified, the system will automatically assign a private IPv4 address to the load balancer.
    - If neither **vip_address** nor **vip_subnet_cidr_id** is specified, no private IPv4 address will be assigned, and the value of **vip_address** will be **null**.
    - **vip_address** cannot be specified for gateway load balancers.
    
    **Range**: The IP address must be in [0-255].[0-255].[0-255].[0-255] format, for example, 192.168.1.1.
    
    **Default value**: N/A
  --loadbalancer.vip_subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the IPv4 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    
    **Constraints**:
    - This parameter is mandatory if you need to create a load balancer with a private IPv4 address. You can query parameter **neutron_subnet_id** in the response by calling the VPC API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets).
    - **vpc_id**, **vip_subnet_cidr_id**, and **ipv6_vip_virsubnet_id** cannot be left blank at the same time. The subnet specified by **vip_subnet_cidr_id** and the subnet specified by **ipv6_vip_virsubnet_id** must be in the VPC specified by **vpc_id**.
    - The subnet specified by **vip_subnet_cidr_id** must be in the VPC specified by **vpc_id** if both **vpc_id** and **vip_subnet_cidr_id** are specified.
    - **vip_subnet_cidr_id** and **ipv6_vip_virsubnet_id** cannot be left blank at the same time when you create gateway load balancers. Their values must be the IPv4 subnet ID and IPv6 network ID of the same subnet.
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
  --loadbalancer.vpc_id
    optional    string    body    **Definition**: Specifies the ID of the VPC where the load balancer is located.
    
    Constraints:
    - You can query parameter **id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/vpcs).
    - **vpc_id**, **vip_subnet_cidr_id**, and **ipv6_vip_virsubnet_id** cannot be left blank at the same time. The subnet specified by **vip_subnet_cidr_id** and the subnet specified by **ipv6_vip_virsubnet_id** must be in the VPC specified by **vpc_id**.
    
    **Range**: The ID must be in UUID format and can contain up to 36 characters.
    
    **Default value**: N/A
  --loadbalancer.waf_failure_action
    optional    string    body    **Definition**: Specifies traffic distribution policies when the WAF is faulty.
    
    **Constraints**: This parameter takes effect only when WAF is enabled for the load balancer.
    
    **Range**:
    - **discard**: Traffic will not be distributed.
    - **forward**: Traffic will be distributed to the backend servers.
    
    **Default value**: **forward**
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateLoadBalancer/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateLoadBalancer/v3 --skeleton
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
      "availability_zone_list": [
        {}
      ],
      "billing_info": "string",
      "charge_mode": "flavor",
      "deletion_protection_enable": true,
      "description": "string",
      "elb_virsubnet_ids": [
        {}
      ],
      "enterprise_project_id": "string",
      "guaranteed": true,
      "gw_flavor_id": "string",
      "id": "string",
      "instance_id": "string",
      "instance_type": "string",
      "ip_target_enable": true,
      "ipv6_bandwidth": {
        "id": "string"
      },
      "ipv6_vip_address": "string",
      "ipv6_vip_virsubnet_id": "string",
      "l4_flavor_id": "string",
      "l7_flavor_id": "string",
      "loadbalancer_type": "string",
      "name": "string",
      "prepaid_options": {
        "auto_pay": true,
        "auto_renew": true,
        "cloud_service_console_url": "string",
        "period_num": 0,
        "period_type": "month",
        "promotion_info": "string"
      },
      "project_id": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "provider": "string",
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
      "publicip": {
        "bandwidth": {
          "billing_info": "string",
          "charge_mode": "bandwidth",
          "id": "string",
          "name": "string",
          "share_type": "PER",
          "size": 0
        },
        "billing_info": "string",
        "description": "string",
        "ip_version": 0,
        "network_type": "string"
      },
      "publicip_ids": [
        {}
      ],
      "service_lb_mode": "lb",
      "tags": [
        {
          "key": "string",
          "value": "string"
        }
      ],
      "vip_address": "string",
      "vip_subnet_cidr_id": "string",
      "vpc_id": "string",
      "waf_failure_action": "discard"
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
hcloud ELB CreateLoadBalancer/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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
    string    **Definition**: Specifies the order number. [(This parameter is returned when the billing mode of the load balancer is yearly/monthly.)](tag:hws)
    
    **Range**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "loadbalancer": {
    "admin_state_up": true,
    "autoscaling": {
      "enable": false,
      "min_l7_flavor_id": ""
    },
    "availability_zone_list": [],
    "billing_info": null,
    "created_at": "2023-03-22T07:59:57Z",
    "description": "",
    "eips": [
      {
        "eip_address": "88.88.87.205",
        "eip_id": "3388574a-4f6f-4471-869e-97d74d21eee9",
        "ip_version": 4
      }
    ],
    "elb_virsubnet_ids": [],
    "elb_virsubnet_type": null,
    "enterprise_project_id": "134f2181-5720-47e7-bd78-1356ed3737d6",
    "frozen_scene": null,
    "global_eips": [],
    "guaranteed": false,
    "id": "29cc669b-3ac8-4498-9094-bdf6193425c2",
    "ip_target_enable": false,
    "ipv6_vip_address": null,
    "ipv6_vip_port_id": null,
    "ipv6_vip_virsubnet_id": null,
    "l4_flavor_id": null,
    "l4_scale_flavor_id": null,
    "l7_flavor_id": null,
    "l7_scale_flavor_id": null,
    "listeners": [],
    "name": "my_loadbalancer",
    "operating_status": "ONLINE",
    "pools": [],
    "project_id": "060576798a80d5762fafc01a9b5eedc7",
    "provider": "vlb",
    "provisioning_status": "ACTIVE",
    "public_border_group": "center",
    "publicips": [
      {
        "ip_version": 4,
        "publicip_address": "88.88.87.205",
        "publicip_id": "3388574a-4f6f-4471-869e-97d74d21eee9"
      }
    ],
    "tags": [
      {
        "key": "tab_key",
        "value": "tag1"
      }
    ],
    "updated_at": "2023-03-22T07:59:59Z",
    "vip_address": "192.168.0.214",
    "vip_port_id": "98697944-0cc7-4d3b-a829-001c2fb82232",
    "vip_subnet_cidr_id": "abf31f3b-706e-4e55-a6dc-f2fcc707fd3a",
    "vpc_id": "a1f33a4c-95b9-48a7-9350-684e2ed844b3",
    "waf_failure_action": ""
  },
  "request_id": "bf29597181cb81b30d19f1a0115a157d"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
