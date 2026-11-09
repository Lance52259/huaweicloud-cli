# AddOrRemoveServicePermissions

This API is used to batch add or delete whitelist records of a VPC endpoint service.
Note
Your account is in the whitelist of your own VPC endpoint service by default.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpc_endpoint_service_id
    required    string    path    Specifies the ID of the VPC endpoint service.
  --action
    required    string    body    Specifies the action to be performed, which can be add or remove.
  --permissions.[N]
    required    array<string>    body    Specifies the domain ID or the organization path under which the VPC endpoints can be created to connect to a VPC endpoint service.
  --permission_type
    optional    string    body    Specifies the whitelist type of the VPC endpoint service.
     - **domainId**: indicates the whitelisted ID of the account that can create VPC endpoints to connect to the VPC endpoint service.
     - **orgPath**: indicates the whitelisted organization path under which accounts can create VPC endpoints to connect to the VPC endpoint service.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPCEP AddOrRemoveServicePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP AddOrRemoveServicePermissions --skeleton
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
    "project_id": "value",
    "vpc_endpoint_service_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPCEP AddOrRemoveServicePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  permissions.[N]
    array<string>    Specifies the IPv4 address or CIDR block.
  permission_type
    string    Specifies the whitelist type of the VPC endpoint service.
     - **domainId**: indicates the whitelisted ID of the account that can create VPC endpoints to connect to the VPC endpoint service.
     - **orgPath**: indicates the whitelisted organization path under which accounts can create VPC endpoints to connect to the VPC endpoint service.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "permissions": [
    "iam:domain::5fc973eea581490997e82ea11a1d0101",
    "iam:domain::5fc973eea581490997e82ea11a1d0102"
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
