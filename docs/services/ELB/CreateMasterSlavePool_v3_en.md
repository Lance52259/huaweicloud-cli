# CreateMasterSlavePool

This API is used to create an active/standby backend server group.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/master-slave-pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool.healthmonitor.delay
    required    integer    body    **Definition**: Specifies the interval between health checks, in seconds.
    
    **Constraints**: N/A
    
    **Range**: **1** to **50**
    
    **Default value**: N/A
  --pool.healthmonitor.max_retries
    required    integer    body    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **OFFLINE** to **ONLINE**. 
    
    **Constraints**: N/A
    
    **Range**: **1** to **10**
    
    **Default value**: N/A
  --pool.healthmonitor.timeout
    required    integer    body    **Definition**: Specifies the maximum time required for waiting for a response from the health check, in seconds. It is recommended that you set the value less than that of parameter **delay**.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.healthmonitor.type
    required    string    body    **Definition**: Specifies the health check protocol.
    
    **Constraints**:
    + If the protocol of the backend server is QUIC, the value can only be **UDP_CONNECT**.
    
    + If the protocol of the backend server is UDP, the value can only be **UDP_CONNECT**.
    
    + If the protocol of the backend server is TCP, the value can only be **TCP**, **HTTP**, or **HTTPS**.
    
    + If the protocol of the backend server is HTTP, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**, or **TLS**.
    
    + If the protocol of the backend server is HTTPS, the value can only be **TCP**, **HTTP**, **HTTPS**, **GRPC**, or **TLS**.
    
    **Range**: The value can be **TCP**, **UDP_CONNECT**, **HTTP**, or **HTTPS**. **UDP_CONNECT** indicates the UDP protocol.
    
    **Default value**: N/A
  --pool.lb_algorithm
    required    string    body    **Definition**: Specifies the load balancing algorithm used by the load balancer to route requests to backend servers in the associated backend server group.
    
    **Constraints**: N/A
    
    **Range**:
    + **ROUND_ROBIN**: weighted round robin
    + **LEAST_CONNECTIONS**: weighted least connections
    + **SOURCE_IP**: source IP hash
    + **QUIC_CID**: connection ID
    
    **Default value**: N/A
    [**QUIC_CID** is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [**QUIC_CID** is not supported in the **eu-nl** region.](tag:dt)
  --pool.members.[N].address
    required    string    body    **Definition**: Specifies the IP address bound to the backend server.
    
    **Constraints**:
    - If **subnet_cidr_id** is left blank, IP as backend servers will be added. In this case, the IP address must be an IPv4 address.
    - If **subnet_cidr_id** is not left blank, ECSs will be added as backend servers. It must be in the subnet specified by **subnet_cidr_id**.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  --pool.members.[N].role
    required    string    body    **Definition**: Specifies the type of the backend server.
    
    **Constraints**: N/A
    
    **Range**:
    + **master**: active backend server
    + **slave**: standby backend server
    
    **Default value**: N/A
  --pool.protocol
    required    string    body    **Definition**: Specifies the protocol used by the backend server group to receive requests.
    
    **Constraints**:
    + If the listener's protocol is **UDP**, the protocol of the backend server group must be **UDP** or **QUIC**.
    
    + If the listener's protocol is **TCP**, the protocol of the backend server group must be **TCP**.
    
    + If the listener's protocol is **TLS**, the protocol of the backend server group can be **TLS** or **TCP**. If the protocol of the backend server group is TCP, **ip_version** must be set to **v4**.
    
    **Range**: The value can be **TCP**, **UDP**, **QUIC**, or **TLS**.  
    
    **Default value**: N/A
    
    [QUIC is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
    [QUIC is not supported in the **eu-nl** region.](tag:dt)
  --pool.type
    required    string    body    **Definition**: Specifies the type of the backend server group.
    
    **Constraints**: N/A
    
    **Range**: 
    + **instance**: Any type of backend servers can be added. **vpc_id** is mandatory.
    + **ip**: Only IP as backend servers can be added. **vpc_id** cannot be specified.
    
    **Default value**: N/A
  --pool.any_port_enable
    optional    boolean    body    **Definition**: Specifies whether to enable **any_port_enable** for a backend server group. If this option is enabled, the listener routes the requests to the backend server over the same port as the frontend port. If this option is disabled, the listener routes the requests over the port specified by **protocol_port**.
    
    **Constraints**: This option is available only for TCP, UDP, and QUIC backend server groups.
    
    **Range**: **false** (disable this option) or **true** (enable this option).
    
    **Constraints**: N/A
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
    optional    string    body    **Definition**: Specifies the supplementary information about the backend server group.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.enterprise_project_id
    optional    string    body    **Definition**: Specifies the ID of the enterprise project. If no enterprise project ID is specified during resource creation, 0 is returned, indicating that the resource belongs to the default enterprise project.
    
    **Constraints**: The enterprise project ID cannot be **""**, **0**, or an enterprise project ID that does not exist.
    
    **Range**: N/A
    
    **Default value**: **0**
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --pool.healthmonitor.domain_name
    optional    string    body    **Definition**: Specifies the domain name that HTTP requests are sent to during the health check.
    
    **Constraints**: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
    
    **Range**: The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
    
    
    **Default value**: **null**, indicating that the virtual IP address of the load balancer is used as the destination address of HTTP requests
  --pool.healthmonitor.expected_codes
    optional    string    body    **Definition**: Specifies the expected HTTP status code.
    
    **Constraints**: This parameter will take effect only when **type** is set to **HTTP**, **HTTPS** or **GRPC**.
    
    **Range**:
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204
    
    **Default value**: If **type** is set to **GRPC**, the default value is 0. If **type** is set to other values, the default value is **200**.
  --pool.healthmonitor.http_method
    optional    string    body    **Definition**: Specifies the HTTP method.
    
    **Constraints**: This parameter is available when **type** is set to **HTTP** or **HTTPS**.
    
    **Range**: **GET**, **HEAD**, or **POST**
    
    **Default value**: **GET**
  --pool.healthmonitor.max_retries_down
    optional    integer    body    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. 
    
    **Constraints**: N/A
    
    **Range**: **1** to **10**
    
    **Default value**: N/A
  --pool.healthmonitor.monitor_port
    optional    integer    body    Specifies the port used for the health check.
    
    **Constraints**: N/A
    
    **Range**: 1 to 65535
    
    **Default value**: **null**, indicating the port of a backend server will be used by default.
  --pool.healthmonitor.name
    optional    string    body    **Definition**: Specifies the health check name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.healthmonitor.url_path
    optional    string    body    **Definition**: Specifies the HTTP request path for the health check. The value must start with a slash (/). 
    
    **Constraints**: This parameter is available only when **type** is set to **HTTP** or **HTTPS**.
    
    **Range**: The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.
    
    **Default value**: **/**
  --pool.ip_version
    optional    string    body    **Definition**: Specifies the IP address version supported by the backend server group.
    
    **Constraints**: N/A 
    
    **Range**:
    [+ Shared load balancers: The value is fixed at **v4**.
    + Dedicated load balancers: The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    [The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hcso_dt)
    
    **Default value**: N/A
    [IPv6 is unsupported. Only **v4** will be returned.](tag:dt)
  --pool.listener_id
    optional    string    body    **Definition**: Specifies the ID of the listener associated with the backend server group.
    
    **Constraints**: Specify at least one of **listener_id**, **loadbalancer_id**, or **type**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.loadbalancer_id
    optional    string    body    **Definition**: Specifies the ID of the load balancer associated with the backend server group.
    
    **Constraints**: Specify at least one of **listener_id**, **loadbalancer_id**, or **type**.
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.members.[N].admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the backend server. 
    
    **Constraints**: Although this parameter can be used in the APIs for creating and updating backend servers, its actual value depends on whether ECSs exist. 
    
    **Range**: If ECSs exist, the value is **true**. Otherwise, the value is **false**.
    
    **Default value**: N/A
  --pool.members.[N].name
    optional    string    body    **Definition**: Specifies the backend server name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.members.[N].protocol_port
    optional    integer    body    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
    > This parameter can be left blank because it does not take effect if **any_port_enable** is set to **true** for a backend server group.
  --pool.members.[N].subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the IPv4 or IPv6 subnet where the backend server resides.
    
    **Constraints**:
    - The IPv4 or IPv6 subnet must be in the same VPC as the subnet of the load balancer. 
    - If **ip_target_enable** is set to **true**, this parameter can be left blank, indicating that an IP as backend server will be added. In this case, IP as backend servers must use private IPv4 addresses, and the protocol of the backend server group must be TCP, UDP, TLS, HTTP, HTTPS, QUIC, or GRPC.
    
    **Range**: N/A
    
    **Default value**: N/A
    [IPv6 is unsupported. Please do not set the value to the ID of an IPv6 subnet.](tag:dt)
  --pool.name
    optional    string    body    **Definition**: Specifies the backend server group name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --pool.project_id
    optional    string    body    **Definition**: Specifies the project ID. For details about how to obtain a project ID, see [Obtaining a Project ID](elb_fl_0008.xml).
    
    **Constraints**: N/A
    
    **Range**: The value can contain a maximum of 32 characters, including digits and lowercase letters.
    
    **Default value**: N/A
    
    > This parameter is invalid. The project ID in the URL is used.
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

Run `hcloud ELB CreateMasterSlavePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateMasterSlavePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "pool": {
      "any_port_enable": true,
      "connection_drain": {
        "enable": true,
        "timeout": 0
      },
      "description": "string",
      "enterprise_project_id": "string",
      "healthmonitor": {
        "delay": 0,
        "domain_name": "string",
        "expected_codes": "string",
        "http_method": "string",
        "max_retries": 0,
        "max_retries_down": 0,
        "monitor_port": 0,
        "name": "string",
        "timeout": 0,
        "type": "string",
        "url_path": "string"
      },
      "ip_version": "string",
      "lb_algorithm": "string",
      "listener_id": "string",
      "loadbalancer_id": "string",
      "members": [
        {
          "address": "string",
          "admin_state_up": true,
          "name": "string",
          "protocol_port": 0,
          "role": "master",
          "subnet_cidr_id": "string"
        }
      ],
      "name": "string",
      "project_id": "string",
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
hcloud ELB CreateMasterSlavePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  pool.description
    string    **Definition**: Specifies the supplementary information about the backend server group.
    
    **Range**: N/A
  pool.id
    string    **Definition**: Specifies the ID of the backend server group.
    
    **Range**: N/A
  pool.lb_algorithm
    string    **Definition**: Specifies the load balancing algorithm used by the load balancer to route requests to backend servers in the associated backend server group.
    
    **Range**:
    + **ROUND_ROBIN**: weighted round robin
    + **LEAST_CONNECTIONS**: weighted least connections
    + **SOURCE_IP**: source IP hash
    + **QUIC_CID**: connection ID
    
    [**QUIC_CID** is not supported.](tag:tm,hws_eu,g42,hk_g42,hcso_dt)
    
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
  pool.members.[N].name
    string    **Definition**: Specifies the backend server name.
    
    **Range**: N/A
  pool.members.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the backend server. 
    
    Although this parameter can be used in the APIs for creating and updating backend servers, its actual value depends on whether ECSs exist. If ECSs exist, the value is **true**. Otherwise, the value is **false**.
    
    **Range**: **true** or **false**
  pool.members.[N].subnet_cidr_id
    string    Specifies the ID of the IPv4 or IPv6 subnet where the backend server works.
    
    If **ip_target_enable** is set to **true**, this parameter can be left blank, indicating that an IP as backend server will be added. In this case, IP as backend servers must use private IPv4 addresses, and the protocol of the backend server group must be TCP, UDP, TLS, HTTP, HTTPS, QUIC[, **GRPCS**](tag:not_open), or GRPC.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not set the value to the ID of an IPv6 subnet.](tag:dt)
  pool.members.[N].protocol_port
    integer    **Definition**: Specifies the port used by the backend server to receive requests.
    > This parameter can be left blank because it does not take effect if **any_port_enable** is set to **true** for a backend server group.
  pool.members.[N].address
    string    **Definition**: Specifies the IP address of the backend server
    
    **Range**: N/A
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  pool.members.[N].ip_version
    string    **Definition**: Specifies the IP address version supported by the backend server. The version depends on the value of **address** returned by the system.
    
    **Range**: **v4** or **v6**
  pool.members.[N].device_owner
    string    **Definition**: Specifies whether the backend server is associated with an ECS.
    
    **Range**:
    + If this parameter is left blank, the backend server is not associated with an ECS. 
    
    + If the value is **compute:{az_name}**, the backend server is associated with an ECS. **{az_name}** indicates the AZ where the ECS resides. 
    
    + If the value is **compute:subeni**, supplementary network interfaces are added as backend servers.
    This parameter is unsupported. Please do not use it.
  pool.members.[N].device_id
    string    **Definition**: Specifies the ID of the ECS with which the backend server is associated. If this parameter is left blank, the backend server is not associated with an ECS. 
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  pool.members.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server if **listener_id** under **status** is not specified. 
    
    **Range**: 
    
    + **ONLINE**: The backend server is running normally.
    + **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    + **OFFLINE**: The cloud server used as the backend server is stopped or does not exist.
    + **INITIAL**: Initial status of the backend server when health check is enabled.
    + **UNKNOWN**: The backend server group is not associated with a listener or the backend server is not associated with an ECS.
  pool.members.[N].reason.reason_code
    string    **Definition**: Specifies the code of the health check failures.
    
    **Range**:
    - **CONNECT_TIMEOUT**: The connection with the backend server times out during a health check.
    - **CONNECT_REFUSED**: The load balancer rejects connections with the backend server during a health check.
    - **CONNECT_FAILED**: The load balancer fails to establish connections with the backend server during a health check.
    - **CONNECT_INTERRUPT**: The load balancer is disconnected from the backend server during a health check.
    - **SSL_HANDSHAKE_ERROR**: The SSL handshakes with the backend server fail during a health check.
    - **RECV_RESPONSE_FAILED**: The load balancer fails to receive responses from the backend server during a health check.
    - **RECV_RESPONSE_TIMEOUT**: The load balancer does not receive responses from the backend server within the timeout duration during a health check.
    - **SEND_REQUEST_FAILED**: The load balancer fails to send a health check request to the backend server during a health check.
    - **SEND_REQUEST_TIMEOUT**: The load balancer fails to send a health check request to the backend server within the timeout duration.
    - **RESPONSE_FORMAT_ERROR**: The load balancer receives invalid responses from the backend server during a health check.
    - **RESPONSE_MISMATCH**: The response code received from the backend server is different from the preset code.
  pool.members.[N].reason.expected_response
    string    **Definition**: Specifies the expected HTTP status code. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
    - A list of status codes that are separated with commas (,), for example, **200,202** or **0,1**. A maximum of five status codes are supported.
    - A status code range. Different ranges are separated with commas (,), for example, **200-204,300-399** or **0-5,10-12,20-30**. A maximum of five ranges are supported.
  pool.members.[N].reason.healthcheck_response
    string    **Definition**: Specifies the returned HTTP status code in the response. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
  pool.members.[N].member_type
    string    **Definition**: Specifies the type of the backend server. 
    
    **Range**: 
    + **ip**: IP as backend servers
    + **instance**: ECSs used as backend servers
  pool.members.[N].instance_id
    string    **Definition**: Specifies the ID of the instance associated with the backend server. If this parameter is left blank, the backend server is not a real device. It may be an IP address.
    
    **Range**: N/A
  pool.members.[N].role
    string    **Definition**: Specifies the type of the backend server.
    
    **Range**: N/A
  pool.members.[N].status.[N].listener_id
    string    **Definition**: Specifies the ID of the listener associated with the backend server.
    
    **Range**: N/A
  pool.members.[N].status.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server. 
    
    **Range**:
    + **ONLINE**: The backend server is running normally.
    + **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    + **OFFLINE**: The cloud server used as the backend server is stopped or does not exist.
    + **INITIAL**: Initial status of the backend server when health check is enabled.
    + **UNKNOWN**: The backend server group is not associated with a listener or the backend server is not associated with an ECS.
  pool.name
    string    **Definition**: Specifies the backend server group name.
    
    **Range**: N/A
  pool.project_id
    string    **Definition**: Specifies the ID of the project where the backend server group is used.
    
    **Range**: N/A
  pool.protocol
    string    **Definition**: Specifies the protocol used by the backend server group to receive requests.
    
    **Range**: The value can be **TCP**, **UDP**, **QUIC**, or **TLS**.  
    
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
    
    **Range**:
    [+ Shared load balancers: The value is fixed at **v4**.
    + Dedicated load balancers: The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hws,hws_hk,ocb,ctc,hcs,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs)
    [The value can be **dualstack** or **v4**. If the protocol of the backend server group is TCP or UDP, the value is **dualstack**. If the protocol of the backend server group is HTTP, the value is **v4**.](tag:hcso_dt)
    
    [IPv6 is unsupported. Only **v4** will be returned.](tag:dt)
  pool.created_at
    string    **Definition**: Specifies the creation time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.updated_at
    string    **Definition**: Specifies the update time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  pool.vpc_id
    string    **Definition**: Specifies the ID of the VPC where the backend server group works.
    
    **Range**: N/A
  pool.type
    string    **Definition**: Specifies the backend server group type.
    
    **Range**:
    + **instance**: Any type of backend servers can be added. **vpc_id** is mandatory.
    + **ip**: Only IP as backend servers can be added. **vpc_id** cannot be specified.
    + **""**: Any type of backend servers can be added.
  pool.enterprise_project_id
    string    **Definition**: Specifies the ID of the enterprise project.
    
    **Range**:
    - **0**: The resource belongs to the default enterprise project.
    - A string in UUID format indicates a non-default enterprise project.
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  pool.healthmonitor.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the health check.
    
    **Range**:
    - **true**: The health check function is enabled.
    - **false**: The health check function is disabled.
  pool.healthmonitor.delay
    integer    **Definition**: Specifies the interval between health checks, in seconds.
    
    **Range**: **1** to **50**
  pool.healthmonitor.domain_name
    string    **Definition**: Specifies the domain name that HTTP requests are sent to during the health check.
    
    **Range**: The value can contain only digits, letters, hyphens (-), and periods (.) and must start with a digit or letter.
  pool.healthmonitor.expected_codes
    string    **Definition**: Specifies the expected HTTP status code.
    
    **Range**:
    + A specific value, for example, 200
    
    + A list of values that are separated with commas (,), for example, 200, 202
    
    + A value range, for example, 200-204
  pool.healthmonitor.http_method
    string    **Definition**: Specifies the HTTP method.
    
    **Range**: **GET**, **HEAD**, or **POST**
  pool.healthmonitor.id
    string    Specifies the health check ID.
    
    **Default value**: N/A
  pool.healthmonitor.max_retries
    integer    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **OFFLINE** to **ONLINE**. 
    
    **Range**: **1** to **10**
  pool.healthmonitor.max_retries_down
    integer    **Definition**: Specifies the number of consecutive health checks when the health check result of a backend server changes from **ONLINE** to **OFFLINE**. 
    
    **Range**: **1** to **10**
  pool.healthmonitor.monitor_port
    integer    Specifies the port used for the health check.
    
    **Range**: 1 to 65535
  pool.healthmonitor.name
    string    **Definition**: Specifies the health check name.
    
    **Range**: N/A
  pool.healthmonitor.timeout
    integer    **Definition**: Specifies the maximum time required for waiting for a response from the health check, in seconds.
    
    **Range**: N/A
  pool.healthmonitor.type
    string    **Definition**: Specifies the health check protocol.
    
    **Range**: The value can be **TCP**, **UDP_CONNECT**, **HTTP**, or **HTTPS**. **UDP_CONNECT** indicates the UDP protocol.
  pool.healthmonitor.url_path
    string    **Definition**: Specifies the HTTP request path for the health check. The value must start with a slash (/), and the default value is **/**. 
    
    **Range**: The value can contain letters, digits, hyphens (-), slashes (/), periods (.), percentage signs (%), question marks (?), pound signs (#), ampersand signs (&), and the extended character set: _;~!()*[]@$^:',+.
  pool.any_port_enable
    boolean    **Definition**: Specifies whether to enable **any_port_enable** for a backend server group. If this option is enabled, the listener routes the requests to the backend server over the same port as the frontend port. If this option is disabled, the listener routes the requests over the port specified by **protocol_port**.
    
    **Range**: N/A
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
  pool.public_border_group
    string    **Definition**: Specifies the public border group.
    
    **Range**:
    - **center**: public border group of the central site
    - Edge site name: public border group of an edge site
    
    [This parameter is unsupported. Please do not use it.](tag:hws_eu,hws_eu_wb,hws_test,fcs,dt,hcso_dt,ctc,cmcc,tm,sbc,hk_sbc,hk_tm,hk_vdf,srg,g42,hk_g42)
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "pool": {
    "any_port_enable": false,
    "connection_drain": null,
    "created_at": "2024-09-11T04:08:02Z",
    "description": "",
    "enterprise_project_id": "0",
    "healthmonitor": {
      "admin_state_up": true,
      "delay": 5,
      "domain_name": "",
      "expected_codes": "200",
      "http_method": "GET",
      "id": "bb84fcd5-a0bf-4516-b99c-d62274f1e28d",
      "max_retries": 10,
      "max_retries_down": 3,
      "monitor_port": null,
      "name": "",
      "timeout": 50,
      "type": "TCP",
      "url_path": "/"
    },
    "id": "060dac1a-a139-4628-9b27-eee5930f7104",
    "ip_version": "dualstack",
    "lb_algorithm": "ROUND_ROBIN",
    "listeners": [
      {
        "id": "0b11747a-b139-492f-9692-2df0b1c87193"
      }
    ],
    "loadbalancers": [
      {
        "id": "696b9e7b-910f-4fbd-8d17-f9cb49fd222c"
      }
    ],
    "members": [
      {
        "address": "192.168.255.56",
        "admin_state_up": false,
        "device_id": "",
        "device_owner": "",
        "id": "b9ceb848-9715-4500-9463-72033151ed9a",
        "instance_id": "",
        "ip_version": "v4",
        "member_type": "instance",
        "name": "",
        "operating_status": "OFFLINE",
        "protocol_port": 80,
        "reason": null,
        "role": "master",
        "status": [
          {
            "listener_id": "0b11747a-b139-492f-9692-2df0b1c87193",
            "operating_status": "OFFLINE"
          }
        ],
        "subnet_cidr_id": "b7e1fb40-74fd-4235-a83c-e0a07a9f2f44"
      },
      {
        "address": "192.168.255.56",
        "admin_state_up": false,
        "device_id": "",
        "device_owner": "",
        "id": "df025ce9-4a04-4249-9b9a-06e35c79436c",
        "instance_id": "",
        "ip_version": "v4",
        "member_type": "instance",
        "name": "",
        "operating_status": "UNKNOWN",
        "protocol_port": 81,
        "reason": null,
        "role": "slave",
        "status": [],
        "subnet_cidr_id": "b7e1fb40-74fd-4235-a83c-e0a07a9f2f44"
      }
    ],
    "name": "master-slave-pool",
    "project_id": "0c1503d710984bad92306faea3654dfd",
    "protocol": "TCP",
    "public_border_group": "center",
    "quic_cid_hash_strategy": null,
    "session_persistence": null,
    "type": "instance",
    "updated_at": "2024-09-11T04:08:02Z",
    "vpc_id": "aa8a8149-1ae2-4f22-b035-30046308f1ac"
  },
  "request_id": "2d974978-0733-404d-a21a-b29204f4803a"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
