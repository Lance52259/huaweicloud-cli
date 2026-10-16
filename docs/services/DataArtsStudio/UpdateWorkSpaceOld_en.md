# UpdateWorkSpaceOld

This API is used to modify a workspace.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/{{instance_id}}/workspace/{{workspace_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DataArts Studio instance ID. For details about how to obtain it, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --workspace_id
    required    string    path    Workspace ID.
  --name
    required    string    body    Workspace name.
  --bad_record_location_name
    optional    string    body    OBS path for DLI dirty data.
  --description
    optional    string    body    Workspace description.
  --eps_id
    optional    string    body    Enterprise project ID.
  --job_log_location_name
    optional    string    body    Job log OBS path.
  --mode
    optional    string    body    Workspace mode. Options: **0**: Basic mode; **1**: Enterprise mode.
  --status
    optional    string    body    Workspace status. Options: **0**: Normal; **5**: Frozen.
```

## Examples

1. Run `hcloud DataArtsStudio UpdateWorkSpaceOld --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateWorkSpaceOld --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bad_record_location_name": "value",
    "description": "value",
    "eps_id": "value",
    "job_log_location_name": "value",
    "mode": "value",
    "name": "value",
    "status": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateWorkSpaceOld --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
