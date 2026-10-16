# ListEndpointInfoDetails

This API is used to query details of a VPC endpoint.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_id
    required    string    path    Specifies the ID of the VPC endpoint.
```

## Examples

```bash
hcloud VPCEP ListEndpointInfoDetails --cli-profile=profileName --project_id=value --vpc_endpoint_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Specifies the unique ID of the VPC endpoint.
  service_type
    string    Specifies the type of the VPC endpoint service that the VPC endpoint is used to connect to.
     - **gateway**: indicates the VPC endpoint services that are configured by the O&M personnel. You can use them directly without creating them by yourselves.
     - **interface**: indicates the cloud services configured by the O&M personnel and private services created by yourselves.
    You cannot configure these cloud services, but can use them.
    You can query the public VPC endpoint services
    to view the VPC endpoint services that are visible and accessible to all users and are configured by the O&M personnel.
    You can create interface VPC endpoint services.
  status
    string    Specifies the status of the VPC endpoint.
     - **pendingAcceptance**: The VPC endpoint is to be accepted.
     - **creating**: The VPC endpoint is being created.
     - **accepted**: The VPC endpoint has been accepted.
     - **rejected**: The VPC endpoint has been rejected.
     - **failed**: The VPC endpoint failed to be created.
     - **deleting**: The VPC endpoint is being deleted.
  active_status.[N]
    array<string>    Specifies the account status.
     - **frozen**: The account is frozen.
     - **active**: The account is unfrozen.
  enable_status
    string    Specifies whether a VPC endpoint is available.
     - **enable**: The VPC endpoint is available.
     - **disable**: The VPC endpoint is not available.
  specification_name
    string    Specifies the specification name of the VPC endpoint service.
  endpoint_service_name
    string    Specifies the name of the VPC endpoint service.
  marker_id
    integer    Specifies the packet ID of the VPC endpoint.
  endpoint_service_id
    string    Specifies the ID of the VPC endpoint service.
  enable_dns
    boolean    Specifies whether to create a domain name.
     - **true**: Create a domain name.
     - **false**: Do not create a domain name.
    Note
    When you create a VPC endpoint for connecting to a gateway VPC endpoint service, no domain name is created regardless of whether **enable_dns** is set to **true** or **false**.
  dns_names.[N]
    array<string>    Specifies the domain name.
  ip
    string    Specifies the IP address for accessing the associated VPC endpoint service.
    This parameter is returned only under the following conditions:
     - You query a VPC endpoint for accessing an interface VPC endpoint service.
     - Connection approval is enabled for the VPC endpoint service, and the connection has been approved.
    **status** of the VPC endpoint can be **accepted** or **rejected**. The **rejected** status only appears when the VPC endpoint is accepted and then rejected.
  vpc_id
    string    Specifies the ID of the VPC where the VPC endpoint is to be created.
  subnet_id
    string    Specifies the ID of the subnet in the VPC specified by **vpc_id**. The ID is in UUID format.
  created_at
    string    Specifies when the VPC endpoint was created.
    The UTC time format **YYYY-MM-DDTHH:MM:SSZ** is used.
  updated_at
    string    Specifies the update time of the VPC endpoint.
    The UTC time format **YYYY-MM-DDTHH:MM:SSZ** is used.
  project_id
    string    Specifies the project ID. For details about how to obtain the project ID, see "Obtaining a Project ID".
  tags.[N].key
    string    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  tags.[N].value
    string    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  error.error_code
    string    Error code.
  error.error_message
    string    Error message.
  whitelist.[N]
    array<string>    Specifies the IPv4 address or CIDR block.
  enable_whitelist
    boolean    Specifies whether access control is enabled.
     - **true**: Access control is enabled.
     - **false**: Access control is disabled.
    If you do not specify this parameter, access control is disabled.
    This parameter is available only when you create a VPC endpoint for connecting to an interface VPC endpoint service.
  routetables.[N]
    array<string>    Specifies the route table ID.
  description
    string    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) nor great than signs (>).
  policy_statement.[N].Effect
    string    - **Allow** indicates that the VPC endpoint policy can be modified.
    - **Deny** indicates that the VPC endpoint policy cannot be modified.
  policy_statement.[N].Action.[N]
    array<string>    Specifies OBS access permissions.
  policy_statement.[N].Resource.[N]
    array<string>    Specifies the OBS object.
  policy_statement.[N].Condition
    object    -
  policy_statement.[N].Sid
    string    Policy id.
  policy_document
    object    Specifies the IAM 5.0 policies.
  endpoint_pool_id
    string    (To be discarded) Specifies the ID of the cluster associated with the VPC endpoint.
  public_border_group
    string    Specifies the public border group information about the pool corresponding to the VPC endpoint.
  ipv6_address
    string    Specifies the IPv6 address of the VPC endpoint service to be connected to.
    
    When creating a VPC endpoint, you can specify the IP address for the VPC endpoint service you will connect to. If you do not specify the IP address, the IP address generated by the system will be used.
    
    Only professional VPC endpoints support this parameter.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2022-04-14T09:35:47Z",
  "enable_dns": false,
  "enable_whitelist": true,
  "endpoint_service_id": "test123",
  "endpoint_service_name": "test123",
  "id": "4189d3c2-8882-4871-a3c2-d380272eed83",
  "ip": "192.168.0.187",
  "marker_id": 16777337,
  "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
  "service_type": "interface",
  "status": "accepted",
  "updated_at": "2022-04-14T09:36:47Z",
  "vpc_id": "4189d3c2-8882-4871-a3c2-d380272eed83",
  "whitelist": [
    "127.0.0.1"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
