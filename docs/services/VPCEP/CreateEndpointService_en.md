# CreateEndpointService

This API is used to create a VPC endpoint service. Other users can create a VPC endpoint to connect to the VPC endpoint service.

Note:
This API is asynchronous. If it is successfully invoked, status code **200** is returned, indicating that the request has been successfully delivered.
It takes 1 to 2 minutes for the system to provision a VPC endpoint service. You can view the creation result by querying the details about the VPC endpoint service.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vpc-endpoint-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --port_id
    required    string    body    Specifies the ID that identifies the backend resource of the VPC endpoint service.
    The ID is in UUID format.
    The value can be:
    - The port ID of the private IP address of a load balancer (recommended).
    For details, see section "Viewing Details of a Load Balancer" in the *Elastic Load Balance API Reference*.
    - The NIC ID of an ECS IP address.
    For details, see the **port_id** field in the response parameters of section "Querying NICs of an ECS"
    in the *Elastic Cloud Server API Reference*.
    - The NIC ID of the virtual server for which the virtual IP address is configured (discarded).
    Note:
    - You cannot create a VPC endpoint service in a VPC whose CIDR block overlaps with 198.19.128.0/17.
    - The destination address of the custom route in the VPC route table cannot overlap with 198.19.128.0/17.
  --server_type
    required    string    body    Specifies the resource type.
     - **VM**: indicates a cloud server.
     - **VIP**: indicates a virtual IP address. (This value has been discarded. **LB** is recommended.)
     - **LB**: indicates a load balancer that works well for high-traffic services that require high reliability and disaster recovery (DR) performance.
  --vpc_id
    required    string    body    Specifies the ID of the VPC where the backend resource of the VPC endpoint service is located.
    For details, see the id field in the response information of the section "Querying VPC Details" in the Virtual Private Cloud API Reference.
  --approval_enabled
    optional    boolean    body    Specifies whether approval is required.
    ● false: No approval is required. The created VPC endpoint is in the accepted state by default.
    ● true: Approval is required. The created VPC endpoint is in the pendingAcceptance state and can be used only after being approved by the user of the VPC endpoint service.
    The default value is true.
  --description
    optional    string    body    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) and great than signs (>).
  --ip
    optional    string    body    Specifies the IPv4 address or domain name of the interface VPC endpoint in VLAN scenarios.
  --ip_version
    optional    string    body    Specifies the IP version of the VPC endpoint service. Only professional VPC endpoint services support this parameter.
    ● **ipv4**: The IP address of the VPC endpoint service is an IPv4 address.
    ● **ipv6**: The IP address of the VPC endpoint service is an IPv6 address.
  --ports.[N].client_port
    optional    integer    body    Specifies the port to be accessed by a VPC endpoint.
    This port is provided by the VPC endpoint, allowing you to access the VPC endpoint service. Supported range: 1 to 65535.
  --ports.[N].protocol
    optional    string    body    Port mapping protocol. TCP is supported.
  --ports.[N].server_port
    optional    integer    body    Specifies the port for accessing the VPC endpoint service.
    This port is associated with backend resources to provide VPC endpoint services. Supported range: 1 to 65535
  --service_name
    optional    string    body    Specifies the name of the VPC endpoint service. The name can contain a maximum of 16 characters, including letters, digits, underscores (_), and hyphens (-).
    - If you do not specify this parameter, the VPC endpoint service name is in **regionName.serviceId** format:
    - If you specify a valid value, the VPC endpoint service name is in the following format: **regionNameserviceNameserviceId**.
  --service_type
    optional    string    body    Specifies the type of the VPC endpoint service.
    Only your private services can be configured into interface VPC endpoint services.
    There are two types of VPC endpoint services: interface and gateway.
     - **gateway**: indicates the VPC endpoint services that are configured by the O&M personnel. You can use them directly without creating them by yourselves.
     - **interface**: indicates the cloud services configured by the O&M personnel and private services created by yourselves.
    You can directly use the cloud services configured by the O&M personnel without creating them by yourself.
    You can query the public VPC endpoint services to view the VPC endpoint services that are visible and accessible to all users and are configured by the O&M personnel.
    You can create VPC endpoints to connect to gateway and interface VPC endpoint services.
  --snat_network_id
    optional    string    body    -
  --tags.[N].key
    optional    string    body    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  --tags.[N].value
    optional    string    body    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  --tcp_proxy
    optional    string    body    Specifies whether to transfer client information, such as source IP addresses, source port numbers, and marker IDs, to the server.
    The information can be sent to the server in the following ways:
     - TCP TOA: The client information is placed into the **tcp option** field and sent to the server.
    Note: TCP TOA is available only when the backend resource is an OBS resource.
     - Proxy Protocol: The client information is placed into the **tcp payload** field and sent to the server.
    **tcp_proxy** is available only when the server can parse the **tcp option** and **tcp payload** fields.
    The value can be one of the following:
     - **close**: Neither TCP TOA nor Proxy Protocol information is carried.
     - **toa_open**: TCP TOA information is carried.
     - **proxy_open**: Proxy Protocol information in carried.
     - **open**: Both TCP TOA and Proxy Protocol information are carried.
    The default value is **close**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP CreateEndpointService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP CreateEndpointService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "approval_enabled": false,
    "description": "string",
    "ip": "string",
    "ip_version": "ipv4",
    "port_id": "string",
    "ports": [
      {
        "client_port": 0,
        "protocol": "TCP",
        "server_port": 0
      }
    ],
    "server_type": "VM",
    "service_name": "string",
    "service_type": "gateway",
    "snat_network_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tcp_proxy": "close",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP CreateEndpointService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the unique ID of the VPC endpoint service.
  port_id
    string    Specifies the ID that identifies the backend resource of the VPC endpoint service.
    The ID is in UUID format.
    The value can be:
     - **LB**: indicates the port ID of the private IP address of a load balancer (recommended).
     - **VM**: indicates the NIC ID of an ECS IP address.
     - **VIP**: indicates the NIC ID of the virtual server for which the virtual IP address is configured. (This value has been discarded. **LB** is recommended.)
  service_name
    string    Specifies the name of the VPC endpoint service.
  server_type
    string    Specifies the resource type.
     - **VM**: cloud server
     - **VIP**: virtual IP address
    - **LB**: enhanced load balancer
  vpc_id
    string    Specifies the ID of the VPC where the backend resource of the VPC endpoint service is located.
  pool_id
    string    Specifies the cluster ID of the VPC endpoint service.
  approval_enabled
    boolean    Specifies whether connection approval is required.
     - **false**: Connection approval is not required. The created VPC endpoint is in the **accepted** state.
     - **true**: Connection approval is required. The created VPC endpoint is in the **pendingAcceptance** state, and it can be used only after being approved by the user of the VPC endpoint service.
  status
    string    Specifies the status of the VPC endpoint service.
     - **creating**: The VPC endpoint service is being created.
     - **available**: The VPC endpoint service is connectable.
     - **failed**: The VPC endpoint service failed to be created.
  service_type
    string    Specifies the type of the VPC endpoint service.
    There are two types of VPC endpoint services: interface and gateway.
     - **gateway**: indicates the VPC endpoint services that are configured by the O&M personnel. You can use them directly without creating them by yourselves.
     - **interface**: indicates the cloud services configured by the O&M personnel and private services created by yourselves.
    You cannot configure these cloud services, but can use them.
    You can create VPC endpoints to connect to gateway and interface VPC endpoint services.
  created_at
    string    Specifies when the VPC endpoint service was created.
    The UTC time format *YYYY-MM-DDTHH:MM:SSZ* is used.
  updated_at
    string    Specifies when the VPC endpoint service was updated.
    The UTC time format *YYYY-MM-DDTHH:MM:SSZ* is used.
  project_id
    string    Specifies the project ID.
  ip
    string    Specifies the IPv4 address or domain name of the interface VPC endpoint in VLAN scenarios.
  ports.[N].client_port
    integer    Specifies the port to be accessed by a VPC endpoint.
    This port is provided by the VPC endpoint, allowing you to access the VPC endpoint service. Supported range: 1 to 65535.
  ports.[N].server_port
    integer    Specifies the port for accessing the VPC endpoint service.
    This port is associated with backend resources to provide VPC endpoint services. Supported range: 1 to 65535
  ports.[N].protocol
    string    Port mapping protocol. TCP is supported.
  tcp_proxy
    string    Specifies whether to transfer client information, such as source IP addresses, source port numbers, and marker IDs, to the server.
    The information can be sent to the server in the following ways:
     - TCP TOA: The client information is placed into the **tcp option** field and sent to the server.
    Note: TCP TOA is available only when the backend resource is an OBS resource.
     - Proxy Protocol: The client information is placed into the **tcp payload** field and sent to the server.
    **tcp_proxy** is available only when the server can parse the **tcp option** and **tcp payload** fields.
    The value can be one of the following:
     - **close**: Neither TCP TOA nor Proxy Protocol information is carried.
     - **toa_open**: TCP TOA information is carried.
     - **proxy_open**: Proxy Protocol information in carried.
     - **open**: Both TCP TOA and Proxy Protocol information are carried.
    The default value is **close**.
  tags.[N].key
    string    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  tags.[N].value
    string    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  description
    string    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) nor great than signs (>).
  enable_policy
    boolean    Specifies whether the VPC endpoint policy can be customized.
     - **false**: The VPC endpoint policy cannot be customized.
     - **true**: The VPC endpoint policy can be customized.
    The default value is **false**.
  ip_version
    string    Specifies the IP version of the VPC endpoint service. Only professional VPC endpoint services support this parameter.
    ● **ipv4**: The IP address of the VPC endpoint service is an IPv4 address.
    ● **ipv6**: The IP address of the VPC endpoint service is an IPv6 address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approval_enabled": false,
  "created_at": "2022-04-14T09:35:47Z",
  "id": "4189d3c2-8882-4871-a3c2-d380272eed83",
  "pool_id": "5289d3c2-8882-4871-a3c2-d380272eed80",
  "port_id": "4189d3c2-8882-4871-a3c2-d380272eed88",
  "ports": [
    {
      "client_port": 8080,
      "protocol": "TCP",
      "server_port": 90
    },
    {
      "client_port": 8081,
      "protocol": "TCP",
      "server_port": 80
    }
  ],
  "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
  "server_type": "VM",
  "service_name": "test123",
  "service_type": "interface",
  "status": "available",
  "vpc_id": "4189d3c2-8882-4871-a3c2-d380272eed80"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
