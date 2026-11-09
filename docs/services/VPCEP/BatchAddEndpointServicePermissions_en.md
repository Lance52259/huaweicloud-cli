# BatchAddEndpointServicePermissions

This API is used to batch add whitelist records for VPC endpoint services of the current user. The description can be added.
Note
Your account is in the whitelist of your own VPC endpoint service by default.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --permissions.[N].description
    required    string    body    Specifies the description of a whitelist record of a VPC endpoint service.
  --permissions.[N].permission
    required    string    body    The permission format is **iam:domain::domain_id** or **organizations:orgPath::org_path**.
     - **iam:domain::** and **organizations:orgPath::** are fixed formats.
     - *domain_id* indicates the ID of the account in which VPC endpoints can be created to access the VPC endpoint service. *org_path* indicates the organization path under which accounts can create VPC endpoints to access the VPC endpoint service.
    *domain_id* can contain a maximum of 64 characters, including only letters and digits.
    *org_path* can contain a maximum of 1,024 characters, including only letters, digits, forward slashes (/), and hyphens (-).
    Example: **iam:domain::6e9dfd51d1124e8d8498dce894923a0dd** or **organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/***
  --permission_type
    optional    string    body    Specifies the whitelist type of the VPC endpoint service.
     - **domainId**: indicates the whitelisted ID of the account that can create VPC endpoints to connect to the VPC endpoint service.
     - **orgPath**: indicates the whitelisted organization path under which accounts can create VPC endpoints to connect to the VPC endpoint service.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP BatchAddEndpointServicePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP BatchAddEndpointServicePermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "permission_type": "domainId",
    "permissions": [
      {
        "description": "string",
        "permission": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP BatchAddEndpointServicePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
      "created_at": "2022-06-16T10:03:27Z",
      "description": "test",
      "id": "ab42a58b-6f8e-43b3-9400-aaf0e393ee0d",
      "permission": "iam:domain::4dbb0ce8766f44a9bfd08ccf8fc02397"
    },
    {
      "created_at": "2022-06-16T10:03:27Z",
      "description": "",
      "id": "dfaaeff1-858d-4631-83c4-be3548a07935",
      "permission": "*"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
