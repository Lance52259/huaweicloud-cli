# DeleteClustersTags

This API is used to delete a cluster tag.

- Service: CSS (CSS)
- API Version: v1
- Request: `DELETE /v1.0/{{project_id}}/{{resource_type}}/{{cluster_id}}/tags/{{key}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster that you want to delete tags from.
  --key
    required    string    path    Name of the tag you want to delete.
  --resource_type
    required    string    path    Resource type. Currently, its value can only be **css-cluster**.
```

## Examples

```bash
hcloud CSS DeleteClustersTags/v1 --cli-profile=profileName --project_id=value --cluster_id=value --key=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
