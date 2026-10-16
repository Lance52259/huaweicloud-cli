# DeleteEndpointPolicy

This API is used to delete the policy of a gateway VPC endpoint. This API will not be used anymore and is not recommended.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}/policy`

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
hcloud VPCEP DeleteEndpointPolicy --cli-profile=profileName --project_id=value --vpc_endpoint_id=value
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
     - **gateway**: indicates VPC endpoint services that are configured by the O&M personnel. You can directly use them.
     - **interface**: indicates cloud services configured by the O&M personnel and private services created by yourselves.
    You cannot configure these cloud services, but can use them.
    You can query the public VPC endpoint services to view the VPC endpoint services that are visible and accessible to all users and are configured by the O&M personnel.
    You can create interface VPC endpoint services.
  status
    string    Specifies the VPC endpoint status.
     - **pendingAcceptance**: The VPC endpoint is to be accepted.
     - **creating**: The VPC endpoint is being created.
     - **accepted**: The VPC endpoint has been accepted.
     - **rejected**: The VPC endpoint has been rejected.
     - **failed**: The VPC endpoint service failed to be created.
     - **deleting**: The VPC endpoint service is being deleted.
  active_status.[N]
    array<string>    Specifies the account status.
     - **frozen**: The account is frozen.
     - **active**: The account is unfrozen.
  endpoint_service_name
    string    Specifies the name of a VPC endpoint service.
  marker_id
    integer    Specifies the packet ID of the VPC endpoint.
  endpoint_service_id
    string    Specifies the ID of the VPC endpoint service.
  ip
    string    Specifies the IP address for accessing the associated VPC endpoint service.
    This parameter is returned only under the following conditions:
     - You query a VPC endpoint for accessing an interface VPC endpoint service.
     - Connection approval has been enabled for the VPC endpoint service, and the connection has been approved.
    **status** of the VPC endpoint can be **accepted** or **rejected**. The **rejected** status only appears when the VPC endpoint is accepted and then rejected.
  vpc_id
    string    Specifies the ID of the VPC where the VPC endpoint is to be created.
  created_at
    string    Specifies when the VPC endpoint was created.
    The UTC time format **YYYY-MM-DDTHH:MM:SSZ** is used.
  updated_at
    string    Specifies the update time of the VPC endpoint.
    The UTC time format **YYYY-MM-DDTHH:MM:SSZ** is used.
  project_id
    string    Specifies the project ID. For details about how to obtain the project ID, see Obtaining a Project ID.
  tags.[N].key
    string    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  tags.[N].value
    string    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  error.[N].error_code
    string    Error code.
  error.[N].error_message
    string    Error message.
  whitelist.[N]
    array<string>    Specifies the IPv4 address or CIDR block.
  enable_whitelist
    boolean    Specifies whether access control is enabled.
     - **true**: Access control is enabled.
     - **false**: Access control is disabled.
    If you do not specify this parameter, **false** will be returned.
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
    string    Specifies the information about the public border group associated with the VPC endpoint. This parameter is returned only when the VPC endpoint is associated with an edge pool.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "active_status": [
    "active"
  ],
  "created_at": "2022-08-03T03:03:54Z",
  "description": "",
  "enable_status": "enable",
  "endpoint_pool_id": "b0ad6a4f-55c0-43f1-a26d-278639661fc2",
  "endpoint_service_id": "4651bc78-5cec-41b7-b448-f77326ebbed0",
  "endpoint_service_name": "br-abc-aaa1.obs_test.4651bc78-5cec-41b7-b448-f77326ebbed0",
  "id": "938c8167-631e-40a4-99f9-493753fbd16b",
  "jobId": "endpoint_add_938c8167-631e-40a4-99f9-493753fbd16b",
  "marker_id": 302035929,
  "project_id": "0605767a3300d5762fb7c0186d9e1779",
  "routetables": [
    "99477d3b-87f6-49d2-8f3b-2ffc72731a38"
  ],
  "service_type": "gateway",
  "specification_name": "default",
  "status": "accepted",
  "tags": [],
  "updated_at": "2022-08-03T03:03:57Z",
  "vpc_id": "0da03835-1dcf-4361-9b87-34139d58dd59"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
