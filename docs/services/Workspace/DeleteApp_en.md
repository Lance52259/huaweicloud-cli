# DeleteApp

Deletes an application.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `DELETE /v1/{{project_id}}/app-center/apps/{{app_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_id
    required    string    path    Application ID.
  --reserve_obs_file
    optional    string    query    Whether to retain OBS bucket files when deleting an application. The default value is **false**.
    **true**: retains OBS bucket files when deleting an application
    **false**: deletes OBS bucket files when deleting an application
```

## Examples

```bash
hcloud Workspace DeleteApp --cli-profile=profileName --project_id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
