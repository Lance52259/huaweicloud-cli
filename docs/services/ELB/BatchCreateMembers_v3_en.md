# BatchCreateMembers

This API is used to add backend servers to the specified backend server group in batches. You can add up to 200 backend servers at a time to a backend server group.

- Service: ELB (ELB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/elb/pools/{{pool_id}}/members/batch-add`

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
  --members.[N].address
    required    string    body    **Definition**: Specifies the IP address of the backend server. This IP address must be in the subnet specified by **subnet_cidr_id**, for example, 192.168.3.11. 
    
    **Constraints**: If **subnet_cidr_id** is left blank, IP as backend servers will be added. In this case, the IP address must be an IPv4 address.
    
    **Range**: N/A
    
    **Default value**: N/A
  --members.[N].protocol_port
    required    integer    body    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Constraints**: **protocol_port** must be set to **0** for gateway load balancers with IP backend server groups associated.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    > This parameter can be left blank because it does not take effect if **any_port_enable** is set to **true** for a backend server group.
  --members.[N].availability_zone
    optional    string    body    **Definition**: Specifies the AZ of the backend server.
    
    **Constraints**: This parameter can be only set for IP as backend servers. If AZ affinity is enabled for the backend server group, this parameter must be set to a valid value for IP as backend servers.
    
    **Range**: AZs available for ECSs in the current region.
    
    **Default value**: N/A
  --members.[N].name
    optional    string    body    **Definition**: Specifies the backend server name.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --members.[N].subnet_cidr_id
    optional    string    body    **Definition**: Specifies the ID of the IPv4 or IPv6 subnet where the backend server resides. **neutron_subnet_id** defines IPv4 subnets, and **neutron_network_id** defines IPv6 subnets.
    You can query parameter **neutron_subnet_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv4 subnet ID.
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv6 subnet ID.
    
    **Constraints**:
    - The IPv4 or IPv6 subnet must be in the same VPC as the subnet of the load balancer. 
    - If **ip_target_enable** is set to **true**, this parameter can be left blank, indicating that an IP as backend server will be added. In this case, IP as backend servers must use private IPv4 addresses, and the protocol of the backend server group must be TCP, UDP, TLS, HTTP, HTTPS, QUIC, or GRPC.
    - If **ip_target_enable** is set to **false**, this parameter must be specified.
    - This parameter must be specified for gateway load balancers with IP backend server groups. The subnet of the backend server must be in the same VPC as the load balancer.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [IPv6 is unsupported. Please do not set the value to the ID of an IPv6 subnet.](tag:dt)
  --members.[N].weight
    optional    integer    body    **Definition**: Specifies the weight of the backend server. Requests are routed based on the load balancing algorithm configured for the backend server group and weights of backend servers.
    The larger the weight is, the higher proportion of requests the backend server receives. If the weight is set to 0, the backend server will not accept new requests.
    
    **Constraints**: This parameter is invalid when **lb_algorithm** is set to **SOURCE_IP** for the backend server group that contains the backend server.
    
    **Range**: 0 to 100
    
    **Default value**: 1
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB BatchCreateMembers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB BatchCreateMembers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "members": [
      {
        "address": "string",
        "availability_zone": "string",
        "name": "string",
        "protocol_port": 0,
        "subnet_cidr_id": "string",
        "weight": 0
      }
    ]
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
hcloud ELB BatchCreateMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  request_id
    string    **Definition**: Specifies the request ID.
    
    **Range**: The value is automatically generated, and can contain characters including digits, lowercase letters, and hyphens (-).
  members.[N].id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
    > The value of this parameter is not the ID of the server but an ID automatically generated for the backend server that is associated with the load balancer.
  members.[N].name
    string    **Definition**: Specifies the backend server name.
    
    **Range**: N/A
  members.[N].project_id
    string    Specifies the ID of the project where the backend server is used.
    
    **Range**: N/A
  members.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the backend server. 
    
    **Range**: **true** or **false**
  members.[N].subnet_cidr_id
    string    **Definition**: Specifies the ID of the IPv4 or IPv6 subnet where the backend server resides. **neutron_subnet_id** defines IPv4 subnets, and **neutron_network_id** defines IPv6 subnets.
    You can query parameter **neutron_subnet_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv4 subnet ID.
    You can query parameter **neutron_network_id** in the response by calling the API (GET https://{VPC_Endpoint}/v1/{project_id}/subnets) to get the IPv6 subnet ID.
    
    **Range**: N/A
    
    [IPv6 is unsupported. Please do not set the value to the ID of an IPv6 subnet.](tag:dt)
  members.[N].protocol_port
    integer    **Definition**: Specifies the port used by the backend server to receive requests.
    
    **Range**: N/A
    
    > This parameter can be left blank because it does not take effect if **any_port_enable** is set to **true** for a backend server group.
  members.[N].weight
    integer    **Definition**: Specifies the weight of the backend server. Requests are routed based on the load balancing algorithm configured for the backend server group and weights of backend servers.
    The larger the weight is, the higher proportion of requests the backend server receives. If the weight is set to 0, the backend server will not accept new requests.
    
    **Range**: 0 to 100
    
    **Default value**: N/A
  members.[N].address
    string    **Definition**: Specifies the IP address of the backend server
    
    **Range**: N/A
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  members.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server. 
    
    **Range**:
    - **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    - **INITIAL**: The backend server is initializing. Health check is configured for the backend server group, but no data has been reported yet.
    - **ONLINE**: The backend server is running normally.
    - **OFFLINE**: The backend server is detected unhealthy, or the cloud server used as the backend server is stopped or does not exist.
    - **UNKNOWN**: The health check has not started yet, or no listener is associated with the backend server group, or the member IP address is not assigned to a cloud service instance (such as ECS, network interface, or supplementary network interface).
  members.[N].reason.reason_code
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
  members.[N].reason.expected_response
    string    **Definition**: Specifies the expected HTTP status code. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
    - A list of status codes that are separated with commas (,), for example, **200,202** or **0,1**. A maximum of five status codes are supported.
    - A status code range. Different ranges are separated with commas (,), for example, **200-204,300-399** or **0-5,10-12,20-30**. A maximum of five ranges are supported.
  members.[N].reason.healthcheck_response
    string    **Definition**: Specifies the returned HTTP status code in the response. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
  members.[N].status.[N].listener_id
    string    **Definition**: Specifies the listener ID.
    
    **Range**: N/A
  members.[N].status.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server. 
    
    **Range**:
    + **ONLINE**: The backend server is running normally.
    + **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    + **OFFLINE**: The ECS used as the backend server is stopped or does not exist.
    + **INITIAL**: Initial status of the backend server when health check is enabled.
    + **UNKNOWN**: The backend server group is not associated with a listener or the backend server is not associated with an ECS.
  members.[N].status.[N].reason.reason_code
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
  members.[N].status.[N].reason.expected_response
    string    **Definition**: Specifies the expected HTTP status code. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
    - A list of status codes that are separated with commas (,), for example, **200,202** or **0,1**. A maximum of five status codes are supported.
    - A status code range. Different ranges are separated with commas (,), for example, **200-204,300-399** or **0-5,10-12,20-30**. A maximum of five ranges are supported.
  members.[N].status.[N].reason.healthcheck_response
    string    **Definition**: Specifies the returned HTTP status code in the response. This parameter will take effect only when **type** is set to **HTTP**, **HTTPS**, or **GRPC**. The status code cannot be **null** if **reason_code** is **RESPONSE_MISMATCH**.
    
    **Range**:
    - A specific status code. If **type** is set to **GRPC**[ or **GRPCS**](tag:not_open), the status code ranges from 0 to 99. If **type** is set to other values, the status code ranges from 200 to 599. For example, the status code can be **0** or **200**.
  members.[N].status.[N].created_at
    string    **Definition**: Specifies the creation time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
  members.[N].status.[N].updated_at
    string    **Definition**: Specifies the update time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
  members.[N].member_type
    string    **Definition**: Specifies the type of the backend server. 
    
    **Range**: 
    + **ip**: IP as backend servers
    + **instance**: ECSs used as backend servers
  members.[N].instance_id
    string    **Definition**: Specifies the ID of the instance associated with the backend server. If this parameter is left blank, the backend server is not a real device. It may be an IP address.
    
    **Range**: N/A
  members.[N].port_id
    string    **Definition**: Specifies the ID of the VPC port bound to the IP address.
    
    **Range**: N/A
  members.[N].ret_status
    string    **Definition**: Specifies the status of adding a backend server. 
    
    **Range**:
    + **successful**: The backend server is added.
    + **existed**: The backend server already exists.
  members.[N].created_at
    string    **Definition**: Specifies the creation time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  members.[N].updated_at
    string    **Definition**: Specifies the update time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "members": [
    {
      "address": "192.168.0.48",
      "admin_state_up": false,
      "id": "9346ad28-6971-456a-9711-2917d023930a",
      "instance_id": "",
      "member_type": "instance",
      "name": "batch_member1",
      "operating_status": "OFFLINE",
      "port_id": "",
      "project_id": "04dd36f964000fe22f9ac00bc85b1a1d",
      "protocol_port": 8080,
      "ret_status": "successful",
      "subnet_cidr_id": "61da8098-954b-4809-bc5a-b99ccef8a398",
      "weight": 1
    },
    {
      "address": "192.168.0.49",
      "admin_state_up": false,
      "id": "94548801-1023-452f-bcf7-6174e77cb772",
      "instance_id": "",
      "member_type": "instance",
      "name": "batch_member2",
      "operating_status": "OFFLINE",
      "port_id": "",
      "project_id": "04dd36f964000fe22f9ac00bc85b1a1d",
      "protocol_port": 8080,
      "ret_status": "successful",
      "subnet_cidr_id": "61da8098-954b-4809-bc5a-b99ccef8a398",
      "weight": 1
    }
  ],
  "request_id": "b5d8bb34d28f3e47b352c14419e8fe04"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
