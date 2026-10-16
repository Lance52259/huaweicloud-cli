# ExpandVolumes

Expands the disk capacity of a desktop.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/volumes/expand`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_volumes_expansion.[N].desktop_id
    optional    string    body    Desktop ID.
  --desktop_volumes_expansion.[N].new_size
    optional    integer    body    Disk size (GB) after capacity expansion.
  --desktop_volumes_expansion.[N].volume_id
    optional    string    body    Disk ID.
```

## Examples

```bash
hcloud Workspace ExpandVolumes --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the disk capacity expansion task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "41162624-ba52-42f3-bdda-15c6d345ff60"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
