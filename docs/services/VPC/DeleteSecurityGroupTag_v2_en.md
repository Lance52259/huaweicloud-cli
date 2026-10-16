# DeleteSecurityGroupTag

This API is used to delete a security group tag.
This API is idempotent. If the key to be deleted does not exist, error 404 is reported. The key cannot be empty or an empty string.

- Service: VPC (VPC)
- API Version: v2
- Request: `DELETE /v2.0/{{project_id}}/security-groups/{{security_group_id}}/tags/{{key}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --key
    required    string    path    Key value
  --security_group_id
    required    string    path    Security Group ID
```

## Examples

```bash
hcloud VPC DeleteSecurityGroupTag/v2 --cli-profile=profileName --project_id=value --key=value --security_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
