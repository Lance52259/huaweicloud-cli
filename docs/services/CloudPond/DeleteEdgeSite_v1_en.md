# DeleteEdgeSite

This API is used to delete an edge site.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:edgeSite:delete](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `DELETE /v1/{{domain_id}}/edge-sites/{{site_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
