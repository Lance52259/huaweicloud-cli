# ListAllMembers

This API is used to query the backend servers under the current project.

- Service: ELB (ELB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/elb/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --address
    optional    array<string>    query    **Definition**: Specifies the IP address of the backend server. This IP address must be in the subnet specified by **subnet_cidr_id**, for example, 192.168.3.11. 
    
    Multiple IP addresses can be used for query in the format of *address=xxx&address=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --admin_state_up
    optional    boolean    query    **Definition**: Specifies the administrative status of the backend server. 
    
    Although this parameter can be used in the APIs for creating and updating backend servers, its actual value depends on whether ECSs exist. If ECSs exist, the value is **true**. Otherwise, the value is **false**.
    
    **Constraints**: N/A
    
    **Range**: **true** or **false**
    
    **Default value**: N/A
  --enterprise_project_id
    optional    array<string>    query    **Definition**: Specifies the ID of the enterprise project.
    Multiple values can be used for query in the format of *enterprise_project_id=xxx&enterprise_project_id=xxx*.
    
    **Constraints**: 
    + If **enterprise_project_id** is not specified, resources in all enterprise projects are queried by default. Fine-grained authorization is performed. The **elb:members:list** permission must be assigned to the user group.
    + If **enterprise_project_id** is specified, the value can be a specific enterprise project ID or **all_granted_eps**. If the value is a specific enterprise project ID, only resources in the enterprise project are queried. If the value is **all_granted_eps**, resources in the enterprise projects with the **elb:members:list** permission are queried.
    
    **Range**: N/A
    
    **Default value**: N/A
    
    [This parameter is unsupported. Please do not use it.](tag:dt,hcso_dt)
  --id
    optional    array<string>    query    **Definition**: Specifies the backend server ID.
    
    Multiple IDs can be used for query in the format of *id=xxx&id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --ip_version
    optional    array<string>    query    **Definition**: Specifies the IP address version. 
    
    Multiple versions can be used for query in the format of *ip_version=xxx&ip_version=xxx*.
    
    **Constraints**: N/A
    
    **Range**: **v4** or **v6**
    
    **Default value**: N/A
  --limit
    optional    integer    query    **Definition**: Specifies the number of records returned on each page.
    
    **Constraints**: N/A
    
    **Range**: 0 to 2000
    
    **Default value**: 2000
  --loadbalancer_id
    optional    array<string>    query    **Definition**: Specifies the ID of the load balancer.
    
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
  --name
    optional    array<string>    query    **Definition**: Specifies the backend server name.
    
    Multiple names can be used for query in the format of *name=xxx&name=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --operating_status
    optional    array<string>    query    **Definition**: Specifies the operating status of the backend server. 
    
    Multiple statuses can be used for query in the format of *operating_status=xxx&operating_status=xxx*.
    
    **Constraints**: N/A
    
    **Range**: 
    - **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    - **INITIAL**: The backend server is initializing. Health check is configured for the backend server group, but no data has been reported yet.
    - **ONLINE**: The backend server is running normally.
    - **OFFLINE**: The backend server is detected unhealthy, or the cloud server used as the backend server is stopped or does not exist.
    - **UNKNOWN**: The health check has not started yet, or no listener is associated with the backend server group, or the member IP address is not assigned to a cloud service instance (such as ECS, network interface, or supplementary network interface).
    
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
  --pool_id
    optional    array<string>    query    **Definition**: Specifies the ID of the backend server group to which the backend server belongs.
    
    Multiple IDs can be used for query in the format of *pool_id=xxx&pool_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --protocol_port
    optional    array<integer>    query    **Definition**: Specifies the port used by the backend servers. 
    
    Multiple ports can be used for query in the format of *protocol_port=xxx&protocol_port=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --subnet_cidr_id
    optional    array<string>    query    **Definition**: Specifies the ID of the subnet where the backend server works. This subnet must be in the same VPC as the subnet of the load balancer associated with the backend server. Only IPv4 subnets are supported.
    
    Multiple IDs can be used for query in the format of *subnet_cidr_id=xxx&subnet_cidr_id=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
  --weight
    optional    array<integer>    query    **Definition**: Specifies the weight of the backend server. Requests are routed to backend servers in the same backend server group based on their weights.
    If the weight is set to 0, the backend server will not accept new requests.
    This parameter is invalid when **lb_algorithm** is set to **SOURCE_IP** for the backend server group that contains the backend server.
    
    Multiple weights can be used for query in the format of *weight=xxx&weight=xxx*.
    
    **Constraints**: N/A
    
    **Range**: N/A
    
    **Default value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListAllMembers/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListAllMembers/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "address": [
      "value1"
    ],
    "admin_state_up": true,
    "enterprise_project_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "ip_version": [
      "value1"
    ],
    "limit": 1,
    "loadbalancer_id": [
      "value1"
    ],
    "marker": "value",
    "name": [
      "value1"
    ],
    "operating_status": [
      "value1"
    ],
    "page_reverse": true,
    "pool_id": [
      "value1"
    ],
    "protocol_port": [
      "value1"
    ],
    "subnet_cidr_id": [
      "value1"
    ],
    "weight": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListAllMembers/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  members.[N].id
    string    **Definition**: Specifies the backend server ID.
    
    **Range**: N/A
    > The value of this parameter is not the ID of the server but an ID automatically generated for the backend server that is associated with the load balancer.
  members.[N].availability_zone
    string    Specifies the AZ where the backend server is running.
    
    **Range**: N/A
  members.[N].name
    string    **Definition**: Specifies the backend server name.
    
    **Range**: N/A
    Note: The name is not an ECS name.
  members.[N].project_id
    string    Specifies the ID of the project where the backend server is used.
    
    **Range**: N/A
  members.[N].pool_id
    string    **Definition**: Specifies the ID of the backend server group to which the backend server belongs. 
    
    **Range**: N/A
    This parameter is unsupported. Please do not use it.
  members.[N].admin_state_up
    boolean    **Definition**: Specifies the administrative status of the backend server. 
    
    Although this parameter can be used in the APIs for creating and updating backend servers, its actual value depends on whether ECSs exist. If ECSs exist, the value is **true**. Otherwise, the value is **false**.
    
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
  members.[N].weight
    integer    **Definition**: Specifies the weight of the backend server. Requests are routed based on the load balancing algorithm configured for the backend server group and weights of backend servers.
    The larger the weight is, the higher proportion of requests the backend server receives. If the weight is set to 0, the backend server will not accept new requests.
    
    **Range**: 0 to 100
  members.[N].address
    string    **Definition**: Specifies the IP address bound to the backend server.
    
    **Range**:
    - If **subnet_cidr_id** is left blank, IP as backend servers will be added. In this case, the IP address must be an IPv4 address.
    - If **subnet_cidr_id** is not left blank, ECSs, BMSs, or supplementary network interfaces will be added as backend servers. It must be in the subnet specified by **subnet_cidr_id**.
    
    [IPv6 is unsupported. The value cannot be an IPv6 address.](tag:dt)
  members.[N].ip_version
    string    **Definition**: Specifies the IP address version supported by the backend server. The version depends on the value of **address** returned by the system.
    
    **Range**: **v4** or **v6**
  members.[N].device_owner
    string    **Definition**: Specifies whether the backend server is associated with an ECS.
    
    **Range**:
    + If this parameter is left blank, the backend server is not associated with an ECS. 
    
    + If the value is **compute:{az_name}**, the backend server is associated with an ECS. **{az_name}** indicates the AZ where the ECS resides. 
    
    + If the value is **compute:subeni**, supplementary network interfaces are added as backend servers.
    This parameter is unsupported. Please do not use it.
  members.[N].device_id
    string    **Definition**: Specifies the ID of the ECS with which the backend server is associated. If this parameter is left blank, the backend server is not associated with an ECS. 
    
    **Range**: N/A
    
    This parameter is unsupported. Please do not use it.
  members.[N].operating_status
    string    **Definition**: Specifies the operating status of the backend server if **listener_id** under **status** is not specified. 
    
    **Range**:
    - **NO_MONITOR**: No health check is configured for the backend server group to which the backend server belongs.
    - **INITIAL**: The backend server is initializing. Health check is configured for the backend server group, but no data has been reported yet.
    - **ONLINE**: The backend server is running normally.
    - **OFFLINE**: The backend server is detected unhealthy, or the cloud server used as the backend server is stopped or does not exist.
    - **UNKNOWN**: The health check has not started yet, or no listener is associated with the backend server group, or the member IP address is not assigned to a cloud service instance (such as ECS, network interface, or supplementary network interface).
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
  members.[N].loadbalancer_id
    string    **Definition**: Specifies the ID of the load balancer. 
    
    This parameter is unsupported. Please do not use it.
  members.[N].loadbalancers.[N].id
    string    **Definition**: Specifies the resource ID.
  members.[N].created_at
    string    **Definition**: Specifies the creation time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.
    ](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  members.[N].updated_at
    string    **Definition**: Specifies the update time. The value must be a UTC time in the format of *yyyy-MM-dd'T'HH:mm:ss'Z'*.
    
    **Range**: N/A
    
    [Note: This parameter will not be returned for resources associated with existing dedicated load balancers and for resources associated with existing and new shared load balancers.](tag:hws,hws_hk,ocb,ctc,g42,tm,cmcc,hk_g42,hws_ocb,hk_vdf,srg,fcs,dt,hk_tm)
  members.[N].member_type
    string    **Definition**: Specifies the type of the backend server. 
    
    **Range**: 
    + **ip**: IP as backend servers
    + **instance**: ECSs used as backend servers
  members.[N].instance_id
    string    **Definition**: Specifies the ID of the instance associated with the backend server. If this parameter is left blank, the backend server is not a real device. It may be an IP address.
    
    **Range**: N/A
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "members": [
    {
      "address": "192.168.0.157",
      "admin_state_up": true,
      "created_at": "2023-05-04T06:55:33Z",
      "device_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "device_owner": "compute:az1",
      "id": "f5e20309-c79c-470c-b59c-3c8378792897",
      "instance_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "ip_version": "v4",
      "loadbalancer_id": "9eafbe79-4d48-46f6-95e6-0bc3da57b96d",
      "loadbalancers": [
        {
          "id": "9eafbe79-4d48-46f6-95e6-0bc3da57b96d"
        }
      ],
      "member_type": "instance",
      "name": "member-1",
      "operating_status": "ONLINE",
      "pool_id": "46cd9381-3d99-4e32-b799-efaf5c274586",
      "project_id": "86f9bb15ce80442680229fcd4dc96582",
      "protocol_port": 80,
      "status": [
        {
          "listener_id": "0663b12d-4a8f-4ee1-8ba2-dd09f2c92ef7",
          "operating_status": "ONLINE"
        },
        {
          "listener_id": "19ac6a54-336f-44ce-9679-50c4f56e9407",
          "operating_status": "ONLINE"
        }
      ],
      "subnet_cidr_id": "1aee2ab8-f238-4c26-8659-2a7a0c201d0a",
      "updated_at": "2023-05-08T01:34:02Z",
      "weight": 1
    },
    {
      "address": "192.168.0.157",
      "admin_state_up": true,
      "created_at": "2023-05-04T12:46:55Z",
      "device_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "device_owner": "compute:az1",
      "id": "f834d6c6-b376-4031-931e-57cb36bca4a8",
      "instance_id": "39b7d471-fbb4-4e6d-ac81-635b4415a27f",
      "ip_version": "v4",
      "loadbalancers": [],
      "member_type": "instance",
      "name": "member-2",
      "operating_status": "OFFLINE",
      "pool_id": "d17d07db-5bab-4a15-aa6f-8561af133ca7",
      "project_id": "86f9bb15ce80442680229fcd4dc96582",
      "protocol_port": 80,
      "status": [],
      "subnet_cidr_id": "1aee2ab8-f238-4c26-8659-2a7a0c201d0a",
      "updated_at": "2023-05-05T03:56:40Z"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "fb1ce58f-2525-4bd9-9606-10851533bd22",
    "previous_marker": "fb19f821-5d5f-4d72-b11c-503e874d3915"
  },
  "request_id": "9bd54b2c-b6c6-4635-9495-dd89bdd917ad"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
