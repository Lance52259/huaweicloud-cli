# NovaAssociateSecurityGroup

This API is used to add an ECS to a security group.

You are suggested to add an ECS to a maximum of five security groups.

- Service: ECS (ECS)
- API Version: v2
- Request: `POST 10 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Specifies the ECS ID.
  --addSecurityGroup.name
    required    string    body    Specifies the UUID or name of the security group to which the ECS is added. The configuration takes effect for the NICs on the ECS.
```

## Examples

```bash
hcloud ECS NovaAssociateSecurityGroup --cli-profile=profileName --project_id=value --server_id=value --addSecurityGroup.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
