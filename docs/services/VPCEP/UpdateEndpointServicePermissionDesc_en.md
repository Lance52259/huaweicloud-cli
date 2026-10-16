# UpdateEndpointServicePermissionDesc

This API is used to update the whitelist description of a VPC endpoint service.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/{{permission_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --permission_id
    required    string    path    Specifies IDs of whitelist records of a VPC endpoint service.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --permission.description
    required    string    body    Specifies the description of a whitelist record of a VPC endpoint service.
```

## Examples

```bash
hcloud VPCEP UpdateEndpointServicePermissionDesc --cli-profile=profileName --project_id=value --permission_id=value --vpc_endpoint_service_id=value --permission.description=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N].id
    string    Specifies primary key IDs of whitelist records of a VPC endpoint service.
  permissions.[N].permission
    string    The permission format is **iam:domain::domain_id** or **organizations:orgPath::org_path**.
     - **iam:domain::** and **organizations:orgPath::** are fixed formats.
     - *domain_id* indicates the ID of the account in which VPC endpoints can be created to access the VPC endpoint service. *org_path* indicates the organization path under which accounts can create VPC endpoints to access the VPC endpoint service.
    *domain_id* can contain only letters and digits. *org_path* can contain only letters, digits, forward slashes (/), and hyphens (-).
    You can also enter an asterisk (*) for *domain_id* or *org_path*, which indicates that this VPC endpoint service allows accesses from any VPC endpoint.
    Example: **iam:domain::6e9dfd51d1124e8d8498dce894923a0dd** or **organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/***
  permissions.[N].permission_type
    string    Specifies the whitelist type of the VPC endpoint service.
     - **domainId**: indicates the whitelisted ID of the account that can create VPC endpoints to connect to the VPC endpoint service.
     - **orgPath**: indicates the whitelisted organization path under which accounts can create VPC endpoints to connect to the VPC endpoint service.
  permissions.[N].description
    string    Specifies the description of a whitelist record of a VPC endpoint service.
  permissions.[N].created_at
    string    Specifies the time when a whitelist record is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    {
      "created_at": "2022-06-16T09:48:21Z",
      "description": "Specifies the whitelist record to the VPC endpoint service added.",
      "id": "849046d9-7342-44ba-b2d2-367d8de6311b",
      "permission": "*"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
