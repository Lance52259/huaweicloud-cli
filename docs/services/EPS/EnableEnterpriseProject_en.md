# EnableEnterpriseProject

This API is used to enable an enterprise project.

- Service: EPS (EPS)
- API Version: v1
- Request: `POST /v1.0/enterprise-projects/{{enterprise_project_id}}/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Enterprise project ID, which cannot be 0.
  --action
    required    string    body    Operation of enabling an enterprise project.
```

## Examples

```bash
hcloud EPS EnableEnterpriseProject --cli-profile=profileName --enterprise_project_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
