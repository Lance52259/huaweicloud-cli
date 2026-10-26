# ListEndpointService

This API is used to query VPC endpoint services.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoint-services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_service_name
    optional    string    query    Specifies the name of the VPC endpoint service. The name is not case-sensitive and supports fuzzy match.
  --id
    optional    string    query    Specifies the unique ID of the VPC endpoint service.
  --limit
    optional    integer    query    Specifies the maximum number of VPC endpoint services displayed on each page.
    The value ranges from 0 to 1000 and is generally 10, 20, or 50. The default number is 10.
  --net_type
    optional    string    query    Specifies the type of the network to which the IPv4 address of the VPC endpoint belongs.
  --offset
    optional    integer    query    Specifies the offset.
    All VPC endpoint services after this offset will be queried. The offset must be an integer greater than 0 but less than the number of VPC endpoint services.
  --public_border_group
    optional    string    query    Specifies the VPC endpoint service that matches the edge attribute in the filtering result.
  --sort_dir
    optional    string    query    Specifies the sorting method of VPC endpoint services, which can be:
    ● desc: VPC endpoint services are sorted in descending order.
    ● asc: VPC endpoint services are sorted in ascending order.
    The default method is desc.
  --sort_key
    optional    string    query    Specifies the sorting field of the VPC endpoint services, which can be:
    ● create_at: VPC endpoint services are sorted by creation time.
    ● update_at: VPC endpoint services are sorted by update time.
    The default field is create_at.
  --status
    optional    string    query    Specifies the status of the VPC endpoint service.
    ● creating: The VPC endpoint service is being created.
    ● available: The VPC endpoint service can be connected.
    ● failed: The VPC endpoint service fails to be created.
    ● deleting: The VPC endpoint service is being deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP ListEndpointService --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP ListEndpointService --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "endpoint_service_name": "value",
    "id": "value",
    "limit": 1,
    "net_type": "value",
    "offset": 1,
    "public_border_group": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP ListEndpointService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  endpoint_services.[N].id
    string    Specifies the unique ID of the VPC endpoint service.
  endpoint_services.[N].port_id
    string    Specifies the ID that identifies the backend resource of the VPC endpoint service.
    The ID is in UUID format. If the backend resource is
    ● A load balancer (recommended), specify the port ID of the private IP address of the load balancer.
    ● An ECS, specify the NIC ID of the ECS IP address.
    ● A virtual IP address (discarded), specify the NIC ID of the physical server where virtual resources are created.
  endpoint_services.[N].service_name
    string    Specifies the name of the VPC endpoint service.
  endpoint_services.[N].server_type
    string    Specifies the resource type.
    ● VM: indicates a cloud server.
    ● VIP: indicates a virtual IP address.
    ● LB: indicates a shared load balancer.
  endpoint_services.[N].vpc_id
    string    Specifies the ID of the VPC to which the backend resource of the VPC endpoint service belongs.
  endpoint_services.[N].approval_enabled
    boolean    Specifies whether approval is required.
    ● false: No approval is required. The created VPC endpoint is in the accepted state by default.
    ● true: Approval is required. The created VPC endpoint is in the pendingAcceptance state, and can be used only after being approved by the user of the VPC endpoint service.
  endpoint_services.[N].status
    string    Specifies the status of the VPC endpoint service.
    ● creating: The VPC endpoint service is being created.
    ● available: The VPC endpoint service can be connected.
    ● failed: The VPC endpoint service fails to be created.
    ● deleting: The VPC endpoint service is being deleted.
  endpoint_services.[N].service_type
    string    Specifies the type of the VPC endpoint service.
    There are two types of VPC endpoint services: interface and gateway.
    ● gateway: VPC endpoint services of this type are configured by O&M personnel. You can use them directly without creating them by yourselves.
    ● interface: Cloud services configured by O&M personnel and private services created by yourselves are included.
    Cloud services configured by O&M personnel do not need to be created. You can use it directly.
    You can create a VPC endpoint for accessing gateway and interface VPC endpoint services.
  endpoint_services.[N].created_at
    string    Specifies the creation time of the VPC endpoint service.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  endpoint_services.[N].updated_at
    string    Specifies the update time of the VPC endpoint service.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  endpoint_services.[N].project_id
    string    Project ID. For details about how to obtain the project ID, see Obtaining a Project ID.
  endpoint_services.[N].domain_id
    string    Domain ID
  endpoint_services.[N].ports.[N].client_port
    integer    Specifies the port to be accessed by a VPC endpoint.
    This port is provided by the VPC endpoint, allowing you to access the VPC endpoint service. Supported range: 1 to 65535.
  endpoint_services.[N].ports.[N].server_port
    integer    Specifies the port for accessing the VPC endpoint service.
    This port is associated with backend resources to provide VPC endpoint services. Supported range: 1 to 65535
  endpoint_services.[N].ports.[N].protocol
    string    Port mapping protocol. TCP is supported.
  endpoint_services.[N].ip
    string    Specifies the IPv4 address or domain name of the interface VPC endpoint in VLAN scenarios.
  endpoint_services.[N].tags.[N].key
    string    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  endpoint_services.[N].tags.[N].value
    string    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  endpoint_services.[N].connection_count
    integer    Specifies the number of VPC endpoints that are in the Creating or Accepted status.
  endpoint_services.[N].tcp_proxy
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
  endpoint_services.[N].error.[N].message
    string    Task error description
  endpoint_services.[N].error.[N].code
    string    Error code of a task exception.
  endpoint_services.[N].description
    string    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) and great than signs (>).
  endpoint_services.[N].supported_editions.[N]
    array<string>    -
  endpoint_services.[N].public_border_group
    string    Specifies the information about Public Border Group of the pool corresponding to the VPC endpoint service.
  endpoint_services.[N].enable_policy
    boolean    Specifies whether the VPC endpoint policy is enabled.
    ● **false**: The VPC endpoint policy cannot be set.
    ● **true**: The VPC endpoint policy can be set.
    The default value is **false**.
  total_count
    integer    Specifies the total number of VPC endpoint services that meet the search criteria. The number is not affected by **limit** or **offset**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoint_services": [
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
      "public_border_group": "br-abc-aaa1",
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
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
