# DisableEnterpriseProject

This API is used to disable an enterprise project.

- Service: EPS (EPS)
- API Version: v1
- Request: `POST 01 /v1.0/enterprise-projects/{{enterprise_project_id}}/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --enterprise_project_id
    required    string    path    -
  --action
    required    string    body    Operation of enabling an enterprise project.
```

## Examples

```bash
hcloud EPS DisableEnterpriseProject --cli-profile=profileName --enterprise_project_id=value --action=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
