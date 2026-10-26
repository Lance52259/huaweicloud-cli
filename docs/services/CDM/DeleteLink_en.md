# DeleteLink

This API is used to delete a link.

- Service: CDM (CDM)
- API Version: v1
- Request: `DELETE /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/link/{{link_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --link_name
    required    string    path    Name of the link to be deleted
```

## Examples

```bash
hcloud CDM DeleteLink --cli-profile=profileName --project_id=value --cluster_id=value --link_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 500)

```json
{
  "errCode": "Cdm.0021",
  "externalMessage": "Given link name is in use"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
