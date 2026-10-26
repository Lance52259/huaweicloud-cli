# ListLoadBalancers

This API is used to query all load balancers.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/loadbalancers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies whether the load balancer is enabled.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: enabled
    - **false**: disabled
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  --autoscaling
    optional    array<string>    query    **Definition**: Specifies whether to enable elastic scaling. Example:
    "autoscaling": {
        "enable": "true"
    }
    
    Multiple values can be used for query in the format of:
    *autoscaling=enable=true&autoscaling=enable=false*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42,hcso,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b)
  --availability_zone_list
    optional    array<string>    query    **Definition**: Specifies the list of AZs where the load balancers are created.
    Multiple values can be used for query in the format of:
    *availability_zone_list=xxx&availability_zone_list=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --billing_info
    optional    array<string>    query    **Definition**: Provides resource billing information.
    Multiple values can be used for query in the format of:
    *billing_info=xxx&billing_info=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg)
  --deletion_protection_enable
    optional    boolean    query    **Definition**: Specifies whether to enable deletion protection.
    
    **Constraints**: N/A
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: N/A
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
  --description
    optional    array<string>    query    **Definition**: Provides supplementary information about the load balancer.
    Multiple values can be used for query in the format of:
    *description=xxx&description=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --eips
    optional    array<string>    query    **Definition**: Specifies the EIP bound to the load balancer. The following is an example:
    "eips": [
        {
            "eip_id": "e9b72a9d-4275-455e-a724-853504e4d9c6",
            "eip_address": "88.88.14.122",
            "ip_version": 4
        }
    ]
    If you want to query the load balancers that have the above EIP bound, you can use the following format:
    eips=ip_version%3D4&eips=eip_address%3D88.88.14.122&eips=eip_id%3De9b72a9d-4275-455e-a724-853504e4d9c6
    Multiple values can be used for query.
    - If **eip_id** is used as the query condition, the format is *eips=eip_id=xxx&eips=eip_id=xxx*.
    - If **eip_address** is used as the query condition, the format is *eips=eip_address=xxx&eips=eip_address=xxx*.
    - If **ip_version** is used as the query condition, the format is *eips=ip_version=xxx&eips=ip_version=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    Note that this parameter has the same meaning as **publicips**.
  --elb_virsubnet_type
    optional    array<string>    query    **Definition**: Specifies the type of the subnet on the downstream plane.
    Multiple values can be used for query in the format of:
    *elb_virsubnet_type=ipv4&elb_virsubnet_type=dualstack*.
    
    **Constraints**: N/A
    
    **Range**:
    - **ipv4**: IPv4 subnets
    - **dualstack**: subnets that support IPv4/IPv6 dual stack
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project where the load balancer is used.
    Multiple values can be used for query in the format of:
    *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:loadbalancers:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:loadbalancers:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --global_eips
    optional    array<string>    query    **Definition**: Specifies the EIP bound to the load balancer. The following shows an example:
    {
        "global_eips": [
            {
                "global_eip_id": "24000000-0000-0000-0000-100000000001",
                "global_eip_address": "10.10.10.10",
                "ip_version": 4
            }
        ]
    }
    Multiple values can be used for query in the format of:
    + If **global_eip_id** is used as the query condition, the format is *global_eips=global_eip_id=xxx&global_eips=global_eip_id=xxx*.
    + If **global_eip_address** is used as the query condition, the format is *global_eips=global_eip_address=xxx&global_eips=global_eip_address=xxx*.
    + If **ip_version** is used as the query condition, the format is *global_eips=ip_version=xxx&global_eips=ip_version=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --guaranteed
    optional    boolean    query    **Definition**: Specifies whether the load balancer is a dedicated load balancer.
    
    **Constraints**: N/A
    
    **Range**:
    - **false**: The load balancer is a shared load balancer.
    - **true**: The load balancer is a dedicated load balancer.
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the load balancer ID.
    Multiple values can be used for query in the format of:
    *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --include_recycle_bin
    optional    boolean    query    **Definition**: Specifies whether to query the load balancers in the recycle bin. 
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: Load balancers in the recycle bin will be returned.
    - **false**: Load balancers in the recycle bin will not be returned.
    
    **Default value**: N/A
  --ip_version
    optional    array<integer>    query    **Definition**: Specifies the IP address version.
    Multiple values can be used for query in the format of:
    *ip_version=xxx&ip_version=xxx*.
    
    **Constraints**: N/A
    
    **Range**: **4** (IPv4 addresses) or **6** (IPv6 addresses)
    
    **Default value**: N/A
    
    [IPv6 is unsupported. The value cannot be **6**.](tag:dt)
  --ipv6_vip_address
    optional    array<string>    query    **Definition**: Specifies the IPv6 address of the load balancer.
    Multiple values can be used for query in the format of:
    *ipv6_vip_address=xxx&ipv6_vip_address=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  --ipv6_vip_port_id
    optional    array<string>    query    **Definition**: Specifies the ID of the port bound to the IPv6 address of the load balancer. 
    Multiple values can be used for query in the format of:
    *ipv6_vip_port_id=xxx&ipv6_vip_port_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  --ipv6_vip_virsubnet_id
    optional    array<string>    query    **Definition**: Specifies the ID of the IPv6 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    Multiple values can be used for query in the format of:
    *ipv6_vip_virsubnet_id=xxx&ipv6_vip_virsubnet_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  --l4_flavor_id
    optional    array<string>    query    **Definition**: Specifies the ID of a flavor at Layer 4.
    Multiple values can be used for query in the format of:
    *l4_flavor_id=xxx&l4_flavor_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  --l4_scale_flavor_id
    optional    array<string>    query    **Definition**: Specifies the ID of an elastic flavor at Layer 4.
    Multiple values can be used for query in the format of:
    *l4_scale_flavor_id=xxx&l4_scale_flavor_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    This parameter is unsupported. Please do not use it.
  --l7_flavor_id
    optional    array<string>    query    **Definition**: Specifies the ID of a flavor at Layer 7.
    Multiple values can be used for query in the format of:
    *l7_flavor_id=xxx&l7_flavor_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  --l7_scale_flavor_id
    optional    array<string>    query    **Definition**: Specifies the ID of an elastic flavor at Layer 7.
    Multiple values can be used for query in the format of:
    *l7_scale_flavor_id=xxx&l7_scale_flavor_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    This parameter is unsupported. Please do not use it.
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --loadbalancer_type
    optional    string    query    **Definition**: Specifies the load balancer type.
    
    **Constraints**: N/A
    
    **Range**:
    - **gateway**: gateway load balancers
    - **null**: other types of load balancers
    
    **Default value**: N/A
  --log_group_id
    optional    string    query    **Definition**: Specifies the ID of the log group that is associated with the load balancer.
    Multiple values can be used for query in the format of:
    *log_group_id=xxx&log_group_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --log_topic_id
    optional    string    query    **Definition**: Specifies the ID of the log topic that is associated with the load balancer.
    Multiple values can be used for query in the format of:
    *log_topic_id=xxx&log_topic_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --marker
    optional    string    query    **Definition**: Specifies the ID of the last record on the previous page.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If the parameter is not specified, only resources on the first page are queried.
    + This parameter cannot be left blank or set to an invalid ID.
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_address
    optional    array<string>    query    **Definition**: Specifies the private IP address of the ECS that is associated with the load balancer as a backend server. This is a query parameter and will not be included in the response.
    Multiple values can be used for query in the format of:
    *member_address=xxx&member_address=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_device_id
    optional    array<string>    query    **Definition**: Specifies the ID of the ECS that is associated with the load balancer as a backend server. This is a query parameter and will not be included in the response.
    Multiple values can be used for query in the format of:
    *member_device_id=xxx&member_device_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the load balancer name.
    Multiple values can be used for query in the format of:
    *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --operating_status
    optional    array<string>    query    **Definition**: Specifies the operating status of the load balancer.
    Multiple values can be used for query in the format of:
    *operating_status=xxx&operating_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **ONLINE**: running
    - **FROZEN**: frozen
    
    **Default value**: N/A
  --page_reverse
    optional    boolean    query    **Definition**: Specifies whether to use reverse query.
    
    **Constraints**:
    + This parameter must be used together with **limit**.
    + If **page_reverse** is set to **true** and you want to query the resources on the previous page, set the value of **marker** to the value of **previous_marker**.
    
    **Range**:
    + **true**: Query resources on the previous page.
    + **false**: Query resources on the next page.
    
    **Default value**: **false**
  --protection_status
    optional    array<string>    query    **Definition**: Specifies the protection status.
    
    **Constraints**: N/A
    
    **Range**:
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: **nonProtection**
  --provisioning_status
    optional    array<string>    query    **Definition**: Specifies the provisioning status of the load balancer.
    Multiple values can be used for query in the format of:
    *provisioning_status=xxx&provisioning_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **ACTIVE**: in use
    - **PENDING_DELETE**: deleting
    
    **Default value**: N/A
  --publicips
    optional    array<string>    query    **Definition**: Specifies the EIP bound to the load balancer. The following is an example:
    "publicips=": [
        {
            "public_id": "e9b72a9d-4275-455e-a724-853504e4d9c6",
            "public_address": "88.88.14.122",
            "ip_version": 4
        }
    ]
    If you want to query the load balancers that have the above EIP bound, you can use the following format:
    publicips=ip_version%3D4&publicips=public_address%3D88.88.14.122&publicips=public_id%3De9b72a9d-4275-455e-a724-853504e4d9c6
    Multiple values can be used for query.
    - If **publicip_id** is used as the query condition, the format is *publicips=publicip_id=xxx&publicips=publicip_id=xxx*.
    
    - If **publicip_address** is used as the query condition, the format is *publicips=publicip_address=xxx&publicips=publicip_address=xxx*.
    
    - If **ip_version** is used as the query condition, the format is *publicips=ip_version=xxx&publicips=ip_version=xxx*.
    
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    
    Note: This parameter has the same meaning as **eips**.
  --vip_address
    optional    array<string>    query    **Definition**: Specifies the private IPv4 address of the load balancer.
    Multiple values can be used for query in the format of:
    *vip_address=xxx&vip_address=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --vip_port_id
    optional    array<string>    query    **Definition**: Specifies the ID of the port bound to the private IPv4 address of the load balancer.
    Multiple values can be used for query in the format of:
    *vip_port_id=xxx&vip_port_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --vip_subnet_cidr_id
    optional    array<string>    query    **Definition**: Specifies the ID of the IPv4 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    Multiple values can be used for query in the format of:
    *vip_subnet_cidr_id=xxx&vip_subnet_cidr_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --vpc_id
    optional    array<string>    query    **Definition**: Specifies the ID of the VPC where the load balancer is located.
    Multiple values can be used for query in the format of *vpc_id=xxx&vpc_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListLoadBalancers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListLoadBalancers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "admin_state_up": true,
    "autoscaling": [
      "value1"
    ],
    "availability_zone_list": [
      "value1"
    ],
    "billing_info": [
      "value1"
    ],
    "deletion_protection_enable": true,
    "description": [
      "value1"
    ],
    "eips": [
      "value1"
    ],
    "elb_virsubnet_type": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "global_eips": [
      "value1"
    ],
    "guaranteed": true,
    "id": [
      "value1"
    ],
    "include_recycle_bin": true,
    "ip_version": [
      "value1"
    ],
    "ipv6_vip_address": [
      "value1"
    ],
    "ipv6_vip_port_id": [
      "value1"
    ],
    "ipv6_vip_virsubnet_id": [
      "value1"
    ],
    "l4_flavor_id": [
      "value1"
    ],
    "l4_scale_flavor_id": [
      "value1"
    ],
    "l7_flavor_id": [
      "value1"
    ],
    "l7_scale_flavor_id": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_type": "value",
    "log_group_id": "value",
    "log_topic_id": "value",
    "marker": "value",
    "member_address": [
      "value1"
    ],
    "member_device_id": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "operating_status": [
      "value1"
    ],
    "page_reverse": true,
    "protection_status": [
      "value1"
    ],
    "provisioning_status": [
      "value1"
    ],
    "publicips": [
      "value1"
    ],
    "vip_address": [
      "value1"
    ],
    "vip_port_id": [
      "value1"
    ],
    "vip_subnet_cidr_id": [
      "value1"
    ],
    "vpc_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListLoadBalancers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  loadbalancers.[N].id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  loadbalancers.[N].description
    string    **Definition**: Provides supplementary information about the load balancer.
    
    **Range**: N/A
  loadbalancers.[N].provisioning_status
    string    **Definition**: Specifies the provisioning status of the load balancer.
    
    **Range**:
    - **ACTIVE**: in use
    - **PENDING_DELETE**: deleting
  loadbalancers.[N].admin_state_up
    boolean    **Definition**: Specifies whether the load balancer is enabled.
    
    **Range**:
    - **true**: enabled
    - **false**: disabled
    
    [This parameter is unsupported. Please do not use it.](tag:dt)
  loadbalancers.[N].provider
    string    **Definition**: Specifies the provider of the load balancer. The value is fixed to **vlb**. 
    
    **Range**: N/A
  loadbalancers.[N].pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  loadbalancers.[N].listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  loadbalancers.[N].operating_status
    string    **Definition**: Specifies the operating status of the load balancer.
    
    **Range**:
    - **ONLINE**: The load balancer is online.
    - **FROZEN**: The load balancer is frozen.
  loadbalancers.[N].name
    string    **Definition**: Specifies the load balancer name.
    
    **Range**: N/A
  loadbalancers.[N].project_id
    string    **Definition**: Specifies the ID of the project where the load balancer is used.
    
    **Range**: N/A
  loadbalancers.[N].vip_subnet_cidr_id
    string    **Definition**: Specifies the ID of the IPv4 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    
    **Range**: N/A
  loadbalancers.[N].vip_address
    string    **Definition**: Specifies the private IPv4 address of the load balancer.
    
    **Range**: N/A
  loadbalancers.[N].vip_port_id
    string    **Definition**: Specifies the ID of the port bound to the private IPv4 address of the load balancer.
    [When you create a load balancer, the system automatically creates a port and associates it with a security group. However, the security group will not take effect.
    ](tag:dt,hcso_dt)
    
    **Range**: N/A
  loadbalancers.[N].tags.[N].key
    string    **Definition**: Specifies the tag key.
    
    **Range**: N/A
  loadbalancers.[N].tags.[N].value
    string    **Definition**: Specifies the tag value.
    
    **Range**: N/A
  loadbalancers.[N].created_at
    string    **Definition**: Specifies the time when the load balancer was created.
    
    **Range**:
    The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
  loadbalancers.[N].updated_at
    string    **Definition**: Specifies the time when the load balancer was updated.
    
    **Range**:
    The value must be in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
  loadbalancers.[N].guaranteed
    boolean    **Definition**: Specifies whether the load balancer is a dedicated load balancer.
    
    **Range**:
    - **false**: The load balancer is a shared load balancer.
    - **true**: The load balancer is a dedicated load balancer.
  loadbalancers.[N].vpc_id
    string    **Definition**: Specifies the ID of the VPC where the load balancer is located.
    
    **Range**: N/A
  loadbalancers.[N].eips.[N].eip_id
    string    **Definition**: Specifies the EIP ID.
    
    **Range**: N/A
  loadbalancers.[N].eips.[N].eip_address
    string    **Definition**: Specifies the EIP.
    
    **Range**: N/A
  loadbalancers.[N].eips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancers.[N].ipv6_vip_address
    string    **Definition**: Specifies the IPv6 address of the load balancer.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  loadbalancers.[N].ipv6_vip_virsubnet_id
    string    **Definition**: Specifies the ID of the IPv6 subnet where the load balancer is located. This subnet is also called the frontend subnet.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  loadbalancers.[N].ipv6_vip_port_id
    string    **Definition**: Specifies the ID of the port bound to the IPv6 address of the load balancer. 
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not use this parameter.](tag:dt)
  loadbalancers.[N].availability_zone_list.[N]
    array<string>    **Definition**: Specifies the list of AZs where the load balancers are created.
    
    **Range**: N/A
  loadbalancers.[N].enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  loadbalancers.[N].billing_info
    string    **Definition**: Provides resource billing information.
    
    **Range**:
    - If the value is left blank, the resource is billed on a pay-per-use basis.
    [- If the value is not left blank, the resource is billed on a yearly/monthly basis. The value must be in the format of *order_id:product_id:region_id:project_id*. For example, CS2107161019CDJZZ:OFFI569702121789763584:az1:057ef081eb00d2732fd1c01a9be75e6f.](tag:hws)
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,srg,fcs,fcs_vm,dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,ct)
  loadbalancers.[N].l4_flavor_id
    string    **Definition**: Specifies the ID of a flavor at Layer 4. 
    If the current load balancer is an elastic flavor instance, this parameter defines the maximum elastic flavor at Layer 4.
    
    **Range**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,fcs)
  loadbalancers.[N].l4_scale_flavor_id
    string    **Definition**: Specifies the ID of an elastic flavor at Layer 4.
    
    **Range**: N/A
    
    > This parameter has been discarded. Do not use it.
  loadbalancers.[N].l7_flavor_id
    string    **Definition**: Specifies the ID of a flavor at Layer 7. 
    If the current load balancer is an elastic flavor instance, this parameter defines the maximum elastic flavor at Layer 7.
    
    **Range**: N/A
    
    [All load balancers share bandwidth resources. This parameter is unsupported. Please do not use it.](tag:hk_vdf,srg,fcs)
  loadbalancers.[N].l7_scale_flavor_id
    string    **Definition**: Specifies the ID of an elastic flavor at Layer 7.
    
    **Range**: N/A
    
    > This parameter has been discarded. Do not use it.
  loadbalancers.[N].gw_flavor_id
    string    **Definition**: Specifies the flavor ID of the gateway load balancer.
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  loadbalancers.[N].loadbalancer_type
    string    **Definition**: Specifies the load balancer type.
    
    **Range**:
    - **gateway**: gateway load balancers
    - **null**: other types of load balancers
    
    This parameter is unsupported. Please do not use it.
  loadbalancers.[N].publicips.[N].publicip_id
    string    **Definition**: Specifies the EIP ID.
    
    **Range**: N/A
  loadbalancers.[N].publicips.[N].publicip_address
    string    **Definition**: Specifies the EIP.
    
    **Range**: N/A
  loadbalancers.[N].publicips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 address
    - **6**: IPv6 address
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancers.[N].global_eips.[N].global_eip_id
    string    **Definition**: Specifies the ID of the global EIP.
    
    **Range**: N/A
  loadbalancers.[N].global_eips.[N].global_eip_address
    string    **Definition**: Specifies the global EIP.
    
    **Range**: N/A
  loadbalancers.[N].global_eips.[N].ip_version
    integer    **Definition**: Specifies the IP address version.
    
    **Range**:
    - **4**: IPv4 addresses
    - **6**: IPv6 addresses
    
    [IPv6 is not supported. Do not set this parameter to **6**.](tag:dt)
  loadbalancers.[N].elb_virsubnet_ids.[N]
    array<string>    **Definition**: Specifies the network IDs of subnets on the downstream plane.
    
    **Range**: N/A
  loadbalancers.[N].elb_virsubnet_type
    string    **Definition**: Specifies the type of the subnet on the downstream plane.
    
    **Range**:
    - **ipv4**: IPv4 subnets
    - **dualstack**: subnets that support IPv4/IPv6 dual stack
  loadbalancers.[N].ip_target_enable
    boolean    **Definition**: Specifies whether to add backend servers that are not in the load balancer's VPC.
    [If you set it to **true**, you can associate servers in a VPC connected through a VPC peering connection, in a VPC connected through a cloud connection, or in an on-premises data center at the other end of a Direct Connect or VPN connection, by using server IP addresses.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,dt,hcso_dt,hws_eu)
    [If you set it to **true**, you can associate servers in a VPC connected through a VPC peering connection, in a VPC connected through a cloud connection, or in an on-premises data center at the other end of a Direct Connect or VPN connection, by using server IP addresses.](tag:srg,fcs)
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  loadbalancers.[N].frozen_scene
    string    **Definition**: Specifies the scenario where the load balancer is frozen.
    If there are multiple scenarios, separate them with commas (,).
    
    **Range**:
    [- **POLICE**: The load balancer is frozen due to security reasons.](tag:hws)
    - **ILLEGAL**: The load balancer is frozen due to violation of laws and regulations.
    - **VERIFY**: Your account has not completed real-name authentication.
    - **PARTNER**: The load balancer is frozen by the partner.
    - **ARREAR**: The load balancer is frozen due to arrears.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42,dt,hcso_dt,ocb,hws_ocb)
  loadbalancers.[N].deletion_protection_enable
    boolean    **Definition**: Specifies whether to enable deletion protection. This parameter is returned only when the deletion protection is enabled in the current region.
    
    **Range**:
    - **false**: This option will be disabled.
    - **true**: This option will be enabled.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  loadbalancers.[N].autoscaling.enable
    boolean    **Definition**: Specifies whether to enable elastic scaling for the load balancer.
    
    **Range**:
    + **true**: This option will be enabled.
    - **false**: This option will be disabled.
  loadbalancers.[N].autoscaling.min_l7_flavor_id
    string    **Definition**: Specifies the ID of the minimum elastic flavor at Layer 7. 
    
    **Range**: N/A
  loadbalancers.[N].public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancers.[N].charge_mode
    string    **Definition**: Specifies the charge mode of the load balancer.
    
    **Range**:
    + **flavor**: billed by the fixed flavor you select. 
    + **lcu**: billed by how many LCUs you have used.
    - Null: If it is a shared load balancer, it is free. If it is a dedicated load balancer, it will be billed by the fixed flavor you select.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_hk,hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  loadbalancers.[N].service_lb_mode
    string    **Definition**: Specifies load balancer mode.
    
    **Range**:
    - **lb**: Cross-tenant access is not supported.
    - **ep**: Cross-tenant access is supported.
    
    This parameter is unsupported. Please do not use it.
  loadbalancers.[N].instance_type
    string    **Definition**: Specifies the internal service to which the load balancer belongs.
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  loadbalancers.[N].instance_id
    string    **Definition**: Specifies the ID of the instance with which the load balancer is associated.
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  loadbalancers.[N].proxy_protocol_extensions.[N].vip_address
    string    **Definition**: Specifies the IPv4 address.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancers.[N].proxy_protocol_extensions.[N].ipv6_vip_address
    string    **Definition**: Specifies the IPv6 address.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancers.[N].proxy_protocol_extensions.[N].extension.ep_id
    string    **Definition**: Specifies the VPC endpoint ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancers.[N].proxy_protocol_extensions.[N].extension.ep_service_id
    string    **Definition**: Specifies the VPC endpoint service ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  loadbalancers.[N].waf_failure_action
    string    **Definition**: Specifies traffic distribution policies when the WAF is faulty.
    
    **Range**: **discard** indicates traffic will not be distributed. **forward** indicates traffic will be distributed to the default backend servers.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_test,hcs,hcs_sm,hcso,hk_vdf,srg,fcs,fcs_vm,mix,hcso_g42,hcso_g42_b,hcso_dt,dt,ocb,ctc,cmcc,tm,ct,sbc,g42,hws_ocb,hk_sbc,hk_tm,hk_g42)
  loadbalancers.[N].protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    - **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
  loadbalancers.[N].protection_reason
    string    **Definition**: Specifies why modification protection is enabled. 
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
  loadbalancers.[N].log_group_id
    string    **Definition**: Specifies the ID of the log group that is associated with the load balancer.
    
    **Range**: N/A
  loadbalancers.[N].log_topic_id
    string    **Definition**: Specifies the ID of the log topic that is associated with the load balancer.
    
    **Range**: N/A
  loadbalancers.[N].custom_qos_limit.l4.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections at Layer 4.
    
    **Range**: N/A
  loadbalancers.[N].custom_qos_limit.l4.cps
    integer    **Definition**: Specifies the maximum number of new connections at Layer 4.
    
    **Range**: N/A
  loadbalancers.[N].custom_qos_limit.l7.connection
    integer    **Definition**: Specifies the maximum number of concurrent connections at Layer 7.
    
    **Range**: N/A
  loadbalancers.[N].custom_qos_limit.l7.cps
    integer    **Definition**: Specifies the maximum number of new connections at Layer 7.
    
    **Range**: N/A
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "loadbalancers": [
    {
      "admin_state_up": true,
      "autoscaling": {
        "enable": false,
        "min_l7_flavor_id": ""
      },
      "availability_zone_list": [
        "az1"
      ],
      "billing_info": null,
      "created_at": "2021-07-26T03:12:37Z",
      "description": "",
      "eips": [],
      "elb_virsubnet_ids": [
        "0b9e3c5e-3ec8-46b3-bab9-80b1450e59ee"
      ],
      "elb_virsubnet_type": "dualstack",
      "enterprise_project_id": "0",
      "frozen_scene": null,
      "guaranteed": true,
      "id": "65672f7e-2024-4c39-9198-98249da479c5",
      "ip_target_enable": false,
      "ipv6_vip_address": "2001:db8:a583:4cb:d6b8:f8b4:4211:fe72",
      "ipv6_vip_port_id": "5186bb47-24e5-4171-b795-62d22846db9b",
      "ipv6_vip_virsubnet_id": "0b9e3c5e-3ec8-46b3-bab9-80b1450e59ee",
      "l4_flavor_id": "aa06b26b-9ff9-43c6-92b9-41e0f746bca6",
      "l4_scale_flavor_id": null,
      "l7_flavor_id": "e2a5675c-a181-444e-b9a5-17b052dc7fb9",
      "l7_scale_flavor_id": null,
      "listeners": [
        {
          "id": "dc9572eb-a5b2-47b3-a982-44892d833892"
        }
      ],
      "log_group_id": null,
      "log_topic_id": null,
      "name": "dxq_2021_07_26_11_12_37",
      "operating_status": "ONLINE",
      "pools": [
        {
          "id": "dc6b01c4-f704-4427-a4c2-21cd5f58d177"
        }
      ],
      "project_id": "057ef081eb00d2732fd1c01a9be75e6f",
      "provider": "vlb",
      "provisioning_status": "ACTIVE",
      "public_border_group": "center",
      "publicips": [],
      "tags": [],
      "updated_at": "2021-07-26T03:12:37Z",
      "vip_address": "172.16.0.152",
      "vip_port_id": "b289f890-a6fa-4405-a9cc-fe62b8a3bed0",
      "vip_subnet_cidr_id": "96e52038-7983-462f-8a96-415d8a280b13",
      "vpc_id": "6e0ee31f-7a46-4530-b32f-ce41f30959d4"
    },
    {
      "admin_state_up": true,
      "autoscaling": {
        "enable": false,
        "min_l7_flavor_id": ""
      },
      "availability_zone_list": [
        "az1"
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
      "id": "cce5318e-c79a-4f68-94a2-9fb285c6efbe",
      "ip_target_enable": false,
      "ipv6_vip_address": null,
      "ipv6_vip_port_id": null,
      "ipv6_vip_virsubnet_id": null,
      "l4_flavor_id": "636ba721-935a-4ca5-a685-8076ce0e4148",
      "l4_scale_flavor_id": null,
      "l7_flavor_id": null,
      "l7_scale_flavor_id": null,
      "listeners": [
        {
          "id": "0ae21c37-8b90-4e73-8a35-eedde6d2538c"
        }
      ],
      "log_group_id": null,
      "log_topic_id": null,
      "name": "elb-reset",
      "operating_status": "ONLINE",
      "pools": [
        {
          "id": "904ecca6-8ebb-4974-9c5c-61d1d66fba17"
        }
      ],
      "project_id": "057ef081eb00d2732fd1c01a9be75e6f",
      "provider": "vlb",
      "provisioning_status": "RECYCLING",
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
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "cce5318e-c79a-4f68-94a2-9fb285c6efbe",
    "previous_marker": "65672f7e-2024-4c39-9198-98249da479c5"
  },
  "request_id": "46b7d911-cece-408c-a2cc-55c78ab025d8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
