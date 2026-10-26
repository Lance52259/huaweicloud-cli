# UpdateEndpointPolicy

This API is used to modify the policy of a VPC endpoint.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/vpc-endpoints/{{vpc_endpoint_id}}/policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_id
    required    string    path    Specifies the ID of the VPC endpoint.
  --policy_document
    optional    object    body    Specifies the IAM 5.0 policies.
  --policy_statement.[N].Action.[N]
    optional    array<string>    body    Specifies OBS access permissions.
  --policy_statement.[N].Condition
    optional    object    body    -
  --policy_statement.[N].Effect
    optional    string    body    - **Allow** indicates that the VPC endpoint policy can be modified.
    - **Deny** indicates that the VPC endpoint policy cannot be modified.
  --policy_statement.[N].Resource.[N]
    optional    array<string>    body    Specifies the OBS object.
  --policy_statement.[N].Sid
    optional    string    body    Policy id.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP UpdateEndpointPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP UpdateEndpointPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy_document": "value",
    "policy_statement": [
      {
        "Action": [
          {}
        ],
        "Condition": "value",
        "Effect": "value",
        "Resource": [
          {}
        ],
        "Sid": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP UpdateEndpointPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
    "string"
  ],
  "created_at": "string",
  "description": "string",
  "enable_whitelist": true,
  "endpoint_pool_id": "string",
  "endpoint_service_id": "string",
  "endpoint_service_name": "string",
  "error": [
    "string"
  ],
  "id": "string",
  "ip": "string",
  "marker_id": 0,
  "policy_document": {},
  "policy_statement": [
    "string"
  ],
  "project_id": "string",
  "public_border_group": "string",
  "routetables": [
    "string"
  ],
  "service_type": "string",
  "status": "string",
  "tags": [
    "string"
  ],
  "updated_at": "string",
  "vpc_id": "string",
  "whitelist": [
    "string"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
