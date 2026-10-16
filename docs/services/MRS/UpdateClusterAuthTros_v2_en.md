# UpdateClusterAuthTros

Enable/Disable cluster interface authorization

- Service: MRS (MRS)
- API Version: v2
- Request: `POST /v2/{{project_id}}/clusters/{{cluster_id}}/manager-auth`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --auth_type
    required    number    body    0 indicates the normal authorization for the cluster interface authorization
  --enable
    required    boolean    body    Operation cluster interface authorization to enable or disable
  --expire_time
    optional    number    body    Configured when enable is set to true, indicating the authorization expiration time.If this value is not provided, the default authorization time is set to a week
```

## Examples

1. Run `hcloud MRS UpdateClusterAuthTros/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud MRS UpdateClusterAuthTros/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "auth_type": 1,
    "enable": true,
    "expire_time": 1
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MRS UpdateClusterAuthTros/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
