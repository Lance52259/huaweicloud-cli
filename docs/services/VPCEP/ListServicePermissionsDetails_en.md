# ListServicePermissionsDetails

This API is used to query whitelist records of a VPC endpoint service.
Note
Your account is in the whitelist of your own VPC endpoint service by default.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --limit
    optional    integer    query    Specifies the number of returned whitelist records of the VPC endpoint service on each page.
    The value ranges from 0 to 500 and is generally 10, 20, or 50. The default number is 10.
  --offset
    optional    integer    query    Specifies the offset.
    All VPC endpoint services after this offset will be queried. The offset must be an integer greater than 0 but less than the number of VPC endpoint services.
  --permission
    optional    string    query    Specifies the permission account ID in iam:domain::domain_id format.
    domain_id indicates the account ID of the authorized user, for example, iam:domain::6e9dfd51d1124e8d8498dce894923a0d. Fuzzy search is supported.
  --sort_dir
    optional    string    query    Specifies the sorting method of whitelist records, which can be:
    ● desc: The whitelist records are sorted in descending order.
    ● asc: The whitelist records are sorted in ascending order.
    The default method is desc.
  --sort_key
    optional    string    query    Specifies the sorting field of whitelist records. The value is create_at, indicating the time when the whitelist record is added.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP ListServicePermissionsDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP ListServicePermissionsDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "permission": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP ListServicePermissionsDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N].id
    string    Specifies the unique ID of the permission.
  permissions.[N].permission
    string    Specifies the permissions.
    The permission formats are as follows:
    - **iam:domain::domain_id**
    **iam:domain::** is a fixed format. *domain_id* indicates the account ID of the user that can be connected.
    *domain_id* can contain a maximum of 64 characters, including only letters and digits.
    
    - **organizations:orgPath::org_path**
    **organizations:orgPath::** is a fixed format. *org_path* indicates the organization path of the user that can be connected.
    *org_path* can contain a maximum of 1,024 characters, including only letters, digits, forward slashes (/), hyphens (-), and question marks (?).
    
    You can also enter an asterisk (*) for *domain_id* or *org_path*, which indicates that this VPC endpoint service allows accesses from any VPC endpoint.
    Examples:
    - **iam:domain::6e9dfd51d1124e8d8498dce894923a0dd**
    - **organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/***
  permissions.[N].permission_type
    string    Specifies the whitelist type of the VPC endpoint service.
     - **domainId**: indicates the whitelisted ID of the account that can create VPC endpoints to connect to the VPC endpoint service.
     - **orgPath**: indicates the whitelisted organization path under which accounts can create VPC endpoints to connect to the VPC endpoint service.
  permissions.[N].created_at
    string    Specifies the time of adding the whitelist record.
    The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  total_count
    integer    Specifies the total number of whitelist records that meet the search criteria. The number is not affected by **limit** or **offset**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    {
      "created_at": "2018-10-18T13:26:40Z",
      "id": "f2659906-c622-480a-83e9-ef42bdb67b90",
      "permission": "*"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
