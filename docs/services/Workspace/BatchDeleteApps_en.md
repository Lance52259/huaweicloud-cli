# BatchDeleteApps

Deletes applications in batches.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v1/{{project_id}}/app-center/apps/actions/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N]
    required    array<string>    body    Unique ID.
  --reserve_obs_file
    optional    boolean    body    Whether to retain OBS bucket files. If this parameter is set to **false** (default), OBS bucket files will be deleted when an application is deleted.
    **true**: OBS bucket files are retained. No operation is performed.
    **false**: OBS bucket files will be deleted when an application is deleted.
```

## Examples

1. Run `hcloud Workspace BatchDeleteApps --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace BatchDeleteApps --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "items": [
      {}
    ],
    "reserve_obs_file": true
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace BatchDeleteApps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
