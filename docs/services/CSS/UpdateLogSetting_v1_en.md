# UpdateLogSetting

This API is used to modify basic log configurations.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/logs/settings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose basic log configurations you want to modify.
  --agency
    optional    string    body    Agency name. You can create an agency to allow CSS to call other cloud services.
  --auto_enable
    optional    boolean    body    Is automatic backup enabled for cluster logs?
  --index_prefix
    optional    string    body    Set the index prefix for saving logs.
  --keep_days
    optional    integer    body    Modify the number of days for which the log is retained.
  --log_base_path
    optional    string    body    Storage path of backed up logs in the OBS bucket.
  --log_bucket
    optional    string    body    Name of the OBS bucket for storing logs.
  --period
    optional    string    body    Cluster log backup start time.
  --target_cluster_id
    optional    string    body    Set the target cluster ID for saving logs.
```

## Examples

1. Run `hcloud CSS UpdateLogSetting/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateLogSetting/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "agency": "value",
    "auto_enable": true,
    "index_prefix": "value",
    "keep_days": 1,
    "log_base_path": "value",
    "log_bucket": "value",
    "period": "value",
    "target_cluster_id": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateLogSetting/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
