# ChangeMode

This API is used to configure the security mode of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/mode/change`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --authority_enable
    required    boolean    body    Security mode. Its value can be:
    - true: enabled
    - false: disabled
    Default value: true
  --https_enable
    required    boolean    body    Enable HTTPS. Its value can be:
    - true: enabled
    - false: disabled
    Default value: true
  --admin_pwd
    optional    string    body    Cluster password in security mode.
```

## Examples

1. Run `hcloud CSS ChangeMode/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS ChangeMode/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "admin_pwd": "value",
    "authority_enable": true,
    "https_enable": true
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS ChangeMode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
