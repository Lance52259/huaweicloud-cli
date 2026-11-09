# UpdateInternalEndpointPermissions

This API is used to add a record to or delete a record from a private network access whitelist.

- Service: SWR (SWR)
- API Version: v2
- Request: `POST /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoint/permissions/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ID of an SWR Enterprise Edition instance
  --action
    required    string    body    Operation type.
    **add**: Add a private network access whitelist record.
    **remove**: Delete private network access whitelist record.
  --permissions.[N]
    required    array<string>    body    The permission formats are as follows:
    - **iam:domain::domain_id**: **iam:domain::** is a fixed format. **domain_id** indicates the account ID of the user that can be connected. **domain_id** can be set to *, or to a value that contains a maximum of 64 characters, including letters (a to z and A to Z), digits (0 to 9).
    - **iam:domainName::domain_name_reg**: **iam:domainName::** is a fixed format. **domain_name_reg** indicates the account ID of the user that can be connected. The value of **domain_name_reg** can contain a maximum of 80 characters, including letters (a to z and A to Z), digits (0 to 9), and following characters: _+*-?{},
    - **organizations:orgPath::org_path**: **organizations:orgPath::** is a fixed format. **org_path** indicates the organization path of the user that can be connected. **org_path** can be set to *, or to a value that contains a maximum of 1,024 characters, including letters (a to z and A to Z), digits (0 to 9), and following characters: /-*?
    - *: If you enter an asterisk, this VPC endpoint service allows access from any VPC endpoints.
    
    Example:
    iam:domain::6e9dfd51d1124e8d8498dce894923a0dd
    iam:domainName::op_svc_vpcep.*
    organizations:orgPath::o-3j59d1231uprgk9yuvlidra7zbzfi578/r-rldbu1vmxdw5ahdkknxnvd5rgag77m2z/ou-7tuddd8nh99rebxltawsm6qct5z7rklv/*
    *: If you enter an asterisk, this VPC endpoint service allows access from any VPC endpoints.
  --permission_type
    optional    string    body    Permission type.
    Options:
    - **domainId**: indicates the IDs of whitelisted accounts that can create VPC endpoints to connect to the VPC endpoint service.
    - **orgPath**: indicates the whitelisted organization paths that can create VPC endpoints to connect to the VPC endpoint service.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SWR UpdateInternalEndpointPermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SWR UpdateInternalEndpointPermissions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "action": "add",
    "permission_type": "domainId",
    "permissions": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SWR UpdateInternalEndpointPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N]
    array<string>    Permission list
  permission_type
    string    Permission type.
    Options:
    - **domainId**: indicates the IDs of whitelisted accounts that can create VPC endpoints to connect to the VPC endpoint service.
    - **orgPath**: indicates the whitelisted organization paths that can create VPC endpoints to connect to the VPC endpoint service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permission_type": "domainId",
  "permissions": [
    "iam:domain::0ffd5fab6e6d42559561f645b168b7ac"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
