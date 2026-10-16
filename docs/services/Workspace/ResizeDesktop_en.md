# ResizeDesktop

Only the CPU and memory can be modified. The disks cannot be changed, and the specifications can only be changed to different ones.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktops/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --mode
    required    string    body    Whether specifications can be modified when the desktop is started. The value is fixed to **STOP_DESKTOP**. If the desktop has been started, the desktop will be stopped before the specifications are modified.
  --product_id
    required    string    body    Package ID. For a batch operation, VMs of the same specifications are used.
  --auto_placement
    optional    string    body    Whether to enable automatic placement. This parameter is used when the specifications of a DeH desktop are changed. The default value is **off** (disabled). You can change the value to **on** to enable automatic placement.
  --desktop_pool_id
    optional    string    body    Desktop pool ID.
  --desktops.[N].desktop_id
    optional    string    body    Desktop ID.
```

## Examples

1. Run `hcloud Workspace ResizeDesktop --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ResizeDesktop --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auto_placement": "value",
    "desktop_pool_id": "value",
    "desktops": [
      {
        "desktop_id": "value"
      }
    ],
    "mode": "value",
    "product_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ResizeDesktop --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  
    string    API response base class, which is used for the response **200** of former APIs and is not included in documents.
  
    object    -
  jobs.[N]
    array<string>    Job response for modifying desktop specifications.
  job_id
    string    Specifies the ID of the specification modification task.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "c566b960-69d1-44ec-9397-2172fdd01xxx",
  "jobs": [
    {
      "desktop_id": "c566b960-69d1-44ec-9397-2172fdd015d9",
      "job_id": "41162624-ba52-42f3-bdda-15c6d345ff60"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
