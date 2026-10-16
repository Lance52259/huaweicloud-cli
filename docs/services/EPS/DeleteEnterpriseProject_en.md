# DeleteEnterpriseProject

Deleting an Enterprise Project

- Service: EPS (EPS)
- API Version: v1
- Request: `DELETE /v1.0/enterprise-projects/{{enterprise_project_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --enterprise_project_id
    required    string    path    Enterprise project ID, Cannot be 0.
    You can use the API for querying the enterprise project list to obtain the ID.
```

## Examples

```bash
hcloud EPS DeleteEnterpriseProject --cli-profile=profileName --enterprise_project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
