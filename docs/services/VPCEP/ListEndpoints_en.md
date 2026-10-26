# ListEndpoints

This API is used to query VPC endpoints.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoints`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --endpoint_service_name
    optional    string    query    Specifies the name of the VPC endpoint service. The name is case insensitive and supports fuzzy match.
  --id
    optional    string    query    Specifies the unique ID of the VPC endpoint.
  --limit
    optional    integer    query    Specifies the maximum number of VPC endpoints displayed on each page.
    The value ranges from 0 to 500 and is generally 10, 20, or 50. The default number is 10.
  --offset
    optional    integer    query    Specifies the offset.
    All VPC endpoint services after this offset will be queried. The offset must be an integer greater than 0 but less than the number of VPC endpoint services.
  --sort_dir
    optional    string    query    Specifies the sorting method of VPC endpoints, which can be:
    ● desc: VPC endpoints are sorted in descending order.
    ● asc: VPC endpoints are sorted in ascending order.
    The default method is desc.
  --sort_key
    optional    string    query    Specifies the sorting field of the VPC endpoints, which can be:
    ●create_at: VPC endpoints are sorted by creation time.
    ●update_at: VPC endpoints are sorted by update time.
    The default field is create_at.
  --vpc_id
    optional    string    query    Specifies the ID of the VPC where the VPC endpoint is to be created.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP ListEndpoints --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP ListEndpoints --skeleton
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
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP ListEndpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  endpoints.[N].id
    string    Specifies the unique ID of the VPC endpoint.
  endpoints.[N].service_type
    string    Specifies the type of the VPC endpoint service that the VPC endpoint is used to connect to.
     - **gateway**: indicates the VPC endpoint services that are configured by the O&M personnel. You can use them directly without creating them by yourselves.
     - **interface**: indicates the cloud services configured by the O&M personnel and private services created by yourselves.
    You cannot configure these cloud services, but can use them.
    You can query the public VPC endpoint services
    to view the VPC endpoint services that are visible and accessible to all users and are configured by the O&M personnel.
    You can create interface VPC endpoint services.
  endpoints.[N].status
    string    Specifies the status of the VPC endpoint.
     - **pendingAcceptance**: The VPC endpoint is to be accepted.
     - **creating**: The VPC endpoint is being created.
     - **accepted**: The VPC endpoint has been accepted.
     - **rejected**: The VPC endpoint has been rejected.
     - **failed**: The VPC endpoint failed to be created.
     - **deleting**: The VPC endpoint is being deleted.
  endpoints.[N].active_status.[N]
    array<string>    Specifies the account status.
     - **frozen**: The account is frozen.
     - **active**: The account is unfrozen.
  endpoints.[N].endpoint_service_name
    string    Specifies the name of the VPC endpoint service.
  endpoints.[N].marker_id
    integer    Specifies the packet ID of the VPC endpoint.
  endpoints.[N].endpoint_service_id
    string    Specifies the ID of the VPC endpoint service.
  endpoints.[N].enable_dns
    boolean    Specifies whether to create a domain name.
     - **true**: Create a domain name.
     - **false**: Do not create a domain name.
    Note
    When you create a VPC endpoint for connecting to a gateway VPC endpoint service, no domain name is created regardless of whether **enable_dns** is set to **true** or **false**.
  endpoints.[N].dns_names.[N]
    array<string>    Specifies the domain name.
  endpoints.[N].ip
    string    Specifies the IP address for accessing the associated VPC endpoint service.
    This parameter is returned only under the following conditions:
     - You query a VPC endpoint for accessing an interface VPC endpoint service.
     - Connection approval is enabled for the VPC endpoint service, and the connection has been approved.
    **status** of the VPC endpoint can be **accepted** or **rejected**. The **rejected** status only appears when the VPC endpoint is accepted and then rejected.
  endpoints.[N].vpc_id
    string    Specifies the ID of the VPC where the VPC endpoint is to be created.
  endpoints.[N].subnet_id
    string    Specifies the ID of the subnet in the VPC specified by **vpc_id**. The ID is in UUID format.
  endpoints.[N].created_at
    string    Specifies when the VPC endpoint was created.
    The UTC time format **YYYY-MM-DDTHH:MM:SSZ** is used.
  endpoints.[N].updated_at
    string    Specifies the update time of the VPC endpoint.
    The UTC time format **YYYY-MM-DDTHH:MM:SSZ** is used.
  endpoints.[N].project_id
    string    Specifies the project ID. For details about how to obtain the project ID, see "Obtaining a Project ID".
  endpoints.[N].tags.[N].key
    string    Specifies the tag key.
    A tag key contains a maximum of 36 Unicode characters.
    It cannot be left blank. It cannot contain equal signs (=), asterisks (*), less than signs (<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  endpoints.[N].tags.[N].value
    string    Specifies the tag key.
    A tag value contains a maximum of 43 Unicode characters and can be an empty string.
    It cannot contain equal signs (=), asterisks (*), less than signs(<), greater than signs (>), backslashes (\), commas (,), vertical bars (|), and slashes (/), and the first and last characters cannot be spaces.
  endpoints.[N].error.[N].error_code
    string    Error code.
  endpoints.[N].error.[N].error_message
    string    Error message.
  endpoints.[N].whitelist.[N]
    array<string>    Specifies the IPv4 address or CIDR block.
  endpoints.[N].enable_whitelist
    boolean    Specifies whether access control is enabled.
     - **true**: Access control is enabled.
     - **false**: Access control is disabled.
    If you do not specify this parameter, access control is disabled.
    This parameter is available only when you create a VPC endpoint for connecting to an interface VPC endpoint service.
  endpoints.[N].routetables.[N]
    array<string>    Specifies the route table ID.
  endpoints.[N].description
    string    Specifies the description field. The value can contain characters such as letters and digits, but cannot contain less than signs (<) nor great than signs (>).
  endpoints.[N].policy_statement.[N].Effect
    string    - **Allow** indicates that the VPC endpoint policy can be modified.
    - **Deny** indicates that the VPC endpoint policy cannot be modified.
  endpoints.[N].policy_statement.[N].Action.[N]
    array<string>    Specifies OBS access permissions.
  endpoints.[N].policy_statement.[N].Resource.[N]
    array<string>    Specifies the OBS object.
  endpoints.[N].policy_statement.[N].Condition
    object    -
  endpoints.[N].policy_statement.[N].Sid
    string    Policy id.
  endpoints.[N].policy_document
    object    Specifies the IAM 5.0 policies.
  endpoints.[N].endpoint_pool_id
    string    (To be discarded) Specifies the ID of the cluster associated with the VPC endpoint.
  endpoints.[N].public_border_group
    string    Specifies the information about the public border group associated with the VPC endpoint. This parameter is returned only when the VPC endpoint is associated with an edge pool.
  total_count
    integer    Specifies the total number of VPC endpoints that meet the search criteria. The number is not affected by **limit** or **offset**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "endpoints": [
    {
      "active_status": "active",
      "created_at": "2018-10-18T06:49:46Z",
      "dns_names": [
        "test123"
      ],
      "enable_dns": "true",
      "enable_whitelist": true,
      "endpoint_pool_id": "ee38223b-aacb-46f0-ba7e-94fa62e35dde",
      "endpoint_service_id": "5133655d-0e28-4090-b669-13f87b355c78",
      "endpoint_service_name": "test123",
      "id": "03184a04-95d5-4555-86c4-e767a371ff99",
      "ip": "192.168.0.232",
      "marker_id": 16777337,
      "project_id": "295dacf46a4842fcbf7844dc2dc2489d",
      "public_border_group": "br-abc-aaa1",
      "service_type": "interface",
      "status": "accepted",
      "subnet_id": "68bfbcc1-dff2-47e4-a9d4-332b9bc1b8de",
      "updated_at": "2018-10-18T06:49:50Z",
      "vpc_id": "84758cf5-9c62-43ae-a778-3dbd8370c0a4",
      "whitelist": [
        "127.0.0.1"
      ]
    },
    {
      "active_status": "active",
      "created_at": "2018-10-18T06:36:20Z",
      "dns_names": [
        "test123"
      ],
      "enable_dns": "true",
      "enable_whitelist": true,
      "endpoint_pool_id": "ee38223b-aacb-46f0-ba7e-94fa62e35dde",
      "endpoint_service_id": "5133655d-0e28-4090-b669-13f87b355c78",
      "endpoint_service_name": "test123",
      "id": "43b0e3b0-eec9-49da-866b-6687b75f9fe5",
      "ip": "192.168.0.115",
      "marker_id": 16777322,
      "project_id": "295dacf46a4842fcbf7844dc2dc2489d",
      "service_type": "interface",
      "status": "accepted",
      "subnet_id": "65528a22-59a1-4972-ba64-88984b3207cd",
      "updated_at": "2018-10-18T06:36:24Z",
      "vpc_id": "e251b400-2963-4131-b38a-da81e32026ee",
      "whitelist": [
        "127.0.0.1"
      ]
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
