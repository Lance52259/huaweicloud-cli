# UpdateDataServiceInstanceLtsLog

Enable LTS log dumping for the data service cluster.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/service/instances/{{instance_id}}/lts-log-dump`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --instance_id
    required    string    path    Indicates the cluster ID.
  --log_dump
    optional    boolean    body    Indicates whether to enable the LTS log dump function. The value true indicates that the function is enabled, and the value false indicates that the function is disabled.
  --log_group_id
    optional    string    body    Log group ID.
  --log_group_name
    optional    string    body    Name of a log group.
  --log_stream_id
    optional    string    body    Log stream ID.
  --log_stream_name
    optional    string    body    Log stream ID.
```

## Examples

1. Run `hcloud DataArtsStudio UpdateDataServiceInstanceLtsLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio UpdateDataServiceInstanceLtsLog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "log_dump": true,
    "log_group_id": "value",
    "log_group_name": "value",
    "log_stream_id": "value",
    "log_stream_name": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio UpdateDataServiceInstanceLtsLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
