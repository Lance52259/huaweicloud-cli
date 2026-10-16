# AddOrRemoveServicePermissions

This API is used to batch add or delete whitelist records of a VPC endpoint service.
Note
Your account is in the whitelist of your own VPC endpoint service by default.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `POST /v1/{{project_id}}/vpc-endpoint-services/{{vpc_endpoint_service_id}}/permissions/action`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud VPCEP AddOrRemoveServicePermissions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPCEP AddOrRemoveServicePermissions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "action": "value",
    "permission_type": "value",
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

```bash
hcloud VPCEP AddOrRemoveServicePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
