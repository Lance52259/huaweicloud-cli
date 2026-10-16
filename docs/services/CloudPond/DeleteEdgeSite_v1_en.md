# DeleteEdgeSite

This API is used to delete an edge site.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:delete](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `DELETE /v1/{{domain_id}}/edge-sites/{{site_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --site_id
    required    string    path    Edge site ID
```

## Examples

```bash
hcloud CloudPond DeleteEdgeSite/v1 --cli-profile=profileName --domain_id=value --site_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
