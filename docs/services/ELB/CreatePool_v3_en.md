# CreatePool

This API is used to create a backend server group.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool.lb_algorithm
    required    string    body    **Definition**: Specifies the load balancing algorithm used by the load balancer to route requests to backend servers in the associated backend server group.
    
    **Constraints**:
    - If the value is **SOURCE_IP** or **QUIC_CID**, the weights of backend servers in the backend server group are invalid.
    - **QUIC_CID** is available only when the protocol of the backend server group is QUIC.
    - [**QUIC_CID** is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    **Range**:
    - **ROUND_ROBIN**: weighted round robin
    - **LEAST_CONNECTIONS**: weighted least connections
    - **SOURCE_IP**: source IP hash
    - **QUIC_CID**: connection ID
    - **2_TUPLE_HASH**: 2-tuple hash that is only available for IP backend server groups
    - **3_TUPLE_HASH**: 3-tuple hash that is only available for IP backend server groups
    - **5_TUPLE_HASH**: 5-tuple hash that is only available for IP backend server groups
    - If this parameter is not specified for an IP backend server group, **5_TUPLE_HASH** is used by default.
    **Default value**: N/A
    [**QUIC_CID** is not supported in the **eu-nl** region.](tag:dt)
  --pool.protocol
    required    string    body    **Definition**: Specifies the protocol used by the backend server group to receive requests.
    
    **Constraints**:
    - If the listener's protocol is **UDP**, the protocol of the backend server group must be **UDP** or **QUIC**.
    - If the listener's protocol is **TCP**, the protocol of the backend server group must be **TCP**.
    - If the listener's protocol is **IP**, the protocol of the backend server group must be **IP**.
    - If the listener's protocol is **HTTP**, the protocol of the backend server group must be **HTTP**.
    - If the listener's protocol is **HTTPS**, the protocol of the backend server group must be **HTTP**, **HTTPS**, or **GRPC**.
    - If the listener's protocol is **TERMINATED_HTTPS**, the protocol of the backend server group must be **HTTP**.
    - If the listener's protocol is **QUIC**, the protocol of the backend server group must be **HTTP**, **HTTPS**, or **GRPC**.
    - If the listener's protocol is **TLS**, the protocol of the backend server group can be **TLS** or **TCP**. If the protocol of the backend server group is TCP, **ip_version** must be set to **v4**.
    - If the backend server group's protocol is **QUIC**, **session_persistence** must be set to **true** and **type** set to **SOURCE_IP**.
    - If the backend server group's protocol is **GRPC**[ or **GRPCS**](tag:not_open), **http2_enable** of the listener must be set to **true**.
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    **Range**: **TCP**, **UDP**, **IP**, **TLS**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **QUIC**
    
    **Default value**: N/A
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  --pool.admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the backend server group. 
    
    **Constraints**: The value can only be **true**.
    
    **Range**: **true**
    
    **Default value**: **true**
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --pool.any_port_enable
    optional    boolean    body    **Definition**: Specifies whether to enable **any_port_enable** for a backend server group. If this option is enabled, the listener routes the requests to the backend server over the same port as the frontend port. If this option is disabled, the listener routes the requests over the port specified by **protocol_port**.
    
    **Constraints**:
    This option is available only for TCP, UDP, or QUIC backend server groups.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: N/A
  --pool.az_affinity.az_minimum_healthy_member_count
    optional    integer    body    **Definition**: Specifies a number that is used to determine the health of an AZ. If the number of healthy servers in the AZ of the load balancer falls below the specified value, **az_unhealthy_fallback_strategy** is triggered. **az_minimum_healthy_member_count** shows the number of healthy servers in a backend server group of an AZ.
    
    **Constraints**:
    - If **enable** is set to **true**, **az_minimum_healthy_member_percentage** and **az_minimum_healthy_member_count** cannot be set to **-1** at the same time.
    - If **enable** is set to **true**, either **az_minimum_healthy_member_percentage** or **az_minimum_healthy_member_count** must be set to **-1**.
    
    **Range**: an integer ranging from **-1** to **10000**. An integer from 0 to 10000 indicates the number of healthy servers in the AZ of the load balancer. **-1** indicates that **az_minimum_healthy_member_percentage** takes effect.
    
    **Default value**: N/A
  --pool.az_affinity.az_minimum_healthy_member_percentage
    optional    integer    body    **Definition**: Specifies a percentage that is used to determine the health of an AZ. If the percentage of healthy servers in the AZ of the load balancer falls below the specified value, **az_unhealthy_fallback_strategy** is triggered. **az_minimum_healthy_member_percentage** shows the percentage of backend servers that are healthy in a backend server group of an AZ. The number of healthy servers is rounded up. For example, in AZ A, if there are three backend servers in the backend server group and **az_minimum_healthy_member_percentage** is set to 66%, the number of healthy servers is rounded up to 2 (3 × 0.66 = 1.98). If there are fewer than two healthy servers in AZ A, **az_unhealthy_fallback_strategy** is triggered. If **az_minimum_healthy_member_percentage** is set to 67%, the number of healthy servers is rounded up to 3 (3 × 0.67 = 2.01). If there are fewer than three healthy servers in AZ A, **az_unhealthy_fallback_strategy** is triggered.
    
    **Constraints**:
    - If **enable** is set to **true**, **az_minimum_healthy_member_percentage** and **az_minimum_healthy_member_count** cannot be set to **-1** at the same time.
    - If **enable** is set to **true**, either **az_minimum_healthy_member_percentage** or **az_minimum_healthy_member_count** must be set to **-1**.
    
    **Range**: an integer ranging from **-1** to **100**. An integer from 0 to 100 indicates the percentage of healthy servers in the AZ of the load balancer. **-1** indicates that **az_minimum_healthy_member_count** takes effect.
    
    **Default value**: N/A
  --pool.az_affinity.az_unhealthy_fallback_strategy
    optional    string    body    **Definition**: Specifies how traffic will be distributed across backend servers in an AZ if the percentage or number of healthy servers in the AZ of the load balancer falls below the specified value.
    
    **Range**: 
    - **forward_to_all_member_of_local_az**: forwards requests across all backend servers in the same AZ as the load balancer, even if some servers are unhealthy. 
    - **forward_to_healthy_member_of_remote_az**: forwards requests across healthy backend servers in different AZs from the load balancer. 
    - **forward_to_all_healthy_member**: forwards requests across healthy backend servers in all AZs. 
    - **forward_to_all_member**: forwards requests across all backend servers in all AZs, even if some servers are unhealthy.
    
    **Constraints**: N/A
    
    **Default value**: **forward_to_all_member_of_local_az**
  --pool.az_affinity.enable
    optional    boolean    body    **Definition**: Specifies whether to enable AZ affinity for the backend server group. If this parameter is set to **true**, ELB forwards traffic across the backend servers in the same AZ as the load balancer.
    
    **Constraints**:
    - This parameter is available only for IP, TCP, and UDP backend server groups.
    - This parameter is not available for backend server groups that are associated with TLS listeners.
    - If the parameter is set to **true**, parameter **pool_health** will be ignored.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: N/A
  --pool.connection_drain.enable
    optional    boolean    body    **Definition**: Specifies whether to enable **connection_drain**.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
  --pool.connection_drain.timeout
    optional    integer    body    **Definition**: Specifies the deregistration delay timeout, in seconds.
    
    **Constraints**: N/A
    
    **Range**: 10 to 4000
    
    **Constraints**: N/A
  --pool.description
    optional    string    body    **Definition**: Provides supplementary information about the backend server group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.enterprise_project_id
    optional    string    body    **Definition**: Specifies the ID of the enterprise project. If no enterprise project ID is specified during resource creation, 0 is returned, indicating that the resource belongs to the default enterprise project.
    
    **Constraints**: The enterprise project ID cannot be **""**, **0**, or an enterprise project ID that does not exist.
    
    **Range**: N/A
    
    **Default value**: **0**
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --pool.ip_version
    optional    string    body    **Definition**: Specifies the IP address version supported by the backend server group. 
    
    **Constraints**: N/A
    
    [**Range**:
    - Shared load balancers: The value is fixed at **v4**.
    - Dedicated load balancers: The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    
    [**Range**: **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hcso_dt)
    
    **Default value**: N/A
    
    [IPv6 is unsupported. Only **v4** will be returned.](tag:dt)
  --pool.listener_id
    optional    string    body    **Definition**: Specifies the ID of the listener with which the backend server group is associated. 
    
    **Constraints**:
    - At least one of **listener_id**, **loadbalancer_id**, and **type** must be specified.
    [- You do not need to specify **listener_id** and **loadbalancer_id** for the backend server group of a dedicated load balancer, but must specify at least one for a shared load balancer.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.loadbalancer_id
    optional    string    body    **Definition**: Specifies the ID of the load balancer with which the backend server group is associated.
    
    **Constraints**:
    - At least one of **listener_id**, **loadbalancer_id**, and **type** must be specified.
    [- You do not need to specify **listener_id** and **loadbalancer_id** for the backend server group of a dedicated load balancer, but must specify at least one for a shared load balancer.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.member_deletion_protection_enable
    optional    boolean    body    **Definition**: Whether to enable removal protection for the backend server. Once the option is enabled, backend servers cannot be removed from the backend server group.
    
    **Constraints**:
    Once the option is enabled, an error will be returned when the following APIs are called to:
    + Delete a load balancer and its associated resources (DELETE /v3/{project_id}/elb/loadbalancers/{loadbalancer_id}/force-elb).
    + Delete a load balancer and its associated EIPs (POST /v3/{project_id}/elb/loadbalancers/{loadbalancer_id}/delete-cascade).
    + Delete a listener and its associated resources (DELETE /v3/{project_id}/elb/listeners/{listener_id}/force).
    + Delete a backend server group and its associated resources (DELETE /v3/{project_id}/elb/pools/{pool_id}/delete-cascade).
    + Remove a backend server (DELETE /v3/{project_id}/elb/pools/{pool_id}/members/{member_id}).
    + Remove backend servers in batches (POST /v3/{project_id}/elb/pools/{pool_id}/members/batch-delete).
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: **false**
    
    > Disable deletion protection or removal protection for your resources before deregistering your account.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  --pool.name
    optional    string    body    **Definition**: Specifies the backend server group name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.pool_health.minimum_healthy_member_count
    optional    integer    body    **Definition**: Specifies the number of healthy backend servers below which the backend server group is considered as unhealthy.
    
    **Range**:
    - **0** (default): **pool_health** does not take effect.
    - **1**: **pool_health** takes effect.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  --pool.project_id
    optional    string    body    **Definition**: Specifies the project ID of the backend server group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.protection_reason
    optional    string    body    **Definition**: Specifies why modification protection is enabled. 
    
    **Constraints**: This parameter is valid only when **protection_status** is set to **consoleProtection**.
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
    
    **Default value**: N/A
  --pool.protection_status
    optional    string    body    **Definition**: Specifies the protection status. 
    
    **Constraints**: N/A
    
    **Range**: 
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
    
    **Default value**: **nonProtection**
  --pool.public_border_group
    optional    string    body    **Definition**: Specifies the public border group.
    
    **Constraints**: N/A
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    **Default value**: N/A
  --pool.quic_cid_hash_strategy.len
    optional    integer    body    **Definition**: Specifies the length of the hash factor in the connection ID. 
    
    **Constraints**: This parameter is valid only when the load balancing algorithm is **QUIC_CID**.
    
    **Range**: 1 to 20
    
    **Default value**: 3
  --pool.quic_cid_hash_strategy.offset
    optional    integer    body    **Definition**: Specifies the start position in the connection ID as the hash factor. 
    
    **Constraints**: This parameter is valid only when the load balancing algorithm is **QUIC_CID**.
    
    **Range**: 0 to 19
    
    **Default value**: 1
  --pool.session_persistence.cookie_name
    optional    string    body    **Definition**: Specifies the cookie name.
    
    **Constraints**:
    - This parameter takes effect only when **type** is set to **APP_COOKIE**. Otherwise, an error will be returned.
    - This parameter is not supported by gateway load balancers. Please do not use it.
    
    **Range**: The value can contain a maximum of 1,024 characters.
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hcso_dt)
  --pool.session_persistence.persistence_timeout
    optional    integer    body    **Definition**: Specifies the stickiness duration, in minutes. 
    
    **Constraints**: This parameter will not take effect when **type** is set to **APP_COOKIE**.
    
    **Range**:
    - If the protocol of the backend server group is TCP or UDP, the value ranges from **1** to **60**, and the default value is **1**.
    - If the protocol of the backend server group is HTTP or HTTPS, the value ranges from **1** to **1440**, and the default value is **1440**.
    
    **Default value**: N/A
  --pool.session_persistence.type
    optional    string    body    **Definition**: Specifies the sticky session type.
    
    [**Constraints**:
    - If the protocol of the backend server group is **TCP** or **UDP**, only **SOURCE_IP** takes effect.
    - If the protocol of the backend server group is **HTTP** or **HTTPS**, only **HTTP_COOKIE** and **APP_COOKIE** take effect.
    - If the backend server group's protocol is **QUIC**, **session_persistence** must be set to **true** and **type** set to **SOURCE_IP**.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,srg,fcs,dt)
    
    [**Constraints**:
    - If the protocol of the backend server group is **TCP** or **UDP**, only **SOURCE_IP** takes effect.
    - If the protocol of the backend server group is **HTTP** or **HTTPS**, only **HTTP_COOKIE** takes effect.](tag:hws_eu,hcso_dt)
    
    **Range**:
    - **SOURCE_IP**: Source IP address-based sticky sessions forward requests from the same IP address to the same backend server.
    - **HTTP_COOKIE**: HTTP cookie-based sticky sessions work by having the load balancer insert a special cookie into the HTTP response. The load balancer reads this cookie in subsequent requests and forwards the requests with this cookie to the same backend server.
    - **APP_COOKIE**: Unlike HTTP cookie-based sticky sessions, application cookie-based sticky sessions require backend servers to insert a cookie of a specified name into responses. The load balancer then forwards subsequent requests with this cookie to the same server that originally issued the cookie.
    
    **Default value**: N/A
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
    [QUIC is not supported.](tag:tm)
  --pool.slow_start.duration
    optional    integer    body    **Definition**: Specifies the slow start duration, in seconds.
    
    **Constraints**: N/A
    
    **Range**: 30 to 1200, in seconds.
    
    **Default value**: 30
  --pool.slow_start.enable
    optional    boolean    body    **Definition**: Specifies whether to enable slow start.
    
    **Constraints**: N/A
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
    
    **Default value**: **false**
  --pool.type
    optional    string    body    **Definition**: Specifies the backend server group type.
    
    **Constraints**:
    - If this parameter is not passed, any type of backend servers can be added. **type** will be returned as an empty string.
    - At least one of **listener_id**, **loadbalancer_id**, and **type** must be specified.
    [- You do not need to specify **listener_id** and **loadbalancer_id** for the backend server group of a dedicated load balancer, but must specify at least one for a shared load balancer.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
    
    **Range**:
    + **instance**: Any type of backend servers can be added. **vpc_id** is mandatory.
    + **ip**: Only IP as backend servers can be added. **vpc_id** cannot be specified. **type** cannot be set to **ip** if the backend server group protocol is **IP**.
    
    **Default value**: N/A
  --pool.vpc_id
    optional    string    body    **Definition**: Specifies the ID of the VPC where the backend server group works.
    
    **Constraints**:
    - The backend server group must be associated with the VPC.
    - Only backend servers in the VPC or IP as backend servers can be added.
    - **type** must be set to **instance**.
    - **vpc_id** must be specified for IP backend server groups. The value must be the same as that defined by **vpc_id** for the load balancer.
    - If **vpc_id** is not specified, VPC ID is determined by the VPC where the backend server works.
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreatePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreatePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "pool": {
      "admin_state_up": true,
      "any_port_enable": true,
      "az_affinity": {
        "az_minimum_healthy_member_count": 0,
        "az_minimum_healthy_member_percentage": 0,
        "az_unhealthy_fallback_strategy": "string",
        "enable": true
      },
      "connection_drain": {
        "enable": true,
        "timeout": 0
      },
      "description": "string",
      "enterprise_project_id": "string",
      "ip_version": "string",
      "lb_algorithm": "string",
      "listener_id": "string",
      "loadbalancer_id": "string",
      "member_deletion_protection_enable": true,
      "name": "string",
      "pool_health": {
        "minimum_healthy_member_count": 0
      },
      "project_id": "string",
      "protection_reason": "string",
      "protection_status": "nonProtection",
      "protocol": "string",
      "public_border_group": "string",
      "quic_cid_hash_strategy": {
        "len": 0,
        "offset": 0
      },
      "session_persistence": {
        "cookie_name": "string",
        "persistence_timeout": 0,
        "type": "SOURCE_IP"
      },
      "slow_start": {
        "duration": 0,
        "enable": true
      },
      "type": "string",
      "vpc_id": "string"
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
hcloud ELB CreatePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  pool.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the backend server group. The value can only be **true**.
    
    **Range**: **true** (enabled)
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  pool.az_affinity.enable
    boolean    **Definition**: Specifies whether to enable AZ affinity for the backend server group. If this parameter is set to **true**, ELB forwards traffic across the backend servers in the same AZ as the load balancer.
    
    **Constraints**:
    - This parameter is available only for IP, TCP, and UDP backend server groups.
    - This parameter is not available for backend server groups that are associated with TLS listeners.
    - If the parameter is set to **true**, parameter **pool_health** will be ignored.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Default value**: N/A
  pool.az_affinity.az_minimum_healthy_member_percentage
    integer    **Definition**: Specifies a percentage that is used to determine the health of an AZ. If the percentage of healthy servers in the AZ of the load balancer falls below the specified value, **az_unhealthy_fallback_strategy** is triggered. **az_minimum_healthy_member_percentage** shows the percentage of backend servers that are healthy in a backend server group of an AZ. The number of healthy servers is rounded up. For example, in AZ A, if there are three backend servers in the backend server group and **az_minimum_healthy_member_percentage** is set to 66%, the number of healthy servers is rounded up to 2 (3 × 0.66 = 1.98). If there are fewer than two healthy servers in AZ A, **az_unhealthy_fallback_strategy** is triggered. If **az_minimum_healthy_member_percentage** is set to 67%, the number of healthy servers is rounded up to 3 (3 × 0.67 = 2.01). If there are fewer than three healthy servers in AZ A, **az_unhealthy_fallback_strategy** is triggered.
    
    **Constraints**:
    - If **enable** is set to **true**, **az_minimum_healthy_member_percentage** and **az_minimum_healthy_member_count** cannot be set to **-1** at the same time.
    - If **enable** is set to **true**, either **az_minimum_healthy_member_percentage** or **az_minimum_healthy_member_count** must be set to **-1**.
    
    **Range**: an integer ranging from **-1** to **100**. An integer from 0 to 100 indicates the percentage of healthy servers in the AZ of the load balancer. **-1** indicates that **az_minimum_healthy_member_count** takes effect.
    
    **Default value**: N/A
  pool.az_affinity.az_minimum_healthy_member_count
    integer    **Definition**: Specifies a number that is used to determine the health of an AZ. If the number of healthy servers in the AZ of the load balancer falls below the specified value, **az_unhealthy_fallback_strategy** is triggered. **az_minimum_healthy_member_count** shows the number of healthy servers in a backend server group of an AZ.
    
    **Constraints**:
    - If **enable** is set to **true**, **az_minimum_healthy_member_percentage** and **az_minimum_healthy_member_count** cannot be set to **-1** at the same time.
    - If **enable** is set to **true**, either **az_minimum_healthy_member_percentage** or **az_minimum_healthy_member_count** must be set to **-1**.
    
    **Range**: an integer ranging from **-1** to **10000**. An integer from 0 to 10000 indicates the number of healthy servers in the AZ of the load balancer. **-1** indicates that **az_minimum_healthy_member_percentage** takes effect.
    
    **Default value**: N/A
  pool.az_affinity.az_unhealthy_fallback_strategy
    string    **Definition**: Specifies how traffic will be distributed across backend servers in an AZ if the percentage or number of healthy servers in the AZ of the load balancer falls below the specified value.
    
    **Range**: 
    - **forward_to_all_member_of_local_az**: forwards requests across all backend servers in the same AZ as the load balancer, even if some servers are unhealthy. 
    - **forward_to_healthy_member_of_remote_az**: forwards requests across healthy backend servers in different AZs from the load balancer. 
    - **forward_to_all_healthy_member**: forwards requests across healthy backend servers in all AZs. 
    - **forward_to_all_member**: forwards requests across all backend servers in all AZs, even if some servers are unhealthy.
    
    **Constraints**: N/A
    
    **Default value**: **forward_to_all_member_of_local_az**
  pool.description
    string    **Definition**: Provides supplementary information about the backend server group.
    
    **Range**: N/A
  pool.healthmonitor_id
    string    **Definition**: Specifies the ID of the health check configured for the backend server group.
    
    **Range**: N/A
  pool.id
    string    **Definition**: Specifies the backend server group ID.
    
    **Range**: N/A
  pool.lb_algorithm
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
  pool.listeners.[N].id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  pool.loadbalancers.[N].id
    string    **Definition**: Specifies the load balancer ID.
    
    **Range**: N/A
  pool.members.[N].id
    string    Specifies the backend server ID.
    
    **Range**: N/A
  pool.name
    string    **Definition**: Specifies the backend server group name.
    
    **Range**: N/A
  pool.project_id
    string    **Definition**: Specifies the project ID of the backend server group.
    
    **Range**: N/A
  pool.protocol
    string    **Definition**: Specifies the protocol used by the backend server group to receive requests from the load balancer.
    
    **Constraints**: N/A
    
    **Range**: The value can be **TCP**, **UDP**, **IP**, **TLS**, **HTTP**, **HTTPS**, **GRPC**[, **GRPCS**](tag:not_open), or **QUIC**.
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  pool.session_persistence.cookie_name
    string    **Definition**: Specifies the cookie name.
    
    **Range**: The value can contain a maximum of 1,024 characters.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hcso_dt)
  pool.session_persistence.type
    string    **Definition**: Specifies the sticky session type.
    
    **Range**:
    - **SOURCE_IP**: Source IP address-based sticky sessions forward requests from the same IP address to the same backend server.
    - **HTTP_COOKIE**: HTTP cookie-based sticky sessions work by having the load balancer insert a special cookie into the HTTP response. The load balancer reads this cookie in subsequent requests and forwards the requests with this cookie to the same backend server.
    - **APP_COOKIE**: Unlike HTTP cookie-based sticky sessions, application cookie-based sticky sessions require backend servers to insert a cookie of a specified name into responses. The load balancer then forwards subsequent requests with this cookie to the same server that originally issued the cookie.
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
    [QUIC is not supported.](tag:tm)
  pool.session_persistence.persistence_timeout
    integer    **Definition**: Specifies the stickiness duration, in minutes. This parameter will not take effect when **type** is set to **APP_COOKIE**.
    
    **Range**:
    - If the protocol of the backend server group is TCP, UDP, or QUIC, the value ranges from **1** to **60**, and the default value is **1**.
    - If the protocol of the backend server group is HTTP or HTTPS, the value ranges from **1** to **1440**, and the default value is **1440**.
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  pool.ip_version
    string    **Definition**: Specifies the IP address version supported by the backend server group. 
    
    [**Range**:
    - Shared load balancers: The value is fixed at **v4**.
    - Dedicated load balancers: The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.
    ](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    
    [**Range**: **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hcso_dt)
    
    [IPv6 is unsupported. Only **v4** will be returned.](tag:dt)
  pool.slow_start.enable
    boolean    **Definition**: Specifies whether to enable slow start.
    
    **Range**:
    - **true**: This option will be enabled.
    - **false**: This option will be disabled.
  pool.slow_start.duration
    integer    **Definition**: Specifies the slow start duration, in seconds.
    
    **Range**: 30 to 1200
  pool.member_deletion_protection_enable
    boolean    **Definition**: Whether to enable removal protection for the backend server. Once the option is enabled, backend servers cannot be removed from the backend server group.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    > Disable deletion protection or removal protection for your resources before deregistering your account.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,g42,hk_g42)
    
    [This parameter is unsupported in the **eu-nl** region. Please do not use it.](tag:dt)
  pool.created_at
    string    **Definition**: Specifies the creation time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.updated_at
    string    **Definition**: Specifies the update time.
    
    **Range**: The value must be a UTC time in the *yyyy-MM-dd'T'HH:mm:ss'Z'* format.
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.vpc_id
    string    **Definition**: Specifies the ID of the VPC where the backend server group works.
    
    **Range**: N/A
  pool.type
    string    **Definition**: Specifies the backend server group type.
    
    **Range**:
    + **instance**: Any type of backend servers can be added. **vpc_id** is mandatory.
    + **ip**: Only IP as backend servers can be added. **vpc_id** cannot be specified. **type** cannot be set to **ip** if the backend server group protocol is **IP**.
    + **""**: Any type of backend servers can be added.
  pool.protection_status
    string    **Definition**: Specifies the protection status.
    
    **Range**:
    + **nonProtection**: The resource is not protected.
    + **consoleProtection**: Modification is not allowed on the console.
  pool.protection_reason
    string    **Definition**: Specifies why modification protection is enabled. 
    
    **Range**: The value can contain a maximum of 255 Unicode characters, excluding angle brackets (<>).
  pool.any_port_enable
    boolean    **Definition**: Specifies whether to enable **any_port_enable** for a backend server group. If this option is enabled, the listener routes the requests to the backend server over the same port as the frontend port. If this option is disabled, the listener routes the requests over the port specified by **protocol_port**.
    
    **Range**: **true** (enable this option) or **false** (disable this option)
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pool.connection_drain.enable
    boolean    **Definition**: Specifies whether to enable **connection_drain**.
    
    **Constraints**: N/A
    
    **Range**: The value can be **true** (enable this option) or **false** (disable this option).
    
    **Default value**: N/A
  pool.connection_drain.timeout
    integer    **Definition**: Specifies the deregistration delay timeout, in seconds.
    
    **Constraints**: N/A
    
    **Range**: 10 to 4000
    
    **Constraints**: N/A
  pool.enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  pool.pool_health.minimum_healthy_member_count
    integer    **Definition**: Specifies the number of healthy backend servers below which the backend server group is considered as unhealthy.
    
    **Range**:
    - **0** (default): **pool_health** does not take effect.
    - **1**: **pool_health** takes effect.
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pool.public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
  pool.quic_cid_hash_strategy.len
    integer    **Definition**: Specifies the length of the hash factor in the connection ID. 
    
    **Constraints**: This parameter is valid only when the load balancing algorithm is **QUIC_CID**.
    
    **Range**: 1 to 20
    
    **Default value**: 3
  pool.quic_cid_hash_strategy.offset
    integer    **Definition**: Specifies the start position in the connection ID as the hash factor. 
    
    **Constraints**: This parameter is valid only when the load balancing algorithm is **QUIC_CID**.
    
    **Range**: 0 to 19
    
    **Default value**: 1
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "pool": {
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
    "name": "my pool",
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
  "request_id": "2d974978-0733-404d-a21a-b29204f4803a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
