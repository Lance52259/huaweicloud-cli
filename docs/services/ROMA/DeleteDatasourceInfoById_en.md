# DeleteDatasourceInfoById

This API is used to delete information about a specified data source based on the data source ID.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/fdi/instances/{{instance_id}}/datasources/{{datasource_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datasource_id
    required    string    path    Data source ID.
  --instance_id
    required    string    path    Instance ID.
```

## Examples

```bash
hcloud ROMA DeleteDatasourceInfoById --cli-profile=profileName --project_id=value --datasource_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
