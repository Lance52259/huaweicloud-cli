# ListPools

This API is used to query all backend server groups.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the backend server group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --any_port_enable
    optional    boolean    query    **Definition**: Specifies whether **any_port_enable** is enabled. If this option is enabled, the listener routes the requests to the backend server over the same port as the frontend port.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enabled) or **false** (disabled).
    
    **Default value**: N/A
  --az_affinity
    optional    array<string>    query    **Definition**: Specifies whether AZ affinity of a backend server group is enabled. The following is an example:
    "az_affinity": {
                "enable": "true"
            }
    
    Multiple values can be used for query in the format of *az_affinity=enable=true&az_affinity=enable=false*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --connection_drain
    optional    boolean    query    **Definition**: Specifies a **connection_drain** value for query, in the format of **connection_drain=true** or **connection_drain=false**.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --description
    optional    array<string>    query    **Definition**: Specifies supplementary information about the backend server group.
    
    Multiple descriptions can be used for query in the format of *description=xxx&description=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of:
    *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:pools:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:pools:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --healthmonitor_id
    optional    array<string>    query    **Definition**: Specifies the ID of the health check configured for the backend server group.
    
    Multiple IDs can be used for query in the format of *healthmonitor_id=xxx&healthmonitor_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --id
    optional    array<string>    query    **Definition**: Specifies the ID of the backend server group.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ip_version
    optional    array<string>    query    **Definition**: Specifies the IP address version supported by the backend server group.
    
    Multiple versions can be used for query in the format of *ip_version=xxx&ip_version=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --lb_algorithm
    optional    array<string>    query    **Definition**: Specifies the load balancing algorithm used by the load balancer to route requests to backend servers in the associated backend server group.
    
    Multiple algorithms can be used for query in the format of *lb_algorithm=xxx&lb_algorithm=xxx*.
    
    **Constraints**: N/A
    
    **Range**: 
    + **ROUND_ROBIN**: weighted round robin
    + **LEAST_CONNECTIONS**: weighted least connections
    + **SOURCE_IP**: source IP hash
    + **QUIC_CID**: connection ID
    + **2_TUPLE_HASH**: 2-tuple hash that is only available for IP backend server groups
    + **3_TUPLE_HASH**: 3-tuple hash that is only available for IP backend server groups
    + **5_TUPLE_HASH**: 5-tuple hash that is only available for IP backend server groups
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --listener_id
    optional    array<string>    query    **Definition**: Specifies the IDs of the associated listeners, including the listeners associated through forwarding policies. 
    
    Multiple IDs can be used for query in the format of *listener_id=xxx&listener_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --loadbalancer_id
    optional    array<string>    query    **Definition**: Specifies the ID of the load balancer with which the backend server group is associated.
    
    Multiple IDs can be used for query in the format of *loadbalancer_id=xxx&loadbalancer_id=xxx*.
    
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
    optional    array<string>    query    **Definition**: Specifies the IP address of the backend server. This is a query parameter and will not be included in the response.
    
    Multiple IP addresses can be used for query in the format of *member_address=xxx&member_address=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_deletion_protection_enable
    optional    boolean    query    **Definition**: Specifies whether to enable deletion protection.
    
    **Constraints**: N/A
    
    **Range**: **false** (disable this option) or **true** (enable this option). All resources will be queried if this parameter is not passed.
    
    **Default value**: N/A
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
  --member_device_id
    optional    array<string>    query    **Definition**: Specifies the ID of the ECS that is associated with the load balancer as a backend server. This is a query parameter and will not be included in the response.
    
    Multiple IDs can be used for query in the format of *member_device_id=xxx&member_device_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member_instance_id
    optional    array<string>    query    **Definition**: Specifies the backend server ID. This is a query parameter and will not be included in the response.
    
    Multiple IDs can be used for query in the format of *member_instance_id=xxx&member_instance_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --name
    optional    array<string>    query    **Definition**: Specifies the backend server group name.
    
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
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
  --pool_health
    optional    string    query    **Definition**: Specifies a **pool_health** value for query, in the format of **minimum_healthy_member_count=0** or **minimum_healthy_member_count=1**.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --protection_status
    optional    array<string>    query    **Definition**: Specifies the protection status. 
    
    **Constraints**: N/A
    
    **Range**: 
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: N/A
  --protocol
    optional    array<string>    query    **Definition**: Specifies the protocol used by the backend server group to receive requests from the load balancer.
    Multiple protocols can be used for query in the format of *protocol=xxx&protocol=xxx*.
    
    **Constraints**: N/A
    
    **Range**: The value can be **TCP**, **UDP**, **IP**, **TLS**, **HTTP**, **HTTPS**, **GRPC**, or **QUIC**.
    
    **Default value**: N/A
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  --public_border_group
    optional    string    query    **Definition**: Specifies the public border group.
    Multiple public border groups can be queried in the format of *public_border_group=xxx&public_border_group=xxx*.
    
    **Constraints**: N/A
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    **Default value**: N/A
  --quic_cid_len
    optional    integer    query    **Definition**: Specifies the QUIC connection ID that is used to query backend server groups. It is used only as a query condition but not as a response parameter.
    Multiple values can be used for query in the format of *quic_cid_len=3&quic_cid_len=5*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --quic_cid_offset
    optional    integer    query    **Definition**: Specifies the QUIC connection ID offset that is used to query backend server groups. It is used only as a query condition but not as a response parameter.
    Multiple values can be used for query in the format of *quic_cid_offset=1&quic_cid_offset=3*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --type
    optional    array<string>    query    **Definition**: Specifies the type of the backend server group.
    
    **Constraints**: N/A
    
    **Range**: 
    + **instance**: Any type of backend servers can be added. **vpc_id** is mandatory.
    + **ip**: Only IP as backend servers can be added. **vpc_id** cannot be specified.
    + **""**: Any type of backend servers can be added.
    
    **Default value**: N/A
  --vpc_id
    optional    array<string>    query    **Definition**: Specifies the ID of the VPC where the backend server group works.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListPools/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListPools/v3 --skeleton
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
    "any_port_enable": true,
    "az_affinity": [
      "value1"
    ],
    "connection_drain": true,
    "description": [
      "value1"
    ],
    "enterprise_project_id": [
      "value1"
    ],
    "healthmonitor_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "lb_algorithm": [
      "value1"
    ],
    "limit": 1,
    "listener_id": [
      "value1"
    ],
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "member_address": [
      "value1"
    ],
    "member_deletion_protection_enable": true,
    "member_device_id": [
      "value1"
    ],
    "member_instance_id": [
      "value1"
    ],
    "name": [
      "value1"
    ],
    "page_reverse": true,
    "pool_health": "value",
    "protection_status": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "public_border_group": "value",
    "quic_cid_len": 1,
    "quic_cid_offset": 1,
    "type": [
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
hcloud ELB ListPools/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  page_info.previous_marker
    string    **Definition**: Specifies the ID of the first record in the pagination query result. If **page_reverse** is set to **true**, this parameter is used together to query resources on the previous page.
    
    **Range**: N/A
  page_info.next_marker
    string    **Definition**: Specifies the ID of the last record in the pagination query result. It is usually used to query resources on the next page.
    
    **Range**: N/A
  page_info.current_count
    integer    **Definition**: Specifies the number of records returned on the current page.
    
    **Range**: N/A
  pools.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the backend server group. The value can only be **true**.
    
    **Range**: **true** (enabled)
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  pools.[N].az_affinity.enable
    boolean    **Definition**: Specifies whether to enable AZ affinity for the backend server group. If this parameter is set to **true**, ELB forwards traffic across the backend servers in the same AZ as the load balancer.
    
    **Constraints**:
    - This parameter is available only for IP, TCP, and UDP backend server groups.
    - This parameter is not available for backend server groups that are associated with TLS listeners.
    - If the parameter is set to **true**, parameter **pool_health** will be ignored.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: N/A
  pools.[N].az_affinity.az_minimum_healthy_member_percentage
    integer    **Definition**: Specifies a percentage that is used to determine the health of an AZ. If the percentage of healthy servers in the AZ of the load balancer falls below the specified value, **az_unhealthy_fallback_strategy** is triggered. **az_minimum_healthy_member_percentage** shows the percentage of backend servers that are healthy in a backend server group of an AZ. The number of healthy servers is rounded up. For example, in AZ A, if there are three backend servers in the backend server group and **az_minimum_healthy_member_percentage** is set to 66%, the number of healthy servers is rounded up to 2 (3 × 0.66 = 1.98). If there are fewer than two healthy servers in AZ A, **az_unhealthy_fallback_strategy** is triggered. If **az_minimum_healthy_member_percentage** is set to 67%, the number of healthy servers is rounded up to 3 (3 × 0.67 = 2.01). If there are fewer than three healthy servers in AZ A, **az_unhealthy_fallback_strategy** is triggered.
    
    **Constraints**:
    - If **enable** is set to **true**, **az_minimum_healthy_member_percentage** and **az_minimum_healthy_member_count** cannot be set to **-1** at the same time.
    - If **enable** is set to **true**, either **az_minimum_healthy_member_percentage** or **az_minimum_healthy_member_count** must be set to **-1**.
    
    **Range**: an integer ranging from **-1** to **100**. An integer from 0 to 100 indicates the percentage of healthy servers in the AZ of the load balancer. **-1** indicates that **az_minimum_healthy_member_count** takes effect.
    
    **Default value**: N/A
  pools.[N].az_affinity.az_minimum_healthy_member_count
    integer    **Definition**: Specifies a number that is used to determine the health of an AZ. If the number of healthy servers in the AZ of the load balancer falls below the specified value, **az_unhealthy_fallback_strategy** is triggered. **az_minimum_healthy_member_count** shows the number of healthy servers in a backend server group of an AZ.
    
    **Constraints**:
    - If **enable** is set to **true**, **az_minimum_healthy_member_percentage** and **az_minimum_healthy_member_count** cannot be set to **-1** at the same time.
    - If **enable** is set to **true**, either **az_minimum_healthy_member_percentage** or **az_minimum_healthy_member_count** must be set to **-1**.
    
    **Range**: an integer ranging from **-1** to **10000**. An integer from 0 to 10000 indicates the number of healthy servers in the AZ of the load balancer. **-1** indicates that **az_minimum_healthy_member_percentage** takes effect.
    
    **Default value**: N/A
  pools.[N].az_affinity.az_unhealthy_fallback_strategy
    string    **Definition**: Specifies how traffic will be distributed across backend servers in an AZ if the percentage or number of healthy servers in the AZ of the load balancer falls below the specified value.
    
    **Range**: 
    - **forward_to_all_member_of_local_az**: forwards requests across all backend servers in the same AZ as the load balancer, even if some servers are unhealthy. 
    - **forward_to_healthy_member_of_remote_az**: forwards requests across healthy backend servers in different AZs from the load balancer. 
    - **forward_to_all_healthy_member**: forwards requests across healthy backend servers in all AZs. 
    - **forward_to_all_member**: forwards requests across all backend servers in all AZs, even if some servers are unhealthy.
    
    **Constraints**: N/A
    
    **Default value**: **forward_to_all_member_of_local_az**
  pools.[N].description
    string    **Definition**: Provides supplementary information about the backend server group.
    
    **Range**: N/A
  pools.[N].healthmonitor_id
    string    **Definition**: Specifies the ID of the health check configured for the backend server group.
    
    **Range**: N/A
  pools.[N].id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  pools.[N].lb_algorithm
    string    **Definition**: Specifies the load balancing algorithm used by the load balancer to route requests to backend servers in the associated backend server group.
    
    **Range**:
    - **ROUND_ROBIN**: weighted round robin
    - **LEAST_CONNECTIONS**: weighted least connections
    - **SOURCE_IP**: source IP hash
    - **QUIC_CID**: connection ID
    - **2_TUPLE_HASH**: 2-tuple hash that is only available for IP backend server groups
    - **3_TUPLE_HASH**: 3-tuple hash that is only available for IP backend server groups
    - **5_TUPLE_HASH**: 5-tuple hash that is only available for IP backend server groups
    - If this parameter is not specified for an IP backend server group, **5_TUPLE_HASH** is used by default.
    [**QUIC_CID** is not supported.](tag:hws_eu,g42,hk_g42,hcso_dt)
    
    [**QUIC_CID** is not supported in the **eu-nl** region.](tag:dt)
  pools.[N].listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  pools.[N].loadbalancers.[N].id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  pools.[N].members.[N].id
    string    Specifies the backend server ID.
    
    **Range**: N/A
  pools.[N].name
    string    **Definition**: Specifies the backend server group name.
    
    **Range**: N/A
  pools.[N].project_id
    string    **Definition**: Specifies the project ID of the backend server group.
    
    **Range**: N/A
  pools.[N].protocol
    string    **Definition**: Specifies the protocol used by the backend server group to receive requests from the load balancer.
    
    **Constraints**: N/A
    
    **Range**: The value can be **TCP**, **UDP**, **IP**, **TLS**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **QUIC**.
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  pools.[N].session_persistence.cookie_name
    string    **Definition**: Specifies the cookie name.
    
    **Range**: The value can contain a maximum of 1,024 characters.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hcso_dt)
  pools.[N].session_persistence.type
    string    **Definition**: Specifies the sticky session type.
    
    **Range**:
    - **SOURCE_IP**: Source IP address-based sticky sessions forward requests from the same IP address to the same backend server.
    - **HTTP_COOKIE**: HTTP cookie-based sticky sessions work by having the load balancer insert a special cookie into the HTTP response. The load balancer reads this cookie in subsequent requests and forwards the requests with this cookie to the same backend server.
    - **APP_COOKIE**: Unlike HTTP cookie-based sticky sessions, application cookie-based sticky sessions require backend servers to insert a cookie of a specified name into responses. The load balancer then forwards subsequent requests with this cookie to the same server that originally issued the cookie.
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
    [QUIC is not supported.](tag:tm)
  pools.[N].session_persistence.persistence_timeout
    integer    **Definition**: Specifies the stickiness duration, in minutes. This parameter will not take effect when **type** is set to **APP_COOKIE**.
    
    **Range**:
    - If the protocol of the backend server group is TCP, UDP, or QUIC, the value ranges from **1** to **60**, and the default value is **1**.
    - If the protocol of the backend server group is HTTP or HTTPS, the value ranges from **1** to **1440**, and the default value is **1440**.
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  pools.[N].ip_version
    string    **Definition**: Specifies the IP address version supported by the backend server group. 
    
    [**Range**:
    - Shared load balancers: The value is fixed at **v4**.
    - Dedicated load balancers: The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    
    [**Range**: **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hcso_dt)
    
    [IPv6 is unsupported. Only **v4** will be returned.](tag:dt)
  pools.[N].slow_start.enable
    boolean    **Definition**: Specifies whether to enable slow start.
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
  pools.[N].slow_start.duration
    integer    **Definition**: Specifies the slow start duration, in seconds.
    
    **Range**: 30 to 1200
  pools.[N].member_deletion_protection_enable
    boolean    **Definition**: Whether to enable removal protection for the backend server. Once the option is enabled, backend servers cannot be removed from the backend server group.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    > Disable deletion protection or removal protection for your resources before deregistering your account.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  pools.[N].created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pools.[N].updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pools.[N].vpc_id
    string    **Definition**: Specifies the ID of the VPC where the backend server group works.
    
    **Range**: N/A
  pools.[N].type
    string    **Definition**: Specifies the backend server group type.
    
    **Range**:
    + **instance**: Any type of backend servers can be added. **vpc_id** is mandatory.
    + **ip**: Only IP as backend servers can be added. **vpc_id** cannot be specified. **type** cannot be set to **ip** if the backend server group protocol is **IP**.
    + **""**: Any type of backend servers can be added.
  pools.[N].protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
  pools.[N].protection_reason
    string    **Definition**: Specifies why modification protection is enabled. 
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
  pools.[N].any_port_enable
    boolean    **Definition**: Specifies whether to enable **any_port_enable** for a backend server group. If this option is enabled, the listener routes the requests to the backend server over the same port as the frontend port. If this option is disabled, the listener routes the requests over the port specified by **protocol_port**.
    
    **Range**: **true** (enable this option) or **false** (disable this option)
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pools.[N].connection_drain.enable
    boolean    **Definition**: Specifies whether to enable **connection_drain**.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
  pools.[N].connection_drain.timeout
    integer    **Definition**: Specifies the deregistration delay timeout, in seconds.
    
    **Constraints**: N/A
    
    **Range**: 10 to 4000
    
    **Constraints**: N/A
  pools.[N].enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  pools.[N].pool_health.minimum_healthy_member_count
    integer    **Definition**: Specifies the number of healthy backend servers below which the backend server group is considered as unhealthy.
    
    **Range**:
    - **0** (default): **pool_health** does not take effect.
    - **1**: **pool_health** takes effect.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pools.[N].public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pools.[N].quic_cid_hash_strategy.len
    integer    **Definition**: Specifies the length of the hash factor in the connection ID. 
    
    **Constraints**: This parameter is valid only when the load balancing algorithm is **QUIC_CID**.
    
    **Range**: 1 to 20
    
    **Default value**: 3
  pools.[N].quic_cid_hash_strategy.offset
    integer    **Definition**: Specifies the start position in the connection ID as the hash factor. 
    
    **Constraints**: This parameter is valid only when the load balancing algorithm is **QUIC_CID**.
    
    **Range**: 0 to 19
    
    **Default value**: 1
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": "0149afd9-18b8-444f-ae7c-87f1b0ddacde",
    "previous_marker": "00ed68a5-8784-424e-8936-8dbb7a9d41e9"
  },
  "pools": [
    {
      "admin_state_up": true,
      "any_port_enable": false,
      "az_affinity": {
        "az_minimum_healthy_member_count": 1,
        "az_minimum_healthy_member_percentage": -1,
        "az_unhealthy_fallback_strategy": "forward_to_all_member_of_local_az",
        "enable": true
      },
      "connection_drain": {
        "enable": true,
        "timeout": 300
      },
      "created_at": "2024-08-19T17:49:53Z",
      "description": "",
      "enterprise_project_id": "0",
      "healthmonitor_id": "a5f47d4c-1187-402f-849c-c0a7767e36f5",
      "id": "00ed68a5-8784-424e-8936-8dbb7a9d41e9",
      "ip_version": "dualstack",
      "lb_algorithm": "ROUND_ROBIN",
      "listeners": [],
      "loadbalancers": [],
      "member_deletion_protection_enable": false,
      "members": [
        {
          "id": "87b1130c-80dc-493d-b98a-add98ea4c6a2"
        }
      ],
      "name": "server_group-0149",
      "pool_health": {
        "minimum_healthy_member_count": 0
      },
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "protocol": "TCP",
      "public_border_group": "center",
      "quic_cid_hash_strategy": null,
      "session_persistence": null,
      "slow_start": null,
      "type": "instance",
      "updated_at": "2024-09-09T09:21:05Z",
      "vpc_id": "651594cf-18a0-4a77-942f-1a4ae216c123"
    },
    {
      "admin_state_up": true,
      "any_port_enable": false,
      "az_affinity": null,
      "connection_drain": null,
      "created_at": "2024-04-29T08:21:47Z",
      "description": "",
      "enterprise_project_id": "0",
      "healthmonitor_id": "9e48250b-4e2a-402a-bc3d-e0c431e82d63",
      "id": "0149afd9-18b8-444f-ae7c-87f1b0ddacde",
      "ip_version": "v4",
      "lb_algorithm": "ROUND_ROBIN",
      "listeners": [],
      "loadbalancers": [],
      "member_deletion_protection_enable": false,
      "members": [
        {
          "id": "bd1500d4-a06d-47d9-bed7-2454b716f63e"
        }
      ],
      "name": "server_group-9930-jpp",
      "pool_health": {
        "minimum_healthy_member_count": 0
      },
      "project_id": "0c1503d710984bad92306faea3654dfd",
      "protection_reason": "",
      "protection_status": "nonProtection",
      "protocol": "HTTP",
      "public_border_group": "center",
      "quic_cid_hash_strategy": null,
      "session_persistence": null,
      "slow_start": {
        "duration": 30,
        "enable": false
      },
      "type": "instance",
      "updated_at": "2024-07-23T03:41:03Z",
      "vpc_id": "60cb5110-771b-4459-89cd-becb303263fc"
    }
  ],
  "request_id": "cc07698a1f12dd65c7d70bf1c56e62e8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
