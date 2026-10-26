# RevokeRoleFromUserOnEnterpriseProject



- Service: IAM (IAM)
- API Version: v3
- Request: `DELETE /v3.0/OS-PERMISSION/enterprise-projects/{{enterprise_project_id}}/users/{{user_id}}/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
