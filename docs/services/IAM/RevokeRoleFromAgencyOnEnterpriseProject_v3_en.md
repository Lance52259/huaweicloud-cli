# RevokeRoleFromAgencyOnEnterpriseProject

This API is used to remove permissions of agencies associated with specified enterprise projects.

- Service: IAM (IAM)
- API Version: v3
- Request: `DELETE /v3.0/OS-PERMISSION/subjects/agency/scopes/enterprise-project/role-assignments`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --role_assignments.[N].agency_id
    required    string    body    Agency ID.
  --role_assignments.[N].enterprise_project_id
    required    string    body    Enterprise project ID.
  --role_assignments.[N].role_id
    required    string    body    Policy ID.
```

## Examples

```bash
hcloud IAM RevokeRoleFromAgencyOnEnterpriseProject/v3 --cli-profile=profileName --role_assignments.[N].agency_id=value --role_assignments.[N].enterprise_project_id=value --role_assignments.[N].role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 204) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
