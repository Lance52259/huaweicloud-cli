# UploadPlugin

This interface is used to upload plugins from an OBS bucket to the cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{projectId}}/clusters/{{clusterId}}/plugin/upload`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --clusterId
    required    string    path    Specify the cluster ID of the cluster whose name is to be changed.
  --projectId
    required    string    path    Project ID. For details about how to obtain the project ID and name, see [Obtaining the Project ID and Name](css_03_0071.xml).
  --bucketName
    required    string    body    -
  --pluginObject
    required    string    body    -
```

## Examples

1. Run `hcloud CSS UploadPlugin/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UploadPlugin/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "bucketName": "value",
    "pluginObject": "value"
  },
  "path": {
    "clusterId": "value",
    "projectId": "value"
  }
}
```

```bash
hcloud CSS UploadPlugin/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
