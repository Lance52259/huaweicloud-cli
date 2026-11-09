# DeleteComponent

This API is used to delete an application component based on the component ID.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `DELETE /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
  --force
    optional    boolean    query    Whether to forcibly delete the application component.
```

## Examples

```bash
hcloud ServiceStage DeleteComponent/v2 --cli-profile=profileName --project_id=value --application_id=value --component_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
