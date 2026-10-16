# RevokeRoleFromUserOnEnterpriseProject



- Service: IAM (IAM)
- API Version: v3
- Request: `DELETE /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/users/{{user_id}}/roles/{{role_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Enterprise project ID.
  --role_id
    required    string    path    Permission ID.
  --user_id
    required    string    path    User ID.
```

## Examples

```bash
hcloud IAM RevokeRoleFromUserOnEnterpriseProject/v3 --cli-profile=profileName --enterprise_project_id=value --role_id=value --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
