# ResizeDesktopPool

Modifies desktop pool specifications.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/desktop-pools/{{pool_id}}/resize`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_id
    required    string    path    Specifies the desktop pool ID.
  --product_id
    required    string    body    Specifies the product ID of the target specifications.
  --desktop_ids.[N]
    optional    array<string>    body    Desktop ID.
  --flavor_id
    optional    string    body    Product specification ID.
  --handle_type
    optional    string    body    Processing type.
    - **ONLY_FOR_EXPAND**: only added desktops
    - **FOR_EXPAND_AND_IDLE**: added and idle desktops
    - **FOR_EXPAND_AND_ALL**: added and existing desktops
  --mode
    optional    string    body    Whether specifications can be modified when the desktop is started. The value is fixed to **STOP_DESKTOP**. If the desktop has been started, the desktop will be stopped before the specifications are modified.
```

## Examples

1. Run `hcloud Workspace ResizeDesktopPool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ResizeDesktopPool --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "desktop_ids": [
      {}
    ],
    "flavor_id": "value",
    "handle_type": "value",
    "mode": "value",
    "product_id": "value"
  },
  "path": {
    "pool_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ResizeDesktopPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    ID of the cloud desktop creation task.
  jobs.[N].desktop_id
    string    Desktop ID.
  jobs.[N].job_id
    string    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "302baff8-3e19-437e-bab3-a2ba2fd15175",
  "jobs": [
    {
      "desktop_id": "c76be6ed-cdc9-4d00-887a-e08ffec6fd1e",
      "job_id": "10fc637a-286a-49d5-81d8-42c0bec3ecbb"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
