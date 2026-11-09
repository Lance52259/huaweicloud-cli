# CreateMember

This API is used to add a backend server.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/pools/{{pool_id}}/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    **Definition**: Specifies the backend server group ID.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member.address
    required    string    body    **Definition**: Specifies the IP address of the backend server.
    
    **Constraints**:
    - If **subnet_cidr_id** is left blank, IP as backend servers will be added. In this case, the IP address must be an IPv4 address.
    - If **subnet_cidr_id** is not left blank, ECSs will be added as backend servers. It must be in the subnet specified by **subnet_cidr_id**.
    
    **Range**: N/A
    
    **Default value**: N/A
    [IPv6 is unsupported. Please do not enter an IPv6 address.](tag:dt)
  --member.admin_state_up
    optional    boolean    body    **Definition**: Specifies the administrative status of the backend server. 
    
    **Constraints**: Although this parameter can be used in the APIs for creating and updating backend servers, its actual value depends on whether ECSs exist. 
    
    **Range**: If ECSs exist, the value is **true**. Otherwise, the value is **false**.
    
    **Default value**: N/A
  --member.availability_zone
    optional    string    body    **Definition**: Specifies the AZ of the backend server.
    
    **Constraints**:
    - This parameter can be only set for IP as backend servers. If AZ affinity is enabled for the backend server group, this parameter must be set to a valid value for IP as backend servers.
    
    **Range**: AZs available for ECSs in the current region.
    
    **Default value**: N/A
  --member.name
    optional    string    body    **Definition**: Specifies the backend server name. Note: The name is not an ECS name. If this parameter is not specified, an empty value will be returned.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member.project_id
    optional    string    body    **Definition**: Specifies the project ID of the backend server.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --member.protocol_port
    optional    integer    body    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Constraints**:
    - This parameter can be left blank because it does not take effect if **any_port_enable** is set to **true** for a backend server group.
    - **protocol_port** must be set to **0** for gateway load balancers with IP backend server groups associated.
    
    **Range**: N/A
    
    **Default value**: N/A
  --member.subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the IPv4 or IPv6 subnet where the backend server resides. **neutron_subnet_id** defines IPv4 subnets, and **neutron_network_id** defines IPv6 subnets.
    
    You can query parameter **neutron_subnet_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv4 subnet ID. 
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv6 network ID.
    
    **Constraints**:
    - The IPv4 or IPv6 subnet must be in the same VPC as the subnet of the load balancer. 
    - If **ip_target_enable** is set to **true**, this parameter can be left blank, indicating that an IP as backend server will be added. In this case, IP as backend servers must use private IPv4 addresses, and the protocol of the backend server group must be TCP, UDP, TLS, HTTP, HTTPS, QUIC, or GRPC.
    - If **ip_target_enable** is set to **false**, this parameter must be specified.
    - This parameter must be specified for gateway load balancers with IP backend server groups. The subnet of the backend server must be in the same VPC as the load balancer.
    
    [IPv6 is unsupported. Please do not set the value to the ID of an IPv6 subnet.](tag:dt)
    
    **Range**: N/A
    
    **Default value**: N/A
  --member.weight
    optional    integer    body    **Definition**: Specifies the weight of the backend server. Requests are routed based on the load balancing algorithm configured for the backend server group and weights of backend servers.
    The larger the weight is, the higher proportion of requests the backend server receives. If the weight is set to 0, the backend server will not accept new requests.
    
    **Constraints**: If **lb_algorithm** is set to **SOURCE_IP** or **QUIC_CID**, this parameter will not take effect.
    
    **Range**: 0 to 100. The default value is 1.
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB CreateMember/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB CreateMember/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "member": {
      "address": "string",
      "admin_state_up": true,
      "availability_zone": "string",
      "name": "string",
      "project_id": "string",
      "protocol_port": 0,
      "subnet_cidr_id": "string",
      "weight": 0
    }
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB CreateMember/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  member.id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
    > The value of this parameter is not the ID of the server but an ID automatically generated for the backend server that is associated with the load balancer.
  member.availability_zone
    string    **Definition**: Specifies the AZ where the backend server is running.
    
    **Range**: N/A
  member.name
    string    **Definition**: Specifies the backend server name.
    
    **Range**: N/A
    Note: The name is not an ECS name.
  member.project_id
    string    **Definition**: Specifies the project ID of the backend server.
    
    **Range**: N/A
  member.admin_state_up
    boolean    **Definition**: Specifies the administrative status of the backend server. 
    
    **Range**: **true** or **false**
  member.subnet_cidr_id
    string    **Definition**: Specifies the ID of the IPv4 or IPv6 subnet where the backend server resides. **neutron_subnet_id** defines IPv4 subnets, and **neutron_network_id** defines IPv6 subnets.
    
    You can query parameter **neutron_subnet_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv4 subnet ID.
    
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv6 subnet ID.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not set the value to the ID of an IPv6 subnet.](tag:dt)
  member.protocol_port
    integer    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Range**: N/A
    
    > This parameter can be left blank because it does not take effect if **any_port_enable** is set to **true** for a backend server group.
  member.weight
    integer    **Definition**: Specifies the weight of the backend server. Requests are routed based on the load balancing algorithm configured for the backend server group and weights of backend servers.
    The larger the weight is, the higher proportion of requests the backend server receives. If the weight is set to 0, the backend server will not accept new requests.
    
    **Range**: 0 to 100
  member.address
    string    **Definition**: Specifies the IP address of the backend server
    
    **Range**: N/A
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  member.ip_version
    string    **Definition**: Specifies the IP address version supported by the backend server. The version depends on the value of **address** returned by the system.
    
    **Range**: **v4** or **v6**
  member.operating_status
    string    **Definition**: Specifies the operating status of the backend server. 
    
    **Range**: 
    - **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    - **INITIAL**: The backend server is initializing. Health check is configured for the backend server group, but no data has been reported yet.
    - **ONLINE**: The backend server is running normally.
    - **OFFLINE**: The backend server is detected unhealthy, or the cloud server used as the backend server is stopped or does not exist.
    - **UNKNOWN**: The health check has not started yet, or no listener is associated with the backend server group, or the member IP address is not assigned to a cloud service instance (such as ECS, network interface, or supplementary network interface).
    
    Multiple statuses can be used for query in the format of *operating_status=xxx&operating_status=xxx*.
  member.status.[N].listener_id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  member.status.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server. 
    
    **Range**:
    + **ONLINE**: The backend server is running normally.
    + **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    + **OFFLINE**: The ECS used as the backend server is stopped or does not exist.
    + **INITIAL**: Initial status of the backend server when health check is enabled.
    + **UNKNOWN**: The backend server group is not associated with a listener or the backend server is not associated with an ECS.
  member.status.[N].reason.reason_code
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
  member.status.[N].reason.expected_response
    string    **Definition**: Specifies the expected HTTP status code. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
    - A list of status codes that are separated with commas (,), for example, **200,202** or **0,1**. A maximum of five status codes are supported.
    - A status code range. Different ranges are separated with commas (,), for example, **200-204,300-399** or **0-5,10-12,20-30**. A maximum of five ranges are supported.
  member.status.[N].reason.healthcheck_response
    string    **Definition**: Specifies the returned HTTP status code in the response. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
  member.status.[N].created_at
    string    **Definition**: Specifies the creation time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
  member.status.[N].updated_at
    string    **Definition**: Specifies the update time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
  member.reason.reason_code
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
  member.reason.expected_response
    string    **Definition**: Specifies the expected HTTP status code. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
    - A list of status codes that are separated with commas (,), for example, **200,202** or **0,1**. A maximum of five status codes are supported.
    - A status code range. Different ranges are separated with commas (,), for example, **200-204,300-399** or **0-5,10-12,20-30**. A maximum of five ranges are supported.
  member.reason.healthcheck_response
    string    **Definition**: Specifies the returned HTTP status code in the response. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
  member.created_at
    string    **Definition**: Specifies the creation time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  member.updated_at
    string    **Definition**: Specifies the update time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  member.member_type
    string    **Definition**: Specifies the backend server type.
    
    **Range**:
    + **ip**: IP as backend servers 
    + **instance**: ECSs used as backend servers
  member.instance_id
    string    **Definition**: Specifies the ID of the instance associated with the backend server. If this parameter is left blank, the backend server is not a real device. It may be an IP address.
    
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "member": {
    "address": "120.10.10.16",
    "admin_state_up": false,
    "availability_zone": "",
    "id": "1923923e-fe8a-484f-bdbc-e11559b1f48f",
    "ip_version": "v4",
    "name": "My member",
    "operating_status": "NO_MONITOR",
    "project_id": "99a3fff0d03c428eac3678da6a7d0f24",
    "protocol_port": 89,
    "status": [
      {
        "listener_id": "427eee03-b569-4d6c-b1f1-712032f7ec2d",
        "operating_status": "NO_MONITOR"
      }
    ],
    "subnet_cidr_id": "c09f620e-3492-4429-ac15-445d5dd9ca74",
    "weight": 1
  },
  "request_id": "f354090d-41db-41e0-89c6-7a943ec50792"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
