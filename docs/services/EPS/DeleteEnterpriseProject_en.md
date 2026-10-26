# DeleteEnterpriseProject

Deleting an Enterprise Project

- Service: EPS (EPS)
- API Version: v1
- Request: `DELETE /v1.0/enterprise-projects/{{enterprise_project_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
