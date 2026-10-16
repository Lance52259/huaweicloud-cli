# ListServiceDetails

This API is used to query details of a VPC endpoint service.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
```

## Examples

```bash
hcloud VPCEP ListServiceDetails --cli-profile=profileName --project_id=value --vpc_endpoint_service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the unique ID of the VPC endpoint service.
  port_id
    string    Specifies the ID that identifies the backend resource of the VPC endpoint service.
    The ID is in UUID format. The value can be:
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
  approval_enabled
    boolean    Specifies whether connection approval is required.
     - **false**: Connection approval is not required. The created VPC endpoint is in the **accepted** state.
     - **true**: Connection approval is required. The created VPC endpoint is in the **pendingAcceptance** state, and it can be used only after being approved by the user of the VPC endpoint service.
  status
    string    Specifies the status of the VPC endpoint service.
     - **creating**: The VPC endpoint service is being created.
     - **available**: The VPC endpoint service is connectable.
     - **failed**: The VPC endpoint service failed to be created.
     - **deleting**: The VPC endpoint service is being deleted.
  service_type
    string    Specifies the type of the VPC endpoint service.
    There are two types of VPC endpoint services: interface and gateway.
     - **gateway**: indicates the VPC endpoint services that are configured by the O&M personnel. You can use them directly without creating them by yourselves.
     - **interface**: indicates the cloud services configured by the O&M personnel and private services created by yourselves.
    You cannot configure these cloud services, but can use them.
    You can create VPC endpoints to connect to gateway and interface VPC endpoint services.
  supported_editions.[N]
    array<string>    -
  created_at
    string    Specifies when the VPC endpoint service was created.
    The UTC time format *YYYY-MM-DDTHH:MM:SSZ* is used.
  updated_at
    string    Specifies when the VPC endpoint service was updated.
    The UTC time format *YYYY-MM-DDTHH:MM:SSZ* is used.
  project_id
    string    Specifies the project ID. For details about how to obtain the project ID, see "Obtaining a Project ID".
  cidr_type
    string    Specifies the CIDR block type.
     - **public**: indicates a public CIDR block.
     - **internal**: indicates a private CIDR block.
    The default value is **internal**.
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
  error.[N].message
    string    Task error description
  error.[N].code
    string    Error code of a task exception.
  enable_policy
    boolean    Specifies whether the VPC endpoint policy can be customized.
     - **false**: The VPC endpoint policy cannot be customized.
     - **true**: The VPC endpoint policy can be customized.
    The default value is **false**.
  description
    string    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) nor great than signs (>).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "approval_enabled": false,
  "created_at": "2022-04-14T09:35:47Z",
  "id": "4189d3c2-8882-4871-a3c2-d380272eed83",
  "port_id": "4189d3c2-8882-4871-a3c2-d380272eed88",
  "ports": [
    {
      "client_port": "8080",
      "protocol": "TCP",
      "server_port": "80"
    },
    {
      "client_port": "8081",
      "protocol": "TCP",
      "server_port": "80"
    }
  ],
  "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
  "server_type": "VM",
  "service_name": "test123",
  "service_type": "interface",
  "status": "available",
  "supported_editions": [
    "basic",
    "profession"
  ],
  "updated_at": "2022-04-14T09:36:47Z",
  "vpc_id": "4189d3c2-8882-4871-a3c2-d380272eed80"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
